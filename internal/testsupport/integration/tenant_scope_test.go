//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// TestStoreScopedRoutesRejectForeignIDs covers PRD-BACKEND-PORTAL-ENABLEMENT
// BR-009/BR-011: a store-scoped route must reject a UUID belonging to another
// tenant, on reads and on writes alike. TestTenantIsolation covers /stores/{id}
// and the X-Store-Id header; this walks the rest of the surface so every
// store-scoped family has an obvious place to be declared safe.
//
// The assertion is deliberately "a client error, not a success": whether a route
// answers 403 or 404 depends on whether it may confirm the id exists, and that is
// the route's choice, not this table's.
func TestStoreScopedRoutesRejectForeignIDs(t *testing.T) {
	h := newHarness(t)
	storeA := h.registerStore(suffix() + "a")
	storeB := h.registerStore(suffix() + "b")

	tokenA := tokenOf(t, storeA)
	idA := storeIDOf(t, storeA)
	idB := storeIDOf(t, storeB)
	tokenB := tokenOf(t, storeB)

	// Objects owned by store B. A UUID that exists but is unreachable is the case a
	// query that only checks authentication, not membership, gets wrong.
	productB := h.createProduct(t, tokenB, suffix()+"p")
	categoryB := h.createCategory(t, tokenB, suffix()+"c")
	unitB := h.createUnit(t, tokenB, suffix()+"u")
	userB := userIDOf(t, storeB)
	txnB := h.firstTransactionID(t, tokenB)

	cases := []struct {
		name   string
		method string
		path   string
		body   map[string]any
	}{
		{"read store", http.MethodGet, "/api/v1/stores/" + idB, nil},
		{"patch store", http.MethodPatch, "/api/v1/stores/" + idB, map[string]any{"name": "Hijacked"}},
		{"read product", http.MethodGet, "/api/v1/products/" + productB, nil},
		{"patch product", http.MethodPatch, "/api/v1/products/" + productB, map[string]any{"name": "Hijacked"}},
		{"delete product", http.MethodDelete, "/api/v1/products/" + productB, nil},
		{"adjust product stock", http.MethodPost, "/api/v1/products/" + productB + "/stock-adjust",
			map[string]any{"type": "adjustment", "delta": 1, "note": "cross-tenant"}},
		{"read product movements", http.MethodGet, "/api/v1/products/" + productB + "/movements", nil},
		{"delete category", http.MethodDelete, "/api/v1/categories/" + categoryB, nil},
		{"delete unit", http.MethodDelete, "/api/v1/units/" + unitB, nil},
		{"read user", http.MethodGet, "/api/v1/users/" + userB, nil},
		{"patch user", http.MethodPatch, "/api/v1/users/" + userB, map[string]any{"fullName": "Hijacked"}},
		{"delete user", http.MethodDelete, "/api/v1/users/" + userB, nil},
		{"reset user password", http.MethodPost, "/api/v1/users/" + userB + "/reset-password",
			map[string]any{"newPassword": "hijacked123"}},
		{"patch membership", http.MethodPatch, "/api/v1/users/" + userB + "/memberships/" + idB,
			map[string]any{"role": "owner"}},
		{"remove membership", http.MethodDelete, "/api/v1/users/" + userB + "/memberships/" + idB, nil},
	}

	if txnB != "" {
		cases = append(cases,
			struct {
				name   string
				method string
				path   string
				body   map[string]any
			}{"read transaction", http.MethodGet, "/api/v1/transactions/" + txnB, nil},
			struct {
				name   string
				method string
				path   string
				body   map[string]any
			}{"read receipt", http.MethodGet, "/api/v1/transactions/" + txnB + "/receipt", nil},
			struct {
				name   string
				method string
				path   string
				body   map[string]any
			}{"void transaction", http.MethodPost, "/api/v1/transactions/" + txnB + "/void",
				map[string]any{"reason": "cross-tenant"}},
		)
	}

	// Requests are pinned to store A: the tenant resolves legitimately and only the
	// path UUID betrays the crossing, which is the mistake this catches.
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := h.doInStore(tc.method, tc.path, tokenA, idA, tc.body)
			if status < 400 || status >= 500 {
				t.Fatalf("status = %d, want a client error: %v", status, body)
			}
		})
	}

	// The same routes, reached with store B's header: authorization is the store's
	// to refuse, and the answer must not confirm whether the store exists.
	headerCases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/users"},
		{http.MethodGet, "/api/v1/products"},
		{http.MethodGet, "/api/v1/settings"},
		{http.MethodGet, "/api/v1/transactions"},
		{http.MethodGet, "/api/v1/categories"},
		{http.MethodGet, "/api/v1/units"},
		{http.MethodGet, "/api/v1/expense-categories"},
		{http.MethodGet, "/api/v1/license/status"},
		{http.MethodGet, "/api/v1/products/low-stock"},
	}
	for _, tc := range headerCases {
		t.Run("foreign header "+tc.path, func(t *testing.T) {
			status, body := h.doInStore(tc.method, tc.path, tokenA, idB, nil)
			if status != http.StatusForbidden && status != http.StatusNotFound {
				t.Fatalf("X-Store-Id for a foreign store on %s = %d, want 403 or 404: %v",
					tc.path, status, body)
			}
		})
	}

	t.Run("no cross-tenant write landed", func(t *testing.T) {
		status, body := h.doInStore(http.MethodGet, "/api/v1/stores/"+idB, tokenB, idB, nil)
		if status != http.StatusOK {
			t.Fatalf("store B unreadable by its own owner: %d %v", status, body)
		}
		if name, _ := body["name"].(string); name == "Hijacked" {
			t.Fatal("a cross-tenant write landed: store B was renamed")
		}
		status, body = h.doInStore(http.MethodGet, "/api/v1/products/"+productB, tokenB, idB, nil)
		if status != http.StatusOK {
			t.Fatalf("product B unreadable by its own owner: %d %v", status, body)
		}
		if name, _ := body["name"].(string); name == "Hijacked" {
			t.Fatal("a cross-tenant write landed: product B was renamed")
		}
	})
}

