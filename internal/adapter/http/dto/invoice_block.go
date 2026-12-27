package dto

import (
	"uuid"

	"tunaique-cloud/internal/domain"
)

type AllocateInvoiceBlockRequest struct {
	DeviceID string `json:"deviceId"`
	Count    int    `json:"count"`
}

type CommitInvoiceBlockRequest struct {
	Used *int64 `json:"used" binding:"required"`
}

type NumberBlockResponse struct {
	ID        uuid.UUID `json:"id"`
	DeviceID  uuid.UUID `json:"deviceId"`
	PeriodKey string    `json:"periodKey"`
	Prefix    string    `json:"prefix"`
	StartNo   int64     `json:"startNo"`
	EndNo     int64     `json:"endNo"`
	BlockSize int       `json:"blockSize"`
	UsedCount int64     `json:"usedCount"`
}

func NumberBlockFrom(b domain.NumberBlock) NumberBlockResponse {
	return NumberBlockResponse{
		ID:        b.ID,
		DeviceID:  b.DeviceID,
		PeriodKey: b.PeriodKey,
		Prefix:    b.Prefix,
		StartNo:   b.StartNo,
		EndNo:     b.EndNo,
		BlockSize: b.BlockSize,
		UsedCount: b.UsedCount,
	}
}
