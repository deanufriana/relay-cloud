package usecase

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// Slugs must be readable by the Indonesian shopkeeper who typed the name, and stable: a
// slug is half the unique key and is published to offline devices.
func TestSlugify(t *testing.T) {
	tests := []struct {
		in   string
		want string
		note string
	}{
		{"Makanan", "makanan", "already a slug"},
		{"Minuman Ringan", "minuman-ringan", "spaces become dashes"},
		{"Ocha 500ml", "ocha-500ml", "digits are kept"},
		{"Roti Bakar Koklat", "roti-bakar-koklat", "multi word"},
		{"  Seragam  ", "seragam", "trimmed"},
		{"Kopi / Teh", "kopi-teh", "punctuation collapses to one dash"},
		{"Sambal-Bawang", "sambal-bawang", "existing dash kept"},
		{"100% Pure", "100-pure", "percent sign dropped"},
		{"!!!", "", "nothing usable"},
		{"", "", "empty"},
		{"Kopi\tGula\nAren", "kopi-gula-aren", "tabs and newlines are separators"},
	}

	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			require.Equal(t, tc.want, Slugify(tc.in), tc.note)
		})
	}
}

// A slug must never contain a path separator or a dot-dot, because it ends up in a URL.
func TestSlugifyIsPathSafe(t *testing.T) {
	for _, in := range []string{"a/b", "a\\b", "../etc", "a/../b", "a%2Fb", "a?b#c"} {
		got := Slugify(in)
		require.NotContains(t, got, "/", in)
		require.NotContains(t, got, "..", in)
		require.NotContains(t, got, "?", in)
		require.NotContains(t, got, "#", in)
	}
}

func TestUniqueSlug(t *testing.T) {
	taken := map[string]bool{}
	exists := func(s string) (bool, error) { return taken[s], nil }

	got, err := UniqueSlug("minuman", exists)
	require.NoError(t, err)
	require.Equal(t, "minuman", got)

	taken["minuman"] = true
	got, err = UniqueSlug("minuman", exists)
	require.NoError(t, err)
	require.Equal(t, "minuman-2", got)

	taken["minuman-2"] = true
	got, err = UniqueSlug("minuman", exists)
	require.NoError(t, err)
	require.Equal(t, "minuman-3", got)

	// An empty base still yields something usable.
	got, err = UniqueSlug("", exists)
	require.NoError(t, err)
	require.Equal(t, "item", got)

	// Collisions are a routine occurrence, not an error path: the base itself must be taken
	// before the suffixes are exhausted.
	taken["banyak"] = true
	for i := 2; i < 50; i++ {
		taken["banyak-"+strconv.Itoa(i)] = true
	}
	got, err = UniqueSlug("banyak", exists)
	require.NoError(t, err)
	require.Equal(t, "banyak-50", got)
}

// §6.3: the generated code is BRG-%03d and must GROW rather than wrap past 999.
func TestFormatGeneratedCode(t *testing.T) {
	require.Equal(t, "BRG-001", FormatGeneratedCode(1))
	require.Equal(t, "BRG-009", FormatGeneratedCode(9))
	require.Equal(t, "BRG-042", FormatGeneratedCode(42))
	require.Equal(t, "BRG-100", FormatGeneratedCode(100))
	require.Equal(t, "BRG-999", FormatGeneratedCode(999))
	// Past 999 the number keeps all its digits rather than wrapping to 000.
	require.Equal(t, "BRG-1000", FormatGeneratedCode(1000))
	require.Equal(t, "BRG-12345", FormatGeneratedCode(12345))
	// A nonsense count must still produce something.
	require.Equal(t, "BRG-001", FormatGeneratedCode(0))
	require.Equal(t, "BRG-001", FormatGeneratedCode(-5))
}

// Codes are stored lower-cased because the unique index is on lower(code) and the printed
// receipt must match what is stored.
func TestNormaliseCode(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"BRG-001", "brg-001"},
		{"  BRG 001 ", "brg-001"}, // an inner space is not in the allow-list
		{"brg/001", "brg-001"},
		{"BRG#001", "brg-001"},
		{"", ""},
		{"---", ""},
		// Non-ASCII is replaced, not transliterated: see NormaliseCode.
		{"Ação", "a-o"},
		{"Café", "caf"},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			require.Equal(t, tc.want, NormaliseCode(tc.in))
		})
	}

	require.LessOrEqual(t, len(NormaliseCode(string(make([]byte, 200)))), 64)
}

