package main

import (
	"encoding/json"
	"fmt"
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

// errFrom makes one plain error with a sentence, for a fake that must fail a call.
func errFrom(sentence string) error { return fmt.Errorf("%s", sentence) }

// TestInventoryMatchesRegistrations is MR-15's three numbers caught earlier: the design's table
// rows, the registrations in routes.go, and openapi.json's path count plus one — because
// /printers carries two operations on one path, so the operation count is the row count and the
// path count is one fewer.
func TestInventoryMatchesRegistrations(t *testing.T) {
	rows := table()

	if len(rows) != 12 {
		t.Fatalf("routes = %d, want the twelve registrations of §9.1", len(rows))
	}

	fragment, err := routesapi.ParseFragment(openAPI)
	if err != nil {
		t.Fatalf("openapi.json is refused by the host's own reader: %v", err)
	}

	paths := fragment.Paths()

	if len(paths) != 10 {
		t.Fatalf("openapi.json declares %d paths, want ten: %v", len(paths), paths)
	}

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

	counted, err := countOperations(openAPI)
	if err != nil {
		t.Fatalf("count openapi.json's operations: %v", err)
	}

	if counted != operations {
		t.Fatalf("openapi.json declares %d operations and routes.go registers %d", counted, operations)
	}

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

// TestNoCatchAllIsRegistered is ui §1's rule: the bundle's two screens are hash routes, so a path
// that matches none of the nine gets the host's own 404 rather than a page from this module.
func TestNoCatchAllIsRegistered(t *testing.T) {
	handler := routes()

	recorded := httptest.NewRecorder()
	handler.ServeHTTP(recorded, httptest.NewRequest(http.MethodGet, "/details", nil))

	if recorded.Code != http.StatusNotFound {
		t.Fatalf("GET /details answered %d, want the mux's own 404", recorded.Code)
	}
}

// TestMutatingRefusesAnUndeclaredAction holds the one wrapper's guard: a non-GET route that
// declares no action would be registered and never checked, so registration refuses it rather
// than serving it.
func TestMutatingRefusesAnUndeclaredAction(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a mutating route with no action was registered")
		}
	}()

	mutating(http.NewServeMux(), "POST /nothing", "", func(http.ResponseWriter, *http.Request) {})
}

// TestOnlyRoutesGoThroughTheWrapper is R7's source-walk: the only place a pattern is registered is
// routes.go, so no registration can skip the wrapper. Two registrations exist — the one a GET
// takes, and the one inside mutating — and a third would be a route that skips the caller check.
func TestOnlyRoutesGoThroughTheWrapper(t *testing.T) {
	source, err := readSource("routes.go")
	if err != nil {
		t.Fatalf("read routes.go: %v", err)
	}

	if got := strings.Count(source, "mux.HandleFunc("); got != 2 {
		t.Fatalf("routes.go registers a pattern in %d places, want the two: a registration outside them skips the caller check", got)
	}

	// Every non-GET registration reaches `mutating`, by the table's own action field.
	for _, held := range table() {
		if held.method == http.MethodGet {
			continue
		}

		if !strings.Contains(source, "mutating(mux, pattern, held.action, held.handler)") {
			t.Fatal("routes() does not pass a non-GET registration through mutating")
		}
	}
}

// TestNoPrincipalRefuses is R12's first half: every route in the table, no principal, a refusal —
// and never an answer built for nobody.
func TestNoPrincipalRefuses(t *testing.T) {
	held := newHarness(t)

	for _, one := range table() {
		recorded := held.call(one.method, one.pattern, "", "", `{}`)

		if recorded.Code != http.StatusUnauthorized {
			t.Errorf("%s %s answered %d with no principal, want 401", one.method, one.pattern, recorded.Code)
		}

		if got := faultCode(t, recorded); got != "NO_PRINCIPAL" {
			t.Errorf("%s %s answered %q, want NO_PRINCIPAL", one.method, one.pattern, got)
		}
	}
}

// TestHostErrorRefuses is R12's second half: a fleet call that errors refuses every reading route
// rather than answering an empty or a full list. The cache is a cache, never a fallback.
func TestHostErrorRefuses(t *testing.T) {
	held := newHarness(t)

	held.fleet.mu.Lock()
	held.fleet.listErr = errFrom("the host is not answering device.list")
	held.fleet.mu.Unlock()

	for _, one := range []struct{ method, path, query string }{
		{http.MethodGet, "/printers", ""},
		{http.MethodGet, "/files", ""},
		{http.MethodGet, "/status", ""},
		{http.MethodGet, "/live", "printer=" + printerA},
	} {
		recorded := held.call(one.method, one.path, one.query, alice, nil)

		if recorded.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s answered %d with the host erroring, want 503", one.method, one.path, recorded.Code)
		}

		if got := faultCode(t, recorded); got != "FLEET_UNAVAILABLE" {
			t.Errorf("%s %s answered %q, want FLEET_UNAVAILABLE", one.method, one.path, got)
		}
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
