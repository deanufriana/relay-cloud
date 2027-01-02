package postgres

import (
	"context"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"tunaique-cloud/internal/adapter/postgres/dbgen"
	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type diningTableRepo struct{ q *dbgen.Queries }

func (r *diningTableRepo) Create(ctx context.Context, t domain.DiningTable) (domain.DiningTable, error) {
	row, err := r.q.CreateDiningTable(ctx, dbgen.CreateDiningTableParams{
		ID:       toUUID(t.ID),
		StoreID:  toUUID(t.StoreID),
		Label:    t.Label,
		QrToken:  t.QRToken,
		IsActive: t.IsActive,
	})
	if err != nil {
		return domain.DiningTable{}, toDBErr(err)
	}
	return mapDiningTable(row), nil
}

func (r *diningTableRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.DiningTable, error) {
	row, err := r.q.GetDiningTable(ctx, dbgen.GetDiningTableParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.DiningTable{}, toDBErr(err)
	}
	return mapDiningTable(row), nil
}

func (r *diningTableRepo) GetByToken(ctx context.Context, token string) (domain.DiningTable, error) {
	row, err := r.q.GetDiningTableByToken(ctx, token)
	if err != nil {
		return domain.DiningTable{}, toDBErr(err)
	}
	return mapDiningTable(row), nil
}

func (r *diningTableRepo) List(ctx context.Context, storeID uuid.UUID) ([]domain.DiningTable, error) {
	rows, err := r.q.ListDiningTables(ctx, toUUID(storeID))
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make([]domain.DiningTable, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapDiningTable(row))
	}
	return out, nil
}

func (r *diningTableRepo) Update(ctx context.Context, storeID, id uuid.UUID, p repository.DiningTablePatch) (domain.DiningTable, error) {
	params := dbgen.UpdateDiningTableParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	}
	if p.Label != nil {
		params.Label = pgtype.Text{String: *p.Label, Valid: true}
	}
	if p.IsActive != nil {
		params.IsActive = pgtype.Bool{Bool: *p.IsActive, Valid: true}
	}
	if p.QRToken != nil {
		params.QrToken = pgtype.Text{String: *p.QRToken, Valid: true}
	}
	row, err := r.q.UpdateDiningTable(ctx, params)
	if err != nil {
		return domain.DiningTable{}, toDBErr(err)
	}
	return mapDiningTable(row), nil
}

