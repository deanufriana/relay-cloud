package postgres

import (
	"context"
	"uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

type deviceRepo struct {
	q *dbgen.Queries
}

var _ repository.DeviceRepo = (*deviceRepo)(nil)

func (r *deviceRepo) GetByName(ctx context.Context, storeID uuid.UUID, name string) (domain.Device, error) {
	row, err := r.q.GetDeviceByName(ctx, dbgen.GetDeviceByNameParams{
		StoreID: toUUID(storeID),
		Lower:   name,
	})
	if err != nil {
		return domain.Device{}, toDBErr(err)
	}
	return deviceFrom(row), nil
}

func (r *deviceRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.Device, error) {
	row, err := r.q.GetDevice(ctx, dbgen.GetDeviceParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.Device{}, toDBErr(err)
	}
	return deviceFrom(row), nil
}

func (r *deviceRepo) Create(ctx context.Context, d domain.Device) (domain.Device, error) {
	row, err := r.q.CreateDevice(ctx, dbgen.CreateDeviceParams{
		ID:         toUUID(d.ID),
		StoreID:    toUUID(d.StoreID),
		Name:       d.Name,
		Platform:   d.Platform,
		AppVersion: d.AppVersion,
	})
	if err != nil {
		return domain.Device{}, toDBErr(err)
	}
	return deviceFrom(row), nil
}

func (r *deviceRepo) Upsert(ctx context.Context, d domain.Device) (domain.Device, error) {
	row, err := r.q.UpsertDevice(ctx, dbgen.UpsertDeviceParams{
		ID:         toUUID(d.ID),
		StoreID:    toUUID(d.StoreID),
		Name:       d.Name,
		Platform:   d.Platform,
		AppVersion: d.AppVersion,
	})
	if err != nil {
		return domain.Device{}, toDBErr(err)
	}
	return deviceFrom(row), nil
}

func (r *deviceRepo) Update(ctx context.Context, storeID uuid.UUID, id uuid.UUID, p repository.DevicePatch) (domain.Device, error) {
	row, err := r.q.UpdateDevice(ctx, dbgen.UpdateDeviceParams{
		Name:          textOrNil(p.Name),
		Platform:      textOrNil(p.Platform),
		AppVersion:    textOrNil(p.AppVersion),
		SyncBlocked:   boolOrNil(p.SyncBlocked),
		BlockedReason: textOrNil(p.BlockedReason),
		StoreID:       toUUID(storeID),
		DeviceID:      toUUID(id),
	})
	if err != nil {
		return domain.Device{}, toDBErr(err)
	}
	return deviceFrom(row), nil
}

func (r *deviceRepo) List(ctx context.Context, storeID uuid.UUID) ([]domain.Device, error) {
	rows, err := r.q.ListDevices(ctx, toUUID(storeID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.Device, 0, len(rows))
	for _, row := range rows {
		out = append(out, deviceFrom(row))
	}
	return out, nil
}
