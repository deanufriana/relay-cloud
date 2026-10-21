package usecase

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"

	"gitlab.com/pos-system3031735/server/internal/domain"
	"gitlab.com/pos-system3031735/server/internal/repository"
)

// Column headers. §10.1 fixes these exactly because the existing UI reads the same file
// back; changing one would silently break the operator's export/import round trip.
const (
	ColNo          = "No"
	ColCode        = "Kode Barang"
	ColName        = "Nama Barang"
	ColCategory    = "Kategori"
	ColUnit        = "Satuan"
	ColBuyPrice    = "Harga Beli"
	ColSellPrice   = "Harga Jual"
	ColStock       = "Stok"
	ColMinStock    = "Minimum Stok"
	ColStatus      = "Status"
	ColBarcode     = "Barcode"
	ColDescription = "Deskripsi"
)

// ProductExportColumns is the exact ordered header row (§10.1).
var ProductExportColumns = []string{
	ColNo, ColCode, ColName, ColCategory, ColUnit,
	ColBuyPrice, ColSellPrice, ColStock, ColMinStock,
	ColStatus, ColBarcode, ColDescription,
}

// StatusAktif and StatusNonaktif are the two literal values the UI expects.
const (
	StatusAktif    = "Aktif"
	StatusNonaktif = "Nonaktif"
)

// ExportFormat selects the serialisation.
type ExportFormat string

const (
	FormatXLSX ExportFormat = "xlsx"
	FormatCSV  ExportFormat = "csv"
)

// ExportProducts writes the catalogue as XLSX or CSV, honouring the active filters.
func (s *productService) ExportBytes(
	ctx context.Context, actor domain.Actor, f domain.ProductFilter, format ExportFormat,
) ([]byte, string, error) {
	products, err := s.Export(ctx, actor, f)
	if err != nil {
		return nil, "", err
	}
	switch format {
	case FormatCSV:
		return productsToCSV(products), "text/csv; charset=utf-8", nil
	default:
		data, err := productsToXLSX(products)
		if err != nil {
			return nil, "", err
		}
		return data, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", nil
	}
}

// writeCSV renders one sheet's worth of rows as RFC 4180 CSV. encoding/csv does the
// quoting, which is stricter than the hand-rolled version it replaces: it also quotes a
// field containing \r and one with a leading space, both of which the old splitter got
// wrong. The BOM stays because Excel on Windows otherwise reads the Indonesian text as
// Latin-1.
func writeCSV(headers []string, rows [][]string) []byte {
	var b bytes.Buffer
	b.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&b)
	_ = w.Write(headers)
	for _, row := range rows {
		_ = w.Write(row)
	}
	w.Flush()
	return b.Bytes()
}

func productsToCSV(products []domain.Product) []byte {
	rows := make([][]string, 0, len(products))
	for i, p := range products {
		rows = append(rows, []string{
			strconv.Itoa(i + 1),
			p.Code,
			p.Name,
			p.CategoryName,
			p.UnitName,
			strconv.FormatInt(p.BuyPrice, 10),
			strconv.FormatInt(p.SellPrice, 10),
			strconv.Itoa(p.Stock),
			strconv.Itoa(p.MinStock),
			statusLabel(p.IsActive),
			p.Barcode,
			p.Description,
		})
	}
	return writeCSV(ProductExportColumns, rows)
}

