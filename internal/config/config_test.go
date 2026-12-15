package config_test

import (
	"log/slog"
	"net/netip"
	"testing"
	"time"

	"github.com/dustedcodes/blog/internal/config"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"ENV_NAME",
		"LOG_LEVEL",
		"APP_NAME",
		"APP_VERSION",
		"HTTP_PORT",
		"PROXY_COUNT",
		"TRUSTED_PROXIES",
		"PUBLIC_HOST",
		"BASE_URL",
		"REDIRECT_WWW",
		"CDN",
		"MAX_REQUEST_SIZE",
		"DISQUS_SHORTNAME",
		"SHUTDOWN_DRAIN_DELAY",
	}
	for _, k := range keys {
		t.Setenv(k, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearConfigEnv(t)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.IsProduction() {
		t.Error("IsProduction() = true, want false")
	}
	if !cfg.HotReload() {
		t.Error("HotReload() = false, want true")
	}
	if cfg.MinLogLevel() != slog.LevelDebug {
		t.Errorf("MinLogLevel() = %v, want %v", cfg.MinLogLevel(), slog.LevelDebug)
	}
	if cfg.ServerAddress() != ":3000" {
		t.Errorf("ServerAddress() = %q, want %q", cfg.ServerAddress(), ":3000")
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("TrustedProxies = %v, want empty (fail closed)", cfg.TrustedProxies)
	}
	if cfg.ShutdownDrainDelay != 0 {
		t.Errorf("ShutdownDrainDelay = %v, want 0 in development", cfg.ShutdownDrainDelay)
	}
	if len(cfg.DomainRedirects()) != 0 {
		t.Errorf("DomainRedirects() = %v, want empty when REDIRECT_WWW=false", cfg.DomainRedirects())
	}
	if got := cfg.AllowedHosts(); len(got) != 1 || got[0] != "dusted.codes" {
		t.Errorf("AllowedHosts() = %v, want [dusted.codes]", got)
	}
}

func TestLoadProduction(t *testing.T) {
	clearConfigEnv(t)

	t.Setenv("ENV_NAME", "Production")
	t.Setenv("LOG_LEVEL", "INFO")
	t.Setenv("HTTP_PORT", "8080")
	t.Setenv("PROXY_COUNT", "2")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 127.0.0.1")
	t.Setenv("PUBLIC_HOST", "dusted.codes")
	t.Setenv("REDIRECT_WWW", "true")
	t.Setenv("MAX_REQUEST_SIZE", "8192")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if !cfg.IsProduction() {
		t.Error("IsProduction() = false, want true")
	}
	if cfg.HotReload() {
		t.Error("HotReload() = true, want false")
	}
	if cfg.MinLogLevel() != slog.LevelInfo {
		t.Errorf("MinLogLevel() = %v, want %v", cfg.MinLogLevel(), slog.LevelInfo)
	}
	if cfg.ServerAddress() != ":8080" {
		t.Errorf("ServerAddress() = %q, want %q", cfg.ServerAddress(), ":8080")
	}
	if cfg.ProxyCount != 2 {
		t.Errorf("ProxyCount = %d, want 2", cfg.ProxyCount)
	}
	wantPrefixes := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("127.0.0.1/32"),
	}
	if len(cfg.TrustedProxies) != len(wantPrefixes) {
		t.Fatalf("TrustedProxies = %v, want %v", cfg.TrustedProxies, wantPrefixes)
	}
	for i, want := range wantPrefixes {
		if cfg.TrustedProxies[i] != want {
			t.Errorf("TrustedProxies[%d] = %v, want %v", i, cfg.TrustedProxies[i], want)
		}
	}
	if cfg.ShutdownDrainDelay != 5*time.Second {
		t.Errorf("ShutdownDrainDelay = %v, want 5s", cfg.ShutdownDrainDelay)
	}
	redirects := cfg.DomainRedirects()
	if redirects["www.dusted.codes"] != "dusted.codes" {
		t.Errorf("DomainRedirects() = %v, want www.dusted.codes -> dusted.codes", redirects)
	}
	allowed := cfg.AllowedHosts()
	if len(allowed) != 2 || allowed[0] != "dusted.codes" || allowed[1] != "www.dusted.codes" {
		t.Errorf("AllowedHosts() = %v, want [dusted.codes www.dusted.codes]", allowed)
	}
	if cfg.MaxRequestSize != 8192 {
		t.Errorf("MaxRequestSize = %d, want 8192", cfg.MaxRequestSize)
	}
}

func TestLoadValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		key  string
		val  string
	}{
		{name: "invalid log level", key: "LOG_LEVEL", val: "NOT_A_LEVEL"},
		{name: "non-numeric port", key: "HTTP_PORT", val: "abc"},
		{name: "zero port", key: "HTTP_PORT", val: "0"},
		{name: "port too high", key: "HTTP_PORT", val: "70000"},
		{name: "negative proxy count", key: "PROXY_COUNT", val: "-1"},
		{name: "invalid trusted proxies", key: "TRUSTED_PROXIES", val: "not-a-cidr"},
		{name: "invalid redirect www", key: "REDIRECT_WWW", val: "maybe"},
		{name: "negative max request size", key: "MAX_REQUEST_SIZE", val: "-5"},
		{name: "invalid drain delay", key: "SHUTDOWN_DRAIN_DELAY", val: "forever"},
		{name: "negative drain delay", key: "SHUTDOWN_DRAIN_DELAY", val: "-1s"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv(tc.key, tc.val)

			if _, err := config.Load(); err == nil {
				t.Fatalf("Load() with %s=%q succeeded, want error", tc.key, tc.val)
			}
		})
	}
}
