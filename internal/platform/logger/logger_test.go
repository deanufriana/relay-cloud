package logger

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestWithPreservesParentAttrs(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	t.Cleanup(func() { SetDefault(prev) })
	SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))

	base := With(t.Context(), slog.String("requestId", "req-1"))
	child := With(base, slog.String("userId", "user-2"))
	grandchild := With(child, slog.String("storeId", "store-3"))

	From(grandchild).Info("ok")
	got := buf.String()
	for _, want := range []string{"requestId=req-1", "userId=user-2", "storeId=store-3"} {
		if !strings.Contains(got, want) {
			t.Errorf("log line %q missing %q", got, want)
		}
	}

	buf.Reset()
	From(base).Info("base")
	if strings.Contains(buf.String(), "userId=") || strings.Contains(buf.String(), "storeId=") {
		t.Errorf("parent context mutated: %q", buf.String())
	}
}
