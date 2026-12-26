package prusalink

import (
	"errors"
	"strings"
	"testing"
)

// measuredChallenge is the challenge the reference printer sends: a realm, a nonce and
// stale, with no qop and no algorithm. It is why this client is RFC 2069 rather than an
// approximation of RFC 2617.
const measuredChallenge = `Digest realm="Printer API", nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093", stale=false`

// TestDigestChallenge is §15.1's test: the measured challenge parses, the five RFC 2069
// fields are in the header, algorithm is copied when the challenge carries one, and a
// wrong password produces a different response.
func TestDigestChallenge(t *testing.T) {
	t.Parallel()

	challenge, err := ParseChallenge(measuredChallenge)
	if err != nil {
		t.Fatalf("parse the measured challenge: %v", err)
	}

	if challenge.Realm != "Printer API" || challenge.Nonce != "dcd98b7102dd2f0e8b11d0f600bfb0c093" {
		t.Fatalf("challenge = %+v", challenge)
	}

	if challenge.UsesQOP() {
		t.Fatal("the measured challenge carries no qop")
	}

	if challenge.Stale {
		t.Fatal("stale was read as true")
	}

	header, err := Authorization("maker", "secret", "GET", "/usb/rich/fence/FENCEP~1.GCO", challenge)
	if err != nil {
		t.Fatalf("build the header: %v", err)
	}

	if !strings.HasPrefix(header, "Digest ") {
		t.Fatalf("header = %q, want a Digest header", header)
	}

	for _, field := range []string{
		`username="maker"`,
		`realm="Printer API"`,
		`nonce="dcd98b7102dd2f0e8b11d0f600bfb0c093"`,
		`uri="/usb/rich/fence/FENCEP~1.GCO"`,
		`response="`,
	} {
		if !strings.Contains(header, field) {
			t.Errorf("the header %q does not carry %s", header, field)
		}
	}

	// Six fields at most, and no qop fields: cnonce and nc are absent because the
	// challenge carries no qop.
	if strings.Contains(header, "cnonce") || strings.Contains(header, "nc=") || strings.Contains(header, "qop") {
		t.Fatalf("the header carries a qop field the challenge never asked for: %q", header)
	}

	if strings.Contains(header, "secret") {
		t.Fatal("the password is in the header")
	}

	// A wrong password is a different response, which is the printer's own test.
	wrong, err := Authorization("maker", "wrong", "GET", "/usb/rich/fence/FENCEP~1.GCO", challenge)
	if err != nil {
		t.Fatalf("build the header for the wrong password: %v", err)
	}

	if wrong == header {
		t.Fatal("a wrong password produced the same response")
	}
}

// TestDigestResponseVector holds the arithmetic to a value computed outside this module:
// MD5( MD5(user:realm:password) : nonce : MD5(method:uri) ). A response checked against
// its own implementation is not checked at all.
func TestDigestResponseVector(t *testing.T) {
	t.Parallel()

	challenge := Challenge{Realm: "Printer API", Nonce: "dcd98b7102dd2f0e8b11d0f600bfb0c093"}

	const want = "89f6efe584ce906af5e125ebf4c60157"

	if got := DigestResponse("maker", "secret", "GET", "/usb/rich/fence/FENCEP~1.GCO", challenge); got != want {
		t.Fatalf("response = %s, want %s", got, want)
	}
}

// TestDigestAlgorithmIsCopied is the one optional field: algorithm travels when the
// challenge carries one, and nothing is invented when it does not.
func TestDigestAlgorithmIsCopied(t *testing.T) {
	t.Parallel()

	withAlgorithm := `Digest realm="Printer API", nonce="abc", algorithm=MD5, qop=""`

	challenge, err := ParseChallenge(withAlgorithm)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if challenge.Algorithm != "MD5" {
		t.Fatalf("algorithm = %q", challenge.Algorithm)
	}

	header, err := Authorization("maker", "secret", "GET", "/x", challenge)
	if err != nil {
		t.Fatalf("build the header: %v", err)
	}

	if !strings.Contains(header, "algorithm=MD5") {
		t.Fatalf("header = %q, want the algorithm copied", header)
	}

	plain := Challenge{Realm: "Printer API", Nonce: "abc"}

	header, err = Authorization("maker", "secret", "GET", "/x", plain)
	if err != nil {
		t.Fatalf("build the header: %v", err)
	}

	if strings.Contains(header, "algorithm") {
		t.Fatalf("header = %q, want no algorithm the challenge did not carry", header)
	}
}

// TestDigestRefusals holds the three things this client refuses rather than
// approximating: no challenge, an incomplete one, and one that asks for qop.
func TestDigestRefusals(t *testing.T) {
	t.Parallel()

	if _, err := ParseChallenge("Bearer abc"); !errors.Is(err, ErrNoChallenge) {
		t.Fatalf("a Bearer answer parsed as a digest challenge: %v", err)
	}

	if _, err := ParseChallenge(`Digest realm="Printer API"`); !errors.Is(err, ErrChallengeIncomplete) {
		t.Fatalf("a challenge with no nonce parsed: %v", err)
	}

	qop, err := ParseChallenge(`Digest realm="Printer API", nonce="abc", qop="auth"`)
	if err != nil {
		t.Fatalf("parse the qop challenge: %v", err)
	}

	if !qop.UsesQOP() {
		t.Fatal("a challenge carrying qop read as none")
	}

	if _, err = Authorization("maker", "secret", "GET", "/x", qop); !errors.Is(err, ErrQOPUnsupported) {
		t.Fatalf("a qop challenge was answered: %v", err)
	}

	if _, err = Authorization("ma\"ker", "secret", "GET", "/x", Challenge{Realm: "r", Nonce: "n"}); !errors.Is(err, ErrBadValue) {
		t.Fatalf("a username with a quote built a header: %v", err)
	}
}

// TestDigestChallengeWithACommaInAValue holds the field splitter: a realm or a nonce with
// a comma inside its quotes is one value, not two fields.
func TestDigestChallengeWithACommaInAValue(t *testing.T) {
	t.Parallel()

	challenge, err := ParseChallenge(`Digest realm="Printer, API", nonce="a,b,c", opaque="x"`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if challenge.Realm != "Printer, API" || challenge.Nonce != "a,b,c" || challenge.Opaque != "x" {
		t.Fatalf("challenge = %+v", challenge)
	}
}

// TestHeaderURI is the small helper a caller uses so a path with a space in it never
// becomes a broken header.
func TestHeaderURI(t *testing.T) {
	t.Parallel()

	got, err := HeaderURI("usb", "rich/fence/FENCEP~1.GCO")
	if err != nil {
		t.Fatalf("build a uri: %v", err)
	}

	if got != "/usb/rich/fence/FENCEP~1.GCO" {
		t.Fatalf("uri = %q", got)
	}

	if _, err = HeaderURI("usb", "a\"b.gcode"); err == nil {
		t.Fatal("a name with a quote built a uri")
	}
}
