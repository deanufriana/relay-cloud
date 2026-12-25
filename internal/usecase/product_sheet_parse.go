package usecase

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

type parsedRow struct {
	row         int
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
		rowNum := i + 2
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
	r.FieldsPerRecord = -1 // allow ragged trailing columns
	r.LazyQuotes = true

	header, err := r.Read()
	if errors.Is(err, io.EOF) {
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
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, domain.NewValidation("file is not readable CSV",
				domain.FieldError{Field: "file", Message: err.Error()})
		}
		if len(cells) == 1 && strings.TrimSpace(cells[0]) == "" {
			continue
		}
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

// parseIDR accepts 12000, "12.000", and "Rp 12.000" (§10.2). Rejects negatives and non-numeric text.
func parseIDR(raw string, row int, field string, acc []RowError) (int64, []RowError) {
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
