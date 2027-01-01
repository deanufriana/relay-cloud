// Package dto holds HTTP request/response shapes (§8).
// Requests and responses use lowerCamelCase JSON.
package dto

import (
	"time"
	"uuid"
)

// auth (§9.1)

type RegisterRequest struct {
	Store struct {
		Name     string `json:"name"`
		Address  string `json:"address"`
		Phone    string `json:"phone"`
		Whatsapp string `json:"whatsapp"`
		NPWP     string `json:"npwp"`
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

type LoginRequest struct {
	Username string     `json:"username"`
	Email    string     `json:"email"`
	Password string     `json:"password" binding:"required"`
	DeviceID *uuid.UUID `json:"deviceId"`
}

type GoogleLoginRequest struct {
	IDToken  string     `json:"idToken" binding:"required"`
	DeviceID *uuid.UUID `json:"deviceId"`
}

type AuthConfigResponse struct {
	GoogleClientID        string `json:"googleClientId"`
	GoogleDesktopClientID string `json:"googleDesktopClientId"`
	GoogleAndroidClientID string `json:"googleAndroidClientId"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refreshToken"`
}

type ForgotPasswordRequest struct {
	Email  string `json:"email"  binding:"required,email"`
	Locale string `json:"locale" binding:"omitempty,oneof=id en"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token"       binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=8"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" binding:"required"`
}

type ResendVerificationRequest struct {
	Email  string `json:"email"  binding:"required"`
	Locale string `json:"locale" binding:"omitempty,oneof=id en"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword"     binding:"required,min=8"`
}

// stores (§9.2)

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

type StoreWithRoleResponse struct {
	StoreResponse
	Role         string `json:"role"`
	MemberStatus string `json:"memberStatus"`
}

// users (§9.3)

type ListUsersQuery struct {
	Search  string `json:"search" form:"search"`
	Role    string `json:"role"   form:"role"`
	Status  string `json:"status" form:"status"`
	Page    int    `json:"page"   form:"page"`
	PerPage int    `json:"perPage" form:"perPage"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email"    binding:"omitempty,email"`
	FullName string `json:"fullName" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Status   string `json:"status"`
}

type UpdateUserRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
	FullName *string `json:"fullName"`
	Phone    *string `json:"phone"`
	Status   *string `json:"status"`
}

type ResetUserPasswordRequest struct {
	NewPassword string `json:"newPassword" binding:"required,min=8"`
}

type MembershipRequest struct {
	Role   *string `json:"role"`
	Status *string `json:"status"`
}

// UserResponse deliberately omits password fields (§9.3).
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

type MemberResponse struct {
	UserResponse
	MembershipID uuid.UUID `json:"membershipId"`
	Role         string    `json:"role"`
	MemberStatus string    `json:"memberStatus"`
}
