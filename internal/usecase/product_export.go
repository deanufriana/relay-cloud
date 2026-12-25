package usecase

import (
	"bytes"
	"context"
	"encoding/csv"
	"strconv"

	"github.com/xuri/excelize/v2"

	"gitlab.com/pos-system3031735/server/internal/domain"
)

// Column headers fixed by §10.1 so export/import round-trips match the UI.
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

var ProductExportColumns = []string{
	ColNo, ColCode, ColName, ColCategory, ColUnit,
	ColBuyPrice, ColSellPrice, ColStock, ColMinStock,
	ColStatus, ColBarcode, ColDescription,
}

const (
	StatusAktif    = "Aktif"
	StatusNonaktif = "Nonaktif"
)

type ExportFormat string

const (
	FormatXLSX ExportFormat = "xlsx"
	FormatCSV  ExportFormat = "csv"
)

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

// writeCSV renders RFC 4180 CSV with a UTF-8 BOM so Excel reads Indonesian text cleanly.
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

func writeSheet(sheet string, headers []string, rows [][]any, boldHeader bool) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if _, err := f.NewSheet(sheet); err != nil {
		return nil, err
	}
	f.SetActiveSheet(1)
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
			p.BuyPrice, // numeric so spreadsheet formulas work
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

func ImportTemplate() ([]byte, error) {
	example := []any{
		1, "BRG-001", "Ocha 500ml", "Minuman", "Botol",
		4000, 8000, 24, 5, StatusAktif, "8991234567890", "Air mineral dalam botol",
	}
	return writeSheet("Barang", ProductExportColumns, [][]any{example}, false)
}

func statusLabel(active bool) string {
	if active {
		return StatusAktif
	}
	return StatusNonaktif
}
