package postgres

import (
	"cmp"
	"context"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"tunaique-cloud/internal/adapter/postgres/dbgen"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/pkg/money"
	"tunaique-cloud/internal/repository"
)

type storeRepo struct {
	q *dbgen.Queries
}

var _ repository.StoreRepo = (*storeRepo)(nil)

func (r *storeRepo) Count(ctx context.Context) (int64, error) {
	n, err := r.q.CountStores(ctx)
	return n, toDBErr(err)
}

func (r *storeRepo) LockBootstrap(ctx context.Context) error {
	return toDBErr(r.q.LockStoreBootstrap(ctx))
}

func (r *storeRepo) Create(ctx context.Context, s domain.Store) (domain.Store, error) {
	rate, err := numericFromBP(s.TaxRateBP)
	if err != nil {
		return domain.Store{}, err
	}
	row, err := r.q.CreateStore(ctx, dbgen.CreateStoreParams{
		ID:                 toUUID(s.ID),
		Name:               s.Name,
		Address:            s.Address,
		City:               textOrEmpty(s.City),
		Province:           textOrEmpty(s.Province),
		RegistrationSource: registrationSource(s.RegistrationSource),
		Phone:              s.Phone,
		Whatsapp:           s.Whatsapp,
		Npwp:               s.NPWP,
		LogoUrl:            s.LogoURL,
		Timezone:           s.Timezone,
		Currency:           s.Currency,
		TaxRate:            rate,
		PriceRounding:      int32(s.PriceRounding),
		InvoiceFormat:      s.InvoiceFormat,
		InvoiceSeqWidth:    int32(s.InvoiceSeqWidth),
	})
	if err != nil {
		return domain.Store{}, toDBErr(err)
	}
	return storeFrom(row)
}

func (r *storeRepo) Get(ctx context.Context, storeID uuid.UUID) (domain.Store, error) {
	row, err := r.q.GetStore(ctx, toUUID(storeID))
	if err != nil {
		return domain.Store{}, toDBErr(err)
	}
	return storeFrom(row)
}

func (r *storeRepo) GetBySlug(ctx context.Context, slug string) (domain.Store, error) {
	row, err := r.q.GetStoreBySlug(ctx, slug)
	if err != nil {
		return domain.Store{}, toDBErr(err)
	}
	return storeFrom(row)
}

func (r *storeRepo) ListForUser(ctx context.Context, userID uuid.UUID) ([]domain.StoreWithRole, error) {
	rows, err := r.q.ListStoresForUser(ctx, toUUID(userID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.StoreWithRole, 0, len(rows))
	for _, row := range rows {
		s, convErr := storeFrom(dbgen.Store{
			ID: row.ID, Name: row.Name, Address: row.Address, Phone: row.Phone,
			Whatsapp: row.Whatsapp, Npwp: row.Npwp, LogoUrl: row.LogoUrl,
			Timezone: row.Timezone, Currency: row.Currency,
			TaxRate: row.TaxRate, PriceRounding: row.PriceRounding,
			InvoiceFormat: row.InvoiceFormat, InvoiceSeqWidth: row.InvoiceSeqWidth,
			IsActive: row.IsActive, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
		if convErr != nil {
			return nil, convErr
		}
		out = append(out, domain.StoreWithRole{
			Store:        s,
			Role:         domain.Role(row.Role),
			MemberStatus: row.MemberStatus,
		})
	}
	return out, nil
}

func (r *storeRepo) ListAll(ctx context.Context) ([]domain.Store, error) {
	rows, err := r.q.ListAllStores(ctx)
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.Store, 0, len(rows))
	for _, row := range rows {
		s, convErr := storeFrom(row)
		if convErr != nil {
			return nil, convErr
		}
		out = append(out, s)
	}
	return out, nil
}

// registrationSource defaults to self_service because that is what every write path means by
// "no opinion": a row only says manual when an operator created it through /admin/stores.
func registrationSource(s string) string {
	return cmp.Or(s, "self_service")
}

// textOrEmpty sends an empty string as NULL, so an unfilled optional column stays absent
// rather than being stored as "" and read back as a value somebody typed.
func textOrEmpty(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func (r *storeRepo) Update(ctx context.Context, storeID uuid.UUID, p repository.StorePatch) (domain.Store, error) {
	params := dbgen.UpdateStoreParams{
		Name:            textOrNil(p.Name),
		Address:         textOrNil(p.Address),
		City:            textOrNil(p.City),
		Province:        textOrNil(p.Province),
		Phone:           textOrNil(p.Phone),
		Whatsapp:        textOrNil(p.Whatsapp),
		Npwp:            textOrNil(p.NPWP),
		LogoUrl:         textOrNil(p.LogoURL),
		Timezone:        textOrNil(p.Timezone),
		Slug:            textOrNil(p.Slug),
		ClearSlug:       p.ClearSlug,
		PriceRounding:   int64ToInt4(p.PriceRounding),
		InvoiceFormat:   textOrNil(p.InvoiceFormat),
		InvoiceSeqWidth: int32OrNil(p.InvoiceSeqWidth),
		IsActive:        boolOrNil(p.IsActive),
		StoreID:         toUUID(storeID),
	}
	if p.TaxRateBP != nil {
		rate, err := numericFromBP(*p.TaxRateBP)
		if err != nil {
			return domain.Store{}, err
		}
		params.TaxRate = rate
	}
	row, err := r.q.UpdateStore(ctx, params)
	if err != nil {
		return domain.Store{}, toDBErr(err)
	}
	return storeFrom(row)
}

// numericFromBP renders basis points into a pgtype.Numeric for INSERT/UPDATE. The value
// goes over the wire as exact text, never as a float.
//
// The Scan argument must be a string: pgtype.Numeric.Scan accepts only a string or nil, and
// handing it the []byte of the same text fails with "cannot scan []uint8".
func numericFromBP(bp int64) (pgtype.Numeric, error) {
	s := money.FormatRateBP(bp)
	var n pgtype.Numeric
	if err := n.Scan(s); err != nil {
		return pgtype.Numeric{}, err
	}
	return n, nil
}

// SampleInvoiceNos supports the §6.6 shape guard.
func (r *storeRepo) SampleInvoiceNos(ctx context.Context, storeID uuid.UUID, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.q.SampleInvoiceNos(ctx, dbgen.SampleInvoiceNosParams{
		StoreID: toUUID(storeID),
		Limit:   int32(limit),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	if len(rows) == 0 {
		return nil, domain.ErrNotFound
	}
	return rows, nil
}
