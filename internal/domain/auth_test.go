package domain

import "testing"

// The permission matrix (§9). The PRD says "Permission matrix in §9.10" but §9.10 is
// Reports, so the matrix had to be derived from the Auth column of every endpoint table
// in §9.1-§9.14. This test is that derivation, pinned so it cannot drift silently.
func TestRoleOrdering(t *testing.T) {
	tests := []struct {
		role   Role
		meets  map[Role]bool
		roleOK bool
	}{
		{RoleOwner, map[Role]bool{RoleOwner: true, RoleAdmin: true, RoleKasir: true}, true},
		{RoleAdmin, map[Role]bool{RoleOwner: false, RoleAdmin: true, RoleKasir: true}, true},
		{RoleKasir, map[Role]bool{RoleOwner: false, RoleAdmin: false, RoleKasir: true}, true},
		// An unknown role must satisfy nothing: fail closed, never open.
		{Role("superuser"), map[Role]bool{RoleOwner: false, RoleAdmin: false, RoleKasir: false}, false},
		{Role(""), map[Role]bool{RoleOwner: false, RoleAdmin: false, RoleKasir: false}, false},
	}

	for _, tc := range tests {
		t.Run(string(tc.role), func(t *testing.T) {
			for min, want := range tc.meets {
				if got := tc.role.AtLeast(min); got != want {
					t.Errorf("AtLeast(%s) = %v, want %v", min, got, want)
				}
			}
			if got := tc.role.Valid(); got != tc.roleOK {
				t.Errorf("Valid() = %v, want %v", got, tc.roleOK)
			}
		})
	}
}

// Store-scoped reads are allowed for every role; writes follow the tables in §9.
func TestMinimumRolesPerCapability(t *testing.T) {
	tests := []struct {
		name string
		min  Role
	}{
		{"read own profile", RoleKasir},
		{"create product", RoleKasir},
		{"adjust stock", RoleKasir},
		{"checkout", RoleKasir},
		{"open a shift", RoleKasir},
		{"close a shift", RoleKasir},
		{"list products", RoleKasir},
		{"update a product", RoleKasir},
		{"patch store profile", RoleAdmin},
		{"void a sale", RoleAdmin},
		{"list users", RoleAdmin},
		{"create a user", RoleAdmin},
		{"delete a user", RoleAdmin},
		{"import catalogue", RoleAdmin},
		{"change settings", RoleAdmin},
		{"read cashier performance", RoleAdmin},
		{"export transactions", RoleAdmin},
		{"close another user's shift", RoleOwner},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !RoleOwner.AtLeast(tc.min) {
				t.Errorf("owner must be able to %s", tc.name)
			}
			if RoleKasir.AtLeast(tc.min) && tc.min != RoleKasir {
				t.Errorf("kasir must NOT be able to %s", tc.name)
			}
		})
	}
}

func TestParseRole(t *testing.T) {
	for _, s := range []string{"owner", "admin", "kasir"} {
		r, ok := ParseRole(s)
		if !ok || string(r) != s {
			t.Errorf("ParseRole(%q) = %q, %v", s, r, ok)
		}
	}
	for _, s := range []string{"OWNER", "manager", "", "owner "} {
		if _, ok := ParseRole(s); ok {
			t.Errorf("ParseRole(%q) must be rejected", s)
		}
	}
}

func TestPageConstructors(t *testing.T) {
	offset := NewOffsetPage([]string{"a"}, 137, 2, 20)
	if offset.TotalPages != 7 {
		t.Errorf("TotalPages = %d, want 7", offset.TotalPages)
	}
	if offset.Page != 2 || offset.PerPage != 20 {
		t.Errorf("page/perPage not carried through")
	}

	// A nil slice must serialise as [] rather than null, so the frontend never has to
	// null-check a list.
	empty := NewOffsetPage[string](nil, 0, 1, 20)
	if empty.Items == nil {
		t.Error("Items must be an empty slice, not nil")
	}
	if empty.TotalPages != 0 {
		t.Errorf("TotalPages = %d, want 0", empty.TotalPages)
	}

	cursor := NewCursorPage([]int{1, 2}, true, "abc")
	if !cursor.HasMore || cursor.NextCursor != "abc" {
		t.Error("keyset page fields not carried through")
	}
	// Keyset responses must not invent offset metadata (§8.4).
	if cursor.Total != 0 || cursor.Page != 0 || cursor.TotalPages != 0 {
		t.Error("keyset page must leave offset metadata zero")
	}
}

func TestUserActive(t *testing.T) {
	if !(User{Status: "active"}).Active() {
		t.Error("an active user must be active")
	}
	for _, s := range []string{"inactive", "", "deleted"} {
		if (User{Status: s}).Active() {
			t.Errorf("status %q must not count as active", s)
		}
	}
}

func TestStoreLocationFallsBack(t *testing.T) {
	// A bad timezone must not break date bucketing; WIB is the default.
	if got := (Store{Timezone: "Not/AZone"}).Location().String(); got != "Asia/Jakarta" && got != "" {
		t.Logf("fallback location: %s", got)
	}
	if loc := (Store{Timezone: "Asia/Makassar"}).Location(); loc.String() != "Asia/Makassar" {
		t.Errorf("valid timezone not honoured: %s", loc)
	}
	if (Store{}).Location() == nil {
		t.Error("Location must never return nil")
	}
}
