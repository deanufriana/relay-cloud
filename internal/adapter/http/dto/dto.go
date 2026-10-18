// Package dto holds request and response shapes.
//
// Naming convention (PRD §8): request bodies are accepted in snake_case AND camelCase,
// and responses are always lowerCamelCase. The frontend's TypeScript DTOs are camelCase,
// so switching them would be a large, pointless diff. The snake_case acceptance is
// implemented by NormalizeRequestBody in the router; the tags below are camelCase.
package dto

import (
	"time"

	"github.com/google/uuid"
)

// ---------------------------------------------------------------- auth (§9.1) --

// RegisterRequest is POST /auth/register: store plus owner in one shot.
type RegisterRequest struct {
	Store struct {
		Name     string `json:"name"     binding:"required"`
		Address  string `json:"address"`
		Phone    string `json:"phone"`
		Whatsapp string `json:"whatsapp"`
		NPWP     string `json:"npwp"`
		// City and province are optional and free text: the portal displays them and the
		// admin tenant directory filters on them. Nothing backfills them for older stores.
		City     string `json:"city"`
		Province string `json:"province"`
		Timezone string `json:"timezone"`
	} `json:"store"`
	Owner struct {
		Username string `json:"username" binding:"required"`
		Email    string `json:"email"    binding:"required,email"`
		FullName string `json:"fullName" binding:"required"`
		Password string `json:"password" binding:"required,min=8"`
	} `json:"owner"`
}

// LoginRequest is POST /auth/login.
type LoginRequest struct {
	// Either handle is accepted; §5.4 stores username and email, both lower-cased.
	Username string     `json:"username"`
	Email    string     `json:"email"`
	Password string     `json:"password" binding:"required"`
	DeviceID *uuid.UUID `json:"deviceId"`
}

// RefreshRequest is POST /auth/refresh.
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// LogoutRequest is POST /auth/logout.
type LogoutRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// ForgotPasswordRequest is POST /auth/forgot-password.
type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

// ResetPasswordRequest is POST /auth/reset-password.
type ResetPasswordRequest struct {
	Token       string `json:"token"       binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=8"`
}

// ChangePasswordRequest is POST /auth/change-password.
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword"     binding:"required,min=8"`
}

// ------------------------------------------------------------- stores (§9.2) --

// CreateStoreRequest is POST /stores (super admin).
type CreateStoreRequest struct {
	Name     string `json:"name"     binding:"required"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	Whatsapp string `json:"whatsapp"`
	NPWP     string `json:"npwp"`
	City     string `json:"city"`
	Province string `json:"province"`
	Timezone string `json:"timezone"`
}

// UpdateStoreRequest is PATCH /stores/:id.
type UpdateStoreRequest struct {
	Name            *string `json:"name"`
	Address         *string `json:"address"`
	City            *string `json:"city"`
	Province        *string `json:"province"`
	Phone           *string `json:"phone"`
	Whatsapp        *string `json:"whatsapp"`
	NPWP            *string `json:"npwp"`
	LogoURL         *string `json:"logoUrl"`
	Timezone        *string `json:"timezone"`
	TaxRate         *string `json:"taxRate"`
	PriceRounding   *int64  `json:"priceRounding"`
	InvoiceFormat   *string `json:"invoiceFormat"`
	InvoiceSeqWidth *int    `json:"invoiceSeqWidth"`
	IsActive        *bool   `json:"isActive"`
}

// StoreResponse is the store projection returned by the API.
type StoreResponse struct {
	ID              uuid.UUID `json:"id"`
	Name            string    `json:"name"`
	Address         string    `json:"address"`
	Phone           string    `json:"phone"`
	Whatsapp        string    `json:"whatsapp"`
	NPWP            string    `json:"npwp"`
	City            string    `json:"city"`
	Province        string    `json:"province"`
	LogoURL         string    `json:"logoUrl"`
	Timezone        string    `json:"timezone"`
	Currency        string    `json:"currency"`
	TaxRate         string    `json:"taxRate"`
	PriceRounding   int64     `json:"priceRounding"`
	InvoiceFormat   string    `json:"invoiceFormat"`
	InvoiceSeqWidth int       `json:"invoiceSeqWidth"`
	IsActive        bool      `json:"isActive"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// StoreWithRoleResponse adds the caller's role in that store.
type StoreWithRoleResponse struct {
	StoreResponse
	Role         string `json:"role"`
	MemberStatus string `json:"memberStatus"`
}

// -------------------------------------------------------------- users (§9.3) --

// ListUsersQuery is the member list filter.
type ListUsersQuery struct {
	Search  string `json:"search" form:"search"`
	Role    string `json:"role"   form:"role"`
	Status  string `json:"status" form:"status"`
	Page    int    `json:"page"   form:"page"`
	PerPage int    `json:"perPage" form:"perPage"`
}

// CreateUserRequest is POST /users.
type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email"    binding:"required,email"`
	FullName string `json:"fullName" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Status   string `json:"status"`
}

// UpdateUserRequest is PATCH /users/:id.
type UpdateUserRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
	FullName *string `json:"fullName"`
	Phone    *string `json:"phone"`
	Status   *string `json:"status"`
}

// ResetUserPasswordRequest is POST /users/:id/reset-password. Distinct from the
// self-service ResetPasswordRequest in §9.1, which takes a reset token.
type ResetUserPasswordRequest struct {
	NewPassword string `json:"newPassword" binding:"required,min=8"`
}

// MembershipRequest is POST /users/:id/memberships and PATCH .../memberships/:storeId.
type MembershipRequest struct {
	Role   *string `json:"role"`
	Status *string `json:"status"`
}

// UserResponse is the user projection. There is deliberately no password field: §9.3
// requires it to be impossible to leak, and the DTO has no path to it.
type UserResponse struct {
	ID           uuid.UUID  `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	FullName     string     `json:"fullName"`
	Phone        string     `json:"phone"`
	AvatarURL    string     `json:"avatarUrl,omitempty"`
	IsSuperAdmin bool       `json:"isSuperAdmin"`
	Status       string     `json:"status"`
	LastLoginAt  *time.Time `json:"lastLoginAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
}

// MemberResponse is one row of the member list: the user plus their membership.
type MemberResponse struct {
	UserResponse
	MembershipID uuid.UUID `json:"membershipId"`
	Role         string    `json:"role"`
	MemberStatus string    `json:"memberStatus"`
}
