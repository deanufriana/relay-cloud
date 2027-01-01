package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/gin-gonic/gin"

	"tunaique-cloud/internal/domain"
	"tunaique-cloud/internal/platform/httpx"
	"tunaique-cloud/internal/usecase"
)

type stubTableOrderUsecase struct {
	usecase.TableOrderUsecase
	broker     usecase.TableOrderEventBroker
	subscribed chan struct{}
}

func (s *stubTableOrderUsecase) SubscribeOrders(_ context.Context, actor domain.Actor) (<-chan usecase.TableOrderEvent, func(), error) {
	ch, unsub := s.broker.Subscribe(actor.StoreID)
	close(s.subscribed)
	return ch, unsub, nil
}

func TestTableOrderHandler_StreamOrders(t *testing.T) {
	gin.SetMode(gin.TestMode)

	broker := usecase.NewTableOrderEventBroker()
	storeID := uuid.NewV7()
	orderID := uuid.NewV7()
	subscribed := make(chan struct{})

	h := NewTableOrderHandler(&stubTableOrderUsecase{broker: broker, subscribed: subscribed}, nil)
	r := gin.New()
	r.GET("/table-orders/stream", func(c *gin.Context) {
		c.Set(httpx.CtxActor, domain.Actor{StoreID: storeID, Role: domain.RoleKasir})
		h.StreamOrders(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/table-orders/stream", nil)
	w := httptest.NewRecorder()

	done := make(chan struct{})
	go func() {
		defer close(done)
		r.ServeHTTP(w, req)
	}()

	<-subscribed
	broker.Publish(storeID, usecase.TableOrderEvent{
		Type:   usecase.TableOrderEventCreated,
		ID:     orderID,
		Status: domain.TableOrderPending,
	})
	// Closing the broker after Publish lets StreamOrders drain the buffered event and exit cleanly.
	broker.CloseAll()
	<-done

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("Content-Type = %q, want text/event-stream", got)
	}
	if got := w.Header().Get("X-Accel-Buffering"); got != "no" {
		t.Fatalf("X-Accel-Buffering = %q, want no", got)
	}
	body := w.Body.String()
	if !strings.Contains(body, ": connected\n\n") {
		t.Fatalf("missing initial connected comment in %q", body)
	}
	if !strings.Contains(body, "event: table_order.created\ndata: ") || !strings.Contains(body, orderID.String()) {
		t.Fatalf("missing SSE event frame for %s in %q", orderID, body)
	}
}
