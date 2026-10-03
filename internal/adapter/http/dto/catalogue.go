package dto

import (
	"github.com/google/uuid"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
)

// -------------------------------------------------------------- catalogue --

// CategoryRequest is POST/PATCH /categories.
type CategoryRequest struct {
	Name string `json:"name" binding:"required"`
}

// UnitRequest is POST/PATCH /units.
type UnitRequest struct {
	Name string `json:"name" binding:"required"`
}

// CategoryResponse is the category projection.
type CategoryResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	IsActive  bool      `json:"isActive"`
	ServerSeq int64     `json:"serverSeq"`
}

// CategoryListResponse is a paginated category list.
type CategoryListResponse struct {
	Data []CategoryResponse `json:"data"`
	Meta httpx.Meta         `json:"meta"`
}

// UnitResponse is the unit projection.
type UnitResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	ServerSeq int64     `json:"serverSeq"`
}

// UnitListResponse is a paginated unit list.
type UnitListResponse struct {
	Data []UnitResponse `json:"data"`
	Meta httpx.Meta     `json:"meta"`
}

// ExpenseCategoryResponse is the expense category projection.
type ExpenseCategoryResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Slug     string    `json:"slug"`
	IsActive bool      `json:"isActive"`
}

// --------------------------------------------------------------- products --

// ProductRequest is POST /products.
//
// `stock` is deliberately absent: §9.5 requires PATCH to reject it with a 400 naming the
// field, because stock moves through the ledger or not at all (§5.5). Opening stock is
// accepted on create only, and it is written as an `initial` movement.
type ProductRequest struct {
	ID           *uuid.UUID `json:"id"`
	Code         *string    `json:"code"`
	Barcode      string     `json:"barcode"`
	Name         string     `json:"name" binding:"required"`
	CategoryID   *uuid.UUID `json:"categoryId"`
	UnitID       *uuid.UUID `json:"unitId"`
	BuyPrice     int64      `json:"buyPrice"`
	SellPrice    int64      `json:"sellPrice"`
	MinStock     int        `json:"minStock"`
	IsActive     *bool      `json:"isActive"`
	ImageURL     string     `json:"imageUrl"`
	Description  string     `json:"description"`
	OpeningStock int        `json:"openingStock"`
	// Stock is present ONLY so the error message can be precise. It is rejected below.
	Stock *int `json:"stock"`
}

// UpdateProductRequest is PATCH /products/:id. Pointers distinguish "absent" from "zero".
type UpdateProductRequest struct {
	Code        *string    `json:"code"`
	Barcode     *string    `json:"barcode"`
	Name        *string    `json:"name"`
	CategoryID  *uuid.UUID `json:"categoryId"`
	UnitID      *uuid.UUID `json:"unitId"`
	BuyPrice    *int64     `json:"buyPrice"`
	SellPrice   *int64     `json:"sellPrice"`
	MinStock    *int       `json:"minStock"`
	IsActive    *bool      `json:"isActive"`
	ImageURL    *string    `json:"imageUrl"`
	Description *string    `json:"description"`
	Stock       *int       `json:"stock"`
}

// ProductResponse is the product projection.
type ProductResponse struct {
	ID           uuid.UUID  `json:"id"`
	Code         string     `json:"code"`
	Barcode      string     `json:"barcode"`
	Name         string     `json:"name"`
	CategoryID   *uuid.UUID `json:"categoryId,omitempty"`
	CategoryName string     `json:"categoryName,omitempty"`
	UnitID       *uuid.UUID `json:"unitId,omitempty"`
	UnitName     string     `json:"unitName,omitempty"`
	BuyPrice     int64      `json:"buyPrice"`
	SellPrice    int64      `json:"sellPrice"`
	Stock        int        `json:"stock"`
	MinStock     int        `json:"minStock"`
	IsActive     bool       `json:"isActive"`
	IsLowStock   bool       `json:"isLowStock"`
	ImageURL     string     `json:"imageUrl"`
	Description  string     `json:"description"`
	CreatedAt    string     `json:"createdAt"`
	UpdatedAt    string     `json:"updatedAt"`
}

