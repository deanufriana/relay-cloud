package dto

import (
	"time"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// Super Admin request bodies (BR-002, BR-003, BR-005, BR-006).
type ProvisionTenantRequest struct {
	Store    StoreInput         `json:"store" binding:"required"`
	OwnerID  uuid.UUID          `json:"ownerId"` // when set, attaches existing user (BR-003)
	Username string             `json:"username"`
	Email    string             `json:"email"`
	FullName string             `json:"fullName"`
	Phone    string             `json:"phone"`
	Password string             `json:"password"`
	License  *SetLicenseRequest `json:"license"`
}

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

// SetLicenseRequest accepts expiresAt (RFC 3339, wins if set) or months; omit both for perpetual offline.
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

type RevokeLicenseRequest struct {
	Reason string `json:"reason" binding:"required,min=3,max=500"`
}

type ReleaseSeatRequest struct {
	Reason                 string `json:"reason" binding:"required,min=3,max=500"`
	ConfirmPendingDataLoss bool   `json:"confirmPendingDataLoss"` // required (BR-006.5)
}

func (r ReleaseSeatRequest) ToUsecase() usecase.ReleaseSeatInput {
	return usecase.ReleaseSeatInput{
		Reason: r.Reason, ConfirmPendingDataLoss: r.ConfirmPendingDataLoss,
	}
}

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
