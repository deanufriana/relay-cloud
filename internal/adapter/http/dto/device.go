package dto

import (
	"time"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// RegisterDeviceRequest registers a POS terminal idempotently (§9.11).
type RegisterDeviceRequest struct {
	DeviceID   string `json:"deviceId"`
	Name       string `json:"name"       binding:"required"`
	Platform   string `json:"platform"`
	AppVersion string `json:"appVersion"`
}

// DeviceRegistrationResponse matches components.schemas.DeviceRegistration.
type DeviceRegistrationResponse struct {
	DeviceID          string `json:"deviceId"`
	OfflineCredential string `json:"offlineCredential"`
	OfflineExpiresAt  string `json:"offlineExpiresAt"`
}

func DeviceRegistrationFrom(r usecase.DeviceRegistration) DeviceRegistrationResponse {
	return DeviceRegistrationResponse{
		DeviceID:          r.DeviceID.String(),
		OfflineCredential: r.OfflineCredential,
		OfflineExpiresAt:  r.OfflineExpiresAt.UTC().Format(time.RFC3339),
	}
}

// DeviceResponse matches components.schemas.Device.
type DeviceResponse struct {
	ID            string  `json:"id"`
	StoreID       string  `json:"storeId"`
	Name          string  `json:"name"`
	Platform      string  `json:"platform"`
	AppVersion    string  `json:"appVersion"`
	LastSyncAt    *string `json:"lastSyncAt"`
	SyncBlocked   bool    `json:"syncBlocked"`
	BlockedReason string  `json:"blockedReason"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
}

func DeviceFrom(d domain.Device) DeviceResponse {
	var lastSync *string
	if d.LastSyncAt != nil {
		s := d.LastSyncAt.UTC().Format(time.RFC3339)
		lastSync = &s
	}
	return DeviceResponse{
		ID:            d.ID.String(),
		StoreID:       d.StoreID.String(),
		Name:          d.Name,
		Platform:      d.Platform,
		AppVersion:    d.AppVersion,
		LastSyncAt:    lastSync,
		SyncBlocked:   d.SyncBlocked,
		BlockedReason: d.BlockedReason,
		CreatedAt:     d.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:     d.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
