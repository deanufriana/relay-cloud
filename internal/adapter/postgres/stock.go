package postgres

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/postgres/dbgen"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// stockRepo is the ONLY writer of products.stock (§5.5). Every other repository that
// needs a stock change must call ApplyStockChange, which is what keeps the ledger and the
// counter in exact agreement.
type stockRepo struct {
	q *dbgen.Queries
}

var _ repository.StockRepo = (*stockRepo)(nil)

// Lock takes row locks in ascending id order.
//
// The ordering is done in SQL (ORDER BY id) rather than here: Postgres may return rows in
// whatever order the plan produces, so sorting in Go after the fact would lock rows in the
// wrong order and still deadlock (§5.5.3). Go-side sorting exists only to produce a stable
// result for the caller.
func (r *stockRepo) Lock(ctx context.Context, storeID uuid.UUID, ids []uuid.UUID) ([]repository.LockedProduct, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.q.LockProductsForUpdate(ctx, dbgen.LockProductsForUpdateParams{
		StoreID: toUUID(storeID),
		Column2: uuidSlice(ids),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]repository.LockedProduct, 0, len(rows))
	for _, row := range rows {
		out = append(out, repository.LockedProduct{
			ID:        mustUUID(row.ID),
			Name:      row.Name,
			Code:      row.Code,
			Stock:     int(row.Stock),
			BuyPrice:  row.BuyPrice,
			SellPrice: row.SellPrice,
			IsActive:  row.IsActive,
			Deleted:   row.DeletedAt.Valid,
		})
	}
	return out, nil
}

// ApplyStockChange writes one ledger row and updates the counter from the SAME projected
// value, so the two can never drift.
//
// Divergence between online and offline is deliberate (§5.5.1):
//
//	online  -> reject an oversell with ErrInsufficientStock; the server has live stock
//	offline -> ALLOW negative stock and flag it; the sale happened and money changed hands
//
// The offline branch is where this repository differs from the PRD's §5.5.1 snippet, which
// clamps to zero. Clamping would break the §5.5 invariant that products.stock equals
// SUM(qty_delta), and §11.5's test asserts exactly that; §5.5, §7.7 and §15.1 all specify
// the permissive behaviour this implements.
func (r *stockRepo) ApplyStockChange(ctx context.Context, m domain.Movement) (int, error) {
	// 1. lock the product row. The caller has already locked in ascending order for the
	//    multi-item case; re-locking here is free and makes this method safe on its own.
	row, err := r.q.GetStockForUpdate(ctx, toUUID(m.ProductID))
	if err != nil {
		return 0, toDBErr(err)
	}
	current := int(row.Stock)

	projected := int(current) + m.QtyDelta
	note := m.Note
	oversold := false

	if projected < 0 {
		switch m.Mode {
		case domain.MovementOfflineSync:
			// Real sale, impossible stock. Keep the arithmetic exact and let the owner
			// reconcile: the note records what was intended, sync_conflicts gets a row, and
			// GET /reports/inventory-alerts surfaces it (§7.7).
			oversold = true
			note = appendOversellNote(note, projected, current)
		default:
			return 0, &domain.StockError{Items: []domain.StockShortfall{{
				ProductID: m.ProductID.String(),
				Name:      row.Name,
				Requested: -m.QtyDelta,
				Available: current,
			}}}
		}
	}

	// 2. write the movement with the projected value
	if _, err := r.q.InsertStockMovement(ctx, dbgen.InsertStockMovementParams{
		ID:              toUUID(m.ID),
		StoreID:         toUUID(m.StoreID),
		ProductID:       toUUID(m.ProductID),
		Type:            string(m.Type),
		QtyDelta:        int32(m.QtyDelta),
		StockAfter:      int32(projected),
		RefType:         m.RefType,
		RefID:           uuidOrNil(deref(m.RefID)),
		Note:            note,
		CreatedBy:       uuidOrNil(deref(m.CreatedBy)),
		DeviceID:        uuidOrNil(deref(m.DeviceID)),
		ClientCreatedAt: tsOrNil(m.ClientCreatedAt),
	}); err != nil {
		return 0, toDBErr(err)
	}

	// 3. update the counter from the same value, not by re-reading
	if _, err := r.q.SetProductStock(ctx, dbgen.SetProductStockParams{
		ID:    toUUID(m.ProductID),
		Stock: int32(projected),
	}); err != nil {
		return 0, toDBErr(err)
	}

	if oversold && m.Type == domain.MovementSale {
		// Best-effort conflict row for the owner console. A failure here must not fail the
		// sale: the money is already taken and the ledger is already correct.
		_ = r.recordOversellConflict(ctx, m, projected)
	}
	return projected, nil
}

