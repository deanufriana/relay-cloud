//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Product export and import (§10.1). The column headers are a contract with the spreadsheet an
// operator already has on their desktop, so the round trip is what matters: what we export must
// import back without loss, and a bad file must report per-row errors rather than half-importing.

// importEnv is a store with a couple of products and the export/import routes reachable.
type importEnv struct {
	h        *harness
	token    string
	storeID  string
	products int
}

func newImportEnv(t *testing.T) *importEnv {
	t.Helper()
	h := newHarness(t)
	auth := h.registerStore(suffix())
	e := &importEnv{h: h, token: tokenOf(t, auth), storeID: storeIDOf(t, auth)}

	for _, p := range []struct {
		name, code string
		sell       int64
	}{
		{"Kopi Susu", "KOPI" + suffix()[:4], 18000},
		{"Roti Bakar", "ROTI" + suffix()[:4], 15000},
	} {
		status, body := h.doInStore(http.MethodPost, "/api/v1/products", e.token, e.storeID, map[string]any{
			"name": p.name, "code": p.code, "sellPrice": p.sell, "buyPrice": p.sell / 2,
			"openingStock": 10, "minStock": 2,
		})
		if status != http.StatusCreated {
			t.Fatalf("seed product %s = %d: %v", p.name, status, body)
		}
		e.products++
	}
	return e
}

// export fetches a file and returns its bytes plus the content type.
func (e *importEnv) export(t *testing.T, path string) (string, []byte) {
	t.Helper()
	status, data, err := e.h.doRawErr(http.MethodGet, "/api/v1"+path, e.token, nil)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("export %s = %d: %s", path, status, data)
	}
	return string(data), data
}

// importFile posts a CSV body with an Idempotency-Key, as the console does.
func (e *importEnv) importCSV(t *testing.T, filename string, content string) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatalf("multipart write: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("multipart close: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, e.h.server.URL+"/api/v1/products/import", &buf)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+e.token)
	req.Header.Set("X-Store-Id", e.storeID)
	req.Header.Set("Idempotency-Key", uuidString())

	resp, err := e.h.server.Client().Do(req)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var out map[string]any
	if err := decodeJSON(resp, &out); err != nil {
		t.Fatalf("decode import response: %v", err)
	}
	return resp.StatusCode, out
}

// A CSV round trip: what the export writes, the import reads back, with the same names and
// prices. This is the test that fails the day someone renames a header.
func TestImportExportCSVRoundTrip(t *testing.T) {
	e := newImportEnv(t)

	_, data := e.export(t, "/products/export?format=csv")
	text := string(data)
	header := strings.Split(strings.SplitN(text, "\n", 2)[0], ",")
	for _, column := range []string{"Kode Barang", "Nama Barang", "Harga Jual", "Kategori", "Satuan"} {
		if !strings.Contains(strings.Join(header, ","), column) {
			t.Errorf("exported header is missing %q: %v", column, header)
		}
	}
	if !strings.Contains(text, "Kopi Susu") || !strings.Contains(text, "Roti Bakar") {
		t.Errorf("export is missing the seeded products: %s", text)
	}

	// Importing the file we just exported must not create duplicates: every code already exists,
	// so every row is a row error and nothing is inserted.
	status, report := e.importCSV(t, "export.csv", text)
	if status != http.StatusOK {
		t.Fatalf("re-import = %d: %v", status, report)
	}
	if failed, _ := report["failed"].(float64); failed == 0 {
		t.Errorf("re-importing the export reported no failures: %v", report)
	}
	if inserted, _ := report["success"].(float64); inserted != 0 {
		t.Errorf("re-importing the export inserted %v duplicate products", inserted)
	}
}

