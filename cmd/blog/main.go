// Package main runs the Dusted Codes static blog HTTP server.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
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
	readHeaderTimeout   = 3 * time.Second
	readTimeout         = 5 * time.Second
	writeTimeout        = 10 * time.Second
	idleTimeout         = 60 * time.Second
	maxHeaderBytes      = 8 << 10 // 8 KiB
	shutdownTimeout     = 10 * time.Second
	assetsCacheHeader   = "public, max-age=15552000"
	defaultLocalCDNPath = "../../cdn"
	permissionsPolicy   = "accelerometer=(), camera=(), geolocation=(), gyroscope=(), " +
		"magnetometer=(), microphone=(), payment=(), usb=()"

	// contentSecurityPolicy is deliberately minimal: it only restricts directives that
	// don't fall back to default-src (base-uri, frame-ancestors) plus plugins (object-src),
	// so it never blocks scripts, styles, images, fonts, media, iframes, or fetches that
	// future templates or blog posts may add, while still preventing <base> tag
	// hijacking of relative URLs, legacy plugin execution, and clickjacking.
	contentSecurityPolicy = "base-uri 'self'; object-src 'none'; frame-ancestors 'none'"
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

// openLocalCDNRoot opens path as a confined root for local development CDN serving.
// If path does not exist (for example inside a container image), it logs a warning and
// returns (nil, false, nil) so the server falls back to cfg.CDN.
func openLocalCDNRoot(logger *slog.Logger, path, cdnURL string) (*os.Root, bool, error) {
	cdnRoot, err := os.OpenRoot(path)
	switch {
	case err == nil:
		return cdnRoot, true, nil
	case errors.Is(err, fs.ErrNotExist):
		logger.Warn("Local CDN directory not found; serving CDN URLs directly.",
			slog.String("dir", path),
			slog.String("cdn", cdnURL))
		return nil, false, nil
	default:
		return nil, false, fmt.Errorf("failed to open local CDN directory: %w", err)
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
	cdnFS fs.FS,
	readyCheck func(context.Context) error,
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
		cdnFS,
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
			ContentSecurityPolicy:     contentSecurityPolicy,
			CrossOriginOpenerPolicy:   headers.COOPSameOrigin,
			CrossOriginResourcePolicy: headers.CORPSameSite,
		}),
		healthz.Probe("/livez", nil),
		healthz.Probe("/readyz", readyCheck),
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

	var cdnFS fs.FS
	if !cfg.IsProduction() {
		cdnRoot, ok, cdnErr := openLocalCDNRoot(logger, defaultLocalCDNPath, cfg.CDN)
		if cdnErr != nil {
			return cdnErr
		}
		if ok {
			defer closeRoot(logger, defaultLocalCDNPath, cdnRoot)
			cdnFS = cdnRoot.FS()
		}
	}

	// ----------------------------------------
	// Bootstrap web application
	// ----------------------------------------
	var ready readiness

	webApp, err := buildHandler(
		ctx,
		cfg,
		logHandler,
		logger,
		assetsRoot.FS(),
		templatesRoot.FS(),
		articlesRoot.FS(),
		cdnFS,
		ready.Check,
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
		slog.String("server.address", cfg.BaseURL),
		slog.String("service.commit", cfg.ApplicationCommit),
		slog.String("service.built_at", cfg.ApplicationBuiltAt))
	httpServer := &http.Server{
		Addr:              cfg.ServerAddress(),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		Handler:           webApp,
		MaxHeaderBytes:    maxHeaderBytes,
	}

	listener, err := net.Listen("tcp", httpServer.Addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", httpServer.Addr, err)
	}

	return serve(ctx, logger, httpServer, listener, &ready, cfg.ShutdownDrainDelay)
}

// serve runs srv on ln until ctx is cancelled, then marks the instance not ready,
// waits drainDelay so load balancers observe the failing /readyz probe, and shuts
// srv down gracefully. It returns early with an error if the server fails.
func serve(
	ctx context.Context,
	logger *slog.Logger,
	srv *http.Server,
	ln net.Listener,
	ready *readiness,
	drainDelay time.Duration,
) error {
	serverErr := make(chan error, 1)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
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
		ready.StartDraining()
		logger.Info("Shutdown signal received, stopping server...")
	}

	if drainDelay > 0 {
		logger.Info("Waiting for load balancer endpoints to drain...",
			slog.String("delay", drainDelay.String()))
		time.Sleep(drainDelay)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("failed to gracefully shut down HTTP server: %w", err)
	}

	logger.Info("Server stopped cleanly.")
	return nil
}
