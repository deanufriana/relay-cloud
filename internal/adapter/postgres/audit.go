package postgres

import (
	"context"
	"encoding/json"
	"net/netip"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

type auditRepo struct {
	q *dbgen.Queries
}

var _ repository.AuditRepo = (*auditRepo)(nil)

// Create writes one audit entry. Failures are returned but callers may choose to ignore
// them: an audit write must never roll back a sale that already took money.
func (r *auditRepo) Create(ctx context.Context, e repository.AuditEntry) error {
	_, err := r.q.InsertAuditLog(ctx, dbgen.InsertAuditLogParams{
		ID:         toUUID(e.ID),
		StoreID:    uuidOrNil(deref(e.StoreID)),
		ActorID:    uuidOrNil(deref(e.ActorID)),
		Action:     e.Action,
		EntityType: e.EntityType,
		EntityID:   uuidOrNil(deref(e.EntityID)),
		BeforeData: nullableJSON(e.Before),
		AfterData:  nullableJSON(e.After),
		IpAddress:  ipOrNil(e.IPAddress),
		UserAgent:  e.UserAgent,
	})
	return toDBErr(err)
}

// List reads a tenant's trail newest first. The keyset cursor is (created_at, id) rather than an
// offset because an audit trail grows while it is being read: with offsets, page two can repeat
// an entry page one just returned.
func (r *auditRepo) List(
	ctx context.Context, storeID uuid.UUID, f repository.AuditFilter,
) ([]repository.AuditEntry, error) {
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := r.q.ListAuditLogs(ctx, dbgen.ListAuditLogsParams{
		StoreID:        toUUID(storeID),
		EntityType:     textOrNil(f.EntityType),
		EntityID:       uuidOrNilPtr(f.EntityID),
		ActorID:        uuidOrNilPtr(f.ActorID),
		Action:         textOrNil(f.Action),
		From:           dateOrNil(f.From),
		To:             dateOrNil(f.To),
		AfterCreatedAt: tsOrNil(f.AfterCreatedAt),
		AfterID:        uuidOrNilPtr(f.AfterID),
		Limit:          int32(limit),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]repository.AuditEntry, 0, len(rows))
	for _, row := range rows {
		e := repository.AuditEntry{
			ID:         mustUUID(row.ID),
			StoreID:    uuidPtr(row.StoreID),
			ActorID:    uuidPtr(row.ActorID),
			Action:     row.Action,
			EntityType: row.EntityType,
			EntityID:   uuidPtr(row.EntityID),
			Before:     row.BeforeData,
			After:      row.AfterData,
		}
		if row.CreatedAt.Valid {
			e.CreatedAt = row.CreatedAt.Time.UTC()
		}
		out = append(out, e)
	}
	return out, nil
}

func nullableJSON(b []byte) []byte {
	if len(b) == 0 {
		return nil
	}
	// Validate before storing: a diff that is not valid JSON would be unreadable later.
	if !json.Valid(b) {
		return nil
	}
	return b
}

func ipOrNil(s *string) *netip.Addr {
	if s == nil || *s == "" {
		return nil
	}
	addr, err := netip.ParseAddr(*s)
	if err != nil {
		return nil
	}
	return &addr
}

type settingRepo struct {
	q *dbgen.Queries
}

var _ repository.SettingRepo = (*settingRepo)(nil)

func (r *settingRepo) Upsert(ctx context.Context, storeID uuid.UUID, group, key string, value []byte) error {
	_, err := r.q.UpsertSetting(ctx, dbgen.UpsertSettingParams{
		ID:        toUUID(uuid.Must(uuid.NewV7())),
		StoreID:   toUUID(storeID),
		GroupName: group,
		Key:       key,
		Value:     value,
	})
	return toDBErr(err)
}

func (r *settingRepo) UpsertMany(ctx context.Context, storeID uuid.UUID, rows []repository.SettingRow) error {
	for _, row := range rows {
		id := uuid.Must(uuid.NewV7())
		if _, err := r.q.UpsertSetting(ctx, dbgen.UpsertSettingParams{
			ID:        toUUID(id),
			StoreID:   toUUID(storeID),
			GroupName: row.GroupName,
			Key:       row.Key,
			Value:     row.Value,
		}); err != nil {
			return toDBErr(err)
		}
	}
	return nil
}

func (r *settingRepo) Get(ctx context.Context, storeID uuid.UUID, group, key string) ([]byte, error) {
	rows, err := r.q.ListSettings(ctx, dbgen.ListSettingsParams{
		StoreID:   toUUID(storeID),
		GroupName: group,
		Key:       textOrNil(&key),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	if len(rows) == 0 {
		return nil, domain.ErrNotFound
	}
	return rows[0].Value, nil
}

func (r *settingRepo) ListGroup(ctx context.Context, storeID uuid.UUID, group string) ([]repository.SettingRow, error) {
	rows, err := r.q.ListSettings(ctx, dbgen.ListSettingsParams{
		StoreID:   toUUID(storeID),
		GroupName: group,
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]repository.SettingRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, repository.SettingRow{
			ID:        mustUUID(row.ID),
			StoreID:   mustUUID(row.StoreID),
			GroupName: row.GroupName,
			Key:       row.Key,
			Value:     row.Value,
		})
	}
	return out, nil
}

type catalogRepo struct {
	q *dbgen.Queries
}

var _ repository.CatalogueRepo = (*catalogRepo)(nil)

func (r *catalogRepo) CreateCategory(ctx context.Context, storeID, id uuid.UUID, name, slug string) error {
	_, err := r.q.CreateCategory(ctx, dbgen.CreateCategoryParams{
		ID:      toUUID(id),
		StoreID: toUUID(storeID),
		Name:    name,
		Slug:    slug,
	})
	return toDBErr(err)
}

func (r *catalogRepo) GetCategoryBySlug(ctx context.Context, storeID uuid.UUID, slug string) (domain.Category, error) {
	row, err := r.q.GetCategoryBySlug(ctx, dbgen.GetCategoryBySlugParams{
		StoreID: toUUID(storeID),
		Slug:    slug,
	})
	if err != nil {
		return domain.Category{}, toDBErr(err)
	}
	return categoryFrom(row), nil
}

func (r *catalogRepo) CreateUnit(ctx context.Context, storeID, id uuid.UUID, name string) error {
	_, err := r.q.CreateUnit(ctx, dbgen.CreateUnitParams{
		ID:      toUUID(id),
		StoreID: toUUID(storeID),
		Name:    name,
	})
	return toDBErr(err)
}

func (r *catalogRepo) CreateExpenseCategory(ctx context.Context, storeID, id uuid.UUID, name, slug string) error {
	_, err := r.q.CreateExpenseCategory(ctx, dbgen.CreateExpenseCategoryParams{
		ID:      toUUID(id),
		StoreID: toUUID(storeID),
		Name:    name,
		Slug:    slug,
	})
	return toDBErr(err)
}