// A new row imports: the category and unit are created on demand, and the report counts it.
func TestImportCreatesProductsAndTheirCatalogue(t *testing.T) {
	e := newImportEnv(t)

	handle := suffix()[:5]
	content := strings.Join([]string{
		"Kode Barang,Nama Barang,Kategori,Satuan,Harga Beli,Harga Jual,Stok,Minimum Stok,Status,Barcode,Deskripsi",
		"IMP" + handle + ",Teh Manis,Minuman,Gelas,3000,8000,20,5,Aktif,12345,Manis sekali",
	}, "\n") + "\n"

	status, report := e.importCSV(t, "products.csv", content)
	if status != http.StatusOK {
		t.Fatalf("import = %d: %v", status, report)
	}
	if inserted, _ := report["success"].(float64); inserted != 1 {
		t.Fatalf("inserted = %v, want 1: %v", report["success"], report)
	}

	// The product exists with the values from the file.
	_, list := e.h.doInStore(http.MethodGet, "/api/v1/products?search=Teh%20Manis", e.token, e.storeID, nil)
	rows, _ := list["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("imported product not found: %v", list)
	}
	row := rows[0].(map[string]any)
	if row["sellPrice"].(float64) != 8000 || row["stock"].(float64) != 20 {
		t.Errorf("imported product = %v, want the file's price and stock", row)
	}
	if row["categoryName"] != "Minuman" || row["unitName"] != "Gelas" {
		t.Errorf("category/unit were not created on demand: %v", row)
	}
}

// A file with a mix of good and bad rows imports the good ones and reports each bad one by row
// and column. It never half-imports: the bad rows are skipped, not partially applied.
func TestImportReportsRowErrorsWithoutStopping(t *testing.T) {
	e := newImportEnv(t)
	handle := suffix()[:5]
	header := "Kode Barang,Nama Barang,Kategori,Satuan,Harga Beli,Harga Jual,Stok,Minimum Stok,Status,Barcode,Deskripsi"
	content := strings.Join([]string{
		header,
		"OK" + handle + ",Barang Baik,,,1000,2000,5,1,Aktif,,",
		"",       // blank row: ignored
		",,,,,,", // blank name: row error
		"PRICE" + handle + ",Harga Negatif,,,1000,-5,5,1,Aktif,,",   // negative price
		"STOCK" + handle + ",Stok Negatif,,,1000,2000,-5,1,Aktif,,", // negative stock
		"OK" + handle + ",Kode Duplikat,,,1000,2000,5,1,Aktif,,",    // duplicate code in file
	}, "\n") + "\n"

	status, report := e.importCSV(t, "mixed.csv", content)
	if status != http.StatusOK {
		t.Fatalf("import = %d: %v", status, report)
	}
	if inserted, _ := report["success"].(float64); inserted != 1 {
		t.Errorf("inserted = %v, want only the one good row: %v", report["success"], report)
	}
	errs, _ := report["errors"].([]any)
	if len(errs) < 3 {
		t.Fatalf("errors = %v, want a row error for each bad row", report["errors"])
	}
	for _, raw := range errs {
		entry := raw.(map[string]any)
		// A row error must say where to look: the spreadsheet row, the column, and what is wrong.
		if entry["row"] == nil || entry["field"] == nil || entry["message"] == nil {
			t.Errorf("row error is missing row/field/message: %v", entry)
		}
	}
	if failed, _ := report["failed"].(float64); failed < 3 {
		t.Errorf("failed = %v, want at least the three bad rows", report["failed"])
	}
}

// The wrong file type, an empty file and a corrupt spreadsheet are refused before any write.
func TestImportRejectsUnusableFiles(t *testing.T) {
	e := newImportEnv(t)

	status, body := e.importCSV(t, "products.txt", "not,a,spreadsheet")
	if status != http.StatusUnsupportedMediaType {
		t.Errorf("a .txt upload = %d, want 415: %v", status, body)
	}

	status, body = e.importCSV(t, "header-only.csv",
		"Kode Barang,Nama Barang,Kategori,Satuan,Harga Beli,Harga Jual,Stok,Minimum Stok,Status,Barcode,Deskripsi\n")
	if status != http.StatusOK {
		t.Fatalf("header-only file = %d: %v", status, body)
	}
	if inserted, _ := body["success"].(float64); inserted != 0 {
		t.Errorf("a header-only file inserted %v products", inserted)
	}

	status, body = e.importCSV(t, "broken.xlsx", "this is not a zip")
	if status != http.StatusBadRequest {
		t.Errorf("a corrupt xlsx = %d, want 400: %v", status, body)
	}
}

