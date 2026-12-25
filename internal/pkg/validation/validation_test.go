package validation

import (
	"errors"
	"strings"
	"testing"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// ValidatePassword is the only validator in this package that returns a
// *domain.ValidationError; its two siblings return the rule text directly. Both shapes are
// load-bearing, so this pins each one.
func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name    string
		pw      string
		wantErr string
	}{
		{"accepts a valid password", "senja1234", ""},
		{"rejects too short", "short", "must be at least 8 characters"},
		// bcrypt truncates at 72 bytes, so 72 is allowed and 73 is not.
		{"accepts exactly the bcrypt limit", strings.Repeat("a", MaxPasswordLength), ""},
		{"rejects past the bcrypt limit", strings.Repeat("a", MaxPasswordLength+1), "must be at most 72 bytes"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePassword(tc.pw)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("ValidatePassword(%q) = %v, want nil", tc.pw, err)
				}
				return
			}
			if err == nil {
				t.Fatalf("ValidatePassword(%q) = nil, want error containing %q", tc.pw, tc.wantErr)
			}
			// Register and CreateUser copy err.Error() into a parent FieldError, so the rule
			// has to survive .Error(), a summary message here silently loses it.
			if got := err.Error(); !strings.Contains(got, tc.wantErr) {
				t.Errorf("err.Error() = %q, want it to contain %q", got, tc.wantErr)
			}
			// ResetPassword and ChangePassword return this error to httpx.Fail, which only
			// renders 400 + field detail when errors.Is finds ErrValidation. Losing the
			// unwrap turns a rejected password into a 500.
			if !errors.Is(err, domain.ErrValidation) {
				t.Errorf("errors.Is(err, domain.ErrValidation) = false, want true")
			}
			ve, ok := errors.AsType[*domain.ValidationError](err)
			if !ok {
				t.Fatalf("errors.AsType[*ValidationError](err) = false, want true")
			}
			if len(ve.Fields) != 1 || ve.Fields[0].Field != "password" {
				t.Errorf("Fields = %+v, want exactly one FieldError on \"password\"", ve.Fields)
			}
		})
	}
}
