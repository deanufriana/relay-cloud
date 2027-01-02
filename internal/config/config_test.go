package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func setBaseEnv(t *testing.T) {
	t.Helper()
	t.Setenv("POSTGRES_USER", "pos")
	t.Setenv("POSTGRES_PASSWORD", "pos")
	t.Setenv("POSTGRES_DB", "senjapos")
	t.Setenv("JWT_SECRET", strings.Repeat("k", 32))
}

func TestLoadAcceptsMinimalValidEnv(t *testing.T) {
	setBaseEnv(t)
	// Override ambient env so a developer's .env (exported by `make test`) cannot mask defaults.
	t.Setenv("POSTGRES_HOST", "")
	t.Setenv("POSTGRES_PORT", "")
	t.Setenv("POSTGRES_SSLMODE", "")
	t.Setenv("STORAGE_DRIVER", "local")
	t.Setenv("ACCESS_TOKEN_TTL", "24h")
	t.Setenv("PORT", "")
	t.Setenv("UPDATE_DIR", "/srv/senjapos/updates")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("default port = %d, want 8080", cfg.Server.Port)
	}
	if cfg.Auth.BcryptCost != 12 {
		t.Errorf("bcrypt cost = %d, want 12 (§11.2)", cfg.Auth.BcryptCost)
	}
	if cfg.Sync.CredentialTTL != 8760*time.Hour {
		t.Errorf("offline credential TTL = %s, want 8760h (§7.8)", cfg.Sync.CredentialTTL)
	}
	if cfg.Jobs.IdempotencyTTL != 168*time.Hour {
		t.Errorf("idempotency TTL = %s, want 168h (§8.5.1)", cfg.Jobs.IdempotencyTTL)
	}
	if len(cfg.CORS.AllowedOrigins) == 0 {
		t.Error("CORS must default to the dev origin rather than allow everything")
	}
	if cfg.Updates.Dir != "/srv/senjapos/updates" {
		t.Errorf("UPDATE_DIR = %q, want the configured updater directory", cfg.Updates.Dir)
	}
}

func TestDatabaseDSNBuildsAndEscapesCredentials(t *testing.T) {
	d := Database{
		Host:     "localhost",
		Port:     5432,
		User:     "pos",
		Password: "pos",
		Name:     "senjapos",
		SSLMode:  "disable",
	}
	want := "postgres://pos:pos@localhost:5432/senjapos?sslmode=disable"
	if got := d.DSN(); got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}

	d.Password = "p@ss:word/1"
	wantEscaped := "postgres://pos:p%40ss%3Aword%2F1@localhost:5432/senjapos?sslmode=disable"
	if got := d.DSN(); got != wantEscaped {
		t.Errorf("DSN() escaped = %q, want %q", got, wantEscaped)
	}
}

func TestLoadDefaultsUpdatesToDisabled(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("STORAGE_DRIVER", "local")
	t.Setenv("ACCESS_TOKEN_TTL", "24h")
	t.Setenv("UPDATE_DIR", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	if cfg.Updates.Dir != "" {
		t.Errorf("UPDATE_DIR = %q, want empty by default", cfg.Updates.Dir)
	}
}

func TestValidateRejectsWeakJWTSecret(t *testing.T) {
	cfg := Config{}
	cfg.Database.URL = "postgres://x"
	cfg.Auth.JWTSecret = "too-short"
	cfg.Auth.AccessTTL = 24 * time.Hour
	cfg.Auth.RefreshTTL = 720 * time.Hour
	cfg.Auth.ResetTTL = 30 * time.Minute
	cfg.Sync.CredentialTTL = 8760 * time.Hour

	err := cfg.Validate()
	if err == nil {
		t.Fatal("a short JWT secret must be rejected")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("error should name the offending variable: %v", err)
	}
}

// §7.8
func TestValidateEnforcesOfflineShiftToken(t *testing.T) {
	cfg := validConfig()
	cfg.Auth.AccessTTL = 2 * time.Hour

	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "ACCESS_TOKEN_TTL") {
		t.Errorf("an access TTL below a shift must be rejected: %v", err)
	}
}

func TestValidateRejectsNonPositiveResetTTL(t *testing.T) {
	for _, ttl := range []time.Duration{0, -time.Minute} {
		cfg := validConfig()
		cfg.Auth.ResetTTL = ttl
		if err := cfg.Validate(); err == nil || !strings.Contains(err.Error(), "RESET_TOKEN_TTL") {
			t.Errorf("ResetTTL=%v must be rejected: %v", ttl, err)
		}
	}
}

func TestValidateRejectsRefreshLongerThanCredential(t *testing.T) {
	cfg := validConfig()
	cfg.Auth.RefreshTTL = cfg.Sync.CredentialTTL

	if err := cfg.Validate(); err == nil {
		t.Error("refresh TTL must be shorter than the device credential TTL")
	}
}

