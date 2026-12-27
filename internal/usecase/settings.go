package usecase

import (
	"context"
	"encoding/json/v2"
	"slices"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/pkg/invoice"
	"tunaique-cloud/internal/pkg/money"
	"tunaique-cloud/internal/repository"
)

// SettingsUsecase is GET /settings and PATCH /settings (§9.9).
//
// The endpoint is a composition, not a table read. `stores` owns the values checkout reads on
// the hot path (tax rate, rounding, invoice identity) and the `settings` table owns everything
// with no column of its own. The client sees one document either way, so the frontend contract
// does not have to know which is which.
type SettingsUsecase interface {
	Get(ctx context.Context, actor domain.Actor) (SettingsView, error)
	Update(ctx context.Context, actor domain.Actor, patch SettingsPatch) (SettingsView, error)
}

// SettingsView is the composed response.
//
// Tax has exactly one knob. `taxRate` of 0 means no tax; there is deliberately no
// `taxEnabled` flag, because two fields for one decision is how a store ends up with a
// configuration that contradicts itself.
type SettingsView struct {
	Store   SettingsStoreGroup   `json:"store"`
	Tax     SettingsTaxGroup     `json:"tax"`
	Receipt SettingsReceiptGroup `json:"receipt"`
	Printer SettingsPrinterGroup `json:"printer"`
	Offline SettingsOfflineGroup `json:"offline"`
}

// SettingsStoreGroup mirrors the stores columns that are settings from the user's point of view.
type SettingsStoreGroup struct {
	Name            string `json:"name"`
	Address         string `json:"address"`
	Phone           string `json:"phone"`
	Whatsapp        string `json:"whatsapp"`
	NPWP            string `json:"npwp"`
	LogoURL         string `json:"logoUrl"`
	Timezone        string `json:"timezone"`
	Currency        string `json:"currency"`
	InvoiceFormat   string `json:"invoiceFormat"`
	InvoiceSeqWidth int    `json:"invoiceSeqWidth"`
}

// SettingsTaxGroup is the tax configuration.
type SettingsTaxGroup struct {
	// TaxRate is the VAT fraction as an exact decimal string, e.g. "0.1100". A string, not a
	// float: 0.11 has no exact binary representation and a round-tripped 0.11 that became
	// 0.11000000000000001 would show up in the owner's tax report.
	TaxRate string `json:"taxRate"`
	// PriceRounding rounds each sale's TOTAL DOWN to the nearest step: 0, 10, 50, 100 or
	// 1000. It is a discount, not a tax adjustment, so the tax figure on the receipt is the
	// exact tax and never moves to fit.
	PriceRounding int `json:"priceRounding"`
	// MaxDiscount caps a single sale's discount in rupiah. Nil means no cap.
	MaxDiscount *int64 `json:"maxDiscount"`
	// DiscountType is the default discount type for the till: percent or fixed.
	DiscountType string `json:"discountType"`
}

// SettingsReceiptGroup is receipt printing.
type SettingsReceiptGroup struct {
	AutoPrint  bool   `json:"autoPrint"`
	FooterNote string `json:"footerNote"`
}

// SettingsPrinterGroup is the thermal printer.
type SettingsPrinterGroup struct {
	PaperSize string `json:"paperSize"`
	Margin    int    `json:"margin"`
}

// SettingsOfflineGroup is the staleness policy (§7.12).
type SettingsOfflineGroup struct {
	MaxOfflineDays  int    `json:"maxOfflineDays"`
	StaleAfterHours int    `json:"staleAfterHours"`
	OnExceed        string `json:"onExceed"`
}

// SettingsPatch is a partial update. A nil field is left alone, which is what lets the client
// send one group without restating the others.
type SettingsPatch struct {
	Name            *string
	Address         *string
	Phone           *string
	Whatsapp        *string
	NPWP            *string
	LogoURL         *string
	Timezone        *string
	InvoiceFormat   *string
	InvoiceSeqWidth *int

	TaxRate       *string
	PriceRounding *int64
	MaxDiscount   *int64
	DiscountType  *string

	AutoPrint  *bool
	FooterNote *string

	PaperSize *string
	Margin    *int64

	MaxOfflineDays  *int64
	StaleAfterHours *int64
	OnExceed        *string
}

type settingsService struct {
	repos repository.Repository
	txm   repository.TxManager
}

// NewSettingsService builds the usecase.
func NewSettingsService(repos repository.Repository, txm repository.TxManager) *settingsService {
	return &settingsService{repos: repos, txm: txm}
}