// ProductListResponse is a paginated product list.
type ProductListResponse struct {
	Data []ProductResponse `json:"data"`
	Meta httpx.Meta        `json:"meta"`
}

// StockAdjustRequest is POST /products/:id/stock-adjust.
type StockAdjustRequest struct {
	Type      string `json:"type" binding:"required"`
	TargetQty *int   `json:"targetQty"`
	Delta     *int   `json:"delta"`
	Note      string `json:"note"`
}

// StockMovementResponse is one ledger row.
type StockMovementResponse struct {
	ID         uuid.UUID  `json:"id"`
	ProductID  uuid.UUID  `json:"productId"`
	Type       string     `json:"type"`
	QtyDelta   int        `json:"qtyDelta"`
	StockAfter int        `json:"stockAfter"`
	RefType    string     `json:"refType"`
	Note       string     `json:"note"`
	CreatedBy  *uuid.UUID `json:"createdBy,omitempty"`
	CreatedAt  string     `json:"createdAt"`
}

// SoftDeleteResponse is the DELETE /products/:id body.
type SoftDeleteResponse struct {
	SoftDeleted bool   `json:"softDeleted"`
	Note        string `json:"note,omitempty"`
}

// ------------------------------------------------------------- projections --

func CategoryFrom(c domain.Category) CategoryResponse {
	return CategoryResponse{
		ID: c.ID, Name: c.Name, Slug: c.Slug,
		IsActive: c.IsActive, ServerSeq: c.ServerSeq,
	}
}

func UnitFrom(u domain.Unit) UnitResponse {
	return UnitResponse{ID: u.ID, Name: u.Name, ServerSeq: u.ServerSeq}
}

func ExpenseCategoryFrom(c domain.ExpenseCategory) ExpenseCategoryResponse {
	return ExpenseCategoryResponse{ID: c.ID, Name: c.Name, Slug: c.Slug, IsActive: c.IsActive}
}

func ProductFrom(p domain.Product) ProductResponse {
	return ProductResponse{
		ID:           p.ID,
		Code:         p.Code,
		Barcode:      p.Barcode,
		Name:         p.Name,
		CategoryID:   p.CategoryID,
		CategoryName: p.CategoryName,
		UnitID:       p.UnitID,
		UnitName:     p.UnitName,
		BuyPrice:     p.BuyPrice,
		SellPrice:    p.SellPrice,
		Stock:        p.Stock,
		MinStock:     p.MinStock,
		IsActive:     p.IsActive,
		// Server-computed so the client never reimplements §6.3 and gets it subtly wrong.
		IsLowStock:  p.LowStock(),
		ImageURL:    p.ImageURL,
		Description: p.Description,
		CreatedAt:   p.CreatedAt.Format(rfc3339),
		UpdatedAt:   p.UpdatedAt.Format(rfc3339),
	}
}

func ProductsFrom(items []domain.Product) []ProductResponse {
	out := make([]ProductResponse, 0, len(items))
	for _, p := range items {
		out = append(out, ProductFrom(p))
	}
	return out
}

func MovementFrom(m domain.StockMovement) StockMovementResponse {
	return StockMovementResponse{
		ID:         m.ID,
		ProductID:  m.ProductID,
		Type:       string(m.Type),
		QtyDelta:   m.QtyDelta,
		StockAfter: m.StockAfter,
		RefType:    m.RefType,
		Note:       m.Note,
		CreatedBy:  m.CreatedBy,
		CreatedAt:  m.CreatedAt.Format(rfc3339),
	}
}

func MovementsFrom(items []domain.StockMovement) []StockMovementResponse {
	out := make([]StockMovementResponse, 0, len(items))
	for _, m := range items {
		out = append(out, MovementFrom(m))
	}
	return out
}
