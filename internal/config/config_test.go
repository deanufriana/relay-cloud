package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

// baseEnv is a minimal valid environment. Tests override single keys to isolate one rule.
func baseEnv(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"DATABASE_URL": "postgres://pos:pos@localhost:5432/senjapos?sslmode=disable",
		"JWT_SECRET":   strings.Repeat("k", 32),
	}
}

func TestLoadAcceptsMinimalValidEnv(t *testing.T) {
	t.Setenv("DATABASE_URL", baseEnv(t)["DATABASE_URL"])
	t.Setenv("JWT_SECRET", baseEnv(t)["JWT_SECRET"])
	// Ensure a previously-set value in the ambient environment cannot mask a rule.
	// `make test` includes .env and exports it, so a local PORT=8090 would otherwise
	// turn this into a test of the developer's .env instead of the default.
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
	if cfg.Sync.BlockSize != 1000 {
		t.Errorf("invoice block size = %d, want 1000 (§7.3)", cfg.Sync.BlockSize)
	}
	if cfg.Sync.CredentialTTL != 8760*time.Hour {
		t.Errorf("offline credential TTL = %s, want 8760h (§7.8)", cfg.Sync.CredentialTTL)
	}
	if cfg.Jobs.IdempotencyTTL != 168*time.Hour {
		t.Errorf("idempotency TTL = %s, want 168h (§8.5.1)", cfg.Jobs.IdempotencyTTL)
	}
	// The business-date window is deliberately NOT asserted here: it is a usecase
	// constant, and MAX_BUSINESS_DATE_AGE_DAYS was removed from config because nothing
	// read it. The live value is pinned in usecase/businessdate_test.go.
	if len(cfg.CORS.AllowedOrigins) == 0 {
		t.Error("CORS must default to the dev origin rather than allow everything")
	}
	if cfg.Updates.Dir != "/srv/senjapos/updates" {
		t.Errorf("UPDATE_DIR = %q, want the configured updater directory", cfg.Updates.Dir)
	}
}

// Empty UPDATE_DIR disables the updater routes, which is what lets a server-only deployment
// ignore this feature entirely.
func TestLoadDefaultsUpdatesToDisabled(t *testing.T) {
	t.Setenv("DATABASE_URL", baseEnv(t)["DATABASE_URL"])
	t.Setenv("JWT_SECRET", baseEnv(t)["JWT_SECRET"])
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
	cfg.Sync.CredentialTTL = 8760 * time.Hour
	cfg.Sync.FeedGrace = 60 * time.Second
	cfg.Sync.BlockSizeMin = 100
	cfg.Sync.BlockSizeMax = 5000

	err := cfg.Validate()
	if err == nil {
		t.Fatal("a short JWT secret must be rejected")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("error should name the offending variable: %v", err)
	}
}

// §7.8: an access token shorter than a shift would strand a cashier who loses
// connectivity mid-shift, so config refuses it.
func TestValidateEnforcesOfflineShiftToken(t *testing.T) {
	cfg := validConfig()
	cfg.Auth.AccessTTL = 2 * time.Hour

	err := cfg.Validate()
	if err == nil || !strings.Contains(err.Error(), "ACCESS_TOKEN_TTL") {
		t.Errorf("an access TTL below a shift must be rejected: %v", err)
	}
}

func TestValidateRejectsRefreshLongerThanCredential(t *testing.T) {
	cfg := validConfig()
	cfg.Auth.RefreshTTL = cfg.Sync.CredentialTTL

	if err := cfg.Validate(); err == nil {
		t.Error("refresh TTL must be shorter than the device credential TTL")
	}
}

// §7.4.1: a feed grace of zero would advance the cursor past in-flight transactions and
// lose rows permanently.
func TestValidateRejectsZeroSyncGrace(t *testing.T) {
	cfg := validConfig()
	cfg.Sync.FeedGrace = 0

	if err := cfg.Validate(); err == nil {
		t.Error("SYNC_FEED_GRACE must be at least a second")
	}
}

// §5.4: v1 ships LocalDisk only. Booting with s3 would silently write nothing, so it must
// fail loudly at startup instead of at the first upload.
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
	cfg.Sync.CredentialTTL = 8760 * time.Hour
	cfg.Sync.FeedGrace = 60 * time.Second
	cfg.Sync.BlockSize = 1000
	cfg.Sync.BlockSizeMin = 100
	cfg.Sync.BlockSizeMax = 5000
	cfg.Sync.ChangeLimit = 500
	cfg.Sync.ChangeLimitMax = 1000
	cfg.Storage.Driver = "local"
	return cfg
}

// An operator who explicitly sets ALLOW_REGISTRATION=false must CLOSE registration, as
// .env.example promises. This test documents the rule; it failed against the first
// implementation because the "unset" flag was doing double duty as both the default and
// the bypass.
func TestRegistrationGateHonoursExplicitFalse(t *testing.T) {
	t.Run("unset means bootstrap-open only", func(t *testing.T) {
		t.Setenv("DATABASE_URL", baseEnv(t)["DATABASE_URL"])
		t.Setenv("JWT_SECRET", baseEnv(t)["JWT_SECRET"])
		os.Unsetenv("ALLOW_REGISTRATION")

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
		t.Setenv("DATABASE_URL", baseEnv(t)["DATABASE_URL"])
		t.Setenv("JWT_SECRET", baseEnv(t)["JWT_SECRET"])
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
		t.Setenv("DATABASE_URL", baseEnv(t)["DATABASE_URL"])
		t.Setenv("JWT_SECRET", baseEnv(t)["JWT_SECRET"])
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

	// compose and most runtimes deliver an unset variable as an empty string, so
	// `ALLOW_REGISTRATION=` has to mean the same thing as leaving the line out.
	t.Run("empty means unset, not closed", func(t *testing.T) {
		t.Setenv("DATABASE_URL", baseEnv(t)["DATABASE_URL"])
		t.Setenv("JWT_SECRET", baseEnv(t)["JWT_SECRET"])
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
