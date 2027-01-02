package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

// TableOrderUsecase handles online-mode QR dining tables and customer table orders.
type TableOrderUsecase interface {
	ListTables(ctx context.Context, actor domain.Actor) ([]domain.DiningTable, error)
	CreateTable(ctx context.Context, actor domain.Actor, label string) (domain.DiningTable, error)
	UpdateTable(ctx context.Context, actor domain.Actor, id uuid.UUID, in UpdateTableInput) (domain.DiningTable, error)
	DeleteTable(ctx context.Context, actor domain.Actor, id uuid.UUID) error
	RegenerateQR(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.DiningTable, error)

	ListOrders(ctx context.Context, actor domain.Actor, statuses []string, limit int) ([]domain.TableOrder, error)
	UpdateOrderStatus(ctx context.Context, actor domain.Actor, id uuid.UUID, status string, transactionID *uuid.UUID) (domain.TableOrder, error)
	SubscribeOrders(ctx context.Context, actor domain.Actor) (<-chan TableOrderEvent, func(), error)

	PublicMenu(ctx context.Context, token string) (PublicMenuView, error)
	PublicMenuBySlug(ctx context.Context, slug string) (PublicMenuView, error)
	CreatePublicOrder(ctx context.Context, token string, in PublicOrderInput) (domain.TableOrder, error)
	GetPublicOrder(ctx context.Context, id uuid.UUID) (domain.TableOrder, error)
}

type UpdateTableInput struct {
	Label    *string
	IsActive *bool
}

type PublicOrderItemInput struct {
	ProductID uuid.UUID
	Qty       int
	Note      string
}

type PublicOrderInput struct {
	CustomerName string
	Note         string
	Items        []PublicOrderItemInput
}

type PublicMenuView struct {
	StoreName  string
	StoreLogo  string
	Currency   string
	TableLabel string
	Categories []domain.Category
	Products   []domain.Product
}

type TableOrderOption func(*tableOrderService)

// WithTableOrderBroker injects a custom event broker (defaults to an in-memory broker).
func WithTableOrderBroker(broker TableOrderEventBroker) TableOrderOption {
	return func(s *tableOrderService) {
		if broker != nil {
			s.broker = broker
		}
	}
}

type tableOrderService struct {
	repos  repository.Repository
	tx     repository.TxManager
	broker TableOrderEventBroker
	now    func() time.Time
}

func NewTableOrderService(repos repository.Repository, tx repository.TxManager, opts ...TableOrderOption) TableOrderUsecase {
	s := &tableOrderService{
		repos:  repos,
		tx:     tx,
		broker: NewTableOrderEventBroker(),
		now:    time.Now,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// requireOnlineMode blocks QR table ordering for offline-only licenses.
// Both active Trial (online-only) and active Online plans are allowed.
func (s *tableOrderService) requireOnlineMode(ctx context.Context, storeID uuid.UUID) error {
	lic, err := s.repos.License.GetLive(ctx, storeID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return fmt.Errorf("%w: QR table ordering requires an active online license", domain.ErrBizRule)
		}
		return err
	}
	if lic.State(s.now()) != domain.LicenseActive {
		return fmt.Errorf("%w: QR table ordering requires an active online license", domain.ErrBizRule)
	}
	if lic.Mode == domain.ModeOffline && lic.Plan != domain.PlanTrial {
		return fmt.Errorf("%w: QR table ordering is only available in online mode", domain.ErrBizRule)
	}
	return nil
}

// requireFeatureEnabled ensures the store owner has opted in to QR table ordering.
func (s *tableOrderService) requireFeatureEnabled(ctx context.Context, storeID uuid.UUID) error {
	raw, err := s.repos.Setting.Get(ctx, storeID, domain.SettingGroupTableOrdering, "enabled")
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		return err
	}
	if !decodeBool(raw, false) {
		return domain.ErrNotFound
	}
	return nil
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func generateQRToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *tableOrderService) ListTables(ctx context.Context, actor domain.Actor) ([]domain.DiningTable, error) {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return nil, err
	}
	return s.repos.DiningTable.List(ctx, actor.StoreID)
}

