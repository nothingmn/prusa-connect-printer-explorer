package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync"
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/bridge"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/enrich"
	"github.com/nothingmn/prusa-connect-printer-explorer/internal/prusalink"
)

// picture is the PNG the fake printer answers, and the bytes a relayed response must carry.
//
//nolint:gochecknoglobals // one fixture the tests share.
var picture = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x01, 0x02, 0x03}

// withPrusaLink gives one harness a configured, answering PrusaLink and binds it to printer A.
//
// The client's address stays the printer's own — plain http on port 80 — and its transport sends the
// request to a test server, which is the only way a test can stand in for a printer without binding
// port 80.
func (h *harness) withPrusaLink(t *testing.T, route http.Handler) *fakePrinter {
	t.Helper()

	printer := &fakePrinter{route: route, served: map[string]int{}}

	printer.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="Printer API", nonce="n1", stale=false`)
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		printer.mu.Lock()
		printer.served[r.URL.Path]++
		printer.mu.Unlock()

		printer.route.ServeHTTP(w, r)
	}))

	t.Cleanup(printer.server.Close)

	target, err := url.Parse(printer.server.URL)
	if err != nil {
		t.Fatalf("parse the test server's URL: %v", err)
	}

	// The slot's client dials the printer's own address, and its transport decides where that
	// request lands: the test server, which is the only way to stand in for a printer without
	// binding port 80.
	h.app.bridges = bridge.New(
		bridge.Defaults{HeadRead: true, FullRead: false, DailyMB: 500},
		[]bridge.Spec{{Number: 1, URL: "http://10.0.0.114", User: "maker", Password: "secret"}},
		prusalink.Options{Transport: toServer{target: target, inner: &http.Transport{}}},
	)
	h.app.bridges.Bind(map[string]string{printerA: "10.0.0.114"},
		map[string]string{printerA: nameA, printerB: nameB})

	// The worker reads through the same bridge, because the binding is the address rule's second
	// stage: a worker with no client binds nothing, and the route would relay for nobody.
	h.app.enrich = enrich.New(nil, h.store, h.app.publisher, enrich.Options{
		Logf:      func(string, ...any) {},
		HeadRead:  true,
		DailyMB:   500,
		Client:    h.app.bridges.ClientFor,
		PrefsFor:  h.app.bridgePrefs,
		LightDone: h.app.walk.LightComplete,
	})
	h.app.enrich.SetOffReason(nil)

	return printer
}

// toServer sends every request to one test server, keeping the path, the query and every header.
type toServer struct {
	target *url.URL
	inner  http.RoundTripper
}

func (s toServer) RoundTrip(request *http.Request) (*http.Response, error) {
	copied := request.Clone(request.Context())
	copied.URL.Scheme = s.target.Scheme
	copied.URL.Host = s.target.Host
	copied.Host = s.target.Host

	return s.inner.RoundTrip(copied)
}

// fakePrinter is one PrusaLink the module can relay from.
type fakePrinter struct {
	server *httptest.Server
	route  http.Handler

	mu     sync.Mutex
	served map[string]int
}

// asked is how many times one path was answered.
func (p *fakePrinter) asked(path string) int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.served[path]
}

// TestThumbnailRelay is AC-17: with PrusaLink configured and answering, a caller who may view the
// printer sees the picture, the answer is `no-store`, no bytes are kept anywhere, and the hint is
// learned in memory alone.
func TestThumbnailRelay(t *testing.T) {
	held := newHarness(t)

	before := sha256Of(t, held.indexFile(printerA))

	printer := held.withPrusaLink(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/thumb/l/usb/rich/fence/FENCEP~1.GCO":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(picture)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	recorded := held.call(http.MethodGet, "/thumbnail", "printer="+printerA+"&path="+fileA, alice, nil)

	if recorded.Code != http.StatusOK {
		t.Fatalf("/thumbnail answered %d: %s", recorded.Code, recorded.Body.String())
	}

	if got := recorded.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("the content type is %q", got)
	}

	if got := recorded.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("the answer's Cache-Control is %q, want no-store", got)
	}

	if recorded.Body.Len() != len(picture) {
		t.Fatalf("the relayed picture is %d bytes, want %d", recorded.Body.Len(), len(picture))
	}

	if got := printer.asked("/thumb/l/usb/rich/fence/FENCEP~1.GCO"); got != 1 {
		t.Fatalf("the printer was asked for the picture %d times, want once", got)
	}

	// Nothing of it is written: the index is untouched, and no document holds image bytes.
	if after := sha256Of(t, held.indexFile(printerA)); after != before {
		t.Fatal("the index document changed under one picture")
	}

	entries, err := os.ReadDir(held.dir + "/printers/" + printerA + "/meta")
	if err == nil && len(entries) != 0 {
		t.Fatalf("the metadata directory holds %d documents after a picture", len(entries))
	}

	// And the hint is in memory, keyed by printer and version.
	snapshot, _ := held.app.publisher.Get(printerA)
	record, _ := snapshot.File(fileA)

	if got, present := held.app.hints.Get(hintKey(printerA, record.Version)); !present || got != "present" {
		t.Fatalf("the hint is %q (present=%v), want present", got, present)
	}
}

// TestThumbnailResolveFindsThePrintersOwnName is §9.9 step 3: a 404 on the guessed path is corrected
// by the printer's own resolve, and the picture the printer names is fetched.
func TestThumbnailResolveFindsThePrintersOwnName(t *testing.T) {
	held := newHarness(t)

	printer := held.withPrusaLink(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/files/usb/FENCEP~1.GCO":
			_, _ = w.Write([]byte(`{"refs":{"thumbnail":"/thumb/l/usb/FENCE~1.GCO"}}`))
		case "/thumb/l/usb/FENCE~1.GCO":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(picture)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))

	recorded := held.call(http.MethodGet, "/thumbnail", "printer="+printerA+"&path="+fileA, alice, nil)

	if recorded.Code != http.StatusOK {
		t.Fatalf("/thumbnail answered %d: %s", recorded.Code, recorded.Body.String())
	}

	if got := printer.asked("/api/v1/files/usb/FENCEP~1.GCO"); got != 1 {
		t.Fatalf("the resolve was asked %d times, want once", got)
	}

	if got := printer.asked("/thumb/l/usb/FENCE~1.GCO"); got != 1 {
		t.Fatalf("the printer's own picture path was fetched %d times, want once", got)
	}
}

// TestThumbnailAbsentIsNoThumbnail is the other side of step 3: a 404 **after a successful resolve**
// is the one signal of *no picture*, and the hint records it.
func TestThumbnailAbsentIsNoThumbnail(t *testing.T) {
	held := newHarness(t)

	held.withPrusaLink(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/files/usb/FENCEP~1.GCO" {
			_, _ = w.Write([]byte(`{"refs":{"thumbnail":"/thumb/l/usb/FENCE~1.GCO"}}`))

			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))

	recorded := held.call(http.MethodGet, "/thumbnail", "printer="+printerA+"&path="+fileA, alice, nil)

	if recorded.Code != http.StatusNotFound {
		t.Fatalf("/thumbnail answered %d, want 404 NO_THUMBNAIL", recorded.Code)
	}

	if got := faultCode(t, recorded); got != "NO_THUMBNAIL" {
		t.Fatalf("the refusal is %q, want NO_THUMBNAIL", got)
	}

	snapshot, _ := held.app.publisher.Get(printerA)
	record, _ := snapshot.File(fileA)

	if got, present := held.app.hints.Get(hintKey(printerA, record.Version)); !present || got != "absent" {
		t.Fatalf("the hint is %q (present=%v), want absent", got, present)
	}
}

// TestThumbnailFailedResolveIsNotAnAbsence is FR-91: a resolve that fails is a failure, never a
// *no picture*.
func TestThumbnailFailedResolveIsNotAnAbsence(t *testing.T) {
	held := newHarness(t)

	held.withPrusaLink(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/files/usb/FENCEP~1.GCO" {
			w.WriteHeader(http.StatusInternalServerError)

			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))

	recorded := held.call(http.MethodGet, "/thumbnail", "printer="+printerA+"&path="+fileA, alice, nil)

	if recorded.Code != http.StatusServiceUnavailable {
		t.Fatalf("/thumbnail answered %d, want 503 PREVIEW_UNAVAILABLE", recorded.Code)
	}

	if got := faultCode(t, recorded); got != "PREVIEW_UNAVAILABLE" {
		t.Fatalf("the refusal is %q, want PREVIEW_UNAVAILABLE", got)
	}
}

// hintKey is the hint cache's key for one file version.
func hintKey(printerID, version string) string {
	return printerID + "\x00" + version
}
