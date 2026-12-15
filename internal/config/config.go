// Package config loads and validates application configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/dustedcodes/go-pkg/config/env"
	"github.com/dustedcodes/go-pkg/logging/handler/logfmt"
)

const (
	defaultHTTPPort          = 3000
	defaultMaxRequestSize    = 4096
	defaultProdDrainDuration = 5 * time.Second
	maxTCPPort               = 65535
)

// Config holds the runtime configuration for the blog web application.
type Config struct {
	EnvironmentName    string
	LogLevel           slog.Leveler
	ApplicationName    string
	ApplicationVersion string
	HTTPPort           int
	ProxyCount         int
	TrustedProxies     []netip.Prefix
	PublicHost         string
	BaseURL            string
	RedirectWWW        bool
	CDN                string
	MaxRequestSize     int64
	DisqusShortname    string
	ShutdownDrainDelay time.Duration
}

// MinLogLevel returns the configured minimum slog level.
func (c *Config) MinLogLevel() slog.Leveler {
	return c.LogLevel
}

// IsProduction reports whether the application is running in the production environment.
func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.EnvironmentName, "production")
}

// HotReload reports whether templates, assets, and articles should reload from disk per request.
func (c *Config) HotReload() bool {
	return !c.IsProduction()
}

// ServerAddress returns the TCP listen address (":<port>") for the HTTP server.
func (c *Config) ServerAddress() string {
	return ":" + strconv.Itoa(c.HTTPPort)
}

// PublicHosts returns the canonical public hosts served by the application.
func (c *Config) PublicHosts() []string {
	return []string{c.PublicHost}
}

// AllowedHosts returns all hosts accepted by the Host allowlist middleware.
func (c *Config) AllowedHosts() []string {
	hosts := []string{c.PublicHost}
	if c.RedirectWWW {
		hosts = append(hosts, "www."+c.PublicHost)
	}

	return hosts
}

// DomainRedirects returns the host-to-canonical-host redirect map (e.g. www to apex).
func (c *Config) DomainRedirects() map[string]string {
	redirects := map[string]string{}

	if c.RedirectWWW {
		for _, dest := range c.PublicHosts() {
			from := "www." + dest
			redirects[from] = dest
		}
	}

	return redirects
}

// Load reads and validates application configuration from environment variables.
func Load() (*Config, error) {
	envName := env.String("ENV_NAME", "Development")
	defaultDrainDelay := time.Duration(0)
	if strings.EqualFold(envName, "production") {
		defaultDrainDelay = defaultProdDrainDuration
	}

	logLevel, err := logfmt.ParseLevel(env.String("LOG_LEVEL", "Debug"))
	if err != nil {
		return nil, fmt.Errorf("invalid LOG_LEVEL: %w", err)
	}

	httpPort, err := env.Int("HTTP_PORT", defaultHTTPPort)
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT: %w", err)
	}
	if httpPort < 1 || httpPort > maxTCPPort {
		return nil, fmt.Errorf("invalid HTTP_PORT: must be between 1 and %d", maxTCPPort)
	}

	proxyCount, err := env.Int("PROXY_COUNT", 0)
	if err != nil {
		return nil, fmt.Errorf("invalid PROXY_COUNT: %w", err)
	}
	if proxyCount < 0 {
		return nil, fmt.Errorf("invalid PROXY_COUNT: must not be negative")
	}

	trustedProxies, err := env.Prefixes("TRUSTED_PROXIES", nil)
	if err != nil {
		return nil, fmt.Errorf("invalid TRUSTED_PROXIES: %w", err)
	}

	redirectWWW, err := env.Bool("REDIRECT_WWW", false)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIRECT_WWW: %w", err)
	}

	maxRequestSize, err := env.Int64("MAX_REQUEST_SIZE", defaultMaxRequestSize)
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_REQUEST_SIZE: %w", err)
	}
	if maxRequestSize < 0 {
		return nil, fmt.Errorf("invalid MAX_REQUEST_SIZE: must not be negative")
	}

	shutdownDrainDelay, err := env.Duration("SHUTDOWN_DRAIN_DELAY", defaultDrainDelay)
	if err != nil {
		return nil, fmt.Errorf("invalid SHUTDOWN_DRAIN_DELAY: %w", err)
	}
	if shutdownDrainDelay < 0 {
		return nil, fmt.Errorf("invalid SHUTDOWN_DRAIN_DELAY: must not be negative")
	}

	return &Config{
		EnvironmentName:    envName,
		LogLevel:           logLevel,
		ApplicationName:    env.String("APP_NAME", "dustedcodes"),
		ApplicationVersion: env.String("APP_VERSION", "0.1.0"),
		HTTPPort:           httpPort,
		ProxyCount:         proxyCount,
		TrustedProxies:     trustedProxies,
		PublicHost:         env.String("PUBLIC_HOST", "dusted.codes"),
		BaseURL:            env.String("BASE_URL", "https://dusted.codes"),
		RedirectWWW:        redirectWWW,
		CDN:                env.String("CDN", "https://cdn.dusted.codes"),
		MaxRequestSize:     maxRequestSize,
		DisqusShortname:    env.String("DISQUS_SHORTNAME", ""),
		ShutdownDrainDelay: shutdownDrainDelay,
	}, nil
}
