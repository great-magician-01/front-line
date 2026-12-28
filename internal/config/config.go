package config

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	Schema   string
	SSLMode  string
}

type Config struct {
	AppPort           string
	Timezone          string
	Location          *time.Location
	LogLevel          string
	LogDir            string
	DB                DBConfig
	InternalToken     string
	SessionTTL        time.Duration
	CookieSecure      bool
	PublicBaseURL     string
	TrustedProxyCIDRs string
}

const DefaultTrustedProxyCIDRs = "127.0.0.1/32,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7"

// ParseTrustedProxyCIDRs parses a comma-separated list of CIDRs or single IPs.
// Empty means the secure default; "none" disables trusting forwarded client IP headers.
func ParseTrustedProxyCIDRs(raw string) ([]netip.Prefix, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = DefaultTrustedProxyCIDRs
	}
	if strings.EqualFold(raw, "none") {
		return nil, nil
	}
	var out []netip.Prefix
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("TRUSTED_PROXY_CIDRS contains an empty entry")
		}
		if p, err := netip.ParsePrefix(part); err == nil {
			out = append(out, p.Masked())
			continue
		}
		if a, err := netip.ParseAddr(part); err == nil {
			out = append(out, netip.PrefixFrom(a, a.BitLen()))
			continue
		}
		return nil, fmt.Errorf("TRUSTED_PROXY_CIDRS entry %q must be an IP or CIDR", part)
	}
	return out, nil
}

var schemaPattern = regexp.MustCompile("^[A-Za-z_][A-Za-z0-9_]{0,62}$")

func Load() (Config, error) {
	_ = godotenv.Load(".env")

	logDir := "data/logs"
	if raw, ok := os.LookupEnv("LOG_DIR"); ok {
		logDir = strings.TrimSpace(raw)
	}
	cfg := Config{
		AppPort:           envOrDefault("APP_PORT", "16895"),
		Timezone:          envOrDefault("TZ", "Asia/Shanghai"),
		LogLevel:          strings.ToLower(envOrDefault("LOG_LEVEL", "info")),
		LogDir:            logDir,
		InternalToken:     strings.TrimSpace(os.Getenv("FOUNDATION_INTERNAL_TOKEN")),
		CookieSecure:      true,
		PublicBaseURL:     strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/"),
		TrustedProxyCIDRs: strings.TrimSpace(os.Getenv("TRUSTED_PROXY_CIDRS")),
	}

	var problems []string
	if port, err := strconv.Atoi(cfg.AppPort); err != nil || port < 1 || port > 65535 {
		problems = append(problems, "APP_PORT must be a valid port")
	}
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		problems = append(problems, "TZ is not a valid timezone")
	} else {
		cfg.Location = loc
	}
	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		problems = append(problems, "LOG_LEVEL must be debug, info, warn or error")
	}

	dbPort, err := strconv.Atoi(envOrDefault("DB_PORT", "5432"))
	if err != nil || dbPort < 1 || dbPort > 65535 {
		problems = append(problems, "DB_PORT must be a valid port")
	}
	cfg.DB = DBConfig{
		Host:     strings.TrimSpace(os.Getenv("DB_HOST")),
		Port:     dbPort,
		Name:     strings.TrimSpace(os.Getenv("DB_NAME")),
		User:     strings.TrimSpace(os.Getenv("DB_USER")),
		Password: os.Getenv("DB_PASSWORD"),
		Schema:   envOrDefault("DB_SCHEMA", "public"),
		SSLMode:  envOrDefault("DB_SSLMODE", "disable"),
	}
	if cfg.DB.Host == "" {
		problems = append(problems, "DB_HOST is required")
	}
	if cfg.DB.Name == "" {
		problems = append(problems, "DB_NAME is required")
	}
	if cfg.DB.User == "" {
		problems = append(problems, "DB_USER is required")
	}
	if !schemaPattern.MatchString(cfg.DB.Schema) {
		problems = append(problems, "DB_SCHEMA must be a safe PostgreSQL identifier")
	}

	if len(cfg.InternalToken) < 32 || strings.HasPrefix(strings.ToLower(cfg.InternalToken), "replace-with") {
		problems = append(problems, "FOUNDATION_INTERNAL_TOKEN is required and must be a non-placeholder secret of at least 32 characters")
	}
	if _, err := ParseTrustedProxyCIDRs(cfg.TrustedProxyCIDRs); err != nil {
		problems = append(problems, err.Error())
	}

	cfg.SessionTTL = envDuration("SESSION_TTL", 168*time.Hour, 5*time.Minute, 90*24*time.Hour, &problems)
	if raw, ok := os.LookupEnv("COOKIE_SECURE"); ok && strings.TrimSpace(raw) != "" {
		v, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			problems = append(problems, "COOKIE_SECURE must be true or false")
		} else {
			cfg.CookieSecure = v
		}
	}
	if cfg.PublicBaseURL != "" {
		u, err := url.Parse(cfg.PublicBaseURL)
		if err != nil || u.Scheme == "" || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
			problems = append(problems, "PUBLIC_BASE_URL must be an absolute http(s) URL without query or fragment")
		}
	}

	if len(problems) > 0 {
		return cfg, fmt.Errorf("invalid configuration: %s", strings.Join(problems, "; "))
	}
	return cfg, nil
}

func (c Config) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.DB.User, c.DB.Password),
		Host:   net.JoinHostPort(c.DB.Host, strconv.Itoa(c.DB.Port)),
		Path:   c.DB.Name,
	}
	q := u.Query()
	if c.DB.SSLMode != "" {
		q.Set("sslmode", c.DB.SSLMode)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envDuration(key string, fallback, min, max time.Duration, problems *[]string) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := time.ParseDuration(raw)
	if err != nil || v < min || v > max {
		*problems = append(*problems, fmt.Sprintf("%s must be a duration between %s and %s", key, min, max))
		return fallback
	}
	return v
}
