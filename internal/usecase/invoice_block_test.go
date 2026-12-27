package usecase

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type fakeBlockStoreRepo struct {
	repository.StoreRepo
	store domain.Store
}

func (f *fakeBlockStoreRepo) Get(_ context.Context, _ uuid.UUID) (domain.Store, error) {
	return f.store, nil
}

type fakeBlockDeviceRepo struct {
	repository.DeviceRepo
	device domain.Device
}

func (f *fakeBlockDeviceRepo) Get(_ context.Context, storeID, id uuid.UUID) (domain.Device, error) {
	if f.device.StoreID == storeID && f.device.ID == id {
		return f.device, nil
	}
	return domain.Device{}, domain.ErrNotFound
}

type fakeBlockTxnRepo struct {
	repository.TxnRepo
	lastNumber int64
}

func (f *fakeBlockTxnRepo) AllocateInvoiceBlock(_ context.Context, _ uuid.UUID, _, _ string, count int) (int64, error) {
	f.lastNumber += int64(count)
	return f.lastNumber, nil
}

type fakeNumberBlockRepo struct {
	blocks        map[uuid.UUID]domain.NumberBlock
	reclaimedTo   *int64
	reclaimExpect *int64
}

func (f *fakeNumberBlockRepo) Create(_ context.Context, b domain.NumberBlock) (domain.NumberBlock, error) {
	if f.blocks == nil {
		f.blocks = map[uuid.UUID]domain.NumberBlock{}
	}
	f.blocks[b.ID] = b
	return b, nil
}

func (f *fakeNumberBlockRepo) Get(_ context.Context, storeID, id uuid.UUID) (domain.NumberBlock, error) {
	b, ok := f.blocks[id]
	if !ok || b.StoreID != storeID {
		return domain.NumberBlock{}, domain.ErrNotFound
	}
	return b, nil
}

func (f *fakeNumberBlockRepo) GetForUpdate(ctx context.Context, storeID, id uuid.UUID) (domain.NumberBlock, error) {
	return f.Get(ctx, storeID, id)
}

func (f *fakeNumberBlockRepo) Commit(_ context.Context, storeID, id uuid.UUID, usedCount int64) (domain.NumberBlock, error) {
	b, ok := f.blocks[id]
	if !ok || b.StoreID != storeID || b.CommittedAt != nil {
		return domain.NumberBlock{}, domain.ErrNotFound
	}
	now := time.Now().UTC()
	b.UsedCount = usedCount
	b.CommittedAt = &now
	f.blocks[id] = b
	return b, nil
}

func (f *fakeNumberBlockRepo) ReclaimTail(_ context.Context, _ uuid.UUID, _, _ string, newLast, expectedLast int64) error {
	f.reclaimedTo = &newLast
	f.reclaimExpect = &expectedLast
	return nil
}

type fakeBlockTx struct {
	repos repository.Repository
}

func (t *fakeBlockTx) InTx(ctx context.Context, fn func(ctx context.Context, repos repository.Repository) error) error {
	return fn(ctx, t.repos)
}

func newInvoiceBlockTestEnv() (*invoiceBlockService, *fakeNumberBlockRepo, *fakeBlockTxnRepo, domain.Actor, uuid.UUID) {
	storeID := uuid.NewV7()
	deviceID := uuid.NewV7()
	blockRepo := &fakeNumberBlockRepo{blocks: map[uuid.UUID]domain.NumberBlock{}}
	txnRepo := &fakeBlockTxnRepo{}
	repos := repository.Repository{
		Store:       &fakeBlockStoreRepo{store: domain.Store{ID: storeID, Timezone: "Asia/Jakarta", InvoiceFormat: "INV-{YYYYMM}-{seq:4}"}},
		Device:      &fakeBlockDeviceRepo{device: domain.Device{ID: deviceID, StoreID: storeID}},
		Txn:         txnRepo,
		NumberBlock: blockRepo,
	}
	svc := NewInvoiceBlockService(repos, &fakeBlockTx{repos: repos})
	actor := domain.Actor{UserID: uuid.NewV7(), StoreID: storeID, Role: domain.RoleKasir}
	return svc, blockRepo, txnRepo, actor, deviceID
}

func TestInvoiceBlockAllocateDefaultAndRangeValidation(t *testing.T) {
	svc, _, _, actor, deviceID := newInvoiceBlockTestEnv()

	for _, bad := range []int{50, 5001, -1} {
		_, err := svc.Allocate(context.Background(), actor, AllocateInvoiceBlockInput{
			DeviceID: deviceID,
			Count:    bad,
		})
		if _, ok := errors.AsType[*domain.ValidationError](err); !ok {
			t.Fatalf("count=%d: expected ValidationError, got %T (%v)", bad, err, err)
		}
	}

	b1, err := svc.Allocate(context.Background(), actor, AllocateInvoiceBlockInput{DeviceID: deviceID})
	if err != nil {
		t.Fatalf("allocate default: %v", err)
	}
	if b1.BlockSize != DefaultInvoiceBlockSize || b1.StartNo != 1 || b1.EndNo != 1000 {
		t.Fatalf("unexpected first block: %+v", b1)
	}

	b2, err := svc.Allocate(context.Background(), actor, AllocateInvoiceBlockInput{DeviceID: deviceID, Count: 250})
	if err != nil {
		t.Fatalf("allocate 250: %v", err)
	}
	if b2.StartNo != 1001 || b2.EndNo != 1250 || b2.BlockSize != 250 {
		t.Fatalf("unexpected second block: %+v", b2)
	}
}

func TestInvoiceBlockCommitReclaimAndIdempotency(t *testing.T) {
	svc, blockRepo, _, actor, deviceID := newInvoiceBlockTestEnv()

	b, err := svc.Allocate(context.Background(), actor, AllocateInvoiceBlockInput{
		DeviceID: deviceID,
		Count:    200,
	})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}

	// Reject used > blockSize.
	if _, err := svc.Commit(context.Background(), actor, b.ID, 201); err == nil {
		t.Fatal("expected validation error for used > blockSize")
	}

	committed, err := svc.Commit(context.Background(), actor, b.ID, 17)
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
	if committed.UsedCount != 17 || committed.CommittedAt == nil {
		t.Fatalf("unexpected committed block: %+v", committed)
	}
	if blockRepo.reclaimedTo == nil || *blockRepo.reclaimedTo != 17 || *blockRepo.reclaimExpect != 200 {
		t.Fatalf("expected reclaim to 17 from 200, got to=%v expect=%v", blockRepo.reclaimedTo, blockRepo.reclaimExpect)
	}

	// Idempotent re-commit with the same used count.
	again, err := svc.Commit(context.Background(), actor, b.ID, 17)
	if err != nil {
		t.Fatalf("idempotent commit: %v", err)
	}
	if again.UsedCount != 17 {
		t.Fatalf("expected UsedCount=17, got %d", again.UsedCount)
	}

	// Mismatched re-commit returns 409 StateConflictError.
	_, err = svc.Commit(context.Background(), actor, b.ID, 25)
	if _, ok := errors.AsType[*domain.StateConflictError](err); !ok {
		t.Fatalf("expected StateConflictError, got %T (%v)", err, err)
	}
}
