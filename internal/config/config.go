// Package config loads and validates every runtime setting from the environment
// (PRD §3: 12-factor, no config files in the image).
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

// Config is the whole process configuration. Nested structs carry an envPrefix, so
// Server.Port is read from SERVER_PORT.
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
}

// Updates is the read-only directory the desktop updater reads. Empty disables the
// /updates routes, so a deployment that does not publish desktop releases is unaffected.
//
// It is deliberately not under Storage: the updater is a public static tree with no signed
// URLs, and mixing it into the user-upload storage root would expose unrelated files.
type Updates struct {
	Dir string `env:"UPDATE_DIR"`
}

// Licence configures the Ed25519 key that signs licence claims.
//
// The key is optional in development so a fresh checkout runs, and REQUIRED in production:
// a server that cannot sign would hand every terminal an unverifiable claim, and the
// terminal's honest response to an unverifiable claim is to close its management features.
// Failing at boot is louder and earlier than that.
type Licence struct {
	// SigningKey is the private key: raw bytes, base64, or base64url. Generate one with
	// `make license-key`.
	SigningKey string `env:"LICENSE_SIGNING_KEY"`
	// RequireLicence refuses to boot in production without a key. On by default in
	// production and off elsewhere, so a dev server needs no setup and a prod one cannot
	// silently lose enforcement.
	RequireLicence *bool `env:"LICENSE_REQUIRED"`
}

// LicenceRequired reports whether the deployment must have a signing key.
//
// It defaults to "yes in production, no elsewhere" rather than being a plain flag: the
// dangerous state is a production server with enforcement quietly off, and a bare
// `LICENSE_REQUIRED=false` in an env file is exactly how that happens.
func (c Config) LicenceRequired() bool {
	if c.Licence.RequireLicence != nil {
		return *c.Licence.RequireLicence
	}
	return c.IsProduction()
}

type Server struct {
	Host            string        `env:"HOST" envDefault:"0.0.0.0"`
	Port            int           `env:"PORT" envDefault:"8080"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"30s"`
	BasePath        string        `env:"BASE_PATH" envDefault:"/api/v1"`
	// Serve the same operational routes (/healthz, /readyz, /metrics, /openapi.yaml)
	// outside the versioned prefix as well. Docker and most probes expect root paths.
	DualHealthRoutes bool `env:"DUAL_HEALTH_ROUTES" envDefault:"true"`
}

type Database struct {
	URL           string        `env:"DATABASE_URL" envRequired:"true"`
	MaxConns      int32         `env:"DB_MAX_CONNS" envDefault:"20"`
	MinConns      int32         `env:"DB_MIN_CONNS" envDefault:"2"`
	MaxConnLife   time.Duration `env:"DB_MAX_CONN_LIFETIME" envDefault:"1h"`
	MaxConnIdle   time.Duration `env:"DB_MAX_CONN_IDLE_TIME" envDefault:"30m"`
	ConnectRetry  time.Duration `env:"DB_CONNECT_RETRY" envDefault:"5s"`
	MigrateOnBoot bool          `env:"MIGRATE_ON_BOOT" envDefault:"true"`
	// Statement timeout guards against a runaway report query (§11.1).
	StatementTimeout time.Duration `env:"DB_STATEMENT_TIMEOUT" envDefault:"15s"`
}

