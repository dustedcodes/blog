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
	"github.com/dustedcodes/go-pkg/http/middleware/headers"
	"github.com/dustedcodes/go-pkg/http/middleware/healthz"
	"github.com/dustedcodes/go-pkg/http/middleware/mware"
	"github.com/dustedcodes/go-pkg/http/middleware/proxy"
	"github.com/dustedcodes/go-pkg/http/middleware/recoverer"
	"github.com/dustedcodes/go-pkg/http/middleware/redirect"
	"github.com/dustedcodes/go-pkg/logging/handlers/logfmt"
	"github.com/dustedcodes/go-pkg/logging/middlewares/httplogger"

	"github.com/dustedcodes/blog/cmd/blog/model"
	"github.com/dustedcodes/blog/cmd/blog/web"
	"github.com/dustedcodes/blog/internal/blog"
	"github.com/dustedcodes/blog/internal/config"
)

const (
	readHeaderTimeout  = 3 * time.Second
	readTimeout        = 5 * time.Second
	writeTimeout       = 10 * time.Second
	idleTimeout        = 60 * time.Second
	maxHeaderBytes     = 8 << 10 // 8 KiB
	shutdownTimeout    = 10 * time.Second
	hstsMaxAgeTwoYears = 60 * 60 * 24 * 365 * 2
	permissionsPolicy  = "accelerometer=(), camera=(), geolocation=(), gyroscope=(), " +
		"magnetometer=(), microphone=(), payment=(), usb=()"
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
	logHandler := logfmt.NewHandler(&logfmt.Options{
		Level:          cfg.MinLogLevel(),
		ServiceName:    cfg.ApplicationName,
		ServiceVersion: cfg.ApplicationVersion,
		Color:          !cfg.IsProduction(),
	})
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
	hstsMaxAge := 0
	var allowHostsMiddleware func(http.Handler) http.Handler
	if cfg.IsProduction() {
		hstsMaxAge = hstsMaxAgeTwoYears
		allowHostsMiddleware = firewall.AllowHosts(cfg.AllowedHosts(), nil)
	}

	middleware := mware.Bind(
		recoverer.HandlePanics(webHandler.Recover),
		headers.SecurityWithOptions(headers.SecurityOptions{
			HSTSMaxAge:                hstsMaxAge,
			HSTSIncludeSubDomains:     cfg.IsProduction(),
			FrameOptions:              "DENY",
			ReferrerPolicy:            "strict-origin-when-cross-origin",
			PermissionsPolicy:         permissionsPolicy,
			CrossOriginOpenerPolicy:   "same-origin",
			CrossOriginResourcePolicy: "same-site",
		}),
		healthz.LivenessProbe,
		proxy.ForwardedHeaders(cfg.ProxyCount),
		httplogger.RequestScoped(httplogger.Config{
			BaseHandler:          logHandler,
			AddTrace:             false,
			LogRequest:           true,
			DisableHeaderLogging: true,
		}),
		allowHostsMiddleware,
		redirect.Hosts(cfg.DomainRedirects(), cfg.RedirectWWW),
		redirect.ForceHTTPS(
			cfg.IsProduction(),
			cfg.PublicHosts()...),
		redirect.TrailingSlash,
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
