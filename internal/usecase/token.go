package usecase

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"uuid"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"tunaique-cloud/internal/domain"
)

// Claims are the JWT payload (§11.2). sid and role let a POS terminal keep working
// through a network drop, because signature verification needs no server round trip
// (§7.8).
type Claims struct {
	jwt.RegisteredClaims
	StoreID string      `json:"sid,omitempty"`
	Role    domain.Role `json:"role,omitempty"`
	// SuperAdmin mirrors users.is_super_admin at the moment the token was minted. It is a claim
	// rather than a database read on every request because the Super Admin surface is a
	// different surface, not a higher store role. The cost is honest and stated: revoking the
	// flag takes effect on the next login, because a token already in flight keeps its claim
	// until it expires.
	SuperAdmin bool   `json:"sa,omitempty"`
	Purpose    string `json:"purpose,omitempty"` // "access" | "reset"
	// PasswordVersion is derived from users.password_hash. A password reset changes the
	// hash, invalidating every outstanding access and reset token without a new table.
	PasswordVersion string `json:"pwd,omitempty"`
	Email           string `json:"email,omitempty"`
}

func passwordVersion(hash string) string {
	sum := sha256.Sum256([]byte(hash))
	return hex.EncodeToString(sum[:16])
}

// TokenIssuer creates and verifies the auth tokens. Both the access token (stateless
// JWT) and the refresh token (opaque, hashed at rest) are minted here.
type TokenIssuer struct {
	secret     []byte
	issuer     string
	accessTTL  time.Duration
	resetTTL   time.Duration
	bcryptCost int
	now        func() time.Time
}

// NewTokenIssuer builds the issuer from config.
func NewTokenIssuer(secret, issuer string, accessTTL, resetTTL time.Duration, bcryptCost int) *TokenIssuer {
	return &TokenIssuer{
		secret:     []byte(secret),
		issuer:     issuer,
		accessTTL:  accessTTL,
		resetTTL:   resetTTL,
		bcryptCost: bcryptCost,
		now:        func() time.Time { return time.Now().UTC() },
	}
}

// HashPassword produces a bcrypt hash at the configured cost (§11.2).
func (t *TokenIssuer) HashPassword(plain string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), t.bcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(h), nil
}

// VerifyPassword reports whether plain matches hash.
func (t *TokenIssuer) VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// DummyVerify burns roughly the same time as a real comparison. §9.1 requires it so a
// missing account and a wrong password are indistinguishable by timing.
func (t *TokenIssuer) DummyVerify() {
	// A precomputed bcrypt hash of a value nobody can supply.
	const decoy = "$2a$12$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
	_ = bcrypt.CompareHashAndPassword([]byte(decoy), []byte("timing-equaliser"))
}

// IssueAccessToken mints a signed access token.
func (t *TokenIssuer) IssueAccessToken(
	userID uuid.UUID, storeID uuid.UUID, role domain.Role, isSuperAdmin bool, passwordHash string,
) (string, time.Time, error) {
	now := t.now()
	exp := now.Add(t.accessTTL)
	claims := Claims{
		Issuer:          t.issuer,
		Subject:         userID.String(),
		ID:              uuid.NewV7().String(),
		IssuedAt:        jwt.NewNumericDate(now),
		NotBefore:       jwt.NewNumericDate(now.Add(-30 * time.Second)), // small clock skew allowance
		ExpiresAt:       jwt.NewNumericDate(exp),
		StoreID:         storeOrEmpty(storeID),
		Role:            role,
		SuperAdmin:      isSuperAdmin,
		Purpose:         "access",
		PasswordVersion: passwordVersion(passwordHash),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, exp, nil
}

// ParseAccessToken verifies signature, algorithm and expiry, and returns the claims.
func (t *TokenIssuer) ParseAccessToken(raw string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(raw, claims, t.keyFunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(t.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", domain.ErrUnauthenticated, err.Error())
	}
	if claims.Purpose != "access" || claims.PasswordVersion == "" {
		return nil, domain.ErrUnauthenticated
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return nil, domain.ErrUnauthenticated
	}
	return claims, nil
}

// IssueResetToken mints the signed 30-minute token used by /auth/reset-password (§9.1).
func (t *TokenIssuer) IssueResetToken(userID uuid.UUID, passwordHash string) (string, error) {
	now := t.now()
	claims := Claims{
		Issuer:          t.issuer,
		Subject:         userID.String(),
		ID:              uuid.NewV7().String(),
		IssuedAt:        jwt.NewNumericDate(now),
		ExpiresAt:       jwt.NewNumericDate(now.Add(t.resetTTL)),
		Purpose:         "reset",
		PasswordVersion: passwordVersion(passwordHash),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

// ParseResetToken verifies a reset token and returns the user and password version it carries.
func (t *TokenIssuer) ParseResetToken(raw string) (uuid.UUID, string, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(raw, claims, t.keyFunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(t.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return uuid.Nil(), "", fmt.Errorf("%w: reset token rejected", domain.ErrUnauthenticated)
	}
	if claims.Purpose != "reset" || claims.PasswordVersion == "" {
		return uuid.Nil(), "", domain.ErrUnauthenticated
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil(), "", domain.ErrUnauthenticated
	}
	return id, claims.PasswordVersion, nil
}

// IssueVerifyEmailToken mints a signed 24-hour token used by /auth/verify-email.
func (t *TokenIssuer) IssueVerifyEmailToken(userID uuid.UUID, email string) (string, error) {
	now := t.now()
	claims := Claims{
		Issuer:    t.issuer,
		Subject:   userID.String(),
		ID:        uuid.NewV7().String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		Purpose:   "verify_email",
		Email:     strings.ToLower(strings.TrimSpace(email)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

// ParseVerifyEmailToken verifies a verify-email token and returns the user ID and email it carries.
func (t *TokenIssuer) ParseVerifyEmailToken(raw string) (uuid.UUID, string, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(raw, claims, t.keyFunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(t.issuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return uuid.Nil(), "", fmt.Errorf("%w: verification token rejected", domain.ErrUnauthenticated)
	}
	if claims.Purpose != "verify_email" || claims.Email == "" {
		return uuid.Nil(), "", domain.ErrUnauthenticated
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil(), "", domain.ErrUnauthenticated
	}
	return id, claims.Email, nil
}

// keyFunc pins the algorithm. Without this an attacker could present an "alg: none"
// token or an RS256 token using the public key as an HMAC secret.
func (t *TokenIssuer) keyFunc(token *jwt.Token) (any, error) {
	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, fmt.Errorf("unexpected signing method %v", token.Header["alg"])
	}
	return t.secret, nil
}

// NewOpaqueToken returns a fresh 32-byte random token and its SHA-256 hash. Only the
// hash is stored; the raw value is returned to the client exactly once (§5.4).
func NewOpaqueToken() (raw, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("read random: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, HashToken(raw), nil
}

// HashToken is the one-way function used for refresh tokens and offline credentials.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// normaliseHandle lowercases and trims a login handle.
func normaliseHandle(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

func storeOrEmpty(id uuid.UUID) string {
	if id == uuid.Nil() {
		return ""
	}
	return id.String()
}
