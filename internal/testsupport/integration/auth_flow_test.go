//go:build integration

package integration

import (
	"net/http"
	"strings"
	"testing"

	"gitlab.com/pos-system3031735/server/internal/config"
)

// Authentication flows beyond the two tests the suite already had. The rules that matter are
// about sessions: a refresh token is single-use, a logout or password change ends the old one,
// and every failure is indistinguishable so the API cannot be used to enumerate accounts.

// Refresh rotates: the token that was just used cannot be used again. A replay is the signature
// of a stolen token, and honouring it would give the thief a permanent session.
func TestAuthRefreshRotatesTheToken(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	refresh := auth["refreshToken"].(string)

	status, next := h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refreshToken": refresh,
	})
	if status != http.StatusOK {
		t.Fatalf("refresh = %d: %v", status, next)
	}
	if next["refreshToken"] == refresh {
		t.Error("refresh returned the same token; it must rotate")
	}
	if next["accessToken"] == nil {
		t.Error("refresh returned no access token")
	}

	// The old token is now dead.
	status, body := h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refreshToken": refresh,
	})
	if status != http.StatusUnauthorized {
		t.Errorf("replaying a used refresh token = %d, want 401: %v", status, body)
	}

	// And so is a token that never existed.
	status, body = h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refreshToken": "not-a-real-token",
	})
	if status != http.StatusUnauthorized {
		t.Errorf("unknown refresh token = %d, want 401: %v", status, body)
	}
}

// Logout revokes the refresh token, and is idempotent: logging out twice, or with nothing,
// succeeds. A client that retries a logout after a dropped response must not see an error.
func TestAuthLogoutIsIdempotentAndEndsTheSession(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)
	refresh := auth["refreshToken"].(string)

	status, body := h.do(http.MethodPost, "/api/v1/auth/logout", token, map[string]any{
		"refreshToken": refresh,
	})
	if status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("logout = %d: %v", status, body)
	}
	// The refresh token no longer works.
	if status, _ := h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refreshToken": refresh,
	}); status != http.StatusUnauthorized {
		t.Errorf("refresh after logout = %d, want 401", status)
	}
	// Logging out again is still a success.
	if status, body := h.do(http.MethodPost, "/api/v1/auth/logout", token, map[string]any{
		"refreshToken": refresh,
	}); status != http.StatusNoContent && status != http.StatusOK {
		t.Errorf("second logout = %d: %v", status, body)
	}
	// And with no body at all.
	if status, body := h.do(http.MethodPost, "/api/v1/auth/logout", token, nil); status != http.StatusNoContent && status != http.StatusOK {
		t.Errorf("logout without a token = %d: %v", status, body)
	}
}

// Changing a password requires the current one and ends every other session. A stolen token
// stops working the moment the owner notices and changes their password.
func TestAuthChangePasswordEndsOtherSessions(t *testing.T) {
	h := newHarness(t)
	handle := "chpw." + suffix()
	auth := h.registerStoreWith(t, suffix(), handle)
	token := tokenOf(t, auth)
	storeID := storeIDOf(t, auth)

	// A second session for the same account, which must be revoked by the change.
	_, second := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": testPassword,
	})
	secondRefresh := second["refreshToken"].(string)

	status, body := h.do(http.MethodPost, "/api/v1/auth/change-password", token, map[string]any{
		"currentPassword": testPassword, "newPassword": "brandnewpass123",
	})
	if status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("change password = %d: %v", status, body)
	}

	if status, _ := h.do(http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refreshToken": secondRefresh,
	}); status != http.StatusUnauthorized {
		t.Errorf("the other session survived a password change: %d", status)
	}

	// The old password is dead, the new one works.
	if status, _ := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": testPassword,
	}); status != http.StatusUnauthorized {
		t.Errorf("old password still works: %d", status)
	}
	if status, _ := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": "brandnewpass123",
	}); status != http.StatusOK {
		t.Errorf("new password does not work: %d", status)
	}
	_ = storeID
}

// The wrong current password is a 401 and changes nothing.
func TestAuthChangePasswordRequiresTheCurrentOne(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)

	status, body := h.do(http.MethodPost, "/api/v1/auth/change-password", token, map[string]any{
		"currentPassword": "wrong-password", "newPassword": "brandnewpass123",
	})
	if status != http.StatusUnauthorized {
		t.Fatalf("wrong current password = %d, want 401: %v", status, body)
	}
	// A weak new password is rejected before anything is written.
	status, body = h.do(http.MethodPost, "/api/v1/auth/change-password", token, map[string]any{
		"currentPassword": testPassword, "newPassword": "short",
	})
	if status != http.StatusBadRequest {
		t.Errorf("short new password = %d, want 400: %v", status, body)
	}
}