func (s *tableOrderService) CreateTable(ctx context.Context, actor domain.Actor, label string) (domain.DiningTable, error) {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return domain.DiningTable{}, err
	}
	label = strings.TrimSpace(label)
	if label == "" || len(label) > 64 {
		return domain.DiningTable{}, domain.NewValidation("label must be between 1 and 64 characters",
			domain.FieldError{Field: "label", Message: "required (1-64 chars)"})
	}
	token, err := generateQRToken()
	if err != nil {
		return domain.DiningTable{}, err
	}
	return s.repos.DiningTable.Create(ctx, domain.DiningTable{
		ID:       uuid.NewV7(),
		StoreID:  actor.StoreID,
		Label:    label,
		QRToken:  token,
		IsActive: true,
	})
}

func (s *tableOrderService) UpdateTable(ctx context.Context, actor domain.Actor, id uuid.UUID, in UpdateTableInput) (domain.DiningTable, error) {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return domain.DiningTable{}, err
	}
	var patch repository.DiningTablePatch
	if in.Label != nil {
		lbl := strings.TrimSpace(*in.Label)
		if lbl == "" || len(lbl) > 64 {
			return domain.DiningTable{}, domain.NewValidation("label must be between 1 and 64 characters",
				domain.FieldError{Field: "label", Message: "required (1-64 chars)"})
		}
		patch.Label = &lbl
	}
	patch.IsActive = in.IsActive
	return s.repos.DiningTable.Update(ctx, actor.StoreID, id, patch)
}

func (s *tableOrderService) DeleteTable(ctx context.Context, actor domain.Actor, id uuid.UUID) error {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return err
	}
	return s.repos.DiningTable.SoftDelete(ctx, actor.StoreID, id)
}

func (s *tableOrderService) RegenerateQR(ctx context.Context, actor domain.Actor, id uuid.UUID) (domain.DiningTable, error) {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return domain.DiningTable{}, err
	}
	token, err := generateQRToken()
	if err != nil {
		return domain.DiningTable{}, err
	}
	return s.repos.DiningTable.Update(ctx, actor.StoreID, id, repository.DiningTablePatch{
		QRToken: &token,
	})
}

func (s *tableOrderService) ListOrders(ctx context.Context, actor domain.Actor, statuses []string, limit int) ([]domain.TableOrder, error) {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return nil, err
	}
	for _, st := range statuses {
		if !domain.IsValidTableOrderStatus(st) {
			return nil, domain.NewValidation("invalid status filter",
				domain.FieldError{Field: "status", Message: "unknown status: " + st})
		}
	}
	return s.repos.TableOrder.List(ctx, actor.StoreID, statuses, limit)
}

func (s *tableOrderService) UpdateOrderStatus(ctx context.Context, actor domain.Actor, id uuid.UUID, status string, transactionID *uuid.UUID) (domain.TableOrder, error) {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return domain.TableOrder{}, err
	}
	status = strings.TrimSpace(status)
	if !domain.IsValidTableOrderStatus(status) {
		return domain.TableOrder{}, domain.NewValidation("invalid order status",
			domain.FieldError{Field: "status", Message: "unknown status"})
	}
	current, err := s.repos.TableOrder.Get(ctx, actor.StoreID, id)
	if err != nil {
		return domain.TableOrder{}, err
	}
	if current.Status == status {
		return current, nil
	}
	if !domain.CanTransitionTableOrder(current.Status, status) {
		return domain.TableOrder{}, fmt.Errorf("%w: cannot transition order from %s to %s", domain.ErrStateConflict, current.Status, status)
	}
	updated, err := s.repos.TableOrder.UpdateStatus(ctx, actor.StoreID, id, current.Status, status, transactionID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.TableOrder{}, fmt.Errorf("%w: order status changed concurrently", domain.ErrStateConflict)
		}
		return domain.TableOrder{}, err
	}
	updated.TableLabel = current.TableLabel
	updated.Items = current.Items
	s.broker.Publish(actor.StoreID, TableOrderEvent{
		Type:   TableOrderEventUpdated,
		ID:     updated.ID,
		Status: updated.Status,
	})
	return updated, nil
}

