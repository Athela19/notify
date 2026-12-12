package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Env             string
	HTTPAddr        string
	AppName         string
	AppBaseURL      string
	DatabaseURL     string
	CORSOrigins     []string
	TrustedProxies  []string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration

	CookieSecure bool
	CookieDomain string
	AccessTTL    time.Duration
	RefreshTTL   time.Duration

	OTPPepper      string
	OTPTTL         time.Duration
	OTPMaxAttempts int

	SMTP   SMTPConfig
	Google GoogleConfig

	WAStoreDSN         string
	EngineInstanceID   string
	EngineLeaseTTL     time.Duration
	EnginePollInterval time.Duration
	EngineSmokeDevices []string
	PairingTimeout     time.Duration

	WebhookSecretKey string
	MetricsToken     string
	SwaggerEnabled   bool
	SuperAdminEmails []string

	SendPaceMinMs          int
	SendPaceJitterMs       int
	SendPauseFails         int
	SendPauseMinutes       int
	BroadcastMaxRecipients int
	QueueLimit             int

	Retention RetentionConfig
}

type RetentionConfig struct {
	Enabled        bool
	DryRun         bool
	Interval       time.Duration
	Batch          int
	MessagesDays   int
	JobsDays       int
	DeliveriesDays int
	AuditDays      int
	SessionsDays   int
	TokensDays     int
}

type SMTPConfig struct {
	Host     string
	Port     int
	TLS      string
	Username string
	Password string
	From     string
}

func (s SMTPConfig) Configured() bool {
	return s.Host != "" && s.From != ""
}

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

func (g GoogleConfig) Configured() bool {
	return g.ClientID != "" && g.ClientSecret != "" && g.RedirectURL != ""
}

func Load() (Config, error) {
	cfg := Config{
		Env:             env("APP_ENV", "development"),
		HTTPAddr:        env("HTTP_ADDR", ":8080"),
		AppName:         env("VITE_APP_NAME", "notify"),
		AppBaseURL:      env("APP_BASE_URL", "http://localhost:5173"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		CORSOrigins:     split(env("CORS_ORIGINS", "http://localhost:5173,http://localhost:3000")),
		TrustedProxies:  split(env("TRUSTED_PROXIES", "")),
		LogLevel:        level(env("LOG_LEVEL", "info")),
		ShutdownTimeout: duration("SHUTDOWN_TIMEOUT", "10s"),
		CookieSecure:    boolean("COOKIE_SECURE", env("APP_ENV", "development") == "production"),
		CookieDomain:    env("COOKIE_DOMAIN", ""),
		AccessTTL:       duration("ACCESS_TTL", "15m"),
		RefreshTTL:      duration("REFRESH_TTL", "720h"),
		OTPPepper:       os.Getenv("OTP_PEPPER"),
		OTPTTL:          duration("OTP_TTL", "10m"),
		OTPMaxAttempts:  integer("OTP_MAX_ATTEMPTS", 5),
		SMTP: SMTPConfig{
			Host:     env("SMTP_HOST", ""),
			Port:     integer("SMTP_PORT", 587),
			TLS:      strings.ToLower(env("SMTP_TLS", "starttls")),
			Username: env("SMTP_USERNAME", ""),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     env("SMTP_FROM", ""),
		},
		Google: GoogleConfig{
			ClientID:     env("GOOGLE_CLIENT_ID", ""),
			ClientSecret: strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET")),
			RedirectURL:  env("GOOGLE_REDIRECT_URL", ""),
		},
		WAStoreDSN:             env("WA_STORE_DSN", ""),
		EngineInstanceID:       env("ENGINE_INSTANCE_ID", ""),
		EngineLeaseTTL:         duration("ENGINE_LEASE_TTL", "60s"),
		EnginePollInterval:     duration("ENGINE_POLL_INTERVAL", "200ms"),
		EngineSmokeDevices:     split(env("ENGINE_SMOKE_DEVICE_IDS", "")),
		PairingTimeout:         duration("PAIRING_TIMEOUT", "5m"),
		WebhookSecretKey:       env("WEBHOOK_SECRET_KEY", ""),
		MetricsToken:           env("METRICS_TOKEN", ""),
		SwaggerEnabled:         boolean("SWAGGER_ENABLED", false),
		SuperAdminEmails:       split(env("SUPER_ADMIN_EMAILS", "")),
		SendPaceMinMs:          integer("SEND_PACE_MIN_MS", 4000),
		SendPaceJitterMs:       integer("SEND_PACE_JITTER_MS", 4000),
		SendPauseFails:         integer("SEND_PAUSE_FAILS", 5),
		SendPauseMinutes:       integer("SEND_PAUSE_MINUTES", 15),
		BroadcastMaxRecipients: integer("BROADCAST_MAX_RECIPIENTS", 500),
		QueueLimit:             integer("QUEUE_LIMIT", 1000),
		Retention: RetentionConfig{
			Enabled:        boolean("RETENTION_ENABLED", true),
			DryRun:         boolean("RETENTION_DRY_RUN", false),
			Interval:       duration("RETENTION_INTERVAL", "6h"),
			Batch:          integer("RETENTION_BATCH", 1000),
			MessagesDays:   integer("RETENTION_MESSAGES_DAYS", 30),
			JobsDays:       integer("RETENTION_JOBS_DAYS", 7),
			DeliveriesDays: integer("RETENTION_DELIVERIES_DAYS", 30),
			AuditDays:      integer("RETENTION_AUDIT_DAYS", 365),
			SessionsDays:   integer("RETENTION_SESSIONS_DAYS", 7),
			TokensDays:     integer("RETENTION_TOKENS_DAYS", 7),
		},
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL wajib diisi")
	}
	if strings.EqualFold(cfg.Env, "production") && len(cfg.EngineSmokeDevices) > 0 {
		return Config{}, fmt.Errorf("ENGINE_SMOKE_DEVICE_IDS tidak diizinkan saat APP_ENV=production")
	}
	if cfg.EnginePollInterval < 100*time.Millisecond || cfg.EnginePollInterval > 30*time.Second {
		return Config{}, fmt.Errorf("ENGINE_POLL_INTERVAL harus antara 100ms dan 30s")
	}
	if cfg.Google.RedirectURL == "" && cfg.AppBaseURL != "" {
		cfg.Google.RedirectURL = strings.TrimRight(cfg.AppBaseURL, "/") + "/api/v1/auth/google/callback"
	}
	return cfg, nil
}

func (c Config) SendPaceMin() time.Duration {
	return time.Duration(c.SendPaceMinMs) * time.Millisecond
}

func (c Config) SendPaceJitter() time.Duration {
	return time.Duration(c.SendPaceJitterMs) * time.Millisecond
}

func (c Config) SendPauseDuration() time.Duration {
	return time.Duration(c.SendPauseMinutes) * time.Minute
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func split(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func level(v string) slog.Level {
	switch strings.ToLower(v) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func duration(key, fallback string) time.Duration {
	d, err := time.ParseDuration(strings.TrimSpace(os.Getenv(key)))
	if err != nil || d <= 0 {
		d, _ = time.ParseDuration(fallback)
	}
	return d
}

func integer(key string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(os.Getenv(key)))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func boolean(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
