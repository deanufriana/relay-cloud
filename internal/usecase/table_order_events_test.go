package usecase

import (
	"testing"
	"time"
	"uuid"
)

func TestInMemoryTableOrderBroker_StoreIsolationAndCleanup(t *testing.T) {
	broker := NewTableOrderEventBroker()
	storeA := uuid.NewV7()
	storeB := uuid.NewV7()

	chA, unsubA := broker.Subscribe(storeA)
	defer unsubA()
	chB, unsubB := broker.Subscribe(storeB)
	defer unsubB()

	want := TableOrderEvent{
		Type:   TableOrderEventCreated,
		ID:     uuid.NewV7(),
		Status: "pending",
	}
	broker.Publish(storeA, want)

	select {
	case got := <-chA:
		if got != want {
			t.Fatalf("storeA got %+v, want %+v", got, want)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for storeA event")
	}

	select {
	case got := <-chB:
		t.Fatalf("storeB unexpectedly received %+v", got)
	default:
	}

	// Unsubscribe closes channel and is idempotent.
	unsubA()
	unsubA()
	if _, ok := <-chA; ok {
		t.Fatal("expected storeA channel to be closed after unsubscribe")
	}
}

func TestInMemoryTableOrderBroker_NonBlockingOnFullBuffer(t *testing.T) {
	broker := NewTableOrderEventBroker()
	storeID := uuid.NewV7()

	ch, unsub := broker.Subscribe(storeID)
	defer unsub()

	for range 32 {
		broker.Publish(storeID, TableOrderEvent{
			Type:   TableOrderEventCreated,
			ID:     uuid.NewV7(),
			Status: "pending",
		})
	}

	if got := len(ch); got != 16 {
		t.Fatalf("buffered events = %d, want 16", got)
	}
}

func TestInMemoryTableOrderBroker_CloseAll(t *testing.T) {
	broker := NewTableOrderEventBroker()
	storeID := uuid.NewV7()

	ch, _ := broker.Subscribe(storeID)
	broker.CloseAll()

	if _, ok := <-ch; ok {
		t.Fatal("expected channel to be closed after CloseAll")
	}

	// Subscribing after CloseAll returns an already-closed channel.
	ch2, unsub2 := broker.Subscribe(storeID)
	defer unsub2()
	if _, ok := <-ch2; ok {
		t.Fatal("expected post-close channel to be closed")
	}
}
