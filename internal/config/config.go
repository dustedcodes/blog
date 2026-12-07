package config

import (
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/dustedcodes/go-pkg/config/env"
)

const (
	defaultMaxRequestSize    = 4096
	defaultProdDrainDuration = 5 * time.Second
)

type Config struct {
	EnvironmentName    string
	LogLevel           slog.Leveler
	ApplicationName    string
	ApplicationVersion string
	HTTPPort           int
	ProxyCount         int
	PublicHost         string
	BaseURL            string
	RedirectWWW        bool
	CDN                string
	MaxRequestSize     int64
	DisqusShortname    string
	ShutdownDrainDelay time.Duration
}

func parseLogLevel(value string) slog.Leveler {
	if len(value) == 0 {
		return slog.LevelInfo
	}

	level := strings.ToLower(strings.Trim(value, " "))

	if level == "debug" || level == "dbg" {
		return slog.LevelDebug
	}
	if level == "info" || level == "information" {
		return slog.LevelInfo
	}
	if level == "warning" || level == "warn" {
		return slog.LevelWarn
	}
	if level == "error" || level == "err" {
		return slog.LevelError
	}

	i, err := strconv.Atoi(value)
	if err == nil {
		return slog.Level(i)
	}

	return slog.LevelInfo
}

func (c *Config) MinLogLevel() slog.Leveler {
	return c.LogLevel
}

func (c *Config) IsProduction() bool {
	return strings.ToLower(c.EnvironmentName) == "production"
}

func (c *Config) HotReload() bool {
	return !c.IsProduction()
}

func (c *Config) ServerAddress() string {
	return ":" + strconv.Itoa(c.HTTPPort)
}

func (c *Config) PublicHosts() []string {
	return []string{c.PublicHost}
}

func (c *Config) AllowedHosts() []string {
	hosts := []string{c.PublicHost}
	if c.RedirectWWW {
		hosts = append(hosts, "www."+c.PublicHost)
	}

	return hosts
}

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

func Load() *Config {
	envName := env.GetOrDefault("ENV_NAME", "Development")
	defaultDrainDelay := time.Duration(0)
	if strings.EqualFold(envName, "production") {
		defaultDrainDelay = defaultProdDrainDuration
	}

	return &Config{
		EnvironmentName:    envName,
		LogLevel:           parseLogLevel(env.GetOrDefault("LOG_LEVEL", "Debug")),
		ApplicationName:    env.GetOrDefault("APP_NAME", "dustedcodes"),
		ApplicationVersion: env.GetOrDefault("APP_VERSION", "0.1.0"),
		HTTPPort:           env.GetIntOrDefault("HTTP_PORT", 3000),
		ProxyCount:         env.GetIntOrDefault("PROXY_COUNT", 0),
		PublicHost:         env.GetOrDefault("PUBLIC_HOST", "dusted.codes"),
		BaseURL:            env.GetOrDefault("BASE_URL", "https://dusted.codes"),
		RedirectWWW:        env.GetBoolOrDefault("REDIRECT_WWW", false),
		CDN:                env.GetOrDefault("CDN", "https://cdn.dusted.codes"),
		MaxRequestSize:     int64(env.GetIntOrDefault("MAX_REQUEST_SIZE", defaultMaxRequestSize)),
		DisqusShortname:    env.GetOrDefault("DISQUS_SHORTNAME", ""),
		ShutdownDrainDelay: env.GetDurationOrDefault("SHUTDOWN_DRAIN_DELAY", defaultDrainDelay),
	}
}
