// Package config loads and validates runtime configuration from the environment (§3).
package config

import (
	"cmp"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	Env     string `env:"APP_ENV" envDefault:"development"`
	Version string `env:"APP_VERSION" envDefault:"dev"`

	Server   Server
	Database Database
	Auth     Auth
	Storage  Storage
	Updates  Updates
	Limits   Limits
	Sync     Sync
	CORS     CORS
	Log      Log
	Jobs     Jobs
	Licence  Licence
	Midtrans Midtrans
	Billing  Billing
	Email    Email
}

// Email configures transactional email delivery via Resend.
type Email struct {
	ResendAPIKey string `env:"RESEND_API_KEY"`
	From         string `env:"EMAIL_FROM" envDefault:"Tunaique <onboarding@resend.dev>"`
	AppPublicURL string `env:"APP_PUBLIC_URL" envDefault:"http://localhost:5173"`
}

// Billing configures server-side IDR progressive subscription pricing and global payment toggle.
// Annual cycle bills AnnualMonths months for a 12-month license (default 10 = save 2 months).
type Billing struct {
	Enabled        bool  `env:"PAYMENTS_ENABLED" envDefault:"true"`
	BaseMonthlyIDR int64 `env:"BILLING_BASE_MONTHLY_IDR" envDefault:"99000"`
	Tier2SeatIDR   int64 `env:"BILLING_TIER2_SEAT_IDR" envDefault:"59000"`
	Tier3SeatIDR   int64 `env:"BILLING_TIER3_SEAT_IDR" envDefault:"39000"`
	AnnualMonths   int   `env:"BILLING_ANNUAL_MONTHS" envDefault:"10"`
}

// Midtrans configures the Midtrans Snap payment gateway for subscription billing.
type Midtrans struct {
	ServerKey    string `env:"MIDTRANS_SERVER_KEY"`
	SignatureKey string `env:"MIDTRANS_SIGNATURE_KEY"` // optional; defaults to MIDTRANS_SERVER_KEY for webhook verification
	ClientKey    string `env:"MIDTRANS_CLIENT_KEY"`
	IsProduction bool   `env:"MIDTRANS_IS_PRODUCTION" envDefault:"false"`
}

// Updates is kept separate from Storage because /updates is a public static tree.
type Updates struct {
	Dir string `env:"UPDATE_DIR"` // empty disables /updates routes
}

// Licence configures the Ed25519 key that signs licence claims.
type Licence struct {
	SigningKey     string `env:"LICENSE_SIGNING_KEY"` // raw bytes, base64, or base64url; `make license-key`
	RequireLicence *bool  `env:"LICENSE_REQUIRED"`    // defaults to true in production
}

func (c Config) LicenceRequired() bool {
	if c.Licence.RequireLicence != nil {
		return *c.Licence.RequireLicence
	}
	return c.IsProduction()
}

