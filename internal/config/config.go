// Package config loads and validates application configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"runtime/debug"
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
	defaultEnvName           = "Production"
	developmentEnvName       = "Development"
	maxTCPPort               = 65535
	unknownBuildMetadata     = "unknown"
	minCommitHashLen         = 7  // shortest abbreviated git hash
	maxCommitHashLen         = 64 // full SHA-256 git object name
	minBuiltAtYear           = 1970
	maxBuiltAtYear           = 9999 // largest four-digit year RFC 3339 can represent
)

// Config holds the runtime configuration for the blog web application.
type Config struct {
	EnvironmentName    string
	LogLevel           slog.Leveler
	ApplicationName    string
	ApplicationVersion string
	// ApplicationCommit is the lowercase git commit hash from APP_COMMIT, the binary's
	// embedded vcs.revision, or "unknown". It is never empty after Load.
	ApplicationCommit string
	// ApplicationBuiltAt is the UTC RFC 3339 build timestamp from APP_BUILT_AT, or
	// "unknown". It is never empty after Load.
	ApplicationBuiltAt string
	HTTPPort           int
	ProxyCount         int
	TrustedProxies     []netip.Prefix
	PublicHost         string
	BaseURL            string
	RedirectWWW        bool
	CDN                string
	MaxRequestSize     int64
	ShutdownDrainDelay time.Duration
}

// MinLogLevel returns the configured minimum slog level.
func (c *Config) MinLogLevel() slog.Leveler {
	return c.LogLevel
}

// IsProduction reports whether the application runs with production hardening (HSTS,
// host allowlist, forced HTTPS, no /panic, no hot reload). Development is an explicit
// opt-in: every ENV_NAME other than "Development" (case-insensitive), including empty,
// unknown, or misspelled values, is treated as production so the service fails closed.
func (c *Config) IsProduction() bool {
	return !isDevelopment(c.EnvironmentName)
}

func isDevelopment(envName string) bool {
	return strings.EqualFold(strings.TrimSpace(envName), developmentEnvName)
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
//
// ENV_NAME defaults to "Production"; local development must opt in with
// ENV_NAME=Development, which also switches the LOG_LEVEL default from Info to Debug
// and the SHUTDOWN_DRAIN_DELAY default from 5s to 0.
func Load() (*Config, error) {
	envName := env.String("ENV_NAME", defaultEnvName)
	defaultLogLevel := "Info"
	defaultDrainDelay := defaultProdDrainDuration
	if isDevelopment(envName) {
		defaultLogLevel = "Debug"
		defaultDrainDelay = 0
	}

	logLevel, err := logfmt.ParseLevel(env.String("LOG_LEVEL", defaultLogLevel))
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

	builtAt := unknownBuildMetadata
	if rawBuiltAt := env.String("APP_BUILT_AT", ""); rawBuiltAt != "" {
		parsedBuiltAt, err := time.Parse(time.RFC3339, rawBuiltAt)
		if err != nil {
			return nil, errors.New("invalid APP_BUILT_AT: must be an RFC 3339 timestamp")
		}
		// Converting to UTC can shift edge-of-range years (e.g. 0000-01-01 with a
		// positive offset) outside what RFC 3339 can represent, so bound the result.
		parsedBuiltAt = parsedBuiltAt.UTC()
		if year := parsedBuiltAt.Year(); year < minBuiltAtYear || year > maxBuiltAtYear {
			return nil, fmt.Errorf(
				"invalid APP_BUILT_AT: year must be between %d and %d",
				minBuiltAtYear, maxBuiltAtYear)
		}
		builtAt = parsedBuiltAt.Format(time.RFC3339)
	}

	commit := defaultCommit()
	if rawCommit := env.String("APP_COMMIT", ""); rawCommit != "" {
		if !isCommitHash(rawCommit) {
			return nil, fmt.Errorf(
				"invalid APP_COMMIT: must be %d to %d hexadecimal characters",
				minCommitHashLen, maxCommitHashLen)
		}
		commit = strings.ToLower(rawCommit)
	}

	return &Config{
		EnvironmentName:    envName,
		LogLevel:           logLevel,
		ApplicationName:    env.String("APP_NAME", "dustedcodes"),
		ApplicationVersion: env.String("APP_VERSION", "0.1.0"),
		ApplicationCommit:  commit,
		ApplicationBuiltAt: builtAt,
		HTTPPort:           httpPort,
		ProxyCount:         proxyCount,
		TrustedProxies:     trustedProxies,
		PublicHost:         env.String("PUBLIC_HOST", "dusted.codes"),
		BaseURL:            env.String("BASE_URL", "https://dusted.codes"),
		RedirectWWW:        redirectWWW,
		CDN:                env.String("CDN", "https://cdn.dusted.codes"),
		MaxRequestSize:     maxRequestSize,
		ShutdownDrainDelay: shutdownDrainDelay,
	}, nil
}

func defaultCommit() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return unknownBuildMetadata
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" && setting.Value != "" {
			return setting.Value
		}
	}
	return unknownBuildMetadata
}

// isCommitHash reports whether s looks like an abbreviated or full git object name.
func isCommitHash(s string) bool {
	if len(s) < minCommitHashLen || len(s) > maxCommitHashLen {
		return false
	}
	for _, c := range []byte(s) {
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return false
		}
	}
	return true
}