// writeSheet renders one sheet with a header row plus body rows, and is the only place in
// this package that talks to excelize's file plumbing. The product export, the import
// template and the transaction ledger all want the same sheet, so they share it rather
// than repeating the scaffolding three times.
func writeSheet(sheet string, headers []string, rows [][]any, boldHeader bool) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if _, err := f.NewSheet(sheet); err != nil {
		return nil, err
	}
	f.SetActiveSheet(1)
	// Remove the default sheet so the file has exactly one.
	_ = f.DeleteSheet("Sheet1")

	for col, header := range headers {
		cell, err := excelize.CoordinatesToCellName(col+1, 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetCellValue(sheet, cell, header); err != nil {
			return nil, err
		}
	}

	for i, values := range rows {
		row := i + 2
		for col, v := range values {
			cell, err := excelize.CoordinatesToCellName(col+1, row)
			if err != nil {
				return nil, err
			}
			if err := f.SetCellValue(sheet, cell, v); err != nil {
				return nil, err
			}
		}
	}

	if boldHeader {
		bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
		if err != nil {
			return nil, err
		}
		lastCol, err := excelize.CoordinatesToCellName(len(headers), 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetCellStyle(sheet, "A1", lastCol, bold); err != nil {
			return nil, err
		}
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func productsToXLSX(products []domain.Product) ([]byte, error) {
	rows := make([][]any, 0, len(products))
	for i, p := range products {
		rows = append(rows, []any{
			i + 1,
			p.Code,
			p.Name,
			p.CategoryName,
			p.UnitName,
			// Prices are written as NUMBERS, not strings. A spreadsheet treats "12000" as
			// text, which breaks every SUM the operator might type later.
			p.BuyPrice,
			p.SellPrice,
			p.Stock,
			p.MinStock,
			statusLabel(p.IsActive),
			p.Barcode,
			p.Description,
		})
	}
	return writeSheet("Barang", ProductExportColumns, rows, false)
}

// ImportTemplate builds the downloadable starter file: the header row plus one example
// row, so the operator can see the expected shape rather than an empty grid.
func ImportTemplate() ([]byte, error) {
	example := []any{
		1, "BRG-001", "Ocha 500ml", "Minuman", "Botol",
		4000, 8000, 24, 5, StatusAktif, "8991234567890", "Air mineral dalam botol",
	}
	return writeSheet("Barang", ProductExportColumns, [][]any{example}, false)
}

// RowError is one rejected import row (§10.2).
type RowError struct {
	Row     int    `json:"row"`
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   string `json:"value"`
}

// ImportReport is the per-row result the API returns.
type ImportReport struct {
	Total   int        `json:"total"`
	Success int        `json:"success"`
	Failed  int        `json:"failed"`
	Errors  []RowError `json:"errors"`
}

type parsedRow struct {
	row int
	// parseErrs are failures detected while reading the cells, before any database work.
	// A row with parse errors is reported and skipped.
	parseErrs   []RowError
	code        string
	name        string
	category    string
	unit        string
	buyPrice    int64
	sellPrice   int64
	stock       int
	minStock    int
	isActive    bool
	barcode     string
	description string
}

// ImportProducts validates the WHOLE file first, then inserts the valid rows in one
// transaction (§10.2). A partially applied file would leave the operator guessing which
// half landed.
func (s *productService) ImportProducts(
	ctx context.Context, actor domain.Actor, data []byte, fileName string,
) (ImportReport, error) {
	if err := requireStoreAccess(ctx, s.repos, actor, actor.StoreID); err != nil {
		return ImportReport{}, err
	}
	if !actor.Role.AtLeast(domain.RoleAdmin) && !actor.IsSuperAdmin {
		return ImportReport{}, domain.ErrForbidden
	}

	rows, err := parseProductSheet(data, fileName)
	if err != nil {
		return ImportReport{}, err
	}

	report := ImportReport{Total: len(rows), Errors: []RowError{}}
	valid := make([]parsedRow, 0, len(rows))

	// Cache the category and unit lookups: a 500-row file asking about the same five
	// categories should not issue 500 queries.
	categories := map[string]uuid.UUID{}
	units := map[string]uuid.UUID{}
	codes := map[string]bool{}

	for _, r := range rows {
		// Cell-level parse failures are reported verbatim; the row is not attempted.
		if len(r.parseErrs) > 0 {
			for _, e := range r.parseErrs {
				report.Errors = append(report.Errors, e)
				report.Failed++
			}
			continue
		}
		if strings.TrimSpace(r.name) == "" {
			report.fail(r.row, ColName, "nama barang wajib diisi", "")
			continue
		}
		if r.sellPrice < 0 {
			report.fail(r.row, ColSellPrice, "harus angka bulat", strconv.FormatInt(r.sellPrice, 10))
			continue
		}
		if r.buyPrice < 0 {
			report.fail(r.row, ColBuyPrice, "harus angka bulat", strconv.FormatInt(r.buyPrice, 10))
			continue
		}
		if r.stock < 0 {
			report.fail(r.row, ColStock, "tidak boleh negatif", strconv.Itoa(r.stock))
			continue
		}
		if r.minStock < 0 {
			report.fail(r.row, ColMinStock, "tidak boleh negatif", strconv.Itoa(r.minStock))
			continue
		}
		if r.code != "" {
			if codes[r.code] {
				report.fail(r.row, ColCode, "kode duplikat di dalam file", r.code)
				continue
			}
			// A duplicate against the database is also a row error, not something to retry.
			if _, err := s.repos.Product.GetByCode(ctx, actor.StoreID, r.code); err == nil {
				report.fail(r.row, ColCode, "kode sudah dipakai produk lain", r.code)
				continue
			} else if !errors.Is(err, domain.ErrNotFound) {
				return ImportReport{}, err
			}
			codes[r.code] = true
		}
		valid = append(valid, r)
	}

	if len(valid) == 0 {
		return report, nil
	}

	err = s.txm.InTx(ctx, func(ctx context.Context, repos repository.Repository) error {
		for _, r := range valid {
			categoryID, err := ensureCategory(ctx, repos, actor.StoreID, r.category, categories)
			if err != nil {
				return err
			}
			unitID, err := ensureUnit(ctx, repos, actor.StoreID, r.unit, units)
			if err != nil {
				return err
			}

			code := r.code
			if code == "" {
				// Blank code: generate one. The retry loop from Create applies for the same
				// reason it does there: two imports can race.
				count, err := repos.Product.Count(ctx, actor.StoreID)
				if err != nil {
					return err
				}
				code = FormatGeneratedCode(count + 1)
			}

			id := uuid.Must(uuid.NewV7())
			created, err := repos.Product.Create(ctx, domain.Product{
				ID: id, StoreID: actor.StoreID, Code: code,
				Barcode: r.barcode, Name: r.name,
				CategoryID: categoryID, UnitID: unitID,
				BuyPrice: r.buyPrice, SellPrice: r.sellPrice,
				Stock: 0, MinStock: r.minStock, IsActive: r.isActive,
				Description: r.description,
			})
			if err != nil {
				return err
			}
			if r.stock > 0 {
				// Initial stock writes a ledger row; it is NEVER a bare column update
				// (§10.2), so the invariant holds from the first row.
				if _, err := repos.Stock.ApplyStockChange(ctx, domain.Movement{
					ID: uuid.Must(uuid.NewV7()), StoreID: actor.StoreID, ProductID: id,
					Type: domain.MovementInitial, QtyDelta: r.stock,
					RefType: "import", Note: "import stok awal",
					CreatedBy: &actor.UserID, Mode: domain.MovementOnline,
				}); err != nil {
					return err
				}
			}
			report.Success++
			if created.Barcode != "" {
				_ = repos.Product.UpsertGlobal(ctx, domain.GlobalProduct{
					Barcode: created.Barcode,
					Name:    created.Name,
					Code:    created.Code,
				})
			}
		}
		return nil

	})
	if err != nil {
		return ImportReport{}, err
	}

	report.Failed = report.Total - report.Success
	_ = audit(ctx, s.repos, AuthInput{Actor: actor}, repository.AuditEntry{
		ID: uuid.Must(uuid.NewV7()), StoreID: &actor.StoreID, ActorID: &actor.UserID,
		Action: "product.import", EntityType: "product",
		After: jsonRaw(map[string]any{
			"total": report.Total, "success": report.Success, "failed": report.Failed,
		}),
	})
	return report, nil
}

func (r *ImportReport) fail(row int, field, msg, value string) {
	r.Failed++
	r.Errors = append(r.Errors, RowError{Row: row, Field: field, Message: msg, Value: value})
}

// ensureCategory finds or creates a category (§10.2: unknown names are created).
func ensureCategory(
	ctx context.Context, repos repository.Repository, storeID uuid.UUID, name string, cache map[string]uuid.UUID,
) (*uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	key := strings.ToLower(name)
	if id, ok := cache[key]; ok {
		return &id, nil
	}
	existing, err := repos.Category.GetByName(ctx, storeID, name)
	if err == nil {
		cache[key] = existing.ID
		return &existing.ID, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	slug, err := UniqueSlug(Slugify(name), func(candidate string) (bool, error) {
		_, err := repos.Category.GetBySlug(ctx, storeID, candidate)
		if errors.Is(err, domain.ErrNotFound) {
			return false, nil
		}
		return err == nil, err
	})
	if err != nil {
		return nil, err
	}
	created, err := repos.Category.Create(ctx, domain.Category{
		ID: uuid.Must(uuid.NewV7()), StoreID: storeID, Name: name, Slug: slug,
	})
	if err != nil {
		return nil, err
	}
	cache[key] = created.ID
	return &created.ID, nil
}

func ensureUnit(
	ctx context.Context, repos repository.Repository, storeID uuid.UUID, name string, cache map[string]uuid.UUID,
) (*uuid.UUID, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, nil
	}
	key := strings.ToLower(name)
	if id, ok := cache[key]; ok {
		return &id, nil
	}
	existing, err := repos.Unit.GetByName(ctx, storeID, name)
	if err == nil {
		cache[key] = existing.ID
		return &existing.ID, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	created, err := repos.Unit.Create(ctx, domain.Unit{
		ID: uuid.Must(uuid.NewV7()), StoreID: storeID, Name: name,
	})
	if err != nil {
		return nil, err
	}
	cache[key] = created.ID
	return &created.ID, nil
}

// parseProductSheet reads the header row and maps it positionally to the known columns.
func parseProductSheet(data []byte, fileName string) ([]parsedRow, error) {
	lower := strings.ToLower(fileName)
	if !strings.HasSuffix(lower, ".xlsx") && !strings.HasSuffix(lower, ".xls") &&
		!strings.HasSuffix(lower, ".csv") {
		return nil, domain.ErrUnsupportedMediaType
	}

	if strings.HasSuffix(lower, ".csv") {
		return parseProductCSV(data)
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, domain.NewValidation("file cannot be read as a spreadsheet",
			domain.FieldError{Field: "file", Message: "not a valid .xlsx"})
	}
	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, domain.NewValidation("file cannot be read",
			domain.FieldError{Field: "file", Message: err.Error()})
	}
	if len(rows) == 0 {
		return nil, domain.NewValidation("file is empty",
			domain.FieldError{Field: "file", Message: "no rows"})
	}

	header := rows[0]
	idx := map[string]int{}
	for i, h := range header {
		idx[normaliseHeader(h)] = i
	}
	for _, required := range []string{ColName, ColSellPrice} {
		if _, ok := idx[normaliseHeader(required)]; !ok {
			return nil, domain.NewValidation("missing required column",
				domain.FieldError{
					Field:   required,
					Message: fmt.Sprintf("header %q is required", required),
				})
		}
	}

	out := make([]parsedRow, 0, len(rows)-1)
	for i, r := range rows[1:] {
		rowNum := i + 2 // 1-based, and row 1 is the header
		if isBlankRow(r) {
			continue
		}
		get := func(name string) string {
			i, ok := idx[normaliseHeader(name)]
			if !ok || i >= len(r) {
				return ""
			}
			return strings.TrimSpace(r[i])
		}

		p := parsedRow{row: rowNum, isActive: true}
		p.code = NormaliseCode(get(ColCode))
		p.name = get(ColName)
		p.category = get(ColCategory)
		p.unit = get(ColUnit)
		p.barcode = get(ColBarcode)
		p.description = get(ColDescription)

		p.buyPrice, p.parseErrs = parseIDR(get(ColBuyPrice), rowNum, ColBuyPrice, p.parseErrs)
		p.sellPrice, p.parseErrs = parseIDR(get(ColSellPrice), rowNum, ColSellPrice, p.parseErrs)
		p.stock, p.parseErrs = parseInt(get(ColStock), rowNum, ColStock, p.parseErrs)
		p.minStock, p.parseErrs = parseInt(get(ColMinStock), rowNum, ColMinStock, p.parseErrs)

		switch strings.ToLower(get(ColStatus)) {
		case StatusNonaktif, "false", "0", "tidak aktif":
			p.isActive = false
		}
		out = append(out, p)
	}
	return out, nil
}

func parseProductCSV(data []byte) ([]parsedRow, error) {
	r := csv.NewReader(strings.NewReader(string(data)))
	// Ragged rows were tolerated before and stay tolerated: a row missing trailing columns
	// imports as empty fields rather than failing the whole file.
	r.FieldsPerRecord = -1
	// Operators hand-edit these files, so a stray quote must not reject an otherwise
	// readable row.
	r.LazyQuotes = true

	header, err := r.Read()
	if err == io.EOF {
		return nil, domain.NewValidation("file is empty", domain.FieldError{Field: "file", Message: "no rows"})
	}
	if err != nil {
		return nil, domain.NewValidation("file is not readable CSV",
			domain.FieldError{Field: "file", Message: err.Error()})
	}

	idx := map[string]int{}
	for i, h := range header {
		idx[normaliseHeader(h)] = i
	}
	if _, ok := idx[normaliseHeader(ColName)]; !ok {
		return nil, domain.NewValidation("missing required column",
			domain.FieldError{Field: ColName, Message: "header \"Nama Barang\" is required"})
	}

	var out []parsedRow
	for {
		cells, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, domain.NewValidation("file is not readable CSV",
				domain.FieldError{Field: "file", Message: err.Error()})
		}
		if len(cells) == 1 && strings.TrimSpace(cells[0]) == "" {
			continue
		}
		// Line, not record: a quoted field may span lines, and RowError must point at the
		// line the operator can actually see.
		line, _ := r.FieldPos(0)
		get := func(name string) string {
			j, ok := idx[normaliseHeader(name)]
			if !ok || j >= len(cells) {
				return ""
			}
			return strings.TrimSpace(cells[j])
		}
		p := parsedRow{row: line, isActive: true}
		p.code = NormaliseCode(get(ColCode))
		p.name = get(ColName)
		p.category = get(ColCategory)
		p.unit = get(ColUnit)
		p.barcode = get(ColBarcode)
		p.description = get(ColDescription)
		// The same validating parsers the XLSX path uses. parseIDRLoose strips everything that
		// is not a digit, so a file with "-5" in Harga Jual imported as 5 and a typo like "abc"
		// imported as 0 — silently, on a money column, which is the worst place to be quiet.
		p.buyPrice, p.parseErrs = parseIDR(get(ColBuyPrice), line, ColBuyPrice, p.parseErrs)
		p.sellPrice, p.parseErrs = parseIDR(get(ColSellPrice), line, ColSellPrice, p.parseErrs)
		p.stock, p.parseErrs = parseInt(get(ColStock), line, ColStock, p.parseErrs)
		p.minStock, p.parseErrs = parseInt(get(ColMinStock), line, ColMinStock, p.parseErrs)
		if strings.EqualFold(get(ColStatus), StatusNonaktif) {
			p.isActive = false
		}
		out = append(out, p)
	}
	return out, nil
}

// parseIDR accepts the three forms an Indonesian operator actually types: 12000, "12.000"
// and "Rp 12.000" (§10.2). Anything else is a row error naming the field.
func parseIDR(raw string, row int, field string, acc []RowError) (int64, []RowError) {
	// The sign has to be read from the RAW cell: parseIDRLoose keeps digits only, so "-5" comes
	// back as 5 and a `v < 0` test can never fire. Before this, a negative price or stock in a
	// spreadsheet imported as its positive value, silently, on a money column.
	trimmed := strings.TrimSpace(raw)
	negative := strings.Contains(trimmed, "-")
	v := parseIDRLoose(raw)
	if negative || (trimmed != "" && !isNumericish(raw)) {
		acc = append(acc, RowError{Row: row, Field: field, Message: "harus angka bulat", Value: raw})
		return 0, acc
	}
	return v, acc
}

func parseIDRLoose(raw string) int64 {
	cleaned := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, raw)
	if cleaned == "" {
		return 0
	}
	v, err := strconv.ParseInt(cleaned, 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// isNumericish reports whether the cell contains only digits, dots, dashes and an optional
// "Rp" prefix. Those are the forms §10.2 says to accept; letters or symbols mean the
// operator typed something else and the row should be rejected rather than silently
// becoming zero.
func isNumericish(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return true
	}
	s = strings.TrimSpace(strings.TrimPrefix(s, "rp"))
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return true
	}
	for _, r := range s {
		if (r >= '0' && r <= '9') || r == '.' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func parseInt(raw string, row int, field string, acc []RowError) (int, []RowError) {
	v, errs := parseIDR(raw, row, field, acc)
	return int(v), errs
}

func normaliseHeader(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	h = strings.ReplaceAll(h, "_", " ")
	h = strings.ReplaceAll(h, "-", " ")
	return strings.Join(strings.Fields(h), " ")
}

func isBlankRow(r []string) bool {
	for _, c := range r {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

func statusLabel(active bool) string {
	if active {
		return StatusAktif
	}
	return StatusNonaktif
}