type Server struct {
	Host             string        `env:"HOST" envDefault:"0.0.0.0"`
	Port             int           `env:"PORT" envDefault:"8080"`
	ShutdownTimeout  time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"30s"`
	DualHealthRoutes bool          `env:"DUAL_HEALTH_ROUTES" envDefault:"true"` // also serve probes at root
	TrustedProxies   []string      `env:"TRUSTED_PROXIES" envSeparator:","`     // empty trusts no proxies
}

type Database struct {
	Host             string        `env:"POSTGRES_HOST" envDefault:"localhost"`
	Port             int           `env:"POSTGRES_PORT" envDefault:"5432"`
	User             string        `env:"POSTGRES_USER" envRequired:"true"`
	Password         string        `env:"POSTGRES_PASSWORD" envRequired:"true"`
	Name             string        `env:"POSTGRES_DB" envRequired:"true"`
	SSLMode          string        `env:"POSTGRES_SSLMODE" envDefault:"disable"`
	MaxConns         int32         `env:"DB_MAX_CONNS" envDefault:"20"`
	MinConns         int32         `env:"DB_MIN_CONNS" envDefault:"2"`
	MaxConnLife      time.Duration `env:"DB_MAX_CONN_LIFETIME" envDefault:"1h"`
	MaxConnIdle      time.Duration `env:"DB_MAX_CONN_IDLE_TIME" envDefault:"30m"`
	ConnectRetry     time.Duration `env:"DB_CONNECT_RETRY" envDefault:"5s"`
	MigrateOnBoot    bool          `env:"MIGRATE_ON_BOOT" envDefault:"true"`
	StatementTimeout time.Duration `env:"DB_STATEMENT_TIMEOUT" envDefault:"15s"` // §11.1

	// URL is derived in Validate() from the POSTGRES_* fields (or set directly in tests).
	URL string `env:"-"`
}

// DSN returns URL when set directly, otherwise builds a properly escaped postgres URI
// from the POSTGRES_* fields.
func (d Database) DSN() string {
	if d.URL != "" {
		return d.URL
	}
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   net.JoinHostPort(d.Host, strconv.Itoa(d.Port)),
		Path:   "/" + d.Name,
	}
	if d.SSLMode != "" {
		q := u.Query()
		q.Set("sslmode", d.SSLMode)
		u.RawQuery = q.Encode()
	}
	return u.String()
}

type Auth struct {
	// HS256 (§11.2).
	JWTSecret  string        `env:"JWT_SECRET" envRequired:"true"`
	Issuer     string        `env:"JWT_ISSUER" envDefault:"tunaique"`
	AccessTTL  time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"24h"`
	RefreshTTL time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"720h"`
	ResetTTL   time.Duration `env:"RESET_TOKEN_TTL" envDefault:"30m"`
	BcryptCost int           `env:"BCRYPT_COST" envDefault:"12"`
	// §9.1 rate limit: 5/min/IP.
	LoginRateLimit    int           `env:"LOGIN_RATE_LIMIT" envDefault:"5"`
	LoginRateWindow   time.Duration `env:"LOGIN_RATE_WINDOW" envDefault:"1m"`
	CheckoutRateLimit int           `env:"CHECKOUT_RATE_LIMIT" envDefault:"600"`
	RateWindow        time.Duration `env:"RATE_WINDOW" envDefault:"1m"`
	// §9.1: when ALLOW_REGISTRATION is unset, only first-run bootstrap is allowed.
	AllowRegistration             bool   `env:"ALLOW_REGISTRATION"`
	AllowRegistrationWhenNoStores bool   `env:"-"` // computed in Validate
	DevResetTokenLogging          bool   `env:"DEV_RESET_TOKEN_LOGGING" envDefault:"false"`
	GoogleClientID                string `env:"GOOGLE_CLIENT_ID"`         // Web OAuth client ID (empty disables web Google Sign-In)
	GoogleDesktopClientID         string `env:"GOOGLE_DESKTOP_CLIENT_ID"` // Desktop OAuth client ID (optional, for tunaique-pos)
	GoogleAndroidClientID         string `env:"GOOGLE_ANDROID_CLIENT_ID"` // Android OAuth client ID (optional, for Android app)
}

type Storage struct {
	Driver          string        `env:"STORAGE_DRIVER" envDefault:"local"`
	LocalDir        string        `env:"STORAGE_LOCAL_DIR" envDefault:"./data/media"`
	MediaSigningKey string        `env:"MEDIA_SIGNING_KEY"` // HMAC token for <img src> (§9.2)
	MediaURLTTL     time.Duration `env:"MEDIA_URL_TTL" envDefault:"10m"`
}

type Limits struct {
	MaxImageBytes int64 `env:"MAX_IMAGE_BYTES" envDefault:"2097152"`  // 2 MB (§8.3 413)
	MaxExcelBytes int64 `env:"MAX_EXCEL_BYTES" envDefault:"10485760"` // 10 MB
	MaxPerPage    int   `env:"MAX_PER_PAGE" envDefault:"100"`         // §8.4
}

type Sync struct {
	CredentialTTL time.Duration `env:"OFFLINE_CREDENTIAL_TTL" envDefault:"8760h"` // 365d (§7.8)
}

type CORS struct {
	AllowedOrigins []string `env:"CORS_ALLOWED_ORIGINS" envSeparator:"," envDefault:"http://localhost:5173"` // §11.2
}

type Log struct {
	Level  string `env:"LOG_LEVEL" envDefault:"info"`
	Format string `env:"LOG_FORMAT" envDefault:"json"`
}

type Jobs struct {
	IdempotencyTTL     time.Duration `env:"IDEMPOTENCY_TTL" envDefault:"168h"`   // 7d (§8.5.1)
	AuditRetention     time.Duration `env:"AUDIT_RETENTION" envDefault:"17520h"` // 24m (§5.4)
	BackgroundInterval time.Duration `env:"BACKGROUND_INTERVAL" envDefault:"1h"`
	Enabled            bool          `env:"BACKGROUND_JOBS_ENABLED" envDefault:"true"`
}

func Load() (Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return Config{}, fmt.Errorf("parse env: %w", err)
	}
	if err := c.Validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}

func (c *Config) Validate() error {
	var problems []string

	if c.Database.URL == "" {
		if c.Database.Port <= 0 || c.Database.Port > 65535 {
			problems = append(problems, "POSTGRES_PORT must be between 1 and 65535")
		}
		if c.Database.User == "" {
			problems = append(problems, "POSTGRES_USER is required")
		}
		if c.Database.Password == "" {
			problems = append(problems, "POSTGRES_PASSWORD is required")
		}
		if c.Database.Name == "" {
			problems = append(problems, "POSTGRES_DB is required")
		}
		c.Database.URL = c.Database.DSN()
	}

	if len(c.Auth.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET must be at least 32 characters")
	}
	if c.Auth.BcryptCost < 10 || c.Auth.BcryptCost > 15 {
		problems = append(problems, "BCRYPT_COST must be between 10 and 15")
	}
	// §7.8: access token must outlive a shift so offline cashiers are not locked out.
	if c.Auth.AccessTTL < 12*time.Hour {
		problems = append(problems, "ACCESS_TOKEN_TTL must be >= 12h so a full offline shift works")
	}
	if c.Auth.RefreshTTL >= c.Sync.CredentialTTL {
		problems = append(problems, "REFRESH_TOKEN_TTL must be shorter than OFFLINE_CREDENTIAL_TTL")
	}
	if c.Auth.ResetTTL <= 0 {
		problems = append(problems, "RESET_TOKEN_TTL must be positive")
	}
	if c.Auth.registrationConfigured() {
		c.Auth.AllowRegistrationWhenNoStores = false
	} else {
		c.Auth.AllowRegistration = false
		c.Auth.AllowRegistrationWhenNoStores = true
	}
	switch c.Storage.Driver { // §5.4: local only in v1
	case "local":
	case "s3":
		return errors.New("config: storage driver s3 is not implemented in v1; use local")
	default:
		problems = append(problems, "STORAGE_DRIVER must be local")
	}
	c.Storage.MediaSigningKey = cmp.Or(c.Storage.MediaSigningKey, c.Auth.JWTSecret)
	c.Email.ResendAPIKey = strings.TrimSpace(c.Email.ResendAPIKey)
	c.Email.From = strings.TrimSpace(c.Email.From)
	c.Email.AppPublicURL = strings.TrimRight(strings.TrimSpace(c.Email.AppPublicURL), "/")
	c.Midtrans.SignatureKey = cmp.Or(strings.TrimSpace(c.Midtrans.SignatureKey), strings.TrimSpace(c.Midtrans.ServerKey))
	if c.Billing.BaseMonthlyIDR <= 0 ||
		c.Billing.Tier2SeatIDR <= 0 ||
		c.Billing.Tier3SeatIDR <= 0 {
		problems = append(problems, "BILLING_*_IDR prices must be > 0")
	}
	if c.Billing.AnnualMonths < 1 || c.Billing.AnnualMonths > 12 {
		problems = append(problems, "BILLING_ANNUAL_MONTHS must be between 1 and 12")
	}
	if c.Env == "production" && c.Auth.DevResetTokenLogging {
		problems = append(problems, "DEV_RESET_TOKEN_LOGGING must be off in production")
	}
	if c.LicenceRequired() && c.Licence.SigningKey == "" {
		problems = append(problems,
			"LICENSE_SIGNING_KEY is required when licensing is required; generate one with `make license-key`")
	}
	c.CORS.AllowedOrigins = trimAll(c.CORS.AllowedOrigins)
	c.Server.TrustedProxies = trimAll(c.Server.TrustedProxies)

	if len(problems) > 0 {
		return fmt.Errorf("invalid config: %s", strings.Join(problems, "; "))
	}
	return nil
}

// registrationConfigured treats empty string as unset (common with compose/containers).
func (a Auth) registrationConfigured() bool {
	return os.Getenv("ALLOW_REGISTRATION") != ""
}

func trimAll(in []string) []string {
	out := in[:0:0]
	for _, s := range in {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (c *Config) IsProduction() bool { return c.Env == "production" }
