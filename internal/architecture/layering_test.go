// Package architecture holds cross-cutting structural tests that no single package owns.
//
// The layering rule lives here because Go cannot express it: `internal/usecase` importing
// `internal/adapter`, or a handler importing pgx, compiles cleanly and only shows up as a
// tangled dependency later. AGENTS.md trap 5 records that nothing enforces this, so this
// file does. It is intentionally the only test in the repo that reads other packages'
// sources — everything else tests behaviour through its own API.
package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

const modulePath = "gitlab.com/pos-system3031735/server"

// forbidden maps a package directory, relative to the repo root, to the import prefixes it
// must never reach for. The adapters are the only place SQL and pgx are allowed to appear,
// and nothing inward of them may depend on an adapter at all.
var forbidden = map[string][]string{
	// domain, usecase and repository are the inside of the hexagon. They talk to each
	// other and to stdlib/third-party packages; the postgres adapter depends on their
	// interfaces, never the other way round.
	"internal/domain":     {modulePath + "/internal/adapter"},
	"internal/usecase":    {modulePath + "/internal/adapter"},
	"internal/repository": {modulePath + "/internal/adapter"},
	// Handlers bind DTOs, call usecases and hand errors to httpx. Both of these would put
	// a *gin.Context next to a pgxpool, which is the coupling the layering exists to stop.
	"internal/adapter/http": {
		"github.com/jackc/pgx",
		modulePath + "/internal/adapter/postgres",
	},
}

// TestLayeringImports fails if any package imports something its layer forbids.
//
// This is a structural guard, not a behaviour test: there is no runtime assertion to make,
// only an import edge to refuse. Run with `make test`.
func TestLayeringImports(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()

	for dir, prefixes := range forbidden {
		t.Run(dir, func(t *testing.T) {
			start := filepath.Join(root, dir)
			err := filepath.WalkDir(start, func(path string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					// Generated code and vendored trees are not ours to police.
					if d.Name() == "dbgen" || strings.HasPrefix(d.Name(), ".") {
						return fs.SkipDir
					}
					return nil
				}
				if !strings.HasSuffix(path, ".go") {
					return nil
				}
				f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
				if err != nil {
					return err
				}
				for _, imp := range f.Imports {
					got := strings.Trim(imp.Path.Value, `"`)
					for _, bad := range prefixes {
						if got == bad || strings.HasPrefix(got, bad+"/") {
							t.Errorf("%s imports %q, but %s must not depend on %q.\n"+
								"See AGENTS.md trap 5: keep the dependency pointing inward —\n"+
								"declare an interface in internal/repository and let the adapter satisfy it.",
								filepath.ToSlash(path), got, dir, bad)
						}
					}
				}
				return nil
			})
			if err != nil {
				t.Fatalf("walking %s: %v", start, err)
			}
		})
	}
}
