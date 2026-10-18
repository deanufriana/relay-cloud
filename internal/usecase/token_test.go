package usecase

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

func newIssuer(t *testing.T) *TokenIssuer {
	t.Helper()
	iss := NewTokenIssuer(strings.Repeat("s", 40), "senjapos", 24*time.Hour, 30*time.Minute, 4)
	// Freeze the clock so expiry arithmetic is deterministic. It must start at "now" and
	// not at some fixed date: verification compares against the real clock, so a frozen
	// past instant would make every token look not-yet-valid.
	frozen := time.Now().UTC().Truncate(time.Second)
	iss.now = func() time.Time { return frozen }
	return iss
}

func TestPasswordHashAndVerify(t *testing.T) {
	iss := newIssuer(t)
	hash, err := iss.HashPassword("senja1234")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "senja1234" {
		t.Fatal("the password must not be stored in the clear")
	}
	if !iss.VerifyPassword(hash, "senja1234") {
		t.Error("the correct password must verify")
	}
	if iss.VerifyPassword(hash, "wrong") {
		t.Error("a wrong password must not verify")
	}
	if iss.VerifyPassword("not-a-bcrypt-hash", "senja1234") {
		t.Error("a malformed hash must not verify")
	}
}

func TestDummyVerifyDoesNotPanic(t *testing.T) {
	// It exists purely to spend bcrypt time on a missing account.
	newIssuer(t).DummyVerify()
}

func TestAccessTokenRoundTrip(t *testing.T) {
	iss := newIssuer(t)
	userID := uuid.Must(uuid.NewV7())
	storeID := uuid.Must(uuid.NewV7())

	raw, exp, err := iss.IssueAccessToken(userID, storeID, domain.RoleAdmin, false)
	if err != nil {
		t.Fatal(err)
	}
	if !exp.After(iss.now()) {
		t.Error("expiry must be in the future")
	}

	claims, err := iss.ParseAccessToken(raw)
	if err != nil {
		t.Fatalf("ParseAccessToken: %v", err)
	}
	if claims.Subject != userID.String() {
		t.Errorf("subject = %s, want %s", claims.Subject, userID)
	}
	if claims.StoreID != storeID.String() {
		t.Errorf("sid = %s, want %s", claims.StoreID, storeID)
	}
	if claims.Role != domain.RoleAdmin {
		t.Errorf("role = %s", claims.Role)
	}
	if claims.ID == "" {
		t.Error("jti must be present")
	}
	// §7.8: the TTL must cover a full shift so an offline cashier can finish the day.
	if got := exp.Sub(iss.now()); got < 12*time.Hour {
		t.Errorf("access TTL = %s, must be at least a 12h shift", got)
	}
}

func TestAccessTokenWithoutStoreIsValid(t *testing.T) {
	// A user with several memberships gets a token with no pinned store; X-Store-Id then
	// selects one.
	iss := newIssuer(t)
	raw, _, err := iss.IssueAccessToken(uuid.Must(uuid.NewV7()), uuid.Nil, domain.Role(""), false)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := iss.ParseAccessToken(raw)
	if err != nil {
		t.Fatal(err)
	}
	if claims.StoreID != "" {
		t.Errorf("sid should be empty, got %q", claims.StoreID)
	}
}

func TestTokenRejections(t *testing.T) {
	iss := newIssuer(t)
	valid, _, err := iss.IssueAccessToken(uuid.Must(uuid.NewV7()), uuid.Nil, domain.RoleOwner, false)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("garbage", func(t *testing.T) {
		if _, err := iss.ParseAccessToken("not-a-token"); err == nil {
			t.Error("garbage must be rejected")
		}
	})

	t.Run("empty", func(t *testing.T) {
		if _, err := iss.ParseAccessToken(""); err == nil {
			t.Error("an empty token must be rejected")
		}
	})

	t.Run("wrong secret", func(t *testing.T) {
		other := NewTokenIssuer(strings.Repeat("x", 40), "senjapos", time.Hour, time.Hour, 4)
		if _, err := other.ParseAccessToken(valid); err == nil {
			t.Error("a token signed with another secret must be rejected")
		}
	})

	t.Run("wrong issuer", func(t *testing.T) {
		other := NewTokenIssuer(strings.Repeat("s", 40), "someone-else", time.Hour, time.Hour, 4)
		if _, err := other.ParseAccessToken(valid); err == nil {
			t.Error("a token from another issuer must be rejected")
		}
	})

	t.Run("expired", func(t *testing.T) {
		past := newIssuer(t)
		past.now = func() time.Time { return time.Now().Add(-48 * time.Hour) }
		raw, _, err := past.IssueAccessToken(uuid.Must(uuid.NewV7()), uuid.Nil, domain.RoleOwner, false)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := iss.ParseAccessToken(raw); err == nil {
			t.Error("an expired token must be rejected")
		}
	})

	t.Run("alg none", func(t *testing.T) {
		// The classic JWT bypass: a token that declares alg=none and carries no signature.
		claims := Claims{
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    "senjapos",
				Subject:   uuid.Must(uuid.NewV7()).String(),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			},
			Purpose: "access",
		}
		unsigned, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).
			SignedString(jwt.UnsafeAllowNoneSignatureType)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := iss.ParseAccessToken(unsigned); err == nil {
			t.Error("alg=none must be rejected")
		}
	})

	t.Run("reset token is not an access token", func(t *testing.T) {
		raw, err := iss.IssueResetToken(uuid.Must(uuid.NewV7()))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := iss.ParseAccessToken(raw); err == nil {
			t.Error("a reset token must not pass as an access token")
		}
	})
}

func TestResetTokenRoundTrip(t *testing.T) {
	iss := newIssuer(t)
	userID := uuid.Must(uuid.NewV7())
	raw, err := iss.IssueResetToken(userID)
	if err != nil {
		t.Fatal(err)
	}
	got, err := iss.ParseResetToken(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got != userID {
		t.Errorf("reset token subject = %s, want %s", got, userID)
	}

	// A reset token expires in 30 minutes (§9.1).
	past := newIssuer(t)
	past.now = func() time.Time { return time.Now().Add(-31 * time.Minute) }
	expired, err := past.IssueResetToken(userID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := iss.ParseResetToken(expired); err == nil {
		t.Error("an expired reset token must be rejected")
	}
}

// The opaque token is returned once; only the hash is stored (§5.4).
func TestOpaqueTokenHashing(t *testing.T) {
	raw, hash, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if raw == "" || hash == "" {
		t.Fatal("both the token and its hash must be produced")
	}
	if raw == hash {
		t.Fatal("the stored value must be a hash, not the token")
	}
	if len(raw) < 40 {
		t.Errorf("token is too short to be unguessable: %d chars", len(raw))
	}
	if HashToken(raw) != hash {
		t.Error("HashToken must reproduce the stored hash")
	}
	if HashToken(raw) == HashToken(raw+"x") {
		t.Error("a one-character change must change the hash")
	}

	// Two draws must differ.
	raw2, hash2, err := NewOpaqueToken()
	if err != nil {
		t.Fatal(err)
	}
	if raw == raw2 || hash == hash2 {
		t.Error("tokens must not repeat")
	}
}

func TestNormaliseHandle(t *testing.T) {
	for in, want := range map[string]string{
		"  Senja.Owner ":    "senja.owner",
		"SENJA@SENJA.STORE": "senja@senja.store",
		"":                  "",
	} {
		if got := normaliseHandle(in); got != want {
			t.Errorf("normaliseHandle(%q) = %q, want %q", in, got, want)
		}
	}
}
