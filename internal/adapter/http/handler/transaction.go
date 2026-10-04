package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/adapter/http/dto"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/middleware"
	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
	"gitlab.com/pos-system3031735/server/internal/usecase"
)

// TxnHandler serves §9.7.
type TxnHandler struct {
	txn  usecase.TxnUsecase
	idem *usecase.IdempotencyGuard
}

// NewTxnHandler builds the handler.
func NewTxnHandler(txn usecase.TxnUsecase, idem *usecase.IdempotencyGuard) *TxnHandler {
	return &TxnHandler{txn: txn, idem: idem}
}

// Checkout handles POST /transactions/checkout. Requires Idempotency-Key (§6.1).
func (h *TxnHandler) Checkout(c *gin.Context) {
	ctx := c.Request.Context()

	var in dto.CheckoutRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}

	items := make([]domain.CheckoutItem, 0, len(in.Items))
	for _, item := range in.Items {
		items = append(items, domain.CheckoutItem{
			ProductID: item.ProductID, Qty: item.Qty, Price: item.Price,
		})
	}

	// The device clock is the device's claim, not a fact: it is parsed, then clamped against
	// the store's calendar (§6.5).
	var clientAt *time.Time
	if in.ClientCreatedAt != nil {
		if parsed, err := time.Parse(time.RFC3339, *in.ClientCreatedAt); err == nil {
			clientAt = &parsed
		}
	}

	// X-Device-Id is authoritative over the body (§8.7), because the header is set by the
	// terminal's own client and cannot be forgotten by a forgotten field.
	deviceID := in.DeviceID
	if header := c.GetHeader(httpx.HeaderDeviceID); header != "" {
		if id, err := uuid.Parse(header); err == nil {
			deviceID = &id
		}
	}

	actor := middleware.MustActor(c)
	key := c.GetHeader(httpx.HeaderIdempotency)

	outcome, err := h.idem.Do(ctx, usecase.Request{
		StoreID:  actor.StoreID,
		Endpoint: "POST /transactions/checkout",
		Key:      key,
		Body:     in,
	}, func(ctx context.Context) (int, any, error) {
		result, err := h.txn.Checkout(ctx, actor, h.idem, key, domain.CheckoutInput{
			Items:           items,
			DiscountType:    in.DiscountType,
			DiscountValue:   in.DiscountValue,
			CustomerID:      in.CustomerID,
			PaymentMethod:   in.PaymentMethod,
			PaidAmount:      in.PaidAmount,
			Note:            in.Note,
			ClientCreatedAt: clientAt,
			DeviceID:        deviceID,
			ClientID:        in.ID,
			OfflineSync:     in.OfflineSync,
		})
		if err != nil {
			return 0, nil, err
		}
		return http.StatusCreated, dto.TransactionFrom(result.Transaction), nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	writeOutcome(c, outcome)
}

// Get handles GET /transactions/:id.
func (h *TxnHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	txn, err := h.txn.Get(ctx, middleware.MustActor(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, dto.TransactionFrom(txn))
}

// Receipt handles GET /transactions/:id/receipt?format=json|html|pdf.
//
// §9.7: v1 serves json and html; pdf is explicitly not implemented and says so rather than
// returning a broken file.
func (h *TxnHandler) Receipt(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	format := c.DefaultQuery("format", "json")

	txn, err := h.txn.Receipt(ctx, middleware.MustActor(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	switch format {
	case "json":
		httpx.OK(c, dto.TransactionFrom(txn))
	case "html":
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(receiptHTML(txn)))
	case "pdf":
		c.JSON(http.StatusNotImplemented, gin.H{
			"code":    "NOT_IMPLEMENTED",
			"message": "PDF generation is deferred to v1.1; use format=html and print from the browser, or format=json",
		})
	default:
		httpx.Fail(c, domain.NewValidation("unsupported receipt format",
			domain.FieldError{Field: "format", Message: "must be json, html or pdf"}))
	}
}

// List handles GET /transactions with KEYSET pagination (§8.4).
func (h *TxnHandler) List(c *gin.Context) {
	f, err := txnFilterFrom(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page, err := h.txn.List(c.Request.Context(), middleware.MustActor(c), f)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, httpx.Envelope[dto.TransactionResponse]{
		Data: dto.TransactionsFrom(page.Items),
		Meta: httpx.Meta{HasMore: page.HasMore, NextCursor: page.NextCursor},
	})
}

// txnFilterFrom reads the shared query parameters. Export and List use the same filters so
// that what a manager sees on screen and what they download are the same set.
func txnFilterFrom(c *gin.Context) (domain.TxnFilter, error) {
	f := domain.TxnFilter{Limit: limitParam(c, 50)}

	if raw := c.Query("from"); raw != "" {
		d, err := time.Parse(time.DateOnly, raw)
		if err != nil {
			return f, dateError("from", raw)
		}
		f.From = &d
	}
	if raw := c.Query("to"); raw != "" {
		d, err := time.Parse(time.DateOnly, raw)
		if err != nil {
			return f, dateError("to", raw)
		}
		f.To = &d
	}
	if raw := c.Query("status"); raw != "" {
		switch raw {
		case domain.TxnPaid, domain.TxnVoided, domain.TxnRefunded, domain.TxnPartialRefund:
			f.Status = &raw
		default:
			return f, domain.NewValidation("invalid status",
				domain.FieldError{Field: "status", Message: raw})
		}
	}
	if raw := c.Query("paymentMethod"); raw != "" {
		if raw != domain.PaymentCash && raw != domain.PaymentQRIS {
			return f, domain.NewValidation("invalid payment method",
				domain.FieldError{Field: "paymentMethod", Message: "must be cash or qris"})
		}
		f.PaymentMethod = &raw
	}
	if raw := c.Query("invoice"); raw != "" {
		f.Invoice = &raw
	}
	if raw := c.Query("customerId"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return f, uuidError("customerId", raw)
		}
		f.CustomerID = &id
	}
	if raw := c.Query("cashierId"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return f, uuidError("cashierId", raw)
		}
		f.CashierID = &id
	}

	// The cursor is opaque to the client: it packs (business_date, id) so the keyset predicate
	// is exactly the sort order.
	if raw := c.Query("cursor"); raw != "" {
		date, id, err := decodeTxnCursor(raw)
		if err != nil {
			return f, err
		}
		f.CursorDate = &date
		f.CursorID = &id
	}
	return f, nil
}

// Export handles GET /transactions/export?format=xlsx|csv.
//
// The route is registered BEFORE /transactions/:id because gin would otherwise try to parse
// "export" as a uuid and answer 400 for a perfectly good export request.
func (h *TxnHandler) Export(c *gin.Context) {
	ctx := c.Request.Context()

	format := usecase.ExportFormat(c.Query("format"))
	if format != usecase.FormatXLSX && format != usecase.FormatCSV {
		httpx.Fail(c, domain.NewValidation("unsupported export format",
			domain.FieldError{Field: "format", Message: "must be xlsx or csv"}))
		return
	}

	f, err := txnFilterFrom(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	data, contentType, err := h.txn.ExportTxnBytes(ctx, middleware.MustActor(c), f, format)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.download(c, contentType, "transaksi."+string(format), data)
}

// Void handles POST /transactions/:id/void. Requires Idempotency-Key.
func (h *TxnHandler) Void(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.VoidRequest
	// A void with no body is legal.
	if err := c.ShouldBindJSON(&in); err != nil {
		in = dto.VoidRequest{}
	}

	actor := middleware.MustActor(c)
	key := c.GetHeader(httpx.HeaderIdempotency)

	outcome, err := h.idem.Do(ctx, usecase.Request{
		StoreID:  actor.StoreID,
		Endpoint: "POST /transactions/{id}/void",
		Key:      key,
		Body:     map[string]any{"transactionId": id.String(), "reason": in.Reason},
	}, func(ctx context.Context) (int, any, error) {
		txn, err := h.txn.Void(ctx, actor, h.idem, key, id, in.Reason)
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, dto.TransactionFrom(txn), nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	writeOutcome(c, outcome)
}

// Refund handles POST /transactions/:id/refund. Requires Idempotency-Key.
func (h *TxnHandler) Refund(c *gin.Context) {
	ctx := c.Request.Context()

	id, ok := pathUUID(c, "id")
	if !ok {
		return
	}
	var in dto.RefundRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, bindError(err))
		return
	}

	lines := make([]domain.RefundLine, 0, len(in.Items))
	for _, item := range in.Items {
		lines = append(lines, domain.RefundLine{ItemID: item.ItemID, Qty: item.Qty})
	}

	actor := middleware.MustActor(c)
	key := c.GetHeader(httpx.HeaderIdempotency)

	outcome, err := h.idem.Do(ctx, usecase.Request{
		StoreID:  actor.StoreID,
		Endpoint: "POST /transactions/{id}/refund",
		Key:      key,
		Body:     map[string]any{"transactionId": id.String(), "reason": in.Reason, "items": in.Items},
	}, func(ctx context.Context) (int, any, error) {
		txn, err := h.txn.Refund(ctx, actor, h.idem, key, domain.RefundInput{
			TxnID:  id,
			Items:  lines,
			Reason: in.Reason,
		})
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, dto.TransactionFrom(txn), nil
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	writeOutcome(c, outcome)
}

func writeOutcome(c *gin.Context, outcome usecase.Outcome) {
	if outcome.Replayed {
		c.Header(httpx.HeaderIdemReplayed, "true")
	}
	c.Data(outcome.Status, "application/json; charset=utf-8", outcome.Body)
}

func dateError(field, value string) error {
	return domain.NewValidation("invalid "+field,
		domain.FieldError{Field: field, Message: strconv.Quote(value) + " is not a valid date"})
}

// uuidError reports a malformed id. The field name is echoed so the frontend can highlight
// the offending input rather than showing a generic toast.
func uuidError(field, value string) error {
	return domain.NewValidation("invalid "+field,
		domain.FieldError{Field: field, Message: strconv.Quote(value) + " is not a uuid"})
}

// download writes a file response with an attachment disposition.
func (h *TxnHandler) download(c *gin.Context, contentType, filename string, data []byte) {
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, filename))
	c.Data(http.StatusOK, contentType, data)
}

// decodeTxnCursor unpacks the opaque keyset cursor. The codec lives in domain so the
// repository that writes Page.NextCursor and this reader cannot drift apart.
func decodeTxnCursor(raw string) (time.Time, uuid.UUID, error) {
	return domain.DecodeCursor(raw)
}

// receiptHTML is a minimal print-optimised page. §3 defers server-side PDF generation, so
// this exists to give a thermal printer something that needs no JavaScript.
func receiptHTML(txn domain.Transaction) string {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="id"><head><meta charset="utf-8">`)
	b.WriteString(`<title>` + htmlEscape(txn.InvoiceNo) + `</title>`)
	b.WriteString(`<style>body{font-family:monospace;width:76mm;margin:0 auto;padding:4mm;`)
	b.WriteString(`font-size:12px}h1{font-size:14px;text-align:center}table{width:100%;border-collapse:collapse}`)
	b.WriteString(`td,th{text-align:left;padding:1px 0}th{font-weight:600}hr{border:0;border-top:1px dashed #000}`)
	b.WriteString(`.r{text-align:right}</style></head><body>`)

	b.WriteString(`<h1>STRUK</h1>`)
	b.WriteString(`<div>` + htmlEscape(txn.InvoiceNo) + `</div>`)
	b.WriteString(`<div>` + htmlEscape(txn.BusinessDate.Format(time.DateOnly)) + `</div>`)
	b.WriteString(`<div>Kasir: ` + htmlEscape(txn.CashierName) + `</div><hr>`)

	b.WriteString(`<table>`)
	for _, item := range txn.Items {
		b.WriteString(`<tr><td colspan="2">` + htmlEscape(item.ProductName) + `</td></tr>`)
		b.WriteString(`<tr><td class="r">` +
			strconv.Itoa(item.Qty) + " x " + formatIDR(item.Price) + `</td>`)
		b.WriteString(`<td class="r">` + formatIDR(item.LineTotal) + `</td></tr>`)
	}
	b.WriteString(`</table><hr>`)

	if txn.DiscountAmount > 0 {
		b.WriteString(`<div>Diskon: -` + formatIDR(txn.DiscountAmount) + `</div>`)
	}
	if txn.TaxAmount > 0 {
		b.WriteString(`<div>PPN: ` + formatIDR(txn.TaxAmount) + `</div>`)
	}
	b.WriteString(`<div><strong>Total: ` + formatIDR(txn.Total) + `</strong></div>`)
	b.WriteString(`<div>Tunai: ` + formatIDR(txn.PaidAmount) + `</div>`)
	if txn.ChangeAmount > 0 {
		b.WriteString(`<div>Kembali: ` + formatIDR(txn.ChangeAmount) + `</div>`)
	}
	b.WriteString(`<div>Metode: ` + strings.ToUpper(txn.PaymentMethod) + `</div><hr>`)
	b.WriteString(`<div style="text-align:center">Terima kasih</div>`)
	b.WriteString(`</body></html>`)
	return b.String()
}

func formatIDR(v int64) string {
	// Thousands separated with dots, matching id-ID, without pulling in a locale library.
	s := strconv.FormatInt(v, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := strings.Join(parts, ".")
	if neg {
		out = "-" + out
	}
	return "Rp " + out
}

func htmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	return r.Replace(s)
}
