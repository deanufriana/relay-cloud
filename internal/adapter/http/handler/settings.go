package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/adapter/http/middleware"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

// SettingsHandler serves GET /settings and PATCH /settings (§9.9).
type SettingsHandler struct {
	settings usecase.SettingsUsecase
}

// NewSettingsHandler builds the handler.
func NewSettingsHandler(settings usecase.SettingsUsecase) *SettingsHandler {
	return &SettingsHandler{settings: settings}
}

// Get handles GET /settings. Any authenticated member of the store may read it: the till needs
// the tax rate and the printer needs the paper size, so gating this on owner would break the
// cashier's own tools.
func (h *SettingsHandler) Get(c *gin.Context) {
	view, err := h.settings.Get(c.Request.Context(), middleware.MustActor(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, view)
}

// SettingsPatchRequest is the partial update body. Every field is a pointer so that "not sent"
// is distinguishable from "set to the zero value": a client that only wants to change the tax
// rate must not silently reset the printer paper size.
type SettingsPatchRequest struct {
	Name            *string `json:"name"`
	Address         *string `json:"address"`
	Phone           *string `json:"phone"`
	Whatsapp        *string `json:"whatsapp"`
	NPWP            *string `json:"npwp"`
	LogoURL         *string `json:"logoUrl"`
	Timezone        *string `json:"timezone"`
	InvoiceFormat   *string `json:"invoiceFormat"`
	InvoiceSeqWidth *int    `json:"invoiceSeqWidth"`

	// TaxRate is the VAT fraction as a decimal string, e.g. "0.1100". "0" turns tax off.
	// There is no taxEnabled flag: one knob for one decision.
	TaxRate       *string `json:"taxRate"`
	PriceRounding *int64  `json:"priceRounding"`
	// MaxDiscount caps one sale's discount in rupiah. Send null to remove the cap.
	MaxDiscount  *int64  `json:"maxDiscount"`
	DiscountType *string `json:"discountType"`

	AutoPrint  *bool   `json:"autoPrint"`
	FooterNote *string `json:"footerNote"`

	PaperSize *string `json:"paperSize"`
	Margin    *int64  `json:"margin"`

	MaxOfflineDays  *int64  `json:"maxOfflineDays"`
	StaleAfterHours *int64  `json:"staleAfterHours"`
	OnExceed        *string `json:"onExceed"`

	TableOrderingEnabled *bool   `json:"tableOrderingEnabled"`
	StoreSlug            *string `json:"storeSlug"`

	QrisStatic *string `json:"qrisStatic"`
	NMID       *string `json:"nmid"`
}

// Update handles PATCH /settings. Admin only: these are business decisions, and a cashier
// choosing their own VAT rate is not a permission anyone should have.
func (h *SettingsHandler) Update(c *gin.Context) {
	var in SettingsPatchRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}

	view, err := h.settings.Update(c.Request.Context(), middleware.MustActor(c), usecase.SettingsPatch{
		Name: in.Name, Address: in.Address, Phone: in.Phone, Whatsapp: in.Whatsapp,
		NPWP: in.NPWP, LogoURL: in.LogoURL, Timezone: in.Timezone,
		InvoiceFormat: in.InvoiceFormat, InvoiceSeqWidth: in.InvoiceSeqWidth,
		TaxRate: in.TaxRate, PriceRounding: in.PriceRounding,
		MaxDiscount: in.MaxDiscount, DiscountType: in.DiscountType,
		AutoPrint: in.AutoPrint, FooterNote: in.FooterNote,
		PaperSize: in.PaperSize, Margin: in.Margin,
		MaxOfflineDays: in.MaxOfflineDays, StaleAfterHours: in.StaleAfterHours,
		OnExceed:             in.OnExceed,
		TableOrderingEnabled: in.TableOrderingEnabled,
		StoreSlug:            in.StoreSlug,
		QrisStatic:           in.QrisStatic,
		NMID:                 in.NMID,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}
