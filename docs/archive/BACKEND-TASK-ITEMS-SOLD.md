# Backend Task: Expose `itemsSold` on `GET /transactions`

## 1. Overview
In the cashier desktop app (`/riwayat` view), the **Item** column currently displays `"-"` instead of the total number of items sold for transactions loaded from the server.

The PostgreSQL query in the backend repository already calculates this aggregate:
```sql
-- db/queries/transaction.sql:104
(SELECT COALESCE(sum(ti.qty), 0) FROM transaction_items ti WHERE ti.transaction_id = t.id) AS items_sold
```
However, the mapped Go Domain model and the HTTP Response DTO drop this field before returning JSON to the client.

---

## 2. Target API Specification

### Endpoint
`GET /api/v1/transactions`

### Expected JSON Response
Each transaction in the `data` array should include `itemsSold` (integer representing total items / `Σ qty`):

```json
{
  "data": [
    {
      "id": "e67b2d5a-5264-4bf8-a00d-5872166a0d42",
      "invoiceNo": "INV-202610-0042",
      "storeId": "8b51d8d3-524f-4d32-b7e1-fb6d2269a0d1",
      "customerId": "",
      "customerName": "",
      "cashierId": "0981e42a-fb02-4f92-9dc4-839e557f920d",
      "cashierName": "Budi",
      "subtotal": 45000,
      "discountType": "",
      "discountValue": 0,
      "discountAmount": 0,
      "taxRate": "0.1100",
      "taxAmount": 4950,
      "roundingDiscount": 0,
      "total": 49950,
      "paidAmount": 50000,
      "changeAmount": 50,
      "paymentMethod": "CASH",
      "status": "paid",
      "note": "",
      "businessDate": "2026-10-07",
      "isSyncedOffline": false,
      "createdAt": "2026-10-07T10:15:30Z",
      "itemsSold": 3
    }
  ],
  "meta": {
    "nextCursor": "...",
    "hasMore": false
  }
}
```

### Field Definition
| Field | Type | Description |
| :--- | :--- | :--- |
| `itemsSold` | `integer` (int64) | Sum of item quantities (`Σ qty`) in the transaction (non-voided). Defaults to `0` if empty. |

---

## 3. Step-by-Step Implementation in `server/`

### Step 1: Update Domain Model
**File:** `internal/domain/transaction.go`
Add `ItemsSold int64` to `type Transaction struct`:

```go
type Transaction struct {
	ID               uuid.UUID
	StoreID          uuid.UUID
	InvoiceNo        string
	// ... existing fields ...
	IsSyncedOffline  bool
	ItemsSold        int64 // Aggregate quantity of items sold
	Items            []TransactionItem
	Adjustments      []TransactionAdjustment
}
```

### Step 2: Connect DB Row Mapping to Domain
**File:** `internal/adapter/postgres/transaction_map.go`
In `transactionListFrom(row dbgen.ListTransactionsRow) domain.Transaction`:

```go
func transactionListFrom(row dbgen.ListTransactionsRow) domain.Transaction {
	return domain.Transaction{
		ID:               mustUUID(row.ID),
		StoreID:          mustUUID(row.StoreID),
		InvoiceNo:        row.InvoiceNo,
		// ... existing fields ...
		IsSyncedOffline:  row.IsSyncedOffline,
		ItemsSold:        row.ItemsSold, // <-- Map from dbgen query result
	}
}
```

### Step 3: Add `itemsSold` to HTTP Response DTO
**File:** `internal/adapter/http/dto/transaction.go`
Add `ItemsSold int64` to `type TransactionResponse struct`:

```go
type TransactionResponse struct {
	ID           string `json:"id"`
	InvoiceNo    string `json:"invoiceNo"`
	StoreID      string `json:"storeId"`
	CustomerID   string `json:"customerId"`
	CustomerName string `json:"customerName"`
	CashierID    string `json:"cashierId"`
	CashierName  string `json:"cashierName"`
	DeviceID     string `json:"deviceId,omitempty"`

	Subtotal         int64  `json:"subtotal"`
	DiscountType     string `json:"discountType"`
	DiscountValue    int64  `json:"discountValue"`
	DiscountAmount   int64  `json:"discountAmount"`
	TaxRate          string `json:"taxRate"`
	TaxAmount        int64  `json:"taxAmount"`
	RoundingDiscount int64  `json:"roundingDiscount"`
	Total            int64  `json:"total"`
	PaidAmount       int64  `json:"paidAmount"`
	ChangeAmount     int64  `json:"changeAmount"`
	PaymentMethod    string `json:"paymentMethod"`
	Status           string `json:"status"`
	Note             string `json:"note"`

	BusinessDate    string `json:"businessDate"`
	IsSyncedOffline bool   `json:"isSyncedOffline"`
	SyncWarning     string `json:"syncWarning,omitempty"`
	CreatedAt       string `json:"createdAt"`

	ItemsSold int64 `json:"itemsSold"` // <-- Total quantity of items sold

	Items       []TransactionItemResponse       `json:"items,omitempty"`
	Adjustments []TransactionAdjustmentResponse `json:"adjustments,omitempty"`
}
```

### Step 4: Map Field in Presenter / Handler
**File:** `internal/adapter/http/dto/transaction.go` (or `internal/adapter/http/handler/transaction.go` wherever `TransactionResponse` is constructed):

Ensure `ItemsSold: t.ItemsSold` is populated when creating `TransactionResponse` from `domain.Transaction`:
```go
res := TransactionResponse{
	// ... existing fields ...
	ItemsSold: t.ItemsSold,
}
```

---

## 4. Frontend Status
The frontend client (`casier-app`) is **already updated** and ready to receive this field immediately:
- Interface `Transaction` in `src/types/api.ts` includes `itemsSold?: number`.
- `HistoryView` and `HistoryTable` will automatically display the number in the **Item** column as soon as the server sends it.
- Backward compatibility: If the server response lacks `itemsSold`, the frontend gracefully falls back to `"-"`.
