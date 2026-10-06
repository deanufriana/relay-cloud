package architecture

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	httpapi "gitlab.com/pos-system3031735/server/internal/adapter/http"
	"gitlab.com/pos-system3031735/server/internal/adapter/http/handler"
	"gitlab.com/pos-system3031735/server/internal/config"
	"gitlab.com/pos-system3031735/server/internal/platform/httpx"
)

// specPath is the SOURCE of the contract: `docs/openapi.yaml`. The Dockerfile copies it to
// `app/api/openapi.yaml` inside the image, because `internal/app` reads the served spec from
// the relative path `api/openapi.yaml`. Reading that path here tested the image layout from
// the repository, where it does not exist, and the gate silently failed for every route.
const specPath = "../../docs/openapi.yaml"

var httpMethods = map[string]bool{"GET": true, "POST": true, "PATCH": true, "PUT": true, "DELETE": true}

// openAPISpec is the slice of api/openapi.yaml these tests need. Extra fields are ignored,
// so the document can grow without touching this.
type openAPISpec struct {
	OpenAPI    string                    `yaml:"openapi"`
	Paths      map[string]map[string]any `yaml:"paths"`
	Components struct {
		Schemas map[string]any `yaml:"schemas"`
	} `yaml:"components"`
}

func loadSpec(t *testing.T) (*openAPISpec, []byte) {
	t.Helper()
	raw, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read %s: %v", specPath, err)
	}
	var s openAPISpec
	if err := yaml.Unmarshal(raw, &s); err != nil {
		t.Fatalf("%s is not valid YAML: %v", specPath, err)
	}
	return &s, raw
}

// TestOpenAPISpecIsWellFormed covers the DoD §14.1 requirement that the spec parses and that
// every $ref resolves. A spec is hand-maintained (README deviation #12, no oapi-codegen), so
// nothing else catches a typo in a schema name; an unresolvable $ref silently breaks every
// tool that reads the contract.
func TestOpenAPISpecIsWellFormed(t *testing.T) {
	s, raw := loadSpec(t)

	if !strings.HasPrefix(s.OpenAPI, "3.") {
		t.Errorf("openapi = %q, want a 3.x document", s.OpenAPI)
	}
	if len(s.Paths) == 0 {
		t.Fatal("paths is empty; the spec documents no endpoints")
	}

	refs := regexp.MustCompile(`#/components/schemas/([A-Za-z0-9_]+)`).FindAllStringSubmatch(string(raw), -1)
	for _, m := range refs {
		if _, ok := s.Components.Schemas[m[1]]; !ok {
			t.Errorf("$ref to %q, which is not defined under components.schemas", m[1])
		}
	}

	ops := 0
	for _, item := range s.Paths {
		for method := range item {
			if httpMethods[strings.ToUpper(method)] {
				ops++
			}
		}
	}
	t.Logf("openapi %s: %d paths, %d operations, %d schemas, %d $refs",
		s.OpenAPI, len(s.Paths), ops, len(s.Components.Schemas), len(refs))
}

// TestOpenAPISpecCoversEveryRoute asserts the spec documents every route the server actually
// registers, so a new endpoint cannot ship undocumented.
//
// The routes come from gin itself rather than from grepping router.go: Engine.Routes() is the
// ground truth after group prefixes and route ordering are applied, so this cannot drift from
// the running server. Only the router-to-spec direction is checked, the spec also documents
// phase-4/6 endpoints that are not registered yet, which is deliberate, so the reverse
// direction would be wrong.
func TestOpenAPISpecCoversEveryRoute(t *testing.T) {
	s, raw := loadSpec(t)

	documented := make(map[string]bool, len(s.Paths))
	for path, item := range s.Paths {
		for method := range item {
			if httpMethods[strings.ToUpper(method)] {
				documented[strings.ToUpper(method)+" "+path] = true
			}
		}
	}

	// A minimal Deps is enough to build the router: handlers only store their service, and
	// nothing is called until a request arrives. OpenAPISpec is passed so /openapi.yaml
	// registers and is checked like any other route.
	cfg := config.Config{}
	cfg.Server.BasePath = "/api/v1"
	metrics := httpx.NewMetrics()
	engine := httpapi.New(httpapi.Deps{
		Config:      cfg,
		Health:      handler.NewHealthHandler("test", "test", time.Now(), nil),
		Metrics:     handler.NewMetricsHandler(metrics.Render),
		MetricsR:    metrics,
		OpenAPISpec: raw,
	})

	base := cfg.Server.BasePath
	for _, r := range engine.Routes() {
		if !httpMethods[r.Method] {
			continue
		}
		// gin spells a path param ":id"; OpenAPI spells it "{id}".
		path := regexp.MustCompile(`:([A-Za-z0-9_]+)`).ReplaceAllString(r.Path, "{$1}")
		path = strings.TrimPrefix(path, base)
		if path == "" {
			path = "/"
		}
		if !documented[r.Method+" "+path] {
			t.Errorf("route %s %s is registered but not documented in %s.\n"+
				"Add it to docs/openapi.yaml: an undocumented endpoint is invisible to every client.",
				r.Method, path, filepath.Base(specPath))
		}
	}
}
