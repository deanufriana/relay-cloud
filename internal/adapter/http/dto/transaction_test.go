package dto_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/domain"
)

func TestTransactionFrom_ItemsSold(t *testing.T) {
	txn := domain.Transaction{
		ID:           uuid.Must(uuid.NewV7()),
		StoreID:      uuid.Must(uuid.NewV7()),
		InvoiceNo:    "INV-001",
		CashierID:    uuid.Must(uuid.NewV7()),
		CashierName:  "Cashier 1",
		BusinessDate: time.Now().UTC(),
		CreatedAt:    time.Now().UTC(),
		ItemsSold:    5,
	}

	resp := dto.TransactionFrom(txn)
	require.Equal(t, int64(5), resp.ItemsSold)

	raw, err := json.Marshal(resp)
	require.NoError(t, err)

	var payload map[string]any
	err = json.Unmarshal(raw, &payload)
	require.NoError(t, err)

	require.Equal(t, float64(5), payload["itemsSold"])
}
