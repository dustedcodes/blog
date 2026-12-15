package config_test

import (
	"log/slog"
	"net/netip"
	"strings"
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
		"APP_COMMIT",
		"APP_BUILT_AT",
		"HTTP_PORT",
		"PROXY_COUNT",
		"TRUSTED_PROXIES",
		"PUBLIC_HOST",
		"BASE_URL",
		"REDIRECT_WWW",
		"CDN",
		"MAX_REQUEST_SIZE",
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

	// An unset ENV_NAME must fail closed into production hardening.
	if cfg.EnvironmentName != "Production" {
		t.Errorf("EnvironmentName = %q, want Production", cfg.EnvironmentName)
	}
	if !cfg.IsProduction() {
		t.Error("IsProduction() = false, want true when ENV_NAME is unset")
	}
	if cfg.HotReload() {
		t.Error("HotReload() = true, want false when ENV_NAME is unset")
	}
	if cfg.MinLogLevel() != slog.LevelInfo {
		t.Errorf("MinLogLevel() = %v, want %v", cfg.MinLogLevel(), slog.LevelInfo)
	}
	if cfg.ServerAddress() != ":3000" {
		t.Errorf("ServerAddress() = %q, want %q", cfg.ServerAddress(), ":3000")
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("TrustedProxies = %v, want empty (fail closed)", cfg.TrustedProxies)
	}
	if cfg.ShutdownDrainDelay != 5*time.Second {
		t.Errorf("ShutdownDrainDelay = %v, want 5s in production", cfg.ShutdownDrainDelay)
	}
	if len(cfg.DomainRedirects()) != 0 {
		t.Errorf("DomainRedirects() = %v, want empty when REDIRECT_WWW=false", cfg.DomainRedirects())
	}
	if got := cfg.AllowedHosts(); len(got) != 1 || got[0] != "dusted.codes" {
		t.Errorf("AllowedHosts() = %v, want [dusted.codes]", got)
	}
	if cfg.ApplicationVersion != "0.1.0" {
		t.Errorf("ApplicationVersion = %q, want %q", cfg.ApplicationVersion, "0.1.0")
	}
	if cfg.ApplicationCommit == "" {
		t.Error("ApplicationCommit = empty, want non-empty default")
	}
	if cfg.ApplicationBuiltAt != "unknown" {
		t.Errorf("ApplicationBuiltAt = %q, want %q", cfg.ApplicationBuiltAt, "unknown")
	}
}

func TestLoadDevelopmentIsExplicitOptIn(t *testing.T) {
	for _, envName := range []string{"Development", "development", "DEVELOPMENT", "  Development  "} {
		t.Run(envName, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("ENV_NAME", envName)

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
			if cfg.ShutdownDrainDelay != 0 {
				t.Errorf("ShutdownDrainDelay = %v, want 0 in development", cfg.ShutdownDrainDelay)
			}
		})
	}
}

func TestLoadUnknownEnvNameFailsClosed(t *testing.T) {
	for _, envName := range []string{"Production", "production", "Staging", "prod", "Dev", "Developmentx", "test"} {
		t.Run(envName, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("ENV_NAME", envName)

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if !cfg.IsProduction() {
				t.Errorf("ENV_NAME=%q: IsProduction() = false, want true (fail closed)", envName)
			}
			if cfg.HotReload() {
				t.Errorf("ENV_NAME=%q: HotReload() = true, want false", envName)
			}
			if cfg.MinLogLevel() != slog.LevelInfo {
				t.Errorf("ENV_NAME=%q: MinLogLevel() = %v, want %v", envName, cfg.MinLogLevel(), slog.LevelInfo)
			}
		})
	}
}

func TestLoadExplicitLogLevelOverridesEnvironmentDefault(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("LOG_LEVEL", "Debug")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if !cfg.IsProduction() || cfg.MinLogLevel() != slog.LevelDebug {
		t.Errorf("IsProduction()=%v MinLogLevel()=%v, want production with Debug", cfg.IsProduction(), cfg.MinLogLevel())
	}
}

func TestLoadBuildMetadata(t *testing.T) {
	clearConfigEnv(t)

	const wantSHA = "0123456789abcdef0123456789abcdef01234567"
	t.Setenv("APP_VERSION", "4.5.0")
	t.Setenv("APP_COMMIT", wantSHA)
	t.Setenv("APP_BUILT_AT", "2026-12-15T14:09:33+02:00")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.ApplicationVersion != "4.5.0" {
		t.Errorf("ApplicationVersion = %q, want %q", cfg.ApplicationVersion, "4.5.0")
	}
	if cfg.ApplicationCommit != wantSHA {
		t.Errorf("ApplicationCommit = %q, want %q", cfg.ApplicationCommit, wantSHA)
	}
	if cfg.ApplicationBuiltAt != "2026-12-15T12:09:33Z" {
		t.Errorf("ApplicationBuiltAt = %q, want %q", cfg.ApplicationBuiltAt, "2026-12-15T12:09:33Z")
	}
}

