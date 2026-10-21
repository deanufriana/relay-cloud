package postgres

import (
	"context"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// adminRepo serves the Super Admin surface. Every method here is cross-tenant on purpose, and
// every method here is only reachable behind middleware.RequireSuperAdmin.
type adminRepo struct {
	q *dbgen.Queries
}

var _ repository.AdminRepo = (*adminRepo)(nil)

func (r *adminRepo) ListTenants(
	ctx context.Context, f repository.TenantFilter,
) ([]repository.TenantSummary, int64, error) {
	rows, err := r.q.ListAdminStores(ctx, dbgen.ListAdminStoresParams{
		StoreID:      uuidOrNilPtr(f.StoreID),
		Search:       textOrNil(f.Search),
		IsActive:     boolOrNil(f.IsActive),
		Mode:         textOrNil(f.Mode),
		City:         textOrNil(f.City),
		Province:     textOrNil(f.Province),
		CreatedFrom:  tsOrNil(f.CreatedFrom),
		CreatedTo:    tsOrNil(f.CreatedTo),
		LicenseState: textOrNil(f.LicenseState),
		SyncStatus:   textOrNil(f.SyncStatus),
		PerPage:      int32(f.Limit),
		Offset:       int32(f.Offset),
	})
	if err != nil {
		return nil, 0, toDBErr(err)
	}

	out := make([]repository.TenantSummary, 0, len(rows))
	var total int64
	for _, row := range rows {
		total = row.TotalCount
		out = append(out, tenantFrom(row))
	}
	if len(rows) == 0 {
		// The window count cannot answer an empty page, and an empty page is what a search
		// that matches nothing produces. One extra round trip in that case, never on the
		// normal path.
		counted, err := r.q.CountAdminStores(ctx, dbgen.CountAdminStoresParams{
			StoreID:      uuidOrNilPtr(f.StoreID),
			Search:       textOrNil(f.Search),
			IsActive:     boolOrNil(f.IsActive),
			Mode:         textOrNil(f.Mode),
			City:         textOrNil(f.City),
			Province:     textOrNil(f.Province),
			CreatedFrom:  tsOrNil(f.CreatedFrom),
			CreatedTo:    tsOrNil(f.CreatedTo),
			LicenseState: textOrNil(f.LicenseState),
			SyncStatus:   textOrNil(f.SyncStatus),
		})
		if err != nil {
			return nil, 0, toDBErr(err)
		}
		total = counted
	}
	return out, total, nil
}

func tenantFrom(row dbgen.ListAdminStoresRow) repository.TenantSummary {
	s := repository.TenantSummary{
		ID:                 mustUUID(row.ID),
		Name:               row.Name,
		City:               textOf(row.City),
		Province:           textOf(row.Province),
		Phone:              row.Phone,
		Whatsapp:           row.Whatsapp,
		IsActive:           row.IsActive,
		CreatedAt:          row.CreatedAt.Time.UTC(),
		RegistrationSource: row.RegistrationSource,
		Owner: repository.TenantOwner{
			Username: row.OwnerUsername,
			Email:    row.OwnerEmail,
			FullName: row.OwnerFullName,
			Phone:    row.OwnerPhone,
			// A store with no owner membership still has to be listed, so an absent lateral
			// join reads as "none" rather than an empty owner with a blank status.
			Status: row.OwnerStatus,
		},
		Devices: repository.TenantDevices{
			Count:        row.DeviceCount,
			BlockedCount: row.BlockedCount,
			StaleCount:   row.StaleCount,
			LastSyncAt:   tsPtr(row.LastSyncAt),
		},
	}
	if row.OwnerID.Valid {
		s.Owner.UserID = mustUUID(row.OwnerID)
	}
	// OwnerStatus is already coalesced to 'none' in SQL, so a store with no owner membership
	// arrives saying so rather than as an empty string the Go side has to interpret.
	// starts_at is NULL only when there is no live licence at all: the lateral join produces
	// all-NULL plan/mode for a tenant that never had one.
	if row.Plan != "" {
		s.License = repository.TenantLicense{
			Present:     true,
			Plan:        row.Plan,
			Mode:        row.Mode,
			StartsAt:    tsPtr(row.StartsAt),
			ExpiresAt:   tsPtr(row.ExpiresAt),
			GraceUntil:  tsPtr(row.GraceUntil),
			AdminNote:   row.AdminNote,
			DeviceSeats: int(row.DeviceSeats),
			ActiveSeats: row.ActiveSeats,
		}
	}
	return s
}

func (r *adminRepo) ListLicenseKeys(
	ctx context.Context, used *bool, limit, offset int,
) ([]repository.LicenseKeySummary, error) {
	rows, err := r.q.ListLicenseKeys(ctx, dbgen.ListLicenseKeysParams{
		Used:    boolOrNil(used),
		PerPage: int32(limit),
		Offset:  int32(offset),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]repository.LicenseKeySummary, 0, len(rows))
	for _, row := range rows {
		k := repository.LicenseKeySummary{
			ID:            mustUUID(row.ID),
			Plan:          row.Plan,
			Mode:          row.Mode,
			Months:        int(row.Months),
			DeviceSeats:   int(row.DeviceSeats),
			UsedAt:        tsPtr(row.UsedAt),
			UsedStoreName: textOf(row.UsedStoreName),
			CreatedAt:     row.CreatedAt.Time.UTC(),
		}
		if row.UsedStoreID.Valid {
			id := mustUUID(row.UsedStoreID)
			k.UsedStoreID = &id
		}
		out = append(out, k)
	}
	return out, nil
}

// Set writes the store's live licence, creating it when there is none.
func (r *licenseRepo) Set(ctx context.Context, l domain.License) (domain.License, error) {
	row, err := r.q.SetLicense(ctx, dbgen.SetLicenseParams{
		ID:          toUUID(l.ID),
		StoreID:     toUUID(l.StoreID),
		Plan:        string(l.Plan),
		Mode:        string(l.Mode),
		DeviceSeats: int32(l.DeviceSeats),
		StartsAt:    toTimestamptz(l.StartsAt),
		ExpiresAt:   tsOrNil(l.ExpiresAt),
		AdminNote:   l.AdminNote,
	})
	if err != nil {
		return domain.License{}, toDBErr(err)
	}
	return licenseFrom(row), nil
}

func (r *licenseRepo) ReleaseSeat(ctx context.Context, storeID, deviceID uuid.UUID) error {
	// :one on purpose. No row means the device held no live seat, which is a different
	// answer from "released", and the caller must not tell an operator a seat was freed when
	// there was none.
	_, err := r.q.RevokeLicenseSeat(ctx, dbgen.RevokeLicenseSeatParams{
		StoreID:  toUUID(storeID),
		DeviceID: toUUID(deviceID),
	})
	return toDBErr(err)
}
