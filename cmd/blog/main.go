package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"syscall"
	"time"

	"github.com/dustedcodes/go-pkg/config/dotenv"
	"github.com/dustedcodes/go-pkg/http/middleware/assets"
	"github.com/dustedcodes/go-pkg/http/middleware/firewall"
	"github.com/dustedcodes/go-pkg/http/middleware/healthz"
	"github.com/dustedcodes/go-pkg/http/middleware/mware"
	"github.com/dustedcodes/go-pkg/http/middleware/proxy"
	"github.com/dustedcodes/go-pkg/http/middleware/recoverer"
	"github.com/dustedcodes/go-pkg/http/middleware/redirect"
	"github.com/dustedcodes/go-pkg/logging/handlers/prettylog"
	"github.com/dustedcodes/go-pkg/logging/middlewares/httplogger"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/cmd/blog/web"
	"github.com/dustedcodes/blog/internal/blog"
	"github.com/dustedcodes/blog/internal/config"
)

const (
	readHeaderTimeout = 3 * time.Second
	readTimeout       = 5 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second
	maxHeaderBytes    = 8 << 10 // 8 KiB
	shutdownTimeout   = 10 * time.Second
)

func main() {
	err := run()
	if err != nil {
		slog.Error("Application terminated with error.", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// -----------------------------
	// Load config
	// -----------------------------
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := dotenv.Load(".env", true)
	if err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}
	cfg := config.Load()

	// -----------------------------
	// Init default logger
	// -----------------------------
	var logHandler slog.Handler
	if cfg.IsProduction() {
		logHandler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level:     cfg.MinLogLevel(),
			AddSource: false,
		})
	} else {
		logHandler = prettylog.NewHandler(&slog.HandlerOptions{
			Level:     cfg.MinLogLevel(),
			AddSource: false,
		})
	}
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	// ----------------------------------------
	// Bootstrap:
	// ----------------------------------------
	assetMiddleware, err :=
		assets.NewMiddleware(
			"dist/assets/",
			"public, max-age=15552000",
			!cfg.IsProduction(),
			false)
	if err != nil {
		return fmt.Errorf("failed to initialize asset middleware: %w", err)
	}
	siteAssets := &model.Assets{
		CSSPath: assetMiddleware.CSS.VirtualFileName,
		JSPath:  assetMiddleware.JS.VirtualFileName,
	}
	blogPosts, err := blog.ReadPosts(ctx, blog.DefaultBlogPostPath)
	if err != nil {
		return fmt.Errorf("failed to read blog posts: %w", err)
	}
	// Sort blog posts by date (newest first).
	sort.Slice(blogPosts, func(i, j int) bool {
		return blogPosts[i].PublishDate.After(blogPosts[j].PublishDate)
	})
	webHandler := web.NewHandler(
		cfg,
		siteAssets,
		blogPosts)

	// ----------------------------------------
	// Web Server:
	// ----------------------------------------
	middleware := mware.Bind(
		recoverer.HandlePanics(webHandler.Recover),
		web.SecurityHeaders(cfg.IsProduction()),
		healthz.LivenessProbe,
		proxy.ForwardedHeaders(cfg.ProxyCount),
		web.SanitizeRequestID,
		httplogger.RequestScoped(httplogger.Config{
			BaseHandler: logHandler,
			AddTrace:    true,
			LogRequest:  true,
			ExcludeHeaders: []string{
				"Authorization",
				"Proxy-Authorization",
				"Cookie",
				"Set-Cookie",
				"X-Api-Key",
			},
		}),
		web.AllowHosts(cfg.IsProduction(), cfg.AllowedHosts()...),
		redirect.Hosts(cfg.DomainRedirects(), cfg.RedirectWWW),
		redirect.ForceHTTPS(
			cfg.IsProduction(),
			cfg.PublicHosts()...),
		web.StripTrailingSlash,
		firewall.LimitRequestSize(cfg.MaxRequestSize),
		assetMiddleware.ServeFiles,
	)
	webApp := middleware(webHandler)

	// -----------------------------
	// Launch web server
	// -----------------------------
	logger.Info("Starting server...",
		"network.local.address", cfg.ServerAddress(),
		"network.local.port", cfg.HTTPPort,
		"server.address", cfg.BaseURL)
	httpServer := &http.Server{
		Addr:              cfg.ServerAddress(),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		Handler:           webApp,
		MaxHeaderBytes:    maxHeaderBytes,
	}

	serverErr := make(chan error, 1)
	go func() {
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case srvErr := <-serverErr:
		if srvErr != nil {
			return fmt.Errorf("HTTP server failed: %w", srvErr)
		}
		return nil
	case <-ctx.Done():
		logger.Info("Shutdown signal received, stopping server...")
	}

	if cfg.ShutdownDrainDelay > 0 {
		logger.Info("Waiting for load balancer endpoints to drain...",
			"delay", cfg.ShutdownDrainDelay.String())
		time.Sleep(cfg.ShutdownDrainDelay)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err = httpServer.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("failed to gracefully shut down HTTP server: %w", err)
	}

	logger.Info("Server stopped cleanly.")
	return nil
}
