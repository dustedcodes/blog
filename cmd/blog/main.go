// Package main runs the Dusted Codes static blog HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/dustedcodes/go-pkg/config/dotenv"
	"github.com/dustedcodes/go-pkg/http/middleware/assets"
	"github.com/dustedcodes/go-pkg/http/middleware/chain"
	"github.com/dustedcodes/go-pkg/http/middleware/firewall"
	"github.com/dustedcodes/go-pkg/http/middleware/headers"
	"github.com/dustedcodes/go-pkg/http/middleware/healthz"
	"github.com/dustedcodes/go-pkg/http/middleware/proxy"
	"github.com/dustedcodes/go-pkg/http/middleware/recoverer"
	"github.com/dustedcodes/go-pkg/http/middleware/redirect"
	"github.com/dustedcodes/go-pkg/http/middleware/requestlog"
	"github.com/dustedcodes/go-pkg/logging/handler/logfmt"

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
	assetsCacheHeader = "public, max-age=15552000"
	permissionsPolicy = "accelerometer=(), camera=(), geolocation=(), gyroscope=(), " +
		"magnetometer=(), microphone=(), payment=(), usb=()"
)

func main() {
	if err := run(); err != nil {
		slog.Error("Application terminated with error.", slog.Any("error", err))
		os.Exit(1)
	}
}

func closeRoot(logger *slog.Logger, name string, root *os.Root) {
	if err := root.Close(); err != nil {
		logger.Warn("Failed to close root directory.", slog.String("dir", name), slog.Any("error", err))
	}
}

func buildHandler(
	ctx context.Context,
	cfg *config.Config,
	logHandler slog.Handler,
	logger *slog.Logger,
	assetsFS fs.FS,
	templatesFS fs.FS,
	articlesFS fs.FS,
) (http.Handler, error) {
	assetMiddleware, err := assets.New(assetsFS, assets.Options{
		CacheControl: assetsCacheHeader,
		DevMode:      !cfg.IsProduction(),
		Logger:       logger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize asset middleware: %w", err)
	}

	siteAssets := &model.Assets{
		CSSPath: assetMiddleware.CSSPath(),
		JSPath:  assetMiddleware.JSPath(),
	}

	blogPosts, err := blog.ReadPosts(ctx, articlesFS)
	if err != nil {
		return nil, fmt.Errorf("failed to read blog posts: %w", err)
	}
	// Sort blog posts by date (newest first).
	slices.SortFunc(blogPosts, func(a, b *blog.Post) int {
		return b.PublishDate.Compare(a.PublishDate)
	})

	webHandler, err := web.NewHandler(
		cfg,
		siteAssets,
		templatesFS,
		articlesFS,
		blogPosts)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize web handler: %w", err)
	}

	var (
		hstsMaxAge              time.Duration
		allowHostsMiddleware    chain.Middleware
		redirectHostsMiddleware chain.Middleware
		forceHTTPSMiddleware    chain.Middleware
	)

	if cfg.IsProduction() {
		hstsMaxAge = headers.HSTSTwoYears

		allowHostsMiddleware, err = firewall.AllowHosts(cfg.AllowedHosts(), nil)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize host allowlist middleware: %w", err)
		}

		forceHTTPSMiddleware, err = redirect.ForceHTTPSFromTrusted(cfg.TrustedProxies, cfg.PublicHosts()...)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize HTTPS redirect middleware: %w", err)
		}
	}

	if domainRedirects := cfg.DomainRedirects(); len(domainRedirects) > 0 {
		redirectHostsMiddleware, err = redirect.HostsFromTrusted(cfg.TrustedProxies, domainRedirects)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize host redirect middleware: %w", err)
		}
	}

	middleware := chain.Compose(
		recoverer.HandlePanics(webHandler.Recover),
		headers.Security(headers.Options{
			HSTSMaxAge:                hstsMaxAge,
			HSTSIncludeSubDomains:     cfg.IsProduction(),
			FrameOptions:              headers.FrameOptionsDeny,
			ReferrerPolicy:            headers.ReferrerPolicyStrictOriginWhenCrossOrigin,
			PermissionsPolicy:         permissionsPolicy,
			CrossOriginOpenerPolicy:   headers.COOPSameOrigin,
			CrossOriginResourcePolicy: headers.CORPSameSite,
		}),
		healthz.LivenessProbe,
		proxy.ForwardedHeadersFromTrusted(cfg.TrustedProxies, cfg.ProxyCount),
		requestlog.Middleware(requestlog.Options{
			BaseHandler:    logHandler,
			TrustedProxies: cfg.TrustedProxies,
		}),
		allowHostsMiddleware,
		redirectHostsMiddleware,
		forceHTTPSMiddleware,
		redirect.TrailingSlash,
		firewall.LimitRequestBody(cfg.MaxRequestSize),
		assetMiddleware.Handler,
	)

	return middleware(webHandler), nil
}

func run() error {
	// -----------------------------
	// Load config
	// -----------------------------
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := dotenv.LoadOptional(".env"); err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// -----------------------------
	// Init default logger
	// -----------------------------
	logHandler := logfmt.NewHandler(logfmt.Options{
		Level:          cfg.MinLogLevel(),
		ServiceName:    cfg.ApplicationName,
		ServiceVersion: cfg.ApplicationVersion,
		Color:          !cfg.IsProduction(),
	})
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	// ----------------------------------------
	// Open confined filesystem roots
	// ----------------------------------------
	assetsRoot, err := os.OpenRoot("dist/assets")
	if err != nil {
		return fmt.Errorf("failed to open assets directory: %w", err)
	}
	defer closeRoot(logger, "dist/assets", assetsRoot)

	templatesRoot, err := os.OpenRoot("dist/templates")
	if err != nil {
		return fmt.Errorf("failed to open templates directory: %w", err)
	}
	defer closeRoot(logger, "dist/templates", templatesRoot)

	articlesRoot, err := os.OpenRoot(blog.DefaultBlogPostPath)
	if err != nil {
		return fmt.Errorf("failed to open articles directory: %w", err)
	}
	defer closeRoot(logger, blog.DefaultBlogPostPath, articlesRoot)

	// ----------------------------------------
	// Bootstrap web application
	// ----------------------------------------
	webApp, err := buildHandler(
		ctx,
		cfg,
		logHandler,
		logger,
		assetsRoot.FS(),
		templatesRoot.FS(),
		articlesRoot.FS(),
	)
	if err != nil {
		return err
	}

	// -----------------------------
	// Launch web server
	// -----------------------------
	logger.Info("Starting server...",
		slog.String("network.local.address", cfg.ServerAddress()),
		slog.Int("network.local.port", cfg.HTTPPort),
		slog.String("server.address", cfg.BaseURL))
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
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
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
			slog.String("delay", cfg.ShutdownDrainDelay.String()))
		time.Sleep(cfg.ShutdownDrainDelay)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to gracefully shut down HTTP server: %w", err)
	}

	logger.Info("Server stopped cleanly.")
	return nil
}
