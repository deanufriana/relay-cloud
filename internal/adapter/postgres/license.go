package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

type licenseRepo struct {
	q *dbgen.Queries
}

var _ repository.LicenseRepo = (*licenseRepo)(nil)

func (r *licenseRepo) GetLive(ctx context.Context, storeID uuid.UUID) (domain.License, error) {
	row, err := r.q.GetLiveLicense(ctx, toUUID(storeID))
	if err != nil {
		return domain.License{}, toDBErr(err)
	}
	return licenseFrom(row), nil
}

func (r *licenseRepo) Create(ctx context.Context, l domain.License) (domain.License, error) {
	row, err := r.q.CreateLicense(ctx, dbgen.CreateLicenseParams{
		ID:          toUUID(l.ID),
		StoreID:     toUUID(l.StoreID),
		Plan:        string(l.Plan),
		DeviceSeats: int32(l.DeviceSeats),
		StartsAt:    toTimestamptz(l.StartsAt),
		ExpiresAt:   toTimestamptz(l.ExpiresAt),
	})
	if err != nil {
		return domain.License{}, toDBErr(err)
	}
	return licenseFrom(row), nil
}

func (r *licenseRepo) Renew(
	ctx context.Context, storeID uuid.UUID, plan domain.Plan, seats int, expiresAt time.Time,
) (domain.License, error) {
	row, err := r.q.RenewLicense(ctx, dbgen.RenewLicenseParams{
		Plan:        string(plan),
		DeviceSeats: int32(seats),
		ExpiresAt:   toTimestamptz(expiresAt),
		StoreID:     toUUID(storeID),
	})
	if err != nil {
		return domain.License{}, toDBErr(err)
	}
	return licenseFrom(row), nil
}

func (r *licenseRepo) Revoke(ctx context.Context, storeID uuid.UUID) error {
	return toDBErr(r.q.RevokeLicense(ctx, toUUID(storeID)))
}

func (r *licenseRepo) CountSeats(ctx context.Context, licenseID uuid.UUID) (int, error) {
	n, err := r.q.CountActiveSeats(ctx, toUUID(licenseID))
	if err != nil {
		return 0, toDBErr(err)
	}
	return int(n), nil
}

func (r *licenseRepo) GetSeat(
	ctx context.Context, licenseID, deviceID uuid.UUID,
) (domain.LicenseSeat, error) {
	row, err := r.q.GetSeat(ctx, dbgen.GetSeatParams{
		LicenseID: toUUID(licenseID),
		DeviceID:  toUUID(deviceID),
	})
	if err != nil {
		return domain.LicenseSeat{}, toDBErr(err)
	}
	return licenseSeatFrom(row), nil
}

// UpsertSeat is what makes a licence check idempotent. A terminal that boots fifty times a
// day still holds exactly one seat, so the allowance is not spent by checking it.
func (r *licenseRepo) UpsertSeat(
	ctx context.Context, licenseID, storeID, deviceID uuid.UUID,
) (domain.LicenseSeat, error) {
	row, err := r.q.UpsertSeat(ctx, dbgen.UpsertSeatParams{
		ID:        toUUID(uuid.New()),
		LicenseID: toUUID(licenseID),
		StoreID:   toUUID(storeID),
		DeviceID:  toUUID(deviceID),
	})
	if err != nil {
		return domain.LicenseSeat{}, toDBErr(err)
	}
	return licenseSeatFrom(row), nil
}

func licenseFrom(row dbgen.License) domain.License {
	return domain.License{
		ID:          mustUUID(row.ID),
		StoreID:     mustUUID(row.StoreID),
		Plan:        domain.Plan(row.Plan),
		DeviceSeats: int(row.DeviceSeats),
		StartsAt:    row.StartsAt.Time.UTC(),
		ExpiresAt:   row.ExpiresAt.Time.UTC(),
		RevokedAt:   tsPtr(row.RevokedAt),
		CreatedAt:   row.CreatedAt.Time.UTC(),
		UpdatedAt:   row.UpdatedAt.Time.UTC(),
	}
}

func licenseSeatFrom(row dbgen.LicenseSeat) domain.LicenseSeat {
	return domain.LicenseSeat{
		ID:          mustUUID(row.ID),
		LicenseID:   mustUUID(row.LicenseID),
		StoreID:     mustUUID(row.StoreID),
		DeviceID:    mustUUID(row.DeviceID),
		FirstSeenAt: row.FirstSeenAt.Time.UTC(),
		LastSeenAt:  row.LastSeenAt.Time.UTC(),
		RevokedAt:   tsPtr(row.RevokedAt),
	}
}