func TestLoadBuildMetadataNormalization(t *testing.T) {
	tests := []struct {
		name       string
		commit     string
		builtAt    string
		wantCommit string // empty means "any non-empty value" (falls back to vcs.revision or unknown)
		wantBuilt  string
	}{
		{
			name:      "unset values never surface as empty",
			wantBuilt: "unknown",
		},
		{
			// Docker sets ENV APP_COMMIT="" / APP_BUILT_AT="" when no build arg is passed.
			name:      "whitespace-only values are treated as unset",
			commit:    "   ",
			builtAt:   "\t",
			wantBuilt: "unknown",
		},
		{
			name:       "uppercase commit is normalized to lowercase",
			commit:     "ABCDEF0",
			builtAt:    "2026-12-15T12:00:00Z",
			wantCommit: "abcdef0",
			wantBuilt:  "2026-12-15T12:00:00Z",
		},
		{
			name:       "surrounding whitespace is trimmed",
			commit:     " 0123456789abcdef0123456789abcdef01234567 ",
			wantCommit: "0123456789abcdef0123456789abcdef01234567",
			wantBuilt:  "unknown",
		},
		{
			name:       "SHA-256 object name is accepted",
			commit:     strings.Repeat("a", 64),
			wantCommit: strings.Repeat("a", 64),
			wantBuilt:  "unknown",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("APP_COMMIT", tc.commit)
			t.Setenv("APP_BUILT_AT", tc.builtAt)

			cfg, err := config.Load()
			if err != nil {
				t.Fatalf("Load() unexpected error: %v", err)
			}
			if tc.wantCommit != "" && cfg.ApplicationCommit != tc.wantCommit {
				t.Errorf("ApplicationCommit = %q, want %q", cfg.ApplicationCommit, tc.wantCommit)
			}
			if cfg.ApplicationCommit == "" {
				t.Error("ApplicationCommit = empty, want non-empty")
			}
			if cfg.ApplicationBuiltAt != tc.wantBuilt {
				t.Errorf("ApplicationBuiltAt = %q, want %q", cfg.ApplicationBuiltAt, tc.wantBuilt)
			}
			if cfg.ApplicationVersion == "" {
				t.Error("ApplicationVersion = empty, want non-empty")
			}
		})
	}
}

func FuzzLoadBuildMetadata(f *testing.F) {
	for _, seed := range [][2]string{
		{"0123456789abcdef0123456789abcdef01234567", "2026-12-15T12:00:00Z"},
		{"ABCDEF0", "2026-12-15T14:09:33+02:00"},
		{"", ""},
		{"abc", "yesterday"},
		{"0123456789abcdeg", "2026-13-45T99:99:99Z"},
		{"<script>alert(1)</script>", "\x00"},
	} {
		f.Add(seed[0], seed[1])
	}

	f.Fuzz(func(t *testing.T, commit, builtAt string) {
		if strings.ContainsRune(commit, 0) || strings.ContainsRune(builtAt, 0) {
			t.Skip("environment variables cannot contain NUL bytes")
		}
		clearConfigEnv(t)
		t.Setenv("APP_COMMIT", commit)
		t.Setenv("APP_BUILT_AT", builtAt)

		cfg, err := config.Load()
		if err != nil {
			return
		}
		if cfg.ApplicationCommit == "" || cfg.ApplicationBuiltAt == "" {
			t.Fatalf("Load() returned empty build metadata: commit=%q built_at=%q",
				cfg.ApplicationCommit, cfg.ApplicationBuiltAt)
		}
		if cfg.ApplicationCommit != strings.ToLower(cfg.ApplicationCommit) {
			t.Fatalf("ApplicationCommit = %q, want lowercase", cfg.ApplicationCommit)
		}
		if cfg.ApplicationBuiltAt != "unknown" {
			parsed, err := time.Parse(time.RFC3339, cfg.ApplicationBuiltAt)
			if err != nil || parsed.Location() != time.UTC {
				t.Fatalf("ApplicationBuiltAt = %q, want UTC RFC 3339", cfg.ApplicationBuiltAt)
			}
		}
	})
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
		{name: "invalid built_at timestamp", key: "APP_BUILT_AT", val: "not-a-timestamp"},
		{name: "built_at shifts to negative year in UTC", key: "APP_BUILT_AT", val: "0000-01-01T00:00:00+00:10"},
		{name: "built_at before unix epoch", key: "APP_BUILT_AT", val: "1969-12-31T23:59:59Z"},
		{name: "built_at past year 9999 in UTC", key: "APP_BUILT_AT", val: "9999-12-31T23:59:59-01:00"},
		{name: "commit too short", key: "APP_COMMIT", val: "abc123"},
		{name: "commit too long", key: "APP_COMMIT", val: strings.Repeat("a", 65)},
		{name: "commit not hex", key: "APP_COMMIT", val: "0123456789abcdeg"},
		{name: "commit with markup", key: "APP_COMMIT", val: "<script>alert(1)</script>"},
		{name: "commit with newline", key: "APP_COMMIT", val: "abcdef0\nlevel=ERROR"},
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