func (s *tableOrderService) SubscribeOrders(ctx context.Context, actor domain.Actor) (<-chan TableOrderEvent, func(), error) {
	if err := s.requireOnlineMode(ctx, actor.StoreID); err != nil {
		return nil, nil, err
	}
	ch, unsubscribe := s.broker.Subscribe(actor.StoreID)
	return ch, unsubscribe, nil
}

func (s *tableOrderService) PublicMenu(ctx context.Context, token string) (PublicMenuView, error) {
	table, err := s.repos.DiningTable.GetByToken(ctx, strings.TrimSpace(token))
	if err != nil {
		return PublicMenuView{}, err
	}
	if !table.IsActive {
		return PublicMenuView{}, domain.ErrNotFound
	}
	if err := s.requireOnlineMode(ctx, table.StoreID); err != nil {
		return PublicMenuView{}, err
	}
	if err := s.requireFeatureEnabled(ctx, table.StoreID); err != nil {
		return PublicMenuView{}, err
	}
	return s.buildMenuView(ctx, table.StoreID, table.Label)
}

func (s *tableOrderService) PublicMenuBySlug(ctx context.Context, slug string) (PublicMenuView, error) {
	store, err := s.repos.Store.GetBySlug(ctx, strings.ToLower(strings.TrimSpace(slug)))
	if err != nil {
		return PublicMenuView{}, err
	}
	if err := s.requireOnlineMode(ctx, store.ID); err != nil {
		return PublicMenuView{}, err
	}
	if err := s.requireFeatureEnabled(ctx, store.ID); err != nil {
		return PublicMenuView{}, err
	}
	return s.buildMenuView(ctx, store.ID, "")
}

func (s *tableOrderService) buildMenuView(ctx context.Context, storeID uuid.UUID, tableLabel string) (PublicMenuView, error) {
	store, err := s.repos.Store.Get(ctx, storeID)
	if err != nil {
		return PublicMenuView{}, err
	}
	cats, err := s.repos.Category.List(ctx, storeID, domain.CategoryFilter{Page: 1, PerPage: 200})
	if err != nil {
		return PublicMenuView{}, err
	}
	activeOnly := true
	prods, err := s.repos.Product.List(ctx, storeID, domain.ProductFilter{
		Page:     1,
		PerPage:  500,
		IsActive: &activeOnly,
	})
	if err != nil {
		return PublicMenuView{}, err
	}
	return PublicMenuView{
		StoreName:  store.Name,
		StoreLogo:  store.LogoURL,
		Currency:   store.Currency,
		TableLabel: tableLabel,
		Categories: cats.Items,
		Products:   prods.Items,
	}, nil
}

