package domain

import (
	"time"

	"github.com/google/uuid"
)

// Category groups products. Slug is unique per store among non-deleted rows.
type Category struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	Name      string
	Slug      string
	IsActive  bool
	ServerSeq int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Unit is the measure of a product (Pcs, Botol, Cup, Bungkus, Box). Name is unique per
// store among non-deleted rows.
type Unit struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	Name      string
	ServerSeq int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ExpenseCategory groups expenses; seeded per store from §5.4.
type ExpenseCategory struct {
	ID        uuid.UUID
	StoreID   uuid.UUID
	Name      string
	Slug      string
	IsActive  bool
	ServerSeq int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// CategoryFilter is the offset-paginated category query (§9.4).
type CategoryFilter struct {
	Search  *string
	Page    int
	PerPage int
}

// UnitFilter is the offset-paginated unit query (§9.4).
type UnitFilter struct {
	Search  *string
	Page    int
	PerPage int
}

// ExpenseCategoryFilter lists expense categories (§9.8).
type ExpenseCategoryFilter struct {
	Search  *string
	Page    int
	PerPage int
}

// Seed data applied in the same transaction as store creation (§9.2). The values come
// from the frontend's own hardcoded lists so the migrated UI shows no empty dropdowns.
var (
	SeedCategories = []struct{ Name, Slug string }{
		{"Makanan", "makanan"},
		{"Minuman", "minuman"},
		{"Cemilan", "cemilan"},
		{"Sembako", "sembako"},
		{"Lainnya", "lainnya"},
	}

	SeedUnits = []string{"Pcs", "Botol", "Cup", "Bungkus", "Box"}

	SeedExpenseCategories = []struct{ Name, Slug string }{
		{"Listrik", "listrik"},
		{"Air", "air"},
		{"Internet", "internet"},
		{"Sewa Toko", "sewa_toko"},
		{"Gaji", "gaji"},
		{"Transportasi", "transportasi"},
		{"Perlengkapan", "perlengkapan"},
		{"Operasional", "operasional"},
	}
)

// Setting groups (§5.4). The stores row owns tax/rounding/invoice identity; these
// groups hold only what has no hot-path column.
const (
	SettingGroupTax     = "tax"
	SettingGroupReceipt = "receipt"
	SettingGroupPrinter = "printer"
	SettingGroupOffline = "offline"
)

// SettingKeys are the keys seeded for every store, with their defaults.
var SettingDefaults = []struct {
	Group   string
	Key     string
	Default string // JSON literal
}{
	{SettingGroupTax, "max_discount", `null`}, // no cap unless set; IDR amount
	{SettingGroupTax, "discount_type", `"percent"`},
	{SettingGroupReceipt, "auto_print", `true`},
	{SettingGroupReceipt, "footer_note", `""`},
	{SettingGroupPrinter, "paper_size", `"thermal-88"`},
	{SettingGroupPrinter, "margin", `0`},
	{SettingGroupOffline, "max_offline_days", `0`}, // 0 = no limit
	{SettingGroupOffline, "stale_after_hours", `6`},
	{SettingGroupOffline, "on_exceed", `"warn"`},
}

// PaperSizes accepted by the printer group.
var PaperSizes = []string{"thermal-58", "thermal-80", "thermal-88"}
