// Package architecture enforces layering boundaries that Go imports alone cannot check (AGENTS.md trap 5).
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

var forbidden = map[string][]string{
	"internal/domain":     {modulePath + "/internal/adapter"},
	"internal/usecase":    {modulePath + "/internal/adapter"},
	"internal/repository": {modulePath + "/internal/adapter"},
	"internal/adapter/http": {
		"github.com/jackc/pgx",
		modulePath + "/internal/adapter/postgres",
	},
}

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
								"See AGENTS.md trap 5: keep the dependency pointing inward,\n"+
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
