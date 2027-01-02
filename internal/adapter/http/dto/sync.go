package dto

import "tunaique-cloud/internal/domain"

type SyncStatusResponse struct {
	ServerTime    string `json:"serverTime"`
	LatestSeq     int64  `json:"latestSeq"`
	ServerVersion string `json:"serverVersion"`
	Maintenance   bool   `json:"maintenance"`
}

type SyncChangesData struct {
	Products          []ProductResponse         `json:"products"`
	Categories        []CategoryResponse        `json:"categories"`
	Units             []UnitResponse            `json:"units"`
	ExpenseCategories []ExpenseCategoryResponse `json:"expenseCategories"`
	Expenses          []ExpenseResponse         `json:"expenses"`
	Transactions      []TransactionResponse     `json:"transactions"`
}

type SyncChangesResponse struct {
	Changes SyncChangesData `json:"changes"`
	Cursor  int64           `json:"cursor"`
	HasMore bool            `json:"hasMore"`
}

func SyncStatusFrom(s domain.SyncStatus) SyncStatusResponse {
	return SyncStatusResponse{
		ServerTime:    s.ServerTime.UTC().Format(rfc3339),
		LatestSeq:     s.LatestSeq,
		ServerVersion: s.ServerVersion,
		Maintenance:   s.Maintenance,
	}
}

func SyncChangesFrom(c domain.SyncChanges, role domain.Role) SyncChangesResponse {
	cats := make([]CategoryResponse, 0, len(c.Categories))
	for _, item := range c.Categories {
		cats = append(cats, CategoryFrom(item))
	}
	units := make([]UnitResponse, 0, len(c.Units))
	for _, item := range c.Units {
		units = append(units, UnitFrom(item))
	}
	expCats := make([]ExpenseCategoryResponse, 0, len(c.ExpenseCategories))
	for _, item := range c.ExpenseCategories {
		expCats = append(expCats, ExpenseCategoryFrom(item))
	}
	return SyncChangesResponse{
		Changes: SyncChangesData{
			Products:          ProductsFromForRole(c.Products, role),
			Categories:        cats,
			Units:             units,
			ExpenseCategories: expCats,
			Expenses:          ExpensesFrom(c.Expenses),
			Transactions:      TransactionsFrom(c.Transactions),
		},
		Cursor:  c.Cursor,
		HasMore: c.HasMore,
	}
}
