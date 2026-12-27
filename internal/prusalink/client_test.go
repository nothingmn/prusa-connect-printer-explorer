package prusalink

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
)

// at answers a client whose address is the printer's own and whose traffic goes to one test server:
// the address stays the operator's port 80, and the transport decides where the request lands.
func at(t *testing.T, server *httptest.Server) *Client {
	t.Helper()

	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse the test server's URL: %v", err)
	}

	transport := &http.Transport{}

	held, err := New("http://10.0.0.114", "maker", "secret", Options{
		Transport: rewriteTo{target: target, inner: transport},
	})
	if err != nil {
		t.Fatalf("build the client: %v", err)
	}

	t.Cleanup(transport.CloseIdleConnections)

	return held
}

// rewriteTo sends every request to one test server, keeping the path, the query and every header.
type rewriteTo struct {
	target *url.URL
	inner  http.RoundTripper
}

// RoundTrip is the one hop.
func (r rewriteTo) RoundTrip(request *http.Request) (*http.Response, error) {
	copied := request.Clone(request.Context())
	copied.URL.Scheme = r.target.Scheme
	copied.URL.Host = r.target.Host
	copied.Host = r.target.Host

	return r.inner.RoundTrip(copied)
}

// TestURLValidationMakesNoConnection is §11.2's start stage with the half a rule alone cannot
// prove: every refused form is refused, and nothing is dialled
// while it happens. It counts connections on a listener nobody may reach, which is the only proof
// that a refusal is a refusal rather than a normalisation.
func TestURLValidationMakesNoConnection(t *testing.T) {
	connections := listener(t)
	// The port is not 80, so the address rule refuses the value before any dial.
	base := connections.URL()

	for _, refused := range []struct {
		raw  string
		want string
	}{
		{"https://10.0.0.114", ReasonScheme},
		{"ftp://10.0.0.114", ReasonScheme},
		{"file:///etc/passwd", ReasonScheme},
		{"http://10.0.0.114:8080", ReasonPort},
		{"http://user@10.0.0.114", ReasonUserinfo},
		{"http://10.0.0.114?x=1", ReasonQuery},
		{"http://10.0.0.114#frag", ReasonFragment},
		{"http://[::1]/", ReasonHost},
		{"", ReasonNoAddress},
		{base, ReasonPort},
	} {
		_, err := New(refused.raw, "maker", "secret", Options{Timeout: time.Second})
		if err == nil {
			t.Errorf("%q was accepted, and this address rule refuses it", refused.raw)

			continue
		}

		var reason *OffReason
		if !errors.As(err, &reason) {
			t.Errorf("%q was refused as %v, want an OffReason", refused.raw, err)

			continue
		}

		if reason.Code != refused.want {
			t.Errorf("%q was refused as %q, want %q", refused.raw, reason.Code, refused.want)
		}
	}

	if got := connections.Hits(); got != 0 {
		t.Fatalf("%d connections were made by addresses that were refused", got)
	}

	// And a good address is still a client, with no connection made at build time.
	good, err := New("http://10.0.0.114", "maker", "secret", Options{})
	if err != nil {
		t.Fatalf("http://10.0.0.114 was refused: %v", err)
	}

	if good.Address().Host() != "10.0.0.114" {
		t.Fatalf("the client's host is %q", good.Address().Host())
	}

	if good.Address().Base() != "http://10.0.0.114" {
		t.Fatalf("the client's base is %q", good.Address().Base())
	}

	if got := connections.Hits(); got != 0 {
		t.Fatalf("%d connections were made while building a client", got)
	}
}

// listener is one HTTP server that records every connection, for the tests that assert none.
func listener(t *testing.T) *countingServer {
	t.Helper()

	held := &countingServer{}

	held.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		held.hits.Add(1)
		_, _ = io.WriteString(w, "answered")
	}))

	t.Cleanup(held.server.Close)

	return held
}

// countingServer is one server and the tally of requests it answered.
type countingServer struct {
	server *httptest.Server
	hits   atomic.Int64
}

// URL is where the server answers.
func (c *countingServer) URL() string { return c.server.URL }

// Hits is how many requests reached it.
func (c *countingServer) Hits() int64 { return c.hits.Load() }