// §5.4
func TestValidateRejectsUnimplementedS3Driver(t *testing.T) {
	cfg := validConfig()
	cfg.Storage.Driver = "s3"

	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "s3") {
		t.Errorf("STORAGE_DRIVER=s3 must be rejected in v1: %v", err)
	}

	cfg.Storage.Driver = "nonsense"
	if err := cfg.Validate(); err == nil {
		t.Error("an unknown storage driver must be rejected")
	}
}

func TestValidateRejectsDevResetLoggingInProduction(t *testing.T) {
	cfg := validConfig()
	cfg.Env = "production"
	cfg.Auth.DevResetTokenLogging = true

	if err := cfg.Validate(); err == nil {
		t.Error("logging reset tokens in production must be refused")
	}
}

func TestTrimAllRemovesBlanks(t *testing.T) {
	got := trimAll([]string{" http://a ", "", "  ", "http://b"})
	if len(got) != 2 || got[0] != "http://a" || got[1] != "http://b" {
		t.Errorf("trimAll = %#v", got)
	}
}

func validConfig() Config {
	cfg := Config{Env: "development"}
	cfg.Database.URL = "postgres://x"
	cfg.Auth.JWTSecret = strings.Repeat("k", 32)
	cfg.Auth.BcryptCost = 12
	cfg.Auth.AccessTTL = 24 * time.Hour
	cfg.Auth.RefreshTTL = 720 * time.Hour
	cfg.Auth.ResetTTL = 30 * time.Minute
	cfg.Sync.CredentialTTL = 8760 * time.Hour
	cfg.Storage.Driver = "local"
	cfg.Billing = Billing{
		Enabled:        true,
		BaseMonthlyIDR: 99_000,
		Tier2SeatIDR:   59_000,
		Tier3SeatIDR:   39_000,
		AnnualMonths:   10,
	}
	return cfg
}

func TestValidConfigPasses(t *testing.T) {
	cfg := validConfig()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("validConfig() must validate cleanly, got: %v", err)
	}
}

func TestRegistrationGateHonoursExplicitFalse(t *testing.T) {
	t.Run("unset means bootstrap-open only", func(t *testing.T) {
		setBaseEnv(t)
		t.Setenv("ALLOW_REGISTRATION", "")
		_ = os.Unsetenv("ALLOW_REGISTRATION")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Auth.AllowRegistration {
			t.Error("registration must not be unconditionally open when the variable is unset")
		}
		if !cfg.Auth.AllowRegistrationWhenNoStores {
			t.Error("an unset gate must still allow first-run bootstrap")
		}
	})

	t.Run("explicit true opens it", func(t *testing.T) {
		setBaseEnv(t)
		t.Setenv("ALLOW_REGISTRATION", "true")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Auth.AllowRegistration {
			t.Error("ALLOW_REGISTRATION=true must open registration")
		}
		if cfg.Auth.AllowRegistrationWhenNoStores {
			t.Error("the bootstrap bypass is unnecessary once registration is open")
		}
	})

	t.Run("explicit false closes it", func(t *testing.T) {
		setBaseEnv(t)
		t.Setenv("ALLOW_REGISTRATION", "false")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Auth.AllowRegistration {
			t.Error("ALLOW_REGISTRATION=false must not open registration")
		}
		if cfg.Auth.AllowRegistrationWhenNoStores {
			t.Error("ALLOW_REGISTRATION=false must CLOSE registration, including bootstrap")
		}
	})

	t.Run("empty means unset, not closed", func(t *testing.T) {
		setBaseEnv(t)
		t.Setenv("ALLOW_REGISTRATION", "")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Auth.AllowRegistration {
			t.Error("an empty gate must not open registration")
		}
		if !cfg.Auth.AllowRegistrationWhenNoStores {
			t.Error("an empty gate must still allow first-run bootstrap")
		}
	})
}

func TestPaymentsEnabledToggle(t *testing.T) {
	t.Run("defaults to true", func(t *testing.T) {
		setBaseEnv(t)
		t.Setenv("PAYMENTS_ENABLED", "")
		_ = os.Unsetenv("PAYMENTS_ENABLED")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Billing.Enabled {
			t.Error("PAYMENTS_ENABLED should default to true")
		}
	})

	t.Run("explicit false disables payments", func(t *testing.T) {
		setBaseEnv(t)
		t.Setenv("PAYMENTS_ENABLED", "false")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Billing.Enabled {
			t.Error("PAYMENTS_ENABLED=false must disable payments")
		}
	})

	t.Run("explicit true enables payments", func(t *testing.T) {
		setBaseEnv(t)
		t.Setenv("PAYMENTS_ENABLED", "true")

		cfg, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Billing.Enabled {
			t.Error("PAYMENTS_ENABLED=true must enable payments")
		}
	})
}
