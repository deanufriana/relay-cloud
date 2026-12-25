package httpx

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// Meta is the pagination block of the success envelope (§8.1). Keyset responses leave
// the offset fields at zero and fill cursor/hasMore instead (§8.4).
//
// total and totalPages are always present, including at zero. `omitempty` on them meant an empty
// result omitted `total`, so a client could not tell "no matches" from "a server that forgot to
// count" — and the admin directory, whose most common response is a search that matched nothing,
// is exactly where that ambiguity hurts. An absent cursor or a false hasMore is genuinely an
// absence, so those keep their omitempty.
type Meta struct {
	Page       int    `json:"page"`
	PerPage    int    `json:"perPage"`
	Total      int64  `json:"total"`
	TotalPages int    `json:"totalPages"`
	HasMore    bool   `json:"hasMore,omitempty"`
	NextCursor string `json:"nextCursor,omitempty"`
}

// Envelope wraps a collection.
type Envelope[T any] struct {
	Data []T  `json:"data"`
	Meta Meta `json:"meta"`
}

// CursorEnvelope wraps a keyset collection. It is deliberately not Envelope: `meta` is the
// offset block, and reporting page 0 of total 0 on a cursor endpoint reads as "no results" to a
// client that knows better.
type CursorEnvelope[T any] struct {
	Data       []T    `json:"data"`
	NextCursor string `json:"nextCursor,omitempty"`
}

// OK writes a bare single resource (§8.1: single resources are returned bare).
func OK[T any](c *gin.Context, body T) { c.JSON(http.StatusOK, body) }

// Created writes 201 with a bare body.
func Created[T any](c *gin.Context, body T) { c.JSON(http.StatusCreated, body) }

// List writes a collection with offset meta.
func List[T any](c *gin.Context, page domain.Page[T]) {
	c.JSON(http.StatusOK, Envelope[T]{
		Data: page.Items,
		Meta: Meta{
			Page: page.Page, PerPage: page.PerPage,
			Total: page.Total, TotalPages: page.TotalPages,
		},
	})
}

// ListCursor writes a collection with keyset meta.
func ListCursor[T any](c *gin.Context, page domain.Page[T]) {
	c.JSON(http.StatusOK, Envelope[T]{
		Data: page.Items,
		Meta: Meta{HasMore: page.HasMore, NextCursor: page.NextCursor},
	})
}

// PageQuery is the parsed offset pagination input (§8.4).
type PageQuery struct {
	Page    int
	PerPage int
}

// ParsePage reads ?page= and ?perPage=, clamping perPage to maxPerPage.
func ParsePage(c *gin.Context, maxPerPage int) PageQuery {
	page := atoiDefault(c.Query("page"), 1)
	perPage := atoiDefault(c.Query("perPage"), 20)
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if maxPerPage > 0 && perPage > maxPerPage {
		perPage = maxPerPage
	}
	return PageQuery{Page: page, PerPage: perPage}
}

// Cursor is the decoded keyset position: an opaque base64url token carrying the sort
// key of the last row seen.
type Cursor struct {
	Date time.Time
	ID   string
}

// EncodeCursor packs (date, id) into an opaque token.
func EncodeCursor(c Cursor) string {
	if c.Date.IsZero() && c.ID == "" {
		return ""
	}
	payload := c.Date.UTC().Format(time.RFC3339Nano) + "|" + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(payload))
}

// DecodeCursor parses a token produced by EncodeCursor.
func DecodeCursor(raw string) (Cursor, error) {
	if strings.TrimSpace(raw) == "" {
		return Cursor{}, nil
	}
	blob, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return Cursor{}, domain.NewValidation("invalid cursor",
			domain.FieldError{Field: "cursor", Message: "malformed"})
	}
	parts := strings.SplitN(string(blob), "|", 2)
	if len(parts) != 2 {
		return Cursor{}, domain.NewValidation("invalid cursor",
			domain.FieldError{Field: "cursor", Message: "malformed"})
	}
	d, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return Cursor{}, domain.NewValidation("invalid cursor",
			domain.FieldError{Field: "cursor", Message: "malformed"})
	}
	return Cursor{Date: d, ID: parts[1]}, nil
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

// CanonicalJSON re-encodes v with object keys sorted, so two byte-different but
// semantically identical request bodies hash identically for idempotency (§8.5.1).
func CanonicalJSON(v any) ([]byte, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, err
	}
	var b strings.Builder
	if err := writeCanonical(&b, generic); err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}

func writeCanonical(b *strings.Builder, v any) error {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sortStrings(keys)
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			kb, _ := json.Marshal(k)
			b.Write(kb)
			b.WriteByte(':')
			if err := writeCanonical(b, t[k]); err != nil {
				return err
			}
		}
		b.WriteByte('}')
	case []any:
		b.WriteByte('[')
		for i, item := range t {
			if i > 0 {
				b.WriteByte(',')
			}
			if err := writeCanonical(b, item); err != nil {
				return err
			}
		}
		b.WriteByte(']')
	default:
		enc, err := json.Marshal(t)
		if err != nil {
			return err
		}
		b.Write(enc)
	}
	return nil
}

func sortStrings(s []string) { slices.Sort(s) }
