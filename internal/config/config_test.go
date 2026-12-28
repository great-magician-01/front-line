package config

import (
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func validEnv(t *testing.T) {
	t.Helper()
	t.Setenv("TZ", "Asia/Shanghai")
	t.Setenv("APP_PORT", "16895")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("LOG_DIR", "data/logs")
	t.Setenv("DB_HOST", "db.internal")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "frontline")
	t.Setenv("DB_USER", "frontline")
	t.Setenv("DB_PASSWORD", "p@ss:word/with special")
	t.Setenv("DB_SCHEMA", "front_line_dev")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("FOUNDATION_INTERNAL_TOKEN", strings.Repeat("a", 48))
	t.Setenv("SESSION_TTL", "48h")
	// Explicitly clear optional and legacy variables that might leak from the host environment.
	for _, key := range []string{"COOKIE_SECURE", "PUBLIC_BASE_URL", "ADMIN_USERNAME", "ADMIN_PASSWORD_HASH", "TRUSTED_PROXY_CIDRS"} {
		if err := unsetenvForTest(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}
}

func unsetenvForTest(key string) error {
	return os.Unsetenv(key)
}

func TestLoadValidConfig(t *testing.T) {
	validEnv(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.AppPort != "16895" || cfg.Timezone != "Asia/Shanghai" || cfg.Location == nil {
		t.Fatalf("unexpected app/timezone config: %+v", cfg)
	}
	if cfg.DB.Host != "db.internal" || cfg.DB.Port != 5432 || cfg.DB.Schema != "front_line_dev" || cfg.DB.SSLMode != "require" {
		t.Fatalf("unexpected db config: %+v", cfg.DB)
	}
	if cfg.SessionTTL != 48*time.Hour || !cfg.CookieSecure {
		t.Fatalf("unexpected session defaults: ttl=%v secure=%v", cfg.SessionTTL, cfg.CookieSecure)
	}
	parsed, err := url.Parse(cfg.DSN())
	if err != nil {
		t.Fatalf("parse dsn: %v", err)
	}
	pw, _ := parsed.User.Password()
	if parsed.Host != "db.internal:5432" || parsed.Path != "/frontline" || pw != "p@ss:word/with special" || parsed.Query().Get("sslmode") != "require" {
		t.Fatalf("unexpected DSN encoding: %s", cfg.DSN())
	}
}

func TestLoadConfigIgnoresLegacyAdminVariables(t *testing.T) {
	validEnv(t)
	t.Setenv("ADMIN_USERNAME", "not-used")
	t.Setenv("ADMIN_PASSWORD_HASH", "not-used")
	if _, err := Load(); err != nil {
		t.Fatalf("legacy admin variables must not affect config loading: %v", err)
	}
}

func TestLoadConfigRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		set  func(t *testing.T)
		want string
	}{
		{"missing internal token", func(t *testing.T) { t.Setenv("FOUNDATION_INTERNAL_TOKEN", "") }, "FOUNDATION_INTERNAL_TOKEN"},
		{"short internal token", func(t *testing.T) { t.Setenv("FOUNDATION_INTERNAL_TOKEN", "too-short") }, "FOUNDATION_INTERNAL_TOKEN"},
		{"placeholder internal token", func(t *testing.T) {
			t.Setenv("FOUNDATION_INTERNAL_TOKEN", "replace-with-at-least-32-random-characters")
		}, "FOUNDATION_INTERNAL_TOKEN"},
		{"invalid trusted proxy cidr", func(t *testing.T) { t.Setenv("TRUSTED_PROXY_CIDRS", "10.0.0.0/99") }, "TRUSTED_PROXY_CIDRS"},
		{"empty trusted proxy entry", func(t *testing.T) { t.Setenv("TRUSTED_PROXY_CIDRS", "127.0.0.1,,::1") }, "TRUSTED_PROXY_CIDRS"},
		{"invalid db schema", func(t *testing.T) { t.Setenv("DB_SCHEMA", "public; DROP TABLE users") }, "DB_SCHEMA"},
		{"missing db host", func(t *testing.T) { t.Setenv("DB_HOST", "") }, "DB_HOST"},
		{"invalid db port", func(t *testing.T) { t.Setenv("DB_PORT", "70000") }, "DB_PORT"},
		{"invalid app port", func(t *testing.T) { t.Setenv("APP_PORT", "abc") }, "APP_PORT"},
		{"invalid timezone", func(t *testing.T) { t.Setenv("TZ", "Mars/Olympus") }, "TZ"},
		{"invalid log level", func(t *testing.T) { t.Setenv("LOG_LEVEL", "verbose") }, "LOG_LEVEL"},
		{"invalid session ttl", func(t *testing.T) { t.Setenv("SESSION_TTL", "1s") }, "SESSION_TTL"},
		{"invalid cookie secure", func(t *testing.T) { t.Setenv("COOKIE_SECURE", "maybe") }, "COOKIE_SECURE"},
		{"invalid public base url", func(t *testing.T) { t.Setenv("PUBLIC_BASE_URL", "ftp://example.com?x=1") }, "PUBLIC_BASE_URL"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			validEnv(t)
			tc.set(t)
			_, err := Load()
			if err == nil {
				t.Fatal("expected configuration error")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %q does not mention %q", err.Error(), tc.want)
			}
		})
	}
}

func TestLoadConfigOptionalOverrides(t *testing.T) {
	validEnv(t)
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("PUBLIC_BASE_URL", "https://news.example.com/")
	t.Setenv("APP_PORT", "16995")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.CookieSecure {
		t.Fatal("COOKIE_SECURE=false was ignored")
	}
	if cfg.PublicBaseURL != "https://news.example.com" {
		t.Fatalf("unexpected public base url: %q", cfg.PublicBaseURL)
	}
}

func TestLoadConfigLogDirEmptyDisablesFileLogging(t *testing.T) {
	validEnv(t)
	if err := os.Unsetenv("LOG_DIR"); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil || cfg.LogDir != "data/logs" {
		t.Fatalf("unset LOG_DIR should default to data/logs, got %q err=%v", cfg.LogDir, err)
	}
	t.Setenv("LOG_DIR", "")
	cfg, err = Load()
	if err != nil || cfg.LogDir != "" {
		t.Fatalf("explicit empty LOG_DIR should disable file logging, got %q err=%v", cfg.LogDir, err)
	}
}

func TestParseTrustedProxyCIDRs(t *testing.T) {
	def, err := ParseTrustedProxyCIDRs("")
	if err != nil || len(def) == 0 {
		t.Fatalf("default proxies: %v %v", def, err)
	}
	none, err := ParseTrustedProxyCIDRs("none")
	if err != nil || len(none) != 0 {
		t.Fatalf("none proxies: %v %v", none, err)
	}
	single, err := ParseTrustedProxyCIDRs("127.0.0.1, 10.0.0.0/8")
	if err != nil || len(single) != 2 || single[0].Bits() != 32 || single[1].Bits() != 8 {
		t.Fatalf("mixed ip/cidr parse: %+v err=%v", single, err)
	}
}
