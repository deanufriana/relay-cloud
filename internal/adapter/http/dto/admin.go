package dto

import (
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// Request bodies for the Super Admin surface (PRD-BACKEND-PORTAL-ENABLEMENT BR-002, BR-003,
// BR-005, BR-006). Responses are the usecase projections, which already carry their own JSON
// tags; duplicating them here would be a second copy to keep in step.

// ProvisionTenantRequest is POST /admin/stores: a tenant and its owner in one transaction.
type ProvisionTenantRequest struct {
	Store StoreInput `json:"store" binding:"required"`

	// OwnerID attaches an existing global identity instead of creating one (BR-003). When it is
	// set, the username/email/fullName/password fields are ignored: one identity, one source.
	OwnerID uuid.UUID `json:"ownerId"`

	// Username, email, fullName, phone and password are required only when OwnerID is empty, so
	// they carry no binding tags: the usecase validates that branch and knows which branch it is,
	// which a struct tag cannot express. Password is never logged and never emailed.
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"fullName"`
	Phone    string `json:"phone"`
	Password string `json:"password"`

	License *SetLicenseRequest `json:"license"`
}

// StoreInput is the store half of a provisioning or administrative request.
type StoreInput struct {
	Name            string `json:"name" binding:"required"`
	Address         string `json:"address"`
	City            string `json:"city"`
	Province        string `json:"province"`
	Phone           string `json:"phone"`
	Whatsapp        string `json:"whatsapp"`
	NPWP            string `json:"npwp"`
	Timezone        string `json:"timezone"`
	TaxRate         string `json:"taxRate"`
	PriceRounding   int64  `json:"priceRounding"`
	InvoiceFormat   string `json:"invoiceFormat"`
	InvoiceSeqWidth int    `json:"invoiceSeqWidth"`
	IsActive        bool   `json:"isActive"`
}

func (s StoreInput) ToUsecase() usecase.StoreInput {
	return usecase.StoreInput{
		Name: s.Name, Address: s.Address, City: s.City, Province: s.Province,
		Phone: s.Phone, Whatsapp: s.Whatsapp, NPWP: s.NPWP, Timezone: s.Timezone,
		TaxRate: s.TaxRate, PriceRounding: s.PriceRounding,
		InvoiceFormat: s.InvoiceFormat, InvoiceSeqWidth: s.InvoiceSeqWidth,
		IsActive: s.IsActive,
	}
}

// UpdateTenantRequest is PATCH /admin/stores/{storeId}.
type UpdateTenantRequest struct {
	Name     *string `json:"name"`
	City     *string `json:"city"`
	Province *string `json:"province"`
	IsActive *bool   `json:"isActive"`
}

func (u UpdateTenantRequest) ToUsecase() usecase.UpdateTenantInput {
	return usecase.UpdateTenantInput{
		Name: u.Name, City: u.City, Province: u.Province, IsActive: u.IsActive,
	}
}

// SetLicenseRequest is PUT /admin/stores/{storeId}/license.
//
// startsAt and expiresAt are RFC 3339 strings, and expiresAt may be omitted entirely for the
// perpetual offline tier. months is the friendlier alternative to expiresAt; both are accepted and
// expiresAt wins when both are present.
type SetLicenseRequest struct {
	Plan        string `json:"plan"`
	Mode        string `json:"mode"`
	StartsAt    string `json:"startsAt"`
	ExpiresAt   string `json:"expiresAt"`
	Months      int    `json:"months"`
	DeviceSeats int    `json:"deviceSeats"`
	AdminNote   string `json:"adminNote"`
}

func (s SetLicenseRequest) ToUsecase() *usecase.SetLicenseInput {
	in := usecase.SetLicenseInput{
		Plan: domain.Plan(s.Plan), Mode: domain.LicenseMode(s.Mode),
		StartsAt: parseRFC3339(s.StartsAt), ExpiresAt: parseRFC3339(s.ExpiresAt),
		Months: s.Months, DeviceSeats: s.DeviceSeats, AdminNote: s.AdminNote,
	}
	return &in
}

// RevokeLicenseRequest is POST /admin/stores/{storeId}/license/revoke.
type RevokeLicenseRequest struct {
	Reason string `json:"reason" binding:"required,min=3,max=500"`
}

// ReleaseSeatRequest is POST /admin/stores/{storeId}/devices/{deviceId}/release-seat.
type ReleaseSeatRequest struct {
	Reason string `json:"reason" binding:"required,min=3,max=500"`
	// ConfirmPendingDataLoss is the operator stating that they have told the shop this terminal's
	// unsynced sales are not recoverable. The API refuses without it (BR-006.5).
	ConfirmPendingDataLoss bool `json:"confirmPendingDataLoss"`
}

func (r ReleaseSeatRequest) ToUsecase() usecase.ReleaseSeatInput {
	return usecase.ReleaseSeatInput{
		Reason: r.Reason, ConfirmPendingDataLoss: r.ConfirmPendingDataLoss,
	}
}

// parseRFC3339 returns nil for an empty value, so an absent and an empty timestamp behave the
// same way instead of failing to parse.
func parseRFC3339(raw string) *time.Time {
	if raw == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil
	}
	t = t.UTC()
	return &t
}
