//go:build integration

package integration

import (
	"net/http"
	"testing"
)

func TestInvoiceBlockAllocateAndCommit(t *testing.T) {
	e := newTxnEnv(t)

	status, dev := e.h.do(http.MethodPost, "/api/v1/sync/devices/register", e.token, map[string]any{
		"name":     "Kasir Offline",
		"platform": "desktop",
	})
	if status != http.StatusCreated {
		t.Fatalf("register device = %d: %v", status, dev)
	}
	deviceID, _ := dev["deviceId"].(string)

	status, block := e.h.do(http.MethodPost, "/api/v1/sync/invoice-blocks", e.token, map[string]any{
		"deviceId": deviceID,
		"count":    200,
	})
	if status != http.StatusCreated {
		t.Fatalf("allocate block = %d: %v", status, block)
	}
	blockID, _ := block["id"].(string)
	assertFields(t, "allocated block", block, map[string]float64{
		"startNo":   1,
		"endNo":     200,
		"blockSize": 200,
	})

	// Commit 17 used -> tail reclaimed to 17.
	status, committed := e.h.do(http.MethodPost, "/api/v1/sync/invoice-blocks/"+blockID+"/commit", e.token, map[string]any{
		"used": 17,
	})
	if status != http.StatusOK {
		t.Fatalf("commit block = %d: %v", status, committed)
	}
	assertFields(t, "committed block", committed, map[string]float64{"usedCount": 17})

	// Next block starts at 18, proving tail reclaim worked.
	status, nextBlock := e.h.do(http.MethodPost, "/api/v1/sync/invoice-blocks", e.token, map[string]any{
		"deviceId": deviceID,
		"count":    100,
	})
	if status != http.StatusCreated {
		t.Fatalf("allocate second block = %d: %v", status, nextBlock)
	}
	assertFields(t, "second block", nextBlock, map[string]float64{"startNo": 18, "endNo": 117})

	// Idempotent re-commit succeeds with 200.
	if status, again := e.h.do(http.MethodPost, "/api/v1/sync/invoice-blocks/"+blockID+"/commit", e.token, map[string]any{
		"used": 17,
	}); status != http.StatusOK {
		t.Fatalf("idempotent commit = %d: %v", status, again)
	}

	// Mismatched re-commit returns 409.
	if status, conflict := e.h.do(http.MethodPost, "/api/v1/sync/invoice-blocks/"+blockID+"/commit", e.token, map[string]any{
		"used": 25,
	}); status != http.StatusConflict {
		t.Fatalf("mismatched commit = %d (want 409): %v", status, conflict)
	}
}