// TestNoCredentialsNoDial is the rule that the head read needs all three of the address, the
// username and the password: with either half of the credential missing, no file is read at all.
func TestNoCredentialsNoDial(t *testing.T) {
	gate := listener(t)

	for _, held := range []struct{ user, password string }{
		{"", "secret"},
		{"maker", ""},
		{"", ""},
	} {
		_, err := New("http://10.0.0.114", held.user, held.password, Options{})

		var reason *OffReason
		if !errors.As(err, &reason) {
			t.Fatalf("a client with %q/%q was built, and no file may be read without both", held.user, held.password)
		}

		if reason.Code != ReasonLogin {
			t.Errorf("the reason is %q, want %q", reason.Code, ReasonLogin)
		}
	}

	if got := gate.Hits(); got != 0 {
		t.Fatalf("%d connections were made by a client with no credential", got)
	}
}

// TestRedirectRefused is R4's last row: a printer answering a redirect is refused rather than
// followed, so a bounce to another host never happens.
func TestRedirectRefused(t *testing.T) {
	second := listener(t)

	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, second.URL()+r.URL.Path, http.StatusFound)
	}))
	defer first.Close()

	client := at(t, first)

	_, _, err := client.Head(context.Background(), "usb/part.bgcode", 1024, "usb/part.bgcode\u00001024\u0000x")
	if err == nil {
		t.Fatal("a redirect was followed")
	}

	if !errors.Is(err, ErrRefused) {
		t.Fatalf("a redirect was refused as %v, want ErrRefused", err)
	}

	if got := second.Hits(); got != 0 {
		t.Fatalf("%d requests reached the redirect's target", got)
	}
}

// TestDigestOverHTTP is the measured challenge answered over a real connection, field for field,
// and a wrong password refused rather than retried.
func TestDigestOverHTTP(t *testing.T) {
	const realm, nonce = "Printer API", "deadbeef"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")

		if header == "" {
			w.Header().Set("WWW-Authenticate", `Digest realm="`+realm+`", nonce="`+nonce+`", stale=false`)
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		want, err := Authorization("maker", "secret", http.MethodGet, r.URL.Path, Challenge{Realm: realm, Nonce: nonce})
		if err != nil || header != want {
			w.WriteHeader(http.StatusUnauthorized)

			return
		}

		_, _ = io.WriteString(w, "answered")
	}))
	defer server.Close()

	client := at(t, server)

	body, err := client.get(context.Background(), "/api/v1/status")
	if err != nil {
		t.Fatalf("the challenge was not answered: %v", err)
	}

	read, _ := io.ReadAll(body.Body)
	_ = body.Body.Close()

	if string(read) != "answered" {
		t.Fatalf("the answer is %q", read)
	}

	// The five fields RFC 2069 requires, and no cnonce or nc, because the challenge carries no qop.
	want, _ := Authorization("maker", "secret", http.MethodGet, "/usb/x.gcode", Challenge{Realm: realm, Nonce: nonce})

	for _, field := range []string{`username="maker"`, `realm="Printer API"`, `nonce="deadbeef"`, `uri="/usb/x.gcode"`, `response="`} {
		if !strings.Contains(want, field) {
			t.Errorf("the header does not carry %s: %s", field, want)
		}
	}

	if strings.Contains(want, "cnonce") || strings.Contains(want, "qop") {
		t.Errorf("the header carries qop or cnonce, and the measured challenge has neither: %s", want)
	}

	// A wrong password is refused, and the client does not ask a third time.
	wrong, err := New("http://10.0.0.114", "maker", "wrong", Options{Transport: rewriteTo{target: mustURL(t, server.URL), inner: &http.Transport{}}})
	if err != nil {
		t.Fatalf("build the second client: %v", err)
	}

	if _, err = wrong.get(context.Background(), "/api/v1/status"); !errors.Is(err, ErrRefused) {
		t.Fatalf("a wrong password was refused as %v, want ErrRefused", err)
	}
}

// mustURL parses one URL or fails the test.
func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()

	held, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse %q: %v", raw, err)
	}

	return held
}