func (r *diningTableRepo) SoftDelete(ctx context.Context, storeID, id uuid.UUID) error {
	n, err := r.q.SoftDeleteDiningTable(ctx, dbgen.SoftDeleteDiningTableParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return toDBErr(err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func mapDiningTable(row dbgen.DiningTable) domain.DiningTable {
	return domain.DiningTable{
		ID:        mustUUID(row.ID),
		StoreID:   mustUUID(row.StoreID),
		Label:     row.Label,
		QRToken:   row.QrToken,
		IsActive:  row.IsActive,
		CreatedAt: row.CreatedAt.Time,
		UpdatedAt: row.UpdatedAt.Time,
	}
}

type tableOrderRepo struct{ q *dbgen.Queries }

func (r *tableOrderRepo) Create(ctx context.Context, o domain.TableOrder) (domain.TableOrder, error) {
	row, err := r.q.CreateTableOrder(ctx, dbgen.CreateTableOrderParams{
		ID:           toUUID(o.ID),
		StoreID:      toUUID(o.StoreID),
		TableID:      toUUID(o.TableID),
		OrderNo:      o.OrderNo,
		Status:       o.Status,
		CustomerName: o.CustomerName,
		Note:         o.Note,
		Subtotal:     o.Subtotal,
	})
	if err != nil {
		return domain.TableOrder{}, toDBErr(err)
	}
	items := make([]domain.TableOrderItem, 0, len(o.Items))
	if len(o.Items) > 0 {
		params := dbgen.CreateTableOrderItemsBatchParams{
			Ids:          make([]pgtype.UUID, len(o.Items)),
			StoreIds:     make([]pgtype.UUID, len(o.Items)),
			OrderIds:     make([]pgtype.UUID, len(o.Items)),
			ProductIds:   make([]pgtype.UUID, len(o.Items)),
			ProductCodes: make([]string, len(o.Items)),
			ProductNames: make([]string, len(o.Items)),
			Prices:       make([]int64, len(o.Items)),
			Qtys:         make([]int32, len(o.Items)),
			Notes:        make([]string, len(o.Items)),
		}
		storeUUID := toUUID(o.StoreID)
		orderUUID := toUUID(o.ID)
		for i, it := range o.Items {
			params.Ids[i] = toUUID(it.ID)
			params.StoreIds[i] = storeUUID
			params.OrderIds[i] = orderUUID
			if it.ProductID != nil {
				params.ProductIds[i] = toUUID(*it.ProductID)
			}
			params.ProductCodes[i] = it.ProductCode
			params.ProductNames[i] = it.ProductName
			params.Prices[i] = it.Price
			params.Qtys[i] = int32(it.Qty)
			params.Notes[i] = it.Note
		}
		savedRows, err := r.q.CreateTableOrderItemsBatch(ctx, params)
		if err != nil {
			return domain.TableOrder{}, toDBErr(err)
		}
		for _, saved := range savedRows {
			items = append(items, mapTableOrderItem(saved))
		}
	}
	out := mapTableOrder(row, o.TableLabel)
	out.Items = items
	return out, nil
}

func (r *tableOrderRepo) Get(ctx context.Context, storeID, id uuid.UUID) (domain.TableOrder, error) {
	row, err := r.q.GetTableOrder(ctx, dbgen.GetTableOrderParams{
		StoreID: toUUID(storeID),
		ID:      toUUID(id),
	})
	if err != nil {
		return domain.TableOrder{}, toDBErr(err)
	}
	order := domain.TableOrder{
		ID:            mustUUID(row.ID),
		StoreID:       mustUUID(row.StoreID),
		TableID:       mustUUID(row.TableID),
		TableLabel:    row.TableLabel,
		OrderNo:       row.OrderNo,
		Status:        row.Status,
		CustomerName:  row.CustomerName,
		Note:          row.Note,
		Subtotal:      row.Subtotal,
		TransactionID: optUUID(row.TransactionID),
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}
	items, err := r.loadItems(ctx, storeID, []pgtype.UUID{row.ID})
	if err != nil {
		return domain.TableOrder{}, err
	}
	order.Items = items[order.ID]
	return order, nil
}

func (r *tableOrderRepo) GetPublic(ctx context.Context, id uuid.UUID) (domain.TableOrder, error) {
	row, err := r.q.GetPublicTableOrder(ctx, toUUID(id))
	if err != nil {
		return domain.TableOrder{}, toDBErr(err)
	}
	storeID := mustUUID(row.StoreID)
	order := domain.TableOrder{
		ID:            mustUUID(row.ID),
		StoreID:       storeID,
		TableID:       mustUUID(row.TableID),
		TableLabel:    row.TableLabel,
		OrderNo:       row.OrderNo,
		Status:        row.Status,
		CustomerName:  row.CustomerName,
		Note:          row.Note,
		Subtotal:      row.Subtotal,
		TransactionID: optUUID(row.TransactionID),
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}
	items, err := r.loadItems(ctx, storeID, []pgtype.UUID{row.ID})
	if err != nil {
		return domain.TableOrder{}, err
	}
	order.Items = items[order.ID]
	return order, nil
}

func (r *tableOrderRepo) List(ctx context.Context, storeID uuid.UUID, statuses []string, limit int) ([]domain.TableOrder, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	rows, err := r.q.ListTableOrders(ctx, dbgen.ListTableOrdersParams{
		StoreID:  toUUID(storeID),
		Limit:    int32(limit),
		Statuses: statuses,
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	if len(rows) == 0 {
		return []domain.TableOrder{}, nil
	}
	ids := make([]pgtype.UUID, len(rows))
	orders := make([]domain.TableOrder, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
		orders[i] = domain.TableOrder{
			ID:            mustUUID(row.ID),
			StoreID:       mustUUID(row.StoreID),
			TableID:       mustUUID(row.TableID),
			TableLabel:    row.TableLabel,
			OrderNo:       row.OrderNo,
			Status:        row.Status,
			CustomerName:  row.CustomerName,
			Note:          row.Note,
			Subtotal:      row.Subtotal,
			TransactionID: optUUID(row.TransactionID),
			CreatedAt:     row.CreatedAt.Time,
			UpdatedAt:     row.UpdatedAt.Time,
		}
	}
	itemsByOrder, err := r.loadItems(ctx, storeID, ids)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		orders[i].Items = itemsByOrder[orders[i].ID]
		if orders[i].Items == nil {
			orders[i].Items = []domain.TableOrderItem{}
		}
	}
	return orders, nil
}

func (r *tableOrderRepo) UpdateStatus(ctx context.Context, storeID, id uuid.UUID, expectedStatus, status string, transactionID *uuid.UUID) (domain.TableOrder, error) {
	params := dbgen.UpdateTableOrderStatusParams{
		StoreID:        toUUID(storeID),
		ID:             toUUID(id),
		Status:         status,
		ExpectedStatus: expectedStatus,
	}
	if transactionID != nil {
		params.TransactionID = toUUID(*transactionID)
	}
	row, err := r.q.UpdateTableOrderStatus(ctx, params)
	if err != nil {
		return domain.TableOrder{}, toDBErr(err)
	}
	return mapTableOrder(row, ""), nil
}

func (r *tableOrderRepo) CountSince(ctx context.Context, storeID uuid.UUID, since time.Time) (int64, error) {
	n, err := r.q.CountTableOrdersSince(ctx, dbgen.CountTableOrdersSinceParams{
		StoreID:   toUUID(storeID),
		CreatedAt: pgtype.Timestamptz{Time: since, Valid: true},
	})
	if err != nil {
		return 0, toDBErr(err)
	}
	return n, nil
}

func (r *tableOrderRepo) loadItems(ctx context.Context, storeID uuid.UUID, orderIDs []pgtype.UUID) (map[uuid.UUID][]domain.TableOrderItem, error) {
	rows, err := r.q.ListTableOrderItems(ctx, dbgen.ListTableOrderItemsParams{
		StoreID: toUUID(storeID),
		Column2: orderIDs,
	})
	if err != nil {
		return nil, toDBErr(err)
	}
	out := make(map[uuid.UUID][]domain.TableOrderItem, len(orderIDs))
	for _, row := range rows {
		oid := mustUUID(row.OrderID)
		out[oid] = append(out[oid], mapTableOrderItem(row))
	}
	return out, nil
}

func mapTableOrder(row dbgen.TableOrder, tableLabel string) domain.TableOrder {
	return domain.TableOrder{
		ID:            mustUUID(row.ID),
		StoreID:       mustUUID(row.StoreID),
		TableID:       mustUUID(row.TableID),
		TableLabel:    tableLabel,
		OrderNo:       row.OrderNo,
		Status:        row.Status,
		CustomerName:  row.CustomerName,
		Note:          row.Note,
		Subtotal:      row.Subtotal,
		TransactionID: optUUID(row.TransactionID),
		CreatedAt:     row.CreatedAt.Time,
		UpdatedAt:     row.UpdatedAt.Time,
	}
}

func mapTableOrderItem(row dbgen.TableOrderItem) domain.TableOrderItem {
	return domain.TableOrderItem{
		ID:          mustUUID(row.ID),
		StoreID:     mustUUID(row.StoreID),
		OrderID:     mustUUID(row.OrderID),
		ProductID:   optUUID(row.ProductID),
		ProductCode: row.ProductCode,
		ProductName: row.ProductName,
		Price:       row.Price,
		Qty:         int(row.Qty),
		Note:        row.Note,
		CreatedAt:   row.CreatedAt.Time,
	}
}

func optUUID(p pgtype.UUID) *uuid.UUID {
	if !p.Valid {
		return nil
	}
	return new(uuid.UUID(p.Bytes))
}