func (s *settingsService) Get(ctx context.Context, actor domain.Actor) (SettingsView, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return SettingsView{}, err
	}
	store, err := s.repos.Store.Get(ctx, actor.StoreID)
	if err != nil {
		return SettingsView{}, err
	}
	rows, err := s.repos.Setting.ListGroup(ctx, actor.StoreID, "")
	if err != nil {
		return SettingsView{}, err
	}

	view := SettingsView{
		Store: SettingsStoreGroup{
			Name: store.Name, Address: store.Address, Phone: store.Phone,
			Whatsapp: store.Whatsapp, NPWP: store.NPWP, LogoURL: store.LogoURL,
			Timezone: store.Timezone, Currency: store.Currency,
			InvoiceFormat: store.InvoiceFormat, InvoiceSeqWidth: store.InvoiceSeqWidth,
		},
		Tax: SettingsTaxGroup{
			TaxRate:       money.FormatRateBP(store.TaxRateBP),
			PriceRounding: int(store.PriceRounding),
		},
	}

	for _, row := range rows {
		switch row.GroupName {
		case domain.SettingGroupTax:
			switch row.Key {
			case "max_discount":
				view.Tax.MaxDiscount = decodeInt64(row.Value)
			case "discount_type":
				view.Tax.DiscountType = decodeString(row.Value, "percent")
			}
		case domain.SettingGroupReceipt:
			switch row.Key {
			case "auto_print":
				view.Receipt.AutoPrint = decodeBool(row.Value, true)
			case "footer_note":
				view.Receipt.FooterNote = decodeString(row.Value, "")
			}
		case domain.SettingGroupPrinter:
			switch row.Key {
			case "paper_size":
				view.Printer.PaperSize = decodeString(row.Value, "thermal-88")
			case "margin":
				view.Printer.Margin = int(decodeInt64Default(row.Value, 0))
			}
		case domain.SettingGroupOffline:
			switch row.Key {
			case "max_offline_days":
				view.Offline.MaxOfflineDays = int(decodeInt64Default(row.Value, 0))
			case "stale_after_hours":
				view.Offline.StaleAfterHours = int(decodeInt64Default(row.Value, 6))
			case "on_exceed":
				view.Offline.OnExceed = decodeString(row.Value, "warn")
			}
		}
	}
	return view, nil
}