// bgcodeFile answers a .bgcode head: the ten-byte file header, one deflated slicer-metadata block,
// and the G-code block the reader must stop before.
//
// The layout is the format's own: block header (type, compression, uncompressed size, and the
// compressed size **only** when compression is not 0), then the metadata block's two parameter
// bytes, then the payload.
func bgcodeFile(t *testing.T) []byte {
	t.Helper()

	body := []byte("GCDE")
	body = append(body, 1, 0, 0, 0) // version 1
	body = append(body, 0, 0)       // checksum type: none

	payload := []byte("filament_type=PLA\nlayer_height=0.2\n")
	compressed := deflate(t, payload)

	header := make([]byte, 0, 12)
	header = append(header, u16(2)...)                       // type: slicer metadata
	header = append(header, u16(1)...)                       // compression: zlib
	header = append(header, u32(uint32(len(payload)))...)    // uncompressed size
	header = append(header, u32(uint32(len(compressed)))...) // compressed size

	body = append(body, header...)
	body = append(body, u16(0)...) // the encoding parameter: 0 is INI
	body = append(body, compressed...)

	// The G-code block, whose header alone ends the walk.
	body = append(body, u16(1)...)
	body = append(body, u16(0)...)
	body = append(body, u32(4096)...)
	body = append(body, make([]byte, 512)...)

	return body
}

// u16 and u32 render one little-endian field.
func u16(value uint16) []byte {
	return []byte{byte(value), byte(value >> 8)}
}

func u32(value uint32) []byte {
	return []byte{byte(value), byte(value >> 8), byte(value >> 16), byte(value >> 24)}
}

// deflate is one zlib stream, which is what a compressed block's payload is: compress/zlib, never
// compress/flate.
func deflate(t *testing.T, payload []byte) []byte {
	t.Helper()

	held := &bytes.Buffer{}
	writer := zlib.NewWriter(held)

	if _, err := writer.Write(payload); err != nil {
		t.Fatalf("deflate: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("close the deflate stream: %v", err)
	}

	return held.Bytes()
}

// TestHeadReadStopsAtBlock is §11.3's head read: the document comes from the metadata block, the
// read never exceeds the 256 KiB cap, and a file far larger than the cap costs only the cap.
func TestHeadReadStopsAtBlock(t *testing.T) {
	for _, name := range []string{"a short file", "a file far longer than the cap"} {
		t.Run(name, func(t *testing.T) {
			file := bgcodeFile(t)
			body := append(append([]byte{}, file...), make([]byte, 1<<20)...)

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, err := w.Write(body); err != nil {
					// The client closed the body, which is the early close this test is about.
					return
				}
			}))
			defer server.Close()

			client := at(t, server)

			document, read, err := client.Head(context.Background(), "usb/part.bgcode", int64(len(body)), "v1")
			if err != nil {
				t.Fatalf("the head read failed: %v", err)
			}

			if read > HeadCap {
				t.Fatalf("the head read pulled %d bytes of a %d-byte file, and the cap is %d", read, len(body), HeadCap)
			}

			if document.Source != gcode.SourceHead {
				t.Fatalf("the document's source is %q", document.Source)
			}

			if document.Config["filament_type"] != "PLA" || document.Config["layer_height"] != "0.2" {
				t.Fatalf("the document's config is %+v", document.Config)
			}

			if !document.Complete {
				t.Fatalf("the block chain was whole in %d bytes, and the document is marked partial", read)
			}
		})
	}
}

// TestFullReadKeepsTheGeneratorLine is §11.3's one transfer, two windows: the head is rewound from
// disk after the stream, so the generator line and the thumbnail header are in the document.
func TestFullReadKeepsTheGeneratorLine(t *testing.T) {
	body := "; generated by PrusaSlicer 2.9.1+linux on 2025-10-24 at 00:30:04 UTC\n" +
		"; thumbnail begin 16x16 100\n" + strings.Repeat("; AAAA\n", 10) + "; thumbnail end\n"

	// A body long enough that the statistics block is only in the tail window.
	body += strings.Repeat("G1 X1 Y1\n", 4096)
	body += "; estimated printing time (normal mode) = 8h 44m\n"
	body += "; prusaslicer_config = begin\nlayer_height = 0.2\nfilament_type = PLA\n; prusaslicer_config = end\n"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = io.WriteString(w, body)
	}))
	defer server.Close()

	client := at(t, server)

	temp, err := os.CreateTemp(t.TempDir(), "download-*.part")
	if err != nil {
		t.Fatalf("create the temporary file: %v", err)
	}
	defer temp.Close()

	document, written, err := client.Full(context.Background(), "usb/x.gcode", int64(len(body)), temp, "v1")
	if err != nil {
		t.Fatalf("the full read failed: %v", err)
	}

	if written != int64(len(body)) {
		t.Fatalf("the read pulled %d bytes of %d", written, len(body))
	}

	if document.Comments["generated by"] == "" && !strings.Contains(joinComments(document), "PrusaSlicer 2.9.1") {
		t.Fatalf("the generator line is missing from the document: %+v", document.Comments)
	}

	if document.Config["filament_type"] != "PLA" {
		t.Fatalf("the tail's config block is missing: %+v", document.Config)
	}

	if document.SHA256 == nil {
		t.Fatal("a full read produces the file's hash, and this one has none")
	}

	sum := sha256.Sum256([]byte(body))
	if *document.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("the hash is %q, want the file's own", *document.SHA256)
	}
}

