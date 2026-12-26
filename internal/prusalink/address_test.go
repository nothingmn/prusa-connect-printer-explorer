package prusalink

import "testing"

// TestURLValidation is the address rule's start-stage half: every refused form of §11.2
// is refused by its own code, and a plain http address on port 80 is accepted.
//
// The design's row for this test also asserts **zero connections** on a fake listener.
// That half arrives with the client in the next wave: this package holds the rule, not
// the dial, so there is nothing here that could connect. The rule itself is the thing
// that decides, and it is what the client will call before it dials.
func TestURLValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw  string
		want string // "" for accepted
		why  string
	}{
		{"http://10.0.0.114", "", "plain http on the default port"},
		{"http://10.0.0.114:80", "", "port 80 written out is the same port"},
		{"  http://10.0.0.114  ", "", "an address with space around it is trimmed"},
		{"http://10.0.0.114/", "", "a bare slash is not a path"},

		{"https://10.0.0.114", ReasonScheme, "https is not the scheme PrusaLink answers"},
		{"ftp://10.0.0.114", ReasonScheme, "and neither is ftp"},
		{"file:///etc/passwd", ReasonScheme, "a file URL names no host at all"},
		{"10.0.0.114", ReasonScheme, "an address with no scheme is not a URL"},
		{"", ReasonNoAddress, "no address is the default state, not a fault"},
		{"   ", ReasonNoAddress, "and so is whitespace"},

		{"http://10.0.0.114:8080", ReasonPort, "the client dials 80 and nothing else"},
		{"http://user@10.0.0.114", ReasonUserinfo, "the credential is the option pair"},
		{"http://user:pass@10.0.0.114", ReasonUserinfo, "and a password in the URL is refused too"},

		{"http://10.0.0.114/usb", ReasonPath, "no path"},
		{"http://10.0.0.114?x=1", ReasonPath, "no query"},
		{"http://10.0.0.114#frag", ReasonPath, "no fragment"},
		{"http://10.0.0.114/usb?x=1", ReasonPath, "and none of them together"},

		{"http://[::1]/", ReasonHost, "a bare IPv6 literal is a host shape this rule refuses"},
		{"http://", ReasonHost, "a URL with no host"},
	}

	for _, held := range cases {
		address, reason := ValidateURL(held.raw)

		switch {
		case held.want == "" && reason != nil:
			t.Errorf("ValidateURL(%q) was refused with %s: %s", held.raw, reason.Code, reason.Sentence)
		case held.want != "" && reason == nil:
			t.Errorf("ValidateURL(%q) was accepted as %q, want %s: %s", held.raw, address.Host(), held.want, held.why)
		case held.want != "" && reason.Code != held.want:
			t.Errorf("ValidateURL(%q) refused with %s, want %s", held.raw, reason.Code, held.want)
		}
	}
}

// TestValidationOrder is §11.2's two stages: the shape is refused before any device
// answer exists, the host is refused only once a printer has reported its own address,
// and a later match **clears** the reason — so an address refused while nothing had
// answered starts working as soon as something does.
func TestValidationOrder(t *testing.T) {
	t.Parallel()

	// Stage one: shape only. Nothing has answered, and a good address is accepted.
	address, reason := ValidateURL("http://10.0.0.114")
	if reason != nil {
		t.Fatalf("a good address was refused at start with %s", reason.Code)
	}

	// Stage two, before any printer's address is known: there is nothing to compare
	// against, and the rule is not asked.
	if address.IsZero() {
		t.Fatal("the address is zero after validation")
	}

	// Stage two, with a printer that reports another address: refused, by name.
	if held := Bind(address, "10.0.0.115"); held == nil || held.Code != ReasonHost {
		t.Fatalf("a foreign host was accepted: %v", held)
	}

	// The same address, once a printer reports it: cleared.
	if held := Bind(address, "10.0.0.114"); held != nil {
		t.Fatalf("a matching address was still refused with %s", held.Code)
	}

	// The clearing is a value, not a latch: an address that matched and then stopped
	// matching is refused again on the next pass.
	if held := Bind(address, "10.0.0.115"); held == nil {
		t.Fatal("the reason did not come back when the binding stopped matching")
	}
}

// TestForeignHostIsRefused is MR-8's foreign host and AC-20's fifth form: a host no
// printer reports is url-host, and enrichment is off with that name.
func TestForeignHostIsRefused(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"http://example.com", "http://10.0.0.115", "http://printer.local"} {
		address, reason := ValidateURL(raw)
		if reason != nil {
			t.Fatalf("%q was refused at the shape stage with %s, and the shape is fine", raw, reason.Code)
		}

		if held := Bind(address, "10.0.0.114"); held == nil || held.Code != ReasonHost {
			t.Fatalf("%q was accepted as a printer's own address", raw)
		}
	}
}

// TestAddressBindsToOnePrinter holds the consequence the design states out loud: one
// address serves one printer, and every other printer has enrichment off with a reason
// that says so rather than pretending.
func TestAddressBindsToOnePrinter(t *testing.T) {
	t.Parallel()

	address, reason := ValidateURL("http://10.0.0.114")
	if reason != nil {
		t.Fatalf("the address was refused: %s", reason.Code)
	}

	printers := map[string]string{"printer-a": "10.0.0.114", "printer-b": "10.0.0.115"}

	if held := Bind(address, printers["printer-a"]); held != nil {
		t.Fatalf("the printer the address names was refused with %s", held.Code)
	}

	other := Bind(address, printers["printer-b"])
	if other == nil || other.Code != ReasonHost {
		t.Fatal("the other printer was not told it is not the one this address names")
	}

	if other.Sentence == "" {
		t.Fatal("the reason carries no sentence for a screen")
	}
}

// TestAddressForms holds the two forms a read builds from an address.
func TestAddressForms(t *testing.T) {
	t.Parallel()

	address, reason := ValidateURL("http://10.0.0.114")
	if reason != nil {
		t.Fatalf("the address was refused: %s", reason.Code)
	}

	if got := address.Base(); got != "http://10.0.0.114" {
		t.Fatalf("Base = %q", got)
	}

	if got := address.URL("/thumb/l/usb/SKULL-~1.GCO"); got != "http://10.0.0.114/thumb/l/usb/SKULL-~1.GCO" {
		t.Fatalf("URL = %q", got)
	}

	if got := address.URL("api/v1/files/usb/a.gcode"); got != "http://10.0.0.114/api/v1/files/usb/a.gcode" {
		t.Fatalf("URL without a leading slash = %q", got)
	}

	var zero Address
	if !zero.IsZero() || zero.Base() != "" || zero.URL("/x") != "" {
		t.Fatal("a zero address answers a URL")
	}
}
