package http

import (
	"strings"
	"testing"
)

// §8 accepts snake_case on the way in and emits camelCase on the way out. This middleware is
// the only thing making the first half true, and it was once defined but never registered, so
// nothing caught it. These tests pin the behaviour; the integration suite pins the wiring.
func TestSnakeToCamel(t *testing.T) {
	cases := []struct{ in, want string }{
		{"sell_price", "sellPrice"},
		{"invoice_seq_width", "invoiceSeqWidth"},
		{"tax_enabled", "taxEnabled"},
		{"id", "id"},
		{"camelCase", "camelCase"},
		{"CamelCase", "CamelCase"},
		{"already_snake_ok", "alreadySnakeOk"},
		// A trailing or doubled underscore must not panic or produce a stray capital.
		{"trailing_", "trailing"},
		{"double__underscore", "doubleUnderscore"},
		{"_leading", "Leading"},
		// Values are never rewritten, only keys. A product name may contain anything.
		{"product_name", "productName"},
	}

	for _, tc := range cases {
		if got := snakeToCamel(tc.in); got != tc.want {
			t.Errorf("snakeToCamel(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeKeysRewritesNestedStructures(t *testing.T) {
	in := map[string]any{
		"invoice_seq_width": 6,
		"tax_enabled":       false,
		"name":              "Toko  underscored  name",
		"nested": map[string]any{
			"product_code": "BRG-1",
			"deeper": map[string]any{
				"unit_name": "pcs",
			},
		},
		"lines": []any{
			map[string]any{"line_total": 100, "product_name": "Kopi"},
		},
		"untouched":     42,
		"already_camel": "yes",
	}

	got, ok := normalizeKeys(in, 0, 12).(map[string]any)
	if !ok {
		t.Fatalf("normalizeKeys did not return a map: %T", normalizeKeys(in, 0, 12))
	}

	// already_camel contains an underscore, so it IS rewritten: the rule is about shape, not
	// about whether the client happened to pick the other convention.
	for _, key := range []string{"invoiceSeqWidth", "taxEnabled", "name", "untouched", "alreadyCamel"} {
		if _, present := got[key]; !present {
			t.Errorf("key %q missing from %v", key, keys(got))
		}
	}
	// Values are untouched: a name containing an underscore must survive verbatim.
	if got["name"] != "Toko  underscored  name" {
		t.Errorf("name = %v; only KEYS are rewritten", got["name"])
	}
	// snake_case keys must be GONE, not merely duplicated.
	for _, stale := range []string{"invoice_seq_width", "tax_enabled", "already_camel"} {
		if _, present := got[stale]; present {
			t.Errorf("snake_case key %q survived; the handler would bind the zero value", stale)
		}
	}

	nested := got["nested"].(map[string]any)
	if _, ok := nested["productCode"]; !ok {
		t.Errorf("nested snake_case not rewritten: %v", keys(nested))
	}
	deeper := nested["deeper"].(map[string]any)
	if _, ok := deeper["unitName"]; !ok {
		t.Errorf("doubly-nested snake_case not rewritten: %v", keys(deeper))
	}

	lines, ok := got["lines"].([]any)
	if !ok || len(lines) != 1 {
		t.Fatalf("lines = %v", got["lines"])
	}
	line0 := lines[0].(map[string]any)
	if _, ok := line0["lineTotal"]; !ok {
		t.Errorf("array element keys not rewritten: %v", keys(line0))
	}
	if line0["productName"] != "Kopi" {
		t.Errorf("array element value was rewritten: %v", line0["productName"])
	}
}

// A hostile body must not be able to blow the stack.
func TestNormalizeKeysRespectsDepthLimit(t *testing.T) {
	// Build a chain deeper than the limit.
	var deep any = map[string]any{"leaf_key": 1}
	for i := 0; i < 40; i++ {
		deep = map[string]any{"nested_key": deep}
	}

	// It must return rather than recurse forever, and must not panic.
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = normalizeKeys(deep, 0, 12)
	}()
	<-done
}

// Beyond the depth limit the payload passes through unchanged rather than being dropped.
// Rewriting stops partway down a very deep body; that is deliberate, because refusing the
// request outright would be a worse failure than an unmapped key nobody sends.
func TestNormalizeKeysStopsAtTheDepthLimit(t *testing.T) {
	// 20 levels of nesting, limit 12. The top is rewritten; the tail is not.
	var deep any = map[string]any{"leaf_key": 1}
	for i := 0; i < 20; i++ {
		deep = map[string]any{"nested_key": deep}
	}

	out := normalizeKeys(deep, 0, 12).(map[string]any)
	if _, ok := out["nestedKey"]; !ok {
		t.Fatalf("the top level must be rewritten: %v", keys(out))
	}

	// Descend only through REWRITTEN keys. Each successful step is one rewritten level.
	node := out
	rewritten := 0
	for {
		next, ok := node["nestedKey"]
		if !ok {
			break
		}
		m, ok := next.(map[string]any)
		if !ok {
			t.Fatal("expected a nested map")
		}
		node = m
		rewritten++
	}
	if rewritten != 12 {
		t.Errorf("rewrote %d levels with a limit of 12", rewritten)
	}
	// The walk stopped on an unrewritten map, which is exactly where the limit took effect.
	if _, ok := node["nested_key"]; !ok {
		t.Errorf("expected the payload to pass through unrewritten past the limit, got %v", keys(node))
	}
}

func TestNormalizeKeysHandlesScalars(t *testing.T) {
	if got := normalizeKeys(nil, 0, 12); got != nil {
		t.Errorf("nil must stay nil, got %v", got)
	}
	for _, v := range []any{"text", 42, true, 3.5} {
		if got := normalizeKeys(v, 0, 12); got != v {
			t.Errorf("normalizeKeys(%v) = %v", v, got)
		}
	}
	// A slice of scalars is walked but nothing changes.
	in := []any{1, "two", false}
	out := normalizeKeys(in, 0, 12).([]any)
	if len(out) != 3 || out[1] != "two" {
		t.Errorf("normalizeKeys(%v) = %v", in, out)
	}
}

// A body that is not JSON is handed back untouched so ShouldBindJSON produces the normal
// validation error rather than a confusing synthetic one. That path lives in the middleware,
// so this only pins the helper it relies on.
func TestSnakeToCamelNeverPanicsOnOddInput(t *testing.T) {
	for _, s := range []string{"", "_", "__", "___", "a_b_c_d_e_f_g_h", "\n\t", "ID", "x_İ"} {
		_ = snakeToCamel(s)
	}
	if got := snakeToCamel("a_b_c_d_e_f_g_h"); got != "aBCDEFGH" {
		t.Errorf("snakeToCamel(a_b_c_d_e_f_g_h) = %q", got)
	}
	if got := snakeToCamel(""); got != "" {
		t.Errorf("snakeToCamel(\"\") = %q", got)
	}
}

func keys(m map[string]any) string {
	var parts []string
	for k := range m {
		parts = append(parts, k)
	}
	return strings.Join(parts, ",")
}