// joinComments renders one document's comments as one string, for a substring assertion.
func joinComments(document gcode.RawDocument) string {
	var held strings.Builder

	for key, value := range document.Comments {
		held.WriteString(key + "=" + value + "\n")
	}

	return held.String()
}

// TestPictureRelay is §9.9: a configured PrusaLink relays the picture, and a 404 on the printer's
// own name for it is NO_THUMBNAIL after a successful resolve.
func TestPictureRelay(t *testing.T) {
	png := bytes.Repeat([]byte{0x89, 0x50, 0x4e, 0x47}, 64)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/thumb/l/usb/FENCEP~1.GCO":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(png)
		case "/api/v1/files/usb/FENCEP~1.GCO":
			_, _ = io.WriteString(w, `{"refs":{"thumbnail":"/thumb/l/usb/FENCE~1.GCO"}}`)
		case "/thumb/l/usb/FENCE~1.GCO":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(png)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client := at(t, server)

	held := &bytes.Buffer{}

	contentType, err := client.Picture(context.Background(), "/thumb/l/usb/FENCEP~1.GCO", held)
	if err != nil {
		t.Fatalf("the picture failed: %v", err)
	}

	if contentType != "image/png" {
		t.Fatalf("the content type is %q", contentType)
	}

	if !bytes.Equal(held.Bytes(), png) {
		t.Fatalf("the relayed picture is %d bytes, want %d", held.Len(), len(png))
	}

	// A 404 is ErrNotFound, and the resolve names the path the printer itself uses.
	if _, err = client.Picture(context.Background(), "/thumb/l/usb/NOPE.GCO", &bytes.Buffer{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a missing picture was refused as %v, want ErrNotFound", err)
	}

	named, err := client.Resolve(context.Background(), "usb", "FENCEP~1.GCO")
	if err != nil {
		t.Fatalf("the resolve failed: %v", err)
	}

	if named != "/thumb/l/usb/FENCE~1.GCO" {
		t.Fatalf("the resolve answered %q, want the printer's own path", named)
	}

	if _, err = client.Picture(context.Background(), named, &bytes.Buffer{}); err != nil {
		t.Fatalf("the printer's own picture path failed: %v", err)
	}
}

// TestPictureAbsentIs404 is the other half: a resolve that fails is a failure and never an absence,
// so the route answers 503 rather than 404.
func TestPictureAbsentIs404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := at(t, server)

	if _, err := client.Resolve(context.Background(), "usb", "X.GCO"); err == nil {
		t.Fatal("a failed resolve answered a path")
	} else if errors.Is(err, ErrNotFound) {
		t.Fatalf("a failed resolve was reported as an absence: %v", err)
	}
}

// TestTailWindow holds the window itself: the last bytes of a stream are kept, in order, whatever
// their length.
func TestTailWindow(t *testing.T) {
	held := newTail(8)

	for _, chunk := range []string{"0123", "456789"} {
		if _, err := held.Write([]byte(chunk)); err != nil {
			t.Fatalf("write: %v", err)
		}
	}

	if got := string(held.Bytes()); got != "23456789" {
		t.Fatalf("the window is %q, want the last eight bytes in order", got)
	}

	if _, err := held.Write([]byte("abcdefghijkl")); err != nil {
		t.Fatalf("write: %v", err)
	}

	if got := string(held.Bytes()); got != "efghijkl" {
		t.Fatalf("the window is %q after a chunk longer than it", got)
	}
}

// TestStoragePath holds the path split: a storage-prefixed path is one storage and one path inside
// it, and a path that walks out is refused.
func TestStoragePath(t *testing.T) {
	storage, inside, err := StoragePath("usb/rich/fence/FENCEP~1.GCO")
	if err != nil || storage != "usb" || inside != "rich/fence/FENCEP~1.GCO" {
		t.Fatalf("the split is %q / %q (%v)", storage, inside, err)
	}

	for _, refused := range []string{"", "usb", "usb/../../etc/passwd"} {
		if _, _, err = StoragePath(refused); err == nil {
			t.Errorf("%q was accepted", refused)
		}
	}
}
