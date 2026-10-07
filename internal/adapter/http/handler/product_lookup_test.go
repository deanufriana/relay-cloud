package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/handler"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

type mockProductUsecase struct {
	usecase.ProductUsecase
	lookupFn func(ctx context.Context, actor domain.Actor, barcode string) (domain.GlobalProduct, error)
}

func (m *mockProductUsecase) LookupGlobal(ctx context.Context, actor domain.Actor, barcode string) (domain.GlobalProduct, error) {
	if m.lookupFn != nil {
		return m.lookupFn(ctx, actor, barcode)
	}
	return domain.GlobalProduct{}, domain.ErrNotFound
}

func TestProductHandler_LookupGlobal(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("returns 400 when barcode is missing or empty", func(t *testing.T) {
		h := handler.NewProductHandler(&mockProductUsecase{}, nil, nil, 10<<20, 100)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/products/lookup?barcode=", nil)
		c.Set("actor", domain.Actor{StoreID: uuid.Must(uuid.NewV7()), UserID: uuid.Must(uuid.NewV7())})

		h.LookupGlobal(c)

		require.Equal(t, http.StatusBadRequest, w.Code)
	})


	t.Run("returns 404 when product is not found in global catalog", func(t *testing.T) {
		mockUC := &mockProductUsecase{
			lookupFn: func(ctx context.Context, actor domain.Actor, barcode string) (domain.GlobalProduct, error) {
				return domain.GlobalProduct{}, domain.ErrNotFound
			},
		}
		h := handler.NewProductHandler(mockUC, nil, nil, 10<<20, 100)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/products/lookup?barcode=8991234567890", nil)
		c.Set("actor", domain.Actor{StoreID: uuid.Must(uuid.NewV7()), UserID: uuid.Must(uuid.NewV7())})

		h.LookupGlobal(c)

		require.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("returns 200 with product details when found", func(t *testing.T) {
		mockUC := &mockProductUsecase{
			lookupFn: func(ctx context.Context, actor domain.Actor, barcode string) (domain.GlobalProduct, error) {
				return domain.GlobalProduct{
					Barcode:   barcode,
					Name:      "Indomie Goreng 85g",
					Code:      "MIE-001",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
				}, nil
			},
		}
		h := handler.NewProductHandler(mockUC, nil, nil, 10<<20, 100)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/products/lookup?barcode=8991234567890", nil)
		c.Set("actor", domain.Actor{StoreID: uuid.Must(uuid.NewV7()), UserID: uuid.Must(uuid.NewV7())})

		h.LookupGlobal(c)

		require.Equal(t, http.StatusOK, w.Code)
		var res dto.GlobalProductResponse
		err := json.Unmarshal(w.Body.Bytes(), &res)
		require.NoError(t, err)
		require.Equal(t, "8991234567890", res.Barcode)
		require.Equal(t, "Indomie Goreng 85g", res.Name)
		require.Equal(t, "MIE-001", res.Code)
	})
}