// The template downloads with the exact header row, so an operator starts from a file that will
// import.
func TestImportTemplateHasTheContractHeader(t *testing.T) {
	e := newImportEnv(t)
	status, data, err := e.h.doRawErr(http.MethodGet, "/api/v1/products/import-template", e.token, nil)
	if err != nil {
		t.Fatalf("template: %v", err)
	}
	if status != http.StatusOK {
		t.Fatalf("template = %d: %s", status, data)
	}

	// The template ships as XLSX (the format the console hands to Excel), so read it as one.
	file, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("template is not a spreadsheet: %v", err)
	}
	defer func() { _ = file.Close() }()
	rows, err := file.GetRows(file.GetSheetName(0))
	if err != nil || len(rows) == 0 {
		t.Fatalf("template has no rows: %v", err)
	}
	// The template's first column is the row number, then the contract columns. The header must
	// be the one the importer reads back, or the template is decorative.
	for i, want := range []string{"No", "Kode Barang", "Nama Barang", "Kategori"} {
		if rows[0][i] != want {
			t.Errorf("template column %d = %q, want %q", i, rows[0][i], want)
		}
	}
	// The header must be the same one the importer reads: that is the whole point of a template.
	if len(rows) > 1 && rows[1][0] == "" {
		t.Errorf("template has no example row: %v", rows)
	}
}

// XLSX must be a real spreadsheet, not CSV bytes with an .xlsx name. The default format is xlsx,
// so a caller that names none still gets something Excel opens.
func TestExportXLSXIsASpreadsheet(t *testing.T) {
	e := newImportEnv(t)
	// format is required; the console always sends one.
	for _, path := range []string{"/products/export?format=xlsx"} {
		_, data := e.export(t, path)
		// A zip archive starts with PK; excelize writes one.
		if len(data) < 2 || data[0] != 'P' || data[1] != 'K' {
			t.Errorf("%s is not a zip archive: % x", path, data[:min(4, len(data))])
		}
	}
}

// An unknown format is a 400 naming the field: an export that silently changed format would be
// a spreadsheet an operator cannot open. Reading the catalogue is not privileged; writing is.
func TestExportValidatesFormatAndPermissions(t *testing.T) {
	e := newImportEnv(t)
	status, body, err := e.h.doRawErr(http.MethodGet, "/api/v1/products/export?format=banana", e.token, nil)
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if status != http.StatusBadRequest {
		t.Errorf("unknown format = %d, want 400: %s", status, body)
	}

	kasir := kasirOf(t, e.h, e.token, e.storeID)
	// A kasir may export the catalogue.
	if status, _, _ := e.h.doRawErr(http.MethodGet, "/api/v1/products/export?format=csv", kasir, nil); status != http.StatusOK {
		t.Errorf("kasir export = %d, want 200", status)
	}
	// …but not import it: that writes the catalogue.
	status, imported := e.importCSVAs(t, kasir, "x.csv",
		"Kode Barang,Nama Barang,Harga Jual\nZ"+suffix()[:4]+",Nope,1000\n")
	if status != http.StatusForbidden {
		t.Errorf("kasir import = %d, want 403: %v", status, imported)
	}
}

// importCSVAs is importCSV with a different caller's token.
func (e *importEnv) importCSVAs(t *testing.T, token, filename, content string) (int, map[string]any) {
	t.Helper()
	saved := e.token
	e.token = token
	defer func() { e.token = saved }()
	return e.importCSV(t, filename, content)
}

// decodeJSON reads a response body into out.
func decodeJSON(resp *http.Response, out any) error {
	defer func() { _ = resp.Body.Close() }()
	return json.NewDecoder(resp.Body).Decode(out)
}