func (r *stockRepo) Insert(ctx context.Context, m domain.StockMovement) (domain.StockMovement, error) {
	row, err := r.q.InsertStockMovement(ctx, dbgen.InsertStockMovementParams{
		ID:              toUUID(m.ID),
		StoreID:         toUUID(m.StoreID),
		ProductID:       toUUID(m.ProductID),
		Type:            string(m.Type),
		QtyDelta:        int32(m.QtyDelta),
		StockAfter:      int32(m.StockAfter),
		RefType:         m.RefType,
		RefID:           uuidOrNil(deref(m.RefID)),
		Note:            m.Note,
		CreatedBy:       uuidOrNil(deref(m.CreatedBy)),
		DeviceID:        uuidOrNil(deref(m.DeviceID)),
		ClientCreatedAt: tsOrNil(m.ClientCreatedAt),
	})
	if err != nil {
		return domain.StockMovement{}, toDBErr(err)
	}
	return movementFrom(row), nil
}

func (r *stockRepo) List(ctx context.Context, storeID, productID uuid.UUID, limit int) ([]domain.StockMovement, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.q.ListStockMovements(ctx, dbgen.ListStockMovementsParams{
		StoreID:   toUUID(storeID),
		ProductID: toUUID(productID),
		Limit:     int32(limit),
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.StockMovement, 0, len(rows))
	for _, row := range rows {
		out = append(out, movementFrom(row))
	}
	return out, nil
}

func (r *stockRepo) SumDelta(ctx context.Context, storeID, productID uuid.UUID) (int64, error) {
	total, err := r.q.SumMovementDelta(ctx, dbgen.SumMovementDeltaParams{
		StoreID:   toUUID(storeID),
		ProductID: toUUID(productID),
	})
	if err != nil {
		return 0, toDBErr(err)
	}
	return total, nil
}

// recordOversellConflict writes the §7.7 conflict row for the owner console.
func (r *stockRepo) recordOversellConflict(ctx context.Context, m domain.Movement, projected int) error {
	payload, err := json.Marshal(map[string]any{
		"intendedQtyDelta": m.QtyDelta,
		"projectedStock":   projected,
		"type":             string(m.Type),
	})
	if err != nil {
		return err
	}
	_, err = r.q.CreateSyncConflict(ctx, dbgen.CreateSyncConflictParams{
		ID:            toUUID(uuid.Must(uuid.NewV7())),
		StoreID:       toUUID(m.StoreID),
		EntityType:    "product",
		EntityID:      toUUID(m.ProductID),
		Reason:        "oversell",
		LocalPayload:  payload,
		RemotePayload: []byte(`{}`),
	})
	return err
}

func appendOversellNote(note string, projected, current int) string {
	if note == "" {
		note = "oversell"
	}
	return note + " (intended stock " + itoa(projected) + ", clamped-from-unavailable " + itoa(current) + ")"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		return "-" + string(b)
	}
	return string(b)
}

func movementFrom(row dbgen.StockMovement) domain.StockMovement {
	return domain.StockMovement{
		ID:              mustUUID(row.ID),
		StoreID:         mustUUID(row.StoreID),
		ProductID:       mustUUID(row.ProductID),
		Type:            domain.MovementType(row.Type),
		QtyDelta:        int(row.QtyDelta),
		StockAfter:      int(row.StockAfter),
		RefType:         row.RefType,
		RefID:           uuidPtr(row.RefID),
		Note:            row.Note,
		CreatedBy:       uuidPtr(row.CreatedBy),
		DeviceID:        uuidPtr(row.DeviceID),
		ClientCreatedAt: tsPtr(row.ClientCreatedAt),
		CreatedAt:       row.CreatedAt.Time.UTC(),
		ServerSeq:       row.ServerSeq,
	}
}

// sortedIDs returns ids in ascending order. Used for deterministic logging and tests; the
// authoritative lock ordering happens in SQL.
func sortedIDs(ids []uuid.UUID) []uuid.UUID {
	out := append([]uuid.UUID(nil), ids...)
	sort.Slice(out, func(i, j int) bool {
		for k := 0; k < 16; k++ {
			if out[i][k] != out[j][k] {
				return out[i][k] < out[j][k]
			}
		}
		return false
	})
	return out
}

// FindBreaches implements the §11.5 invariant check in SQL.
func (r *stockRepo) FindBreaches(ctx context.Context, storeID uuid.UUID) ([]repository.StockBreach, error) {
	rows, err := r.q.FindStockInvariantBreaches(ctx, toUUID(storeID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]repository.StockBreach, 0, len(rows))
	for _, row := range rows {
		out = append(out, repository.StockBreach{
			ProductID: mustUUID(row.ID),
			Code:      row.Code,
			Name:      row.Name,
			Counter:   int(row.Counter),
			Ledger:    row.Ledger,
		})
	}
	return out, nil
}
