package postgres

import (
	"testing"

	"tunaique-cloud/internal/domain"
)

func TestFinalizeSyncChanges(t *testing.T) {
	t.Run("empty keeps cursor at since", func(t *testing.T) {
		got := finalizeSyncChanges(42, 10, domain.SyncChanges{
			Products:          []domain.Product{},
			Categories:        []domain.Category{},
			Units:             []domain.Unit{},
			ExpenseCategories: []domain.ExpenseCategory{},
			Expenses:          []domain.Expense{},
			Transactions:      []domain.Transaction{},
		})
		if got.HasMore {
			t.Fatalf("expected HasMore=false")
		}
		if got.Cursor != 42 {
			t.Fatalf("expected Cursor=42, got %d", got.Cursor)
		}
	})

	t.Run("no table hits limit advances to max seq", func(t *testing.T) {
		got := finalizeSyncChanges(0, 5, domain.SyncChanges{
			Products:     []domain.Product{{ServerSeq: 1}, {ServerSeq: 2}},
			Transactions: []domain.Transaction{{ServerSeq: 9}},
		})
		if got.HasMore {
			t.Fatalf("expected HasMore=false")
		}
		if got.Cursor != 9 {
			t.Fatalf("expected Cursor=9, got %d", got.Cursor)
		}
		if len(got.Products) != 2 || len(got.Transactions) != 1 {
			t.Fatalf("expected all rows kept")
		}
	})

	t.Run("one truncated table caps cursor and defers higher rows from other tables", func(t *testing.T) {
		got := finalizeSyncChanges(0, 3, domain.SyncChanges{
			Products:     []domain.Product{{ServerSeq: 1}, {ServerSeq: 2}, {ServerSeq: 3}},
			Transactions: []domain.Transaction{{ServerSeq: 2}, {ServerSeq: 10}, {ServerSeq: 11}},
		})
		if !got.HasMore {
			t.Fatalf("expected HasMore=true")
		}
		if got.Cursor != 3 {
			t.Fatalf("expected Cursor=3, got %d", got.Cursor)
		}
		if len(got.Products) != 3 {
			t.Fatalf("expected 3 products, got %d", len(got.Products))
		}
		if len(got.Transactions) != 1 || got.Transactions[0].ServerSeq != 2 {
			t.Fatalf("expected only transaction seq<=3, got %+v", got.Transactions)
		}
	})

	t.Run("multiple truncated tables cap at lowest last seq", func(t *testing.T) {
		got := finalizeSyncChanges(0, 2, domain.SyncChanges{
			Products:   []domain.Product{{ServerSeq: 40}, {ServerSeq: 50}},
			Categories: []domain.Category{{ServerSeq: 20}, {ServerSeq: 30}},
			Expenses:   []domain.Expense{{ServerSeq: 25}, {ServerSeq: 35}},
		})
		if !got.HasMore {
			t.Fatalf("expected HasMore=true")
		}
		if got.Cursor != 30 {
			t.Fatalf("expected Cursor=30, got %d", got.Cursor)
		}
		if len(got.Products) != 0 {
			t.Fatalf("expected products >30 deferred, got %d", len(got.Products))
		}
		if len(got.Categories) != 2 {
			t.Fatalf("expected 2 categories, got %d", len(got.Categories))
		}
		if len(got.Expenses) != 1 || got.Expenses[0].ServerSeq != 25 {
			t.Fatalf("expected only expense seq<=30, got %+v", got.Expenses)
		}
	})
}
