package repository

import (
	"context"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
)

type DiningTablePatch struct {
	Label    *string
	IsActive *bool
	QRToken  *string
}

type DiningTableRepo interface {
	Create(ctx context.Context, t domain.DiningTable) (domain.DiningTable, error)
	Get(ctx context.Context, storeID, id uuid.UUID) (domain.DiningTable, error)
	// GetByToken is intentionally global: public QR scans only carry the opaque qr_token.
	GetByToken(ctx context.Context, token string) (domain.DiningTable, error)
	List(ctx context.Context, storeID uuid.UUID) ([]domain.DiningTable, error)
	Update(ctx context.Context, storeID, id uuid.UUID, p DiningTablePatch) (domain.DiningTable, error)
	SoftDelete(ctx context.Context, storeID, id uuid.UUID) error
}

type TableOrderRepo interface {
	Create(ctx context.Context, o domain.TableOrder) (domain.TableOrder, error)
	Get(ctx context.Context, storeID, id uuid.UUID) (domain.TableOrder, error)
	// GetPublic is intentionally global: customer status polling uses the unguessable order UUID.
	GetPublic(ctx context.Context, id uuid.UUID) (domain.TableOrder, error)
	List(ctx context.Context, storeID uuid.UUID, statuses []string, limit int) ([]domain.TableOrder, error)
	UpdateStatus(ctx context.Context, storeID, id uuid.UUID, expectedStatus, status string, transactionID *uuid.UUID) (domain.TableOrder, error)
	CountSince(ctx context.Context, storeID uuid.UUID, since time.Time) (int64, error)
}