// §10.2: an Indonesian operator types "12.000" or "Rp 12.000" as often as "12000", and
// rejecting those would make the import unusable in practice.
func TestParseIDRLooseAcceptsIndonesianFormatting(t *testing.T) {
	tests := []struct {
		in   string
		want int64
	}{
		{"12000", 12000},
		{"12.000", 12000},
		{"12,000", 12000},
		{"Rp 12.000", 12000},
		{"rp 12.000", 12000},
		{"RP12.000", 12000},
		{"  12.000  ", 12000},
		{"1.234.567", 1234567},
		{"", 0},
		{"abc", 0},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			require.Equal(t, tc.want, parseIDRLoose(tc.in))
		})
	}
}

func TestIsNumericish(t *testing.T) {
	for _, ok := range []string{"", "12000", "12.000", "Rp 12.000", "1.234.567", " -5 "} {
		require.True(t, isNumericish(ok), "should accept %q", ok)
	}
	for _, bad := range []string{"abc", "12abc", "1,2x", "12 000 000 000 000 000 000 000 x"} {
		require.False(t, isNumericish(bad), "should reject %q", bad)
	}
}

// The export headers are fixed by §10.1 because the existing UI reads them back.
func TestProductExportColumnsAreExact(t *testing.T) {
	want := []string{
		"No", "Kode Barang", "Nama Barang", "Kategori", "Satuan",
		"Harga Beli", "Harga Jual", "Stok", "Minimum Stok",
		"Status", "Barcode", "Deskripsi",
	}
	require.Equal(t, want, ProductExportColumns)
}

func TestStatusLabels(t *testing.T) {
	require.Equal(t, "Aktif", statusLabel(true))
	require.Equal(t, "Nonaktif", statusLabel(false))
}

// writeCSV must produce RFC 4180 quoting: a comma, a quote and a real newline all force
// the field to be quoted, and an embedded quote is doubled.
func TestWriteCSVQuotesLikeRFC4180(t *testing.T) {
	out := writeCSV(
		[]string{"a", "b", "c", "d"},
		[][]string{{"simple", "has,comma", `has"quote`, "line\nbreak"}},
	)
	// Strip the UTF-8 BOM Excel needs before comparing the body.
	require.Equal(t,
		"a,b,c,d\nsimple,\"has,comma\",\"has\"\"quote\",\"line\nbreak\"\n",
		string(out[3:]),
	)
}

// A product name containing a comma used to shift every following column, because the
// reader split each line on "," instead of honouring quotes. That silently mis-imported
// the category, unit, prices and stock of any such product.
func TestParseProductCSVSurvivesQuotedComma(t *testing.T) {
	const doc = `No,Kode Barang,Nama Barang,Kategori,Satuan,Harga Beli,Harga Jual,Stok,Minimum Stok,Status,Barcode,Deskripsi
1,BRG-001,"Ocha, 500ml",Minuman,Botol,4000,8000,24,5,Aktif,899123,"Isi 500 ml, dingin"
`
	rows, err := parseProductCSV([]byte(doc))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, "Ocha, 500ml", rows[0].name)
	require.Equal(t, "Minuman", rows[0].category)
	require.Equal(t, "Botol", rows[0].unit)
	require.Equal(t, int64(8000), rows[0].sellPrice)
	require.Equal(t, 24, rows[0].stock)
	require.Equal(t, "Isi 500 ml, dingin", rows[0].description)
}

// A row missing trailing columns imports as empty fields rather than failing the file,
// which is how the hand-rolled reader behaved and how operators' spreadsheets are.
func TestParseProductCSVToleratesShortRow(t *testing.T) {
	const doc = `No,Nama Barang,Kategori,Harga Jual
1,Ocha,Minuman,8000
2,Kopi
`
	rows, err := parseProductCSV([]byte(doc))
	require.NoError(t, err)
	require.Len(t, rows, 2)
	require.Equal(t, "Kopi", rows[1].name)
	require.Equal(t, "", rows[1].category)
	require.Equal(t, int64(0), rows[1].sellPrice)
}

// Header matching must tolerate the ways a spreadsheet mangles a header.
func TestNormaliseHeader(t *testing.T) {
	require.Equal(t, "kode barang", normaliseHeader("Kode Barang"))
	require.Equal(t, "kode barang", normaliseHeader("  KODE_BARANG "))
	require.Equal(t, "minimum stok", normaliseHeader("Minimum-Stok"))
	require.Equal(t, "harga beli", normaliseHeader("Harga  Beli"))
}