type Auth struct {
	// HS256 (§11.2). RS256 only if a separate auth service ever appears.
	JWTSecret  string        `env:"JWT_SECRET" envRequired:"true"`
	Issuer     string        `env:"JWT_ISSUER" envDefault:"senjapos"`
	AccessTTL  time.Duration `env:"ACCESS_TOKEN_TTL" envDefault:"24h"`
	RefreshTTL time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"720h"`
	ResetTTL   time.Duration `env:"RESET_TOKEN_TTL" envDefault:"30m"`
	BcryptCost int           `env:"BCRYPT_COST" envDefault:"12"`
	// §9.1 rate limit: 5/min/IP.
	LoginRateLimit    int           `env:"LOGIN_RATE_LIMIT" envDefault:"5"`
	LoginRateWindow   time.Duration `env:"LOGIN_RATE_WINDOW" envDefault:"1m"`
	CheckoutRateLimit int           `env:"CHECKOUT_RATE_LIMIT" envDefault:"600"`
	RateWindow        time.Duration `env:"RATE_WINDOW" envDefault:"1m"`
	// §9.1 registration is "first-run bootstrap", not a public signup page.
	//
	// AllowRegistration is the operator's explicit decision, if any. When the variable is
	// absent, registration is closed except for the first-run bootstrap below, so a fresh
	// database can be set up while a live one cannot be joined by strangers.
	AllowRegistration bool `env:"ALLOW_REGISTRATION"`
	// AllowRegistrationWhenNoStores is COMPUTED in Validate, never read from the
	// environment: it is true only when the operator expressed no opinion.
	AllowRegistrationWhenNoStores bool `env:"-"`
	// Emits the password-reset token to the log. Never enable in production.
	DevResetTokenLogging bool `env:"DEV_RESET_TOKEN_LOGGING" envDefault:"false"`
}

type Storage struct {
	Driver string `env:"STORAGE_DRIVER" envDefault:"local"`
	// LocalDisk root. Relative paths resolve against the process working directory.
	LocalDir string `env:"STORAGE_LOCAL_DIR" envDefault:"./data/media"`
	// Signed media URLs: <img src> cannot carry an Authorization header, so the
	// local driver needs a short-lived HMAC query token (§9.2).
	MediaSigningKey string        `env:"MEDIA_SIGNING_KEY"`
	MediaURLTTL     time.Duration `env:"MEDIA_URL_TTL" envDefault:"10m"`
	// S3 is deliberately absent. v1 ships local disk only and Validate rejects
	// STORAGE_DRIVER=s3, so S3_BUCKET / S3_REGION could never have had an effect; add
	// them with the driver that reads them, not before.
}

type Limits struct {
	MaxImageBytes int64 `env:"MAX_IMAGE_BYTES" envDefault:"2097152"`  // 2 MB (§8.3 413)
	MaxExcelBytes int64 `env:"MAX_EXCEL_BYTES" envDefault:"10485760"` // 10 MB
	// §8.4 offset pagination ceiling.
	MaxPerPage int `env:"MAX_PER_PAGE" envDefault:"100"`
}

type Sync struct {
	// §7.4.1 cursor-safety grace window. Rows newer than this are withheld from the
	// change feed so an in-flight transaction with a lower server_seq cannot be
	// skipped when it commits late.
	FeedGrace      time.Duration `env:"SYNC_FEED_GRACE" envDefault:"60s"`
	ChangeLimit    int           `env:"SYNC_CHANGE_LIMIT" envDefault:"500"`
	ChangeLimitMax int           `env:"SYNC_CHANGE_LIMIT_MAX" envDefault:"1000"`
	// §7.3 block allocation.
	BlockSize    int `env:"INVOICE_BLOCK_SIZE" envDefault:"1000"`
	BlockSizeMin int `env:"INVOICE_BLOCK_SIZE_MIN" envDefault:"100"`
	BlockSizeMax int `env:"INVOICE_BLOCK_SIZE_MAX" envDefault:"5000"`
	// §7.8 device credential: 365 days, not 30.
	CredentialTTL time.Duration `env:"OFFLINE_CREDENTIAL_TTL" envDefault:"8760h"`
}

type CORS struct {
	// Explicit allow-list (§11.2). Credentials stay off: bearer tokens, not cookies.
	AllowedOrigins []string `env:"CORS_ALLOWED_ORIGINS" envSeparator:"," envDefault:"http://localhost:5173"`
}

type Log struct {
	Level  string `env:"LOG_LEVEL" envDefault:"info"`
	Format string `env:"LOG_FORMAT" envDefault:"json"`
}

type Jobs struct {
	// §8.5.1 idempotency rows older than this are swept.
	IdempotencyTTL time.Duration `env:"IDEMPOTENCY_TTL" envDefault:"168h"`
	// §5.4 audit retention: 24 months.
	AuditRetention     time.Duration `env:"AUDIT_RETENTION" envDefault:"17520h"`
	BackgroundInterval time.Duration `env:"BACKGROUND_INTERVAL" envDefault:"1h"`
	Enabled            bool          `env:"BACKGROUND_JOBS_ENABLED" envDefault:"true"`
}

// Load parses the environment and validates the result.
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

	if len(c.Auth.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET must be at least 32 characters")
	}
	if c.Auth.BcryptCost < 10 || c.Auth.BcryptCost > 15 {
		problems = append(problems, "BCRYPT_COST must be between 10 and 15")
	}
	// §7.8: the access TTL must exceed a shift or a cashier who loses connectivity
	// mid-shift cannot finish the day.
	if c.Auth.AccessTTL < 12*time.Hour {
		problems = append(problems, "ACCESS_TOKEN_TTL must be >= 12h so a full offline shift works")
	}
	if c.Auth.RefreshTTL >= c.Sync.CredentialTTL {
		problems = append(problems, "REFRESH_TOKEN_TTL must be shorter than OFFLINE_CREDENTIAL_TTL")
	}
	// Registration gating. The previous implementation reused one flag for both "the
	// operator said nothing" and "allow while empty", so an explicit ALLOW_REGISTRATION=false
	// still left registration open on a fresh database.
	if c.Auth.registrationConfigured() {
		c.Auth.AllowRegistrationWhenNoStores = false
	} else {
		c.Auth.AllowRegistration = false
		c.Auth.AllowRegistrationWhenNoStores = true
	}
	if c.Sync.FeedGrace < time.Second {
		problems = append(problems, "SYNC_FEED_GRACE must be >= 1s to be a real cursor-safety lag")
	}
	if c.Sync.BlockSizeMin > c.Sync.BlockSize || c.Sync.BlockSize > c.Sync.BlockSizeMax {
		problems = append(problems, "INVOICE_BLOCK_SIZE must lie within its min/max bounds")
	}
	if c.ChangeLimitMax() < c.Sync.ChangeLimit {
		problems = append(problems, "SYNC_CHANGE_LIMIT must not exceed SYNC_CHANGE_LIMIT_MAX")
	}
	// v1 ships LocalDisk only (§5.4). Selecting s3 would silently write nothing, so
	// fail at boot instead of at the first upload.
	switch c.Storage.Driver {
	case "local":
	case "s3":
		return errors.New("config: storage driver s3 is not implemented in v1; use local")
	default:
		problems = append(problems, "STORAGE_DRIVER must be local")
	}
	if c.Storage.MediaSigningKey == "" {
		c.Storage.MediaSigningKey = c.Auth.JWTSecret
	}
	if c.Env == "production" && c.Auth.DevResetTokenLogging {
		problems = append(problems, "DEV_RESET_TOKEN_LOGGING must be off in production")
	}
	if c.LicenceRequired() && c.Licence.SigningKey == "" {
		problems = append(problems,
			"LICENSE_SIGNING_KEY is required when licensing is required; generate one with `make license-key`")
	}
	c.CORS.AllowedOrigins = trimAll(c.CORS.AllowedOrigins)

	if len(problems) > 0 {
		return fmt.Errorf("invalid config: %s", strings.Join(problems, "; "))
	}
	return nil
}

// ChangeLimitMax is a method so Validate reads top-down.
func (c *Config) ChangeLimitMax() int { return c.Sync.ChangeLimitMax }

// registrationConfigured reports whether the operator set ALLOW_REGISTRATION explicitly.
//
// Empty counts as unset on purpose: container runtimes and compose both deliver an unset
// variable as an empty string, and a bare `ALLOW_REGISTRATION=` must mean the same thing as
// leaving the line out. Only a real value ("true", "false") is an opinion.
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

// IsProduction reports whether production-only rules apply.
func (c *Config) IsProduction() bool { return c.Env == "production" }
