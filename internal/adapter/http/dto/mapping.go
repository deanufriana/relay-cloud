package dto

import (
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/pkg/money"
)

// StoreFrom maps a domain store to the API projection.
//
// taxRate is emitted as an exact decimal string ("0.1100") rather than a float. §9.7
// shows 0.11 on the wire; a string is the same value without giving the client a float to
// re-multiply, and it keeps numeric(5,4) precision visible.
func StoreFrom(s domain.Store) StoreResponse {
	return StoreResponse{
		ID:              s.ID,
		Name:            s.Name,
		Address:         s.Address,
		Phone:           s.Phone,
		Whatsapp:        s.Whatsapp,
		NPWP:            s.NPWP,
		City:            s.City,
		Province:        s.Province,
		LogoURL:         s.LogoURL,
		Timezone:        s.Timezone,
		Currency:        s.Currency,
		TaxRate:         bpToRate(s.TaxRateBP),
		PriceRounding:   s.PriceRounding,
		InvoiceFormat:   s.InvoiceFormat,
		InvoiceSeqWidth: s.InvoiceSeqWidth,
		IsActive:        s.IsActive,
		CreatedAt:       s.CreatedAt,
		UpdatedAt:       s.UpdatedAt,
	}
}

func StoreWithRoleFrom(s domain.StoreWithRole) StoreWithRoleResponse {
	return StoreWithRoleResponse{
		StoreResponse: StoreFrom(s.Store),
		Role:          string(s.Role),
		MemberStatus:  s.MemberStatus,
	}
}

// UserFrom maps a domain user. PasswordHash is unreachable from here by construction.
func UserFrom(u domain.User) UserResponse {
	return UserResponse{
		ID:           u.ID,
		Username:     u.Username,
		Email:        u.Email,
		FullName:     u.FullName,
		Phone:        u.Phone,
		AvatarURL:    u.AvatarURL,
		IsSuperAdmin: u.IsSuperAdmin,
		Status:       u.Status,
		LastLoginAt:  u.LastLoginAt,
		CreatedAt:    u.CreatedAt,
	}
}

func MemberFrom(m domain.MemberUser) MemberResponse {
	return MemberResponse{
		UserResponse: UserResponse{
			ID:          m.UserID,
			Username:    m.Username,
			Email:       m.Email,
			FullName:    m.FullName,
			Phone:       m.Phone,
			AvatarURL:   m.AvatarURL,
			Status:      m.UserStatus,
			LastLoginAt: m.LastLoginAt,
			CreatedAt:   m.CreatedAt,
		},
		MembershipID: m.MembershipID,
		Role:         string(m.Role),
		MemberStatus: m.MemberStatus,
	}
}

// bpToRate renders basis points as the exact numeric(5,4) literal.
func bpToRate(bp int64) string { return money.FormatRateBP(bp) }
