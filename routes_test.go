package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/prusa3d/prusa-connect/sdk/routesapi"
)

// operationMethods are the path-item members that are operations.
//
//nolint:gochecknoglobals // a fixed set this test reads.
var operationMethods = []string{"get", "put", "post", "delete", "patch", "head", "options", "trace"}

// TestInventoryMatchesRegistrations is MR-15's three numbers caught earlier: the design's
// table rows, the registrations in routes.go, and openapi.json's path count plus one —
// because /printers carries two operations on one path, so the operation count is the row
// count and the path count is one fewer.
func TestInventoryMatchesRegistrations(t *testing.T) {
	t.Parallel()

	rows := table()

	if len(rows) != 10 {
		t.Fatalf("routes = %d, want the ten registrations of §9.1", len(rows))
	}

	fragment, err := routesapi.ParseFragment(openAPI)
	if err != nil {
		t.Fatalf("openapi.json is refused by the host's own reader: %v", err)
	}

	paths := fragment.Paths()

	if len(paths) != 9 {
		t.Fatalf("openapi.json declares %d paths, want nine: %v", len(paths), paths)
	}

	// Every registration is described, and every description is a registration.
	described := make(map[string]bool, len(paths))
	for _, path := range paths {
		described[path] = true
	}

	registered := make(map[string]bool, len(rows))
	operations := 0

	for _, held := range rows {
		registered[held.pattern] = true
		operations++

		if !described[held.pattern] {
			t.Errorf("%s %s is registered and openapi.json does not describe it", held.method, held.pattern)
		}
	}

	for path := range described {
		if !registered[path] {
			t.Errorf("openapi.json describes %s and no route registers it", path)
		}
	}

	// The operations in the fragment, counted the way the design counts them.
	counted, err := countOperations(openAPI)
	if err != nil {
		t.Fatalf("count openapi.json's operations: %v", err)
	}

	if counted != operations {
		t.Fatalf("openapi.json declares %d operations and routes.go registers %d", counted, operations)
	}

	// A non-GET route declares the action it asks about, and a GET declares none.
	for _, held := range rows {
		switch {
		case held.method == http.MethodGet && held.action != "":
			t.Errorf("GET %s declares the action %q, and a read asks none", held.pattern, held.action)
		case held.method != http.MethodGet && held.action != actionOperateResource:
			t.Errorf("%s %s declares %q, want %q", held.method, held.pattern, held.action, actionOperateResource)
		}
	}
}

// countOperations counts the operations in an OpenAPI fragment.
func countOperations(document []byte) (int, error) {
	var held struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}

	if err := json.Unmarshal(document, &held); err != nil {
		return 0, err
	}

	counted := 0

	for _, item := range held.Paths {
		for method := range item {
			for _, known := range operationMethods {
				if method == known {
					counted++

					break
				}
			}
		}
	}

	return counted, nil
}

// TestEveryRouteAnswersTheRefusal holds the table to its own behaviour in this release:
// every one of the ten answers the registered NotBuilt refusal, with problem+json and the
// route's own name in it. A route that answered an empty body would draw as an empty index
// in a screen, which is the one thing this wave must not do.
func TestEveryRouteAnswersTheRefusal(t *testing.T) {
	t.Parallel()

	handler := routes()

	for _, held := range table() {
		request := httptest.NewRequest(held.method, held.pattern, nil)
		recorded := httptest.NewRecorder()

		handler.ServeHTTP(recorded, request)

		if recorded.Code != http.StatusNotImplemented {
			t.Errorf("%s %s answered %d, want %d", held.method, held.pattern, recorded.Code, http.StatusNotImplemented)
		}

		if got := recorded.Header().Get("Content-Type"); got != "application/problem+json" {
			t.Errorf("%s %s answered %q, want problem+json", held.method, held.pattern, got)
		}

		if !strings.Contains(recorded.Body.String(), "ROUTE_NOT_BUILT") {
			t.Errorf("%s %s answered %q, want the ROUTE_NOT_BUILT code", held.method, held.pattern, recorded.Body.String())
		}
	}
}

// TestNoCatchAllIsRegistered is ui §1's rule: the bundle's two screens are hash routes, so
// a path that matches none of the nine gets the host's own 404 rather than a page from this
// module.
func TestNoCatchAllIsRegistered(t *testing.T) {
	t.Parallel()

	handler := routes()

	recorded := httptest.NewRecorder()
	handler.ServeHTTP(recorded, httptest.NewRequest(http.MethodGet, "/details", nil))

	if recorded.Code != http.StatusNotFound {
		t.Fatalf("GET /details answered %d, want the mux's own 404", recorded.Code)
	}
}

// TestMutatingRefusesAnUndeclaredAction holds the one wrapper's guard: a non-GET route that
// declares no action would be registered and never checked, so registration refuses it
// rather than serving it.
func TestMutatingRefusesAnUndeclaredAction(t *testing.T) {
	t.Parallel()

	defer func() {
		if recover() == nil {
			t.Fatal("a mutating route with no action was registered")
		}
	}()

	mutating(http.NewServeMux(), "POST /nothing", "", func(http.ResponseWriter, *http.Request) {})
}

// TestOnlyRoutesGoThroughTheWrapper is R7's source-walk, in this wave's shape: the only
// place a pattern is registered is routes.go, so no registration can skip the wrapper.
func TestOnlyRoutesGoThroughTheWrapper(t *testing.T) {
	t.Parallel()

	source, err := readSource("routes.go")
	if err != nil {
		t.Fatalf("read routes.go: %v", err)
	}

	// Two registrations: the one a GET takes, and the one inside mutating.
	if got := strings.Count(source, "mux.HandleFunc("); got != 2 {
		t.Fatalf("routes.go registers a pattern in %d places, want the two: a registration outside them skips the caller check", got)
	}
}

// readSource reads one file of this package.
func readSource(name string) (string, error) {
	held, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}

	return string(held), nil
}
