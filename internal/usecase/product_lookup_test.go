package usecase

import (
	"context"
	"testing"
	"uuid"

	"github.com/stretchr/testify/require"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/repository"
)

type stubProductRepo struct {
	repository.ProductRepo
	getGlobalFn    func(ctx context.Context, barcode string) (domain.GlobalProduct, error)
	upsertGlobalFn func(ctx context.Context, p domain.GlobalProduct) error
}

func (s *stubProductRepo) GetGlobalByBarcode(ctx context.Context, barcode string) (domain.GlobalProduct, error) {
	return s.getGlobalFn(ctx, barcode)
}

func (s *stubProductRepo) UpsertGlobal(ctx context.Context, p domain.GlobalProduct) error {
	if s.upsertGlobalFn != nil {
		return s.upsertGlobalFn(ctx, p)
	}
	return nil
}

type stubStoreRepo struct {
	repository.StoreRepo
}

func (s *stubStoreRepo) Get(ctx context.Context, id uuid.UUID) (domain.Store, error) {
	return domain.Store{ID: id}, nil
}

type stubBarcodeLookup struct {
	fn func(ctx context.Context, barcode string) (string, string, bool, error)
}

func (s *stubBarcodeLookup) Lookup(ctx context.Context, barcode string) (string, string, bool, error) {
	return s.fn(ctx, barcode)
}

func TestLookupGlobal_ExternalFallbackAndCache(t *testing.T) {
	storeID := uuid.NewV7()
	actor := domain.Actor{StoreID: storeID, UserID: uuid.NewV7(), Role: domain.RoleOwner, IsSuperAdmin: true}

	t.Run("hits global cache without calling external lookup", func(t *testing.T) {
		extCalled := false
		repos := repository.Repository{
			Store: &stubStoreRepo{},
			Product: &stubProductRepo{
				getGlobalFn: func(ctx context.Context, barcode string) (domain.GlobalProduct, error) {
					return domain.GlobalProduct{Barcode: barcode, Name: "Cached Item"}, nil
				},
			},
		}
		svc := NewProductService(repos, nil, WithBarcodeLookup(&stubBarcodeLookup{
			fn: func(ctx context.Context, barcode string) (string, string, bool, error) {
				extCalled = true
				return "Other", "", true, nil
			},
		}))

		got, err := svc.LookupGlobal(context.Background(), actor, "8991234567890")
		require.NoError(t, err)
		require.Equal(t, "Cached Item", got.Name)
		require.False(t, extCalled)
	})

	t.Run("falls back to external lookup and upserts cache on miss", func(t *testing.T) {
		var cached domain.GlobalProduct
		repos := repository.Repository{
			Store: &stubStoreRepo{},
			Product: &stubProductRepo{
				getGlobalFn: func(ctx context.Context, barcode string) (domain.GlobalProduct, error) {
					return domain.GlobalProduct{}, domain.ErrNotFound
				},
				upsertGlobalFn: func(ctx context.Context, p domain.GlobalProduct) error {
					cached = p
					return nil
				},
			},
		}
		svc := NewProductService(repos, nil, WithBarcodeLookup(&stubBarcodeLookup{
			fn: func(ctx context.Context, barcode string) (string, string, bool, error) {
				return "Indomie Mi Goreng 85 g", "https://images.openfoodfacts.org/indomie.jpg", true, nil
			},
		}))

		got, err := svc.LookupGlobal(context.Background(), actor, "8991234567890")
		require.NoError(t, err)
		require.Equal(t, "8991234567890", got.Barcode)
		require.Equal(t, "Indomie Mi Goreng 85 g", got.Name)
		require.Equal(t, "https://images.openfoodfacts.org/indomie.jpg", got.ImageURL)
		require.Equal(t, got.Barcode, cached.Barcode)
		require.Equal(t, got.Name, cached.Name)
		require.Equal(t, got.ImageURL, cached.ImageURL)
	})

	t.Run("returns ErrNotFound when external lookup misses", func(t *testing.T) {
		repos := repository.Repository{
			Store: &stubStoreRepo{},
			Product: &stubProductRepo{
				getGlobalFn: func(ctx context.Context, barcode string) (domain.GlobalProduct, error) {
					return domain.GlobalProduct{}, domain.ErrNotFound
				},
			},
		}
		svc := NewProductService(repos, nil, WithBarcodeLookup(&stubBarcodeLookup{
			fn: func(ctx context.Context, barcode string) (string, string, bool, error) {
				return "", "", false, nil
			},
		}))

		_, err := svc.LookupGlobal(context.Background(), actor, "8991234567890")
		require.ErrorIs(t, err, domain.ErrNotFound)
	})
}

func TestValidateImageURL(t *testing.T) {
	require.NoError(t, validateImageURL(""))
	require.NoError(t, validateImageURL("products/abc.jpg"))
	require.NoError(t, validateImageURL("https://images.openfoodfacts.org/item.jpg"))
	require.Error(t, validateImageURL("javascript:alert(1)"))
	require.Error(t, validateImageURL("http://example.com/a.jpg"))
	require.Error(t, validateImageURL("../etc/passwd"))
}