// doInStore issues a request pinned to one store with X-Store-Id and decodes the body.
func (h *harness) doInStore(method, path, token, storeID string, body any) (int, map[string]any) {
	h.t.Helper()

	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			h.t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, h.server.URL+path, reader)
	if err != nil {
		h.t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if storeID != "" {
		req.Header.Set("X-Store-Id", storeID)
	}

	resp, err := h.server.Client().Do(req)
	if err != nil {
		h.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatalf("read body: %v", err)
	}
	decoded := map[string]any{}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &decoded); err != nil {
			// A non-JSON body is not a failure here; the status is what is asserted.
			decoded = map[string]any{"raw": string(data)}
		}
	}
	return resp.StatusCode, decoded
}

// createProduct creates a product in the caller's store and returns its id.
func (h *harness) createProduct(t *testing.T, token, name string) string {
	t.Helper()
	id, _ := h.storeIDOfToken(t, token)
	status, body := h.doInStore(http.MethodPost, "/api/v1/products", token, id, map[string]any{
		"name": "Produk " + name, "sellPrice": 10000, "minStock": 1, "openingStock": 5,
	})
	if status != http.StatusCreated {
		t.Fatalf("create product: %d %v", status, body)
	}
	productID, _ := body["id"].(string)
	if productID == "" {
		t.Fatalf("product has no id: %v", body)
	}
	return productID
}

func (h *harness) createCategory(t *testing.T, token, name string) string {
	t.Helper()
	id, _ := h.storeIDOfToken(t, token)
	status, body := h.doInStore(http.MethodPost, "/api/v1/categories", token, id, map[string]any{
		"name": "Kategori " + name,
	})
	if status != http.StatusCreated {
		t.Fatalf("create category: %d %v", status, body)
	}
	categoryID, _ := body["id"].(string)
	return categoryID
}

func (h *harness) createUnit(t *testing.T, token, name string) string {
	t.Helper()
	id, _ := h.storeIDOfToken(t, token)
	status, body := h.doInStore(http.MethodPost, "/api/v1/units", token, id, map[string]any{
		"name": "Unit " + name,
	})
	if status != http.StatusCreated {
		t.Fatalf("create unit: %d %v", status, body)
	}
	unitID, _ := body["id"].(string)
	return unitID
}

// storeIDOfToken reads the caller's first store id from /auth/me.
func (h *harness) storeIDOfToken(t *testing.T, token string) (string, map[string]any) {
	t.Helper()
	status, body := h.doInStore(http.MethodGet, "/api/v1/auth/me", token, "", nil)
	if status != http.StatusOK {
		t.Fatalf("auth/me: %d %v", status, body)
	}
	memberships, _ := body["memberships"].([]any)
	if len(memberships) == 0 {
		t.Fatalf("no membership in auth/me: %v", body)
	}
	first, _ := memberships[0].(map[string]any)
	id, _ := first["storeId"].(string)
	return id, body
}

// firstTransactionID returns the store's most recent transaction, or "" when it has none.
func (h *harness) firstTransactionID(t *testing.T, token string) string {
	t.Helper()
	id, _ := h.storeIDOfToken(t, token)
	status, body := h.doInStore(http.MethodGet, "/api/v1/transactions?limit=1", token, id, nil)
	if status != http.StatusOK {
		t.Fatalf("list transactions: %d %v", status, body)
	}
	rows, _ := body["data"].([]any)
	if len(rows) == 0 {
		return ""
	}
	first, _ := rows[0].(map[string]any)
	txnID, _ := first["id"].(string)
	return txnID
}