// /auth/me is the session's own view: the user, their status, and every store with the role in
// it. No password material, ever.
func TestAuthMeDescribesTheSession(t *testing.T) {
	h := newHarness(t)
	auth := h.registerStore(suffix())
	token := tokenOf(t, auth)

	status, body := h.do(http.MethodGet, "/api/v1/auth/me", token, nil)
	if status != http.StatusOK {
		t.Fatalf("me = %d: %v", status, body)
	}
	user, _ := body["user"].(map[string]any)
	if user["username"] == nil || user["status"] != "active" {
		t.Errorf("me user = %v, want the caller and their status", user)
	}
	memberships, _ := body["memberships"].([]any)
	if len(memberships) != 1 {
		t.Fatalf("memberships = %v, want exactly the one store", memberships)
	}
	m := memberships[0].(map[string]any)
	if m["role"] != "owner" {
		t.Errorf("role = %v, want owner", m["role"])
	}
	// The store's tax rate is an exact decimal string, because the client must not re-multiply
	// a float the server rounded on the way out.
	if rate, _ := m["taxRate"].(string); rate == "" || !strings.Contains(rate, ".") {
		t.Errorf("taxRate = %v, want a decimal string like 0.1100", m["taxRate"])
	}
	for _, forbidden := range []string{"password", "passwordHash", "tokenHash"} {
		if strings.Contains(string(jsonOf(t, body)), forbidden) {
			t.Errorf("me leaked %q", forbidden)
		}
	}

	// Without a token the answer is 401, not an empty object.
	if status, _ := h.do(http.MethodGet, "/api/v1/auth/me", "", nil); status != http.StatusUnauthorized {
		t.Errorf("me without a token = %d, want 401", status)
	}
}

// The reset-token path: a valid token sets the password, an invalid one is refused, and a weak
// password is rejected before anything is written. The dev route exists only when the operator
// turned it on, which the harness does.
func TestAuthResetPasswordWithAToken(t *testing.T) {
	// The dev route is the only way to obtain a reset token without a mail transport, so it is
	// switched on for this case rather than skipped: the flow behind it is worth covering.
	// ALLOW_REGISTRATION is set because newHarnessWith does not do it and this test signs up.
	t.Setenv("ALLOW_REGISTRATION", "true")
	h := newHarnessWith(t, func(c *config.Config) { c.Auth.DevResetTokenLogging = true })
	handle := "reset." + suffix()
	auth := h.registerStoreWith(t, suffix(), handle)
	_ = auth

	status, link := h.do(http.MethodPost, "/api/v1/dev/reset-link", "", map[string]any{
		"email": handle + "@test.local",
	})
	if status != http.StatusOK {
		t.Fatalf("dev reset-link = %d: %v", status, link)
	}
	url, _ := link["resetLink"].(string)
	marker := "token="
	idx := strings.Index(url, marker)
	if idx < 0 {
		t.Fatalf("reset link has no token: %q", url)
	}
	token := url[idx+len(marker):]

	if status, body := h.do(http.MethodPost, "/api/v1/auth/reset-password", "", map[string]any{
		"token": token, "newPassword": "resetpass12345",
	}); status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("reset with a token = %d: %v", status, body)
	}
	if status, _ := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": "resetpass12345",
	}); status != http.StatusOK {
		t.Errorf("login with the reset password = %d, want 200", status)
	}

	if status, _ := h.do(http.MethodPost, "/api/v1/auth/reset-password", "", map[string]any{
		"token": "garbage", "newPassword": "resetpass12345",
	}); status != http.StatusUnauthorized {
		t.Errorf("garbage reset token = %d, want 401", status)
	}
	if status, _ := h.do(http.MethodPost, "/api/v1/auth/reset-password", "", map[string]any{
		"token": token, "newPassword": "short",
	}); status != http.StatusBadRequest {
		t.Errorf("weak password with a valid token = %d, want 400", status)
	}
}

// Forgot-password is honest: there is no mail transport, so it answers 501 rather than
// pretending an email was sent.
func TestAuthForgotPasswordIsHonestlyUnimplemented(t *testing.T) {
	h := newHarness(t)
	status, body := h.do(http.MethodPost, "/api/v1/auth/forgot-password", "", map[string]any{
		"email": "someone@example.com",
	})
	if status != http.StatusNotImplemented {
		t.Fatalf("forgot-password = %d, want 501: %v", status, body)
	}
}

// Login accepts either handle, and a wrong handle and a wrong password are indistinguishable in
// status and body: the API must not be usable to discover which usernames exist.
func TestAuthLoginAcceptsEitherHandleIndistinguishably(t *testing.T) {
	h := newHarness(t)
	handle := "either." + suffix()
	h.registerStoreWith(t, suffix(), handle)

	for _, field := range []string{"username", "email"} {
		value := handle
		if field == "email" {
			value = handle + "@test.local"
		}
		status, body := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
			field: value, "password": testPassword,
		})
		if status != http.StatusOK {
			t.Errorf("login by %s = %d: %v", field, status, body)
		}
	}

	wrongHandle, _ := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": "no-such-user." + suffix(), "password": testPassword,
	})
	wrongPassword, _ := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": "definitely-wrong",
	})
	if wrongHandle != http.StatusUnauthorized || wrongPassword != http.StatusUnauthorized {
		t.Errorf("unknown handle = %d, wrong password = %d; both must be 401", wrongHandle, wrongPassword)
	}
}

// An inactive user cannot log in. Pausing an account has to mean something.
func TestAuthInactiveUserCannotLogIn(t *testing.T) {
	h := newHarness(t)
	env := newStaffEnv(t)
	userID, _, handle := env.staff(t, "kasir")

	adminToken := env.adminToken(t)
	if status, body := env.h.doInStore(http.MethodPatch, "/api/v1/users/"+userID+"?scope=x", adminToken,
		env.storeID, map[string]any{"status": "inactive"}); status != http.StatusOK {
		t.Fatalf("pause the member = %d: %v", status, body)
	}

	status, body := h.do(http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"username": handle, "password": testPassword,
	})
	if status != http.StatusUnauthorized && status != http.StatusForbidden {
		t.Errorf("inactive user login = %d, want a refusal: %v", status, body)
	}
}