func (s *tableOrderService) CreatePublicOrder(ctx context.Context, token string, in PublicOrderInput) (domain.TableOrder, error) {
	table, err := s.repos.DiningTable.GetByToken(ctx, strings.TrimSpace(token))
	if err != nil {
		return domain.TableOrder{}, err
	}
	if !table.IsActive {
		return domain.TableOrder{}, domain.ErrNotFound
	}
	if err := s.requireOnlineMode(ctx, table.StoreID); err != nil {
		return domain.TableOrder{}, err
	}
	if err := s.requireFeatureEnabled(ctx, table.StoreID); err != nil {
		return domain.TableOrder{}, err
	}
	if len(in.Items) == 0 {
		return domain.TableOrder{}, domain.NewValidation("order must contain at least one item",
			domain.FieldError{Field: "items", Message: "required"})
	}
	if len(in.Items) > 100 {
		return domain.TableOrder{}, domain.NewValidation("too many items in one order",
			domain.FieldError{Field: "items", Message: "maximum 100 lines"})
	}

	customerName := truncateRunes(strings.TrimSpace(in.CustomerName), 80)
	orderNote := truncateRunes(strings.TrimSpace(in.Note), 300)

	var created domain.TableOrder
	err = s.tx.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		orderID := uuid.NewV7()
		items := make([]domain.TableOrderItem, 0, len(in.Items))
		requestedByProduct := make(map[uuid.UUID]int, len(in.Items))
		shortfallIdx := make(map[uuid.UUID]int)
		var shortfalls []domain.StockShortfall
		var subtotal int64

		productIDs := make([]uuid.UUID, 0, len(in.Items))
		seenProduct := make(map[uuid.UUID]struct{}, len(in.Items))
		for _, line := range in.Items {
			if line.Qty <= 0 || line.Qty > 999 {
				return domain.NewValidation("item quantity must be between 1 and 999",
					domain.FieldError{Field: "items.qty", Message: "must be 1-999"})
			}
			if _, ok := seenProduct[line.ProductID]; !ok {
				seenProduct[line.ProductID] = struct{}{}
				productIDs = append(productIDs, line.ProductID)
			}
		}
		fetched, err := repos.Product.GetByIDs(ctx, table.StoreID, productIDs)
		if err != nil {
			return err
		}
		productsByID := make(map[uuid.UUID]domain.Product, len(fetched))
		for _, p := range fetched {
			productsByID[p.ID] = p
		}

		for _, line := range in.Items {
			prod, ok := productsByID[line.ProductID]
			if !ok {
				return domain.ErrNotFound
			}
			if !prod.IsActive {
				return &domain.InactiveProductError{
					ProductID:   prod.ID.String(),
					ProductName: prod.Name,
				}
			}
			requestedByProduct[prod.ID] += line.Qty
			if requestedByProduct[prod.ID] > prod.Stock {
				if idx, exists := shortfallIdx[prod.ID]; exists {
					shortfalls[idx].Requested = requestedByProduct[prod.ID]
				} else {
					shortfallIdx[prod.ID] = len(shortfalls)
					shortfalls = append(shortfalls, domain.StockShortfall{
						ProductID: prod.ID.String(),
						Name:      prod.Name,
						Requested: requestedByProduct[prod.ID],
						Available: prod.Stock,
					})
				}
			}
			note := truncateRunes(strings.TrimSpace(line.Note), 200)
			pid := prod.ID
			items = append(items, domain.TableOrderItem{
				ID:          uuid.NewV7(),
				StoreID:     table.StoreID,
				OrderID:     orderID,
				ProductID:   &pid,
				ProductCode: prod.Code,
				ProductName: prod.Name,
				Price:       prod.SellPrice, // Always recomputed server-side.
				Qty:         line.Qty,
				Note:        note,
			})
			subtotal += prod.SellPrice * int64(line.Qty)
		}
		if len(shortfalls) > 0 {
			return &domain.StockError{Items: shortfalls}
		}

		store, err := repos.Store.Get(ctx, table.StoreID)
		if err != nil {
			return err
		}
		localNow := s.now().In(store.Location())
		dayStart := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, store.Location())
		seq, err := repos.TableOrder.CountSince(ctx, table.StoreID, dayStart)
		if err != nil {
			return err
		}
		idStr := orderID.String()
		suffix := strings.ToUpper(idStr[len(idStr)-4:])
		orderNo := fmt.Sprintf("ORD-%03d-%s", seq+1, suffix)

		saved, err := repos.TableOrder.Create(ctx, domain.TableOrder{
			ID:           orderID,
			StoreID:      table.StoreID,
			TableID:      table.ID,
			TableLabel:   table.Label,
			OrderNo:      orderNo,
			Status:       domain.TableOrderPending,
			CustomerName: customerName,
			Note:         orderNote,
			Subtotal:     subtotal,
			Items:        items,
		})
		if err != nil {
			return err
		}
		created = saved
		return nil
	})
	if err != nil {
		return domain.TableOrder{}, err
	}
	s.broker.Publish(table.StoreID, TableOrderEvent{
		Type:   TableOrderEventCreated,
		ID:     created.ID,
		Status: created.Status,
	})
	return created, nil
}

func (s *tableOrderService) GetPublicOrder(ctx context.Context, id uuid.UUID) (domain.TableOrder, error) {
	return s.repos.TableOrder.GetPublic(ctx, id)
}