// Update applies a patch. Store-owned keys go to the stores columns and the rest to the settings
// table, in one transaction, so the composed view can never be observed half-updated.
func (s *settingsService) Update(
	ctx context.Context, actor domain.Actor, patch SettingsPatch,
) (SettingsView, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return SettingsView{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return SettingsView{}, domain.ErrForbidden
	}

	// Validate before touching anything, so a rejected patch changes nothing.
	if patch.TaxRate != nil {
		if _, err := validateTaxRate(*patch.TaxRate); err != nil {
			return SettingsView{}, err
		}
	}
	if patch.PriceRounding != nil && !validRounding(*patch.PriceRounding) {
		return SettingsView{}, domain.NewValidation("unsupported price rounding",
			domain.FieldError{Field: "priceRounding",
				Message: "must be 0, 10, 50, 100 or 1000"})
	}
	if patch.MaxDiscount != nil && *patch.MaxDiscount < 0 {
		return SettingsView{}, domain.NewValidation("maxDiscount must not be negative",
			domain.FieldError{Field: "maxDiscount", Message: "must be >= 0"})
	}
	if patch.DiscountType != nil && *patch.DiscountType != "percent" && *patch.DiscountType != "fixed" {
		return SettingsView{}, domain.NewValidation("unsupported discount type",
			domain.FieldError{Field: "discountType", Message: "must be percent or fixed"})
	}
	if patch.PaperSize != nil && !contains(domain.PaperSizes, *patch.PaperSize) {
		return SettingsView{}, domain.NewValidation("unsupported paper size",
			domain.FieldError{Field: "paperSize", Message: domain.PaperSizes[0] + ", " +
				domain.PaperSizes[1] + " or " + domain.PaperSizes[2]})
	}
	if patch.Timezone != nil {
		if _, err := time.LoadLocation(*patch.Timezone); err != nil {
			return SettingsView{}, domain.NewValidation("unknown timezone",
				domain.FieldError{Field: "timezone", Message: *patch.Timezone})
		}
	}
	if patch.InvoiceFormat != nil {
		current, err := s.repos.Store.Get(ctx, actor.StoreID)
		if err != nil {
			return SettingsView{}, err
		}
		if *patch.InvoiceFormat != current.InvoiceFormat {
			if err := invoice.Validate(*patch.InvoiceFormat); err != nil {
				return SettingsView{}, domain.NewValidation("invalid invoice format",
					domain.FieldError{Field: "invoiceFormat", Message: err.Error()})
			}
			if err := assertInvoiceShapeCompatible(ctx, s.repos.Store, actor.StoreID, *patch.InvoiceFormat); err != nil {
				return SettingsView{}, err
			}
		}
	}
	if patch.OnExceed != nil && *patch.OnExceed != "warn" && *patch.OnExceed != "block" {
		return SettingsView{}, domain.NewValidation("unsupported offline policy",
			domain.FieldError{Field: "onExceed", Message: "must be warn or block"})
	}

	storePatch := repository.StorePatch{
		Name: patch.Name, Address: patch.Address, Phone: patch.Phone,
		Whatsapp: patch.Whatsapp, NPWP: patch.NPWP, LogoURL: patch.LogoURL,
		Timezone: patch.Timezone,
	}
	if patch.TaxRate != nil {
		bp, _ := validateTaxRate(*patch.TaxRate)
		storePatch.TaxRateBP = &bp
	}
	if patch.PriceRounding != nil {
		storePatch.PriceRounding = patch.PriceRounding
	}
	storePatch.InvoiceFormat = patch.InvoiceFormat
	if patch.InvoiceSeqWidth != nil {
		v := int64(*patch.InvoiceSeqWidth)
		storePatch.InvoiceSeqWidth = &v
	}

	if err := s.txm.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		if _, err := repos.Store.Update(ctx, actor.StoreID, storePatch); err != nil {
			return err
		}
		rows := make([]repository.SettingRow, 0, 8)
		add := func(group, key string, value any) error {
			raw, err := json.Marshal(value)
			if err != nil {
				return err
			}
			rows = append(rows, repository.SettingRow{
				ID: uuid.NewV7(), StoreID: actor.StoreID,
				GroupName: group, Key: key, Value: raw,
			})
			return nil
		}
		if patch.MaxDiscount != nil {
			if err := add(domain.SettingGroupTax, "max_discount", patch.MaxDiscount); err != nil {
				return err
			}
		}
		if patch.DiscountType != nil {
			if err := add(domain.SettingGroupTax, "discount_type", *patch.DiscountType); err != nil {
				return err
			}
		}
		if patch.AutoPrint != nil {
			if err := add(domain.SettingGroupReceipt, "auto_print", *patch.AutoPrint); err != nil {
				return err
			}
		}
		if patch.FooterNote != nil {
			if err := add(domain.SettingGroupReceipt, "footer_note", *patch.FooterNote); err != nil {
				return err
			}
		}
		if patch.PaperSize != nil {
			if err := add(domain.SettingGroupPrinter, "paper_size", *patch.PaperSize); err != nil {
				return err
			}
		}
		if patch.Margin != nil {
			if err := add(domain.SettingGroupPrinter, "margin", *patch.Margin); err != nil {
				return err
			}
		}
		if patch.MaxOfflineDays != nil {
			if err := add(domain.SettingGroupOffline, "max_offline_days", *patch.MaxOfflineDays); err != nil {
				return err
			}
		}
		if patch.StaleAfterHours != nil {
			if err := add(domain.SettingGroupOffline, "stale_after_hours", *patch.StaleAfterHours); err != nil {
				return err
			}
		}
		if patch.OnExceed != nil {
			if err := add(domain.SettingGroupOffline, "on_exceed", *patch.OnExceed); err != nil {
				return err
			}
		}
		if len(rows) == 0 {
			return nil
		}
		return repos.Setting.UpsertMany(ctx, actor.StoreID, rows)
	}); err != nil {
		return SettingsView{}, err
	}

	return s.Get(ctx, actor)
}

func validRounding(step int64) bool {
	switch step {
	case 0, 10, 50, 100, 1000:
		return true
	default:
		return false
	}
}

func contains(list []string, want string) bool {
	return slices.Contains(list, want)
}

// decode helpers. The settings table stores jsonb, so every read has to tolerate the row being
// absent, null, or holding an unexpected type: a settings read must never be the reason a
// cashier cannot take money.
// decodeInt64 returns nil for a JSON null, which is how "no cap" is stored. Coercing null to 0
// would be behaviourally equivalent today, since 0 also means no cap, but the settings screen
// needs to tell the owner "no limit" apart from "limit of zero rupiah".
func decodeInt64(raw []byte) *int64 {
	var v *int64
	if err := json.Unmarshal(raw, &v); err != nil || v == nil {
		return nil
	}
	return v
}

func decodeInt64Default(raw []byte, def int64) int64 {
	var v int64
	if err := json.Unmarshal(raw, &v); err != nil {
		return def
	}
	return v
}

func decodeString(raw []byte, def string) string {
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return def
	}
	return v
}

func decodeBool(raw []byte, def bool) bool {
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return def
	}
	return v
}
