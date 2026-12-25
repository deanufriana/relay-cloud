package postgres

import (
	"context"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// adminRepo is cross-tenant; reachable only behind middleware.RequireSuperAdmin.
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
		// Window count returns 0 rows on an empty page; fall back to COUNT.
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
			Status:   row.OwnerStatus, // coalesced to "none" in SQL when absent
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
	// :one so no row surfaces as ErrNotFound when the device held no live seat.
	_, err := r.q.RevokeLicenseSeat(ctx, dbgen.RevokeLicenseSeatParams{
		StoreID:  toUUID(storeID),
		DeviceID: toUUID(deviceID),
	})
	return toDBErr(err)
}
