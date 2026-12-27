package prusalink

import "testing"

// TestSanitisation is the tolerant-input rule of PMC-04 as one table: what a person
// pastes, what it becomes, and — for everything that cannot be removed without changing
// which printer was meant — the name of the refusal.
//
// The accepted column is the *sanitised host*, so a case that strips a scheme, a path or
// a port proves the stripping rather than merely that something was accepted.
func TestSanitisation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw   string
		want  string // the sanitised host, for an accepted value
		code  string // the refusal's name, for a refused one
		about string
	}{
		// Accepted, and what each accepted form becomes.
		{"http://10.0.0.114", "10.0.0.114", "", "plain http on the default port"},
		{"http://10.0.0.114:80", "10.0.0.114", "", "port 80 written out is stripped"},
		{"  http://10.0.0.114  ", "10.0.0.114", "", "space around the value is trimmed"},
		{"http://10.0.0.114/", "10.0.0.114", "", "a trailing slash is dropped"},
		{"http://10.0.0.114/usb/rich", "10.0.0.114", "", "a path is dropped, not refused"},
		{"http://10.0.0.114:80/some/path/", "10.0.0.114", "", "port, path and slash together"},
		{"HTTP://10.0.0.114", "10.0.0.114", "", "the scheme is read without regard to case"},
		{"http://Printer.Local", "printer.local", "", "the host is lowercased"},
		{"10.0.0.114", "10.0.0.114", "", "a bare address is what the option asks for"},
		{"printer.local", "printer.local", "", "a bare hostname too"},
		{" http://printer-01.lan:80/ ", "printer-01.lan", "", "a hostname with a hyphen and a port"},

		// Refused, each by its own name.
		{"", "", ReasonEmpty, "an empty value names nothing"},
		{"    ", "", ReasonEmpty, "and so does whitespace"},
		{"https://10.0.0.114", "", ReasonScheme, "https is refused, not stripped"},
		{"HTTPS://10.0.0.114", "", ReasonScheme, "in any case"},
		{"ftp://10.0.0.114", "", ReasonScheme, "and so is every other scheme"},
		{"file:///etc/passwd", "", ReasonScheme, "a file URL names no host at all"},
		{"http://10.0.0.114:8080", "", ReasonPort, "the client dials 80 and nothing else"},
		{"http://10.0.0.114:443", "", ReasonPort, "and a port that is not 80 is never normalised"},
		{"http://user@10.0.0.114", "", ReasonUserinfo, "the credential is the option pair"},
		{"http://user:pass@10.0.0.114", "", ReasonUserinfo, "a password in the URL is refused too"},
		{"http://10.0.0.114?x=1", "", ReasonQuery, "a query names a page, not a printer"},
		{"http://10.0.0.114#frag", "", ReasonFragment, "and so does a fragment"},
		{"http://10.0.0.114/usb?x=1", "", ReasonQuery, "a query behind a path is still a query"},
		{"http://", "", ReasonHost, "a URL with no host"},
		{"http://:80", "", ReasonHost, "a port with no host"},
		{"http://[::1]/", "", ReasonHost, "an IPv6 literal is not a host shape this rule accepts"},
		{"http://::1", "", ReasonHost, "and neither is one written without brackets"},
		// A dotted value that is not a quad is still a legal DNS host name, and the
		// hostname rule is what decides it: the bind stage is what refuses a name no
		// printer reports, which is the honest place for that refusal.
		{"http://10.0.0", "10.0.0", "", "three parts is not a quad, and is a host name"},
		{"http://10.0.0.256", "10.0.0.256", "", "and neither is a part over 255"},
		{"http://10.0.0.0114", "10.0.0.0114", "", "nor is one with a leading zero"},
		{"http://printer..local", "", ReasonHost, "an empty label is not a hostname"},
		{"http://-printer.local", "", ReasonHost, "a label may not begin with a hyphen"},
		{"http://printer_.local", "", ReasonHost, "an underscore is not a DNS-1123 character"},
		{"http://printer .local", "", ReasonHost, "nor is a space"},
	}

	for _, held := range cases {
		address, reason := Sanitise(held.raw)

		switch {
		case held.code == "" && reason != nil:
			t.Errorf("Sanitise(%q) was refused with %s, want %q: %s", held.raw, reason.Code, held.want, held.about)
		case held.code != "" && reason == nil:
			t.Errorf("Sanitise(%q) was accepted as %q, want %s: %s", held.raw, address.Host(), held.code, held.about)
		case held.code != "" && reason.Code != held.code:
			t.Errorf("Sanitise(%q) refused with %s, want %s: %s", held.raw, reason.Code, held.code, held.about)
		case held.code == "" && address.Host() != held.want:
			t.Errorf("Sanitise(%q) = %q, want %q: %s", held.raw, address.Host(), held.want, held.about)
		}

		if reason != nil && reason.Sentence == "" {
			t.Errorf("Sanitise(%q) refused with %s and no sentence for a screen", held.raw, reason.Code)
		}
	}
}

// TestValidateURLKeepsTheUnconfiguredState holds the one place the module-level rule
// differs from the slot rule: no address at all is the default state of a module nobody
// configured, not a refusal to show in red.
func TestValidateURLKeepsTheUnconfiguredState(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "   "} {
		if _, reason := ValidateURL(raw); reason == nil || reason.Code != ReasonNoAddress {
			t.Fatalf("ValidateURL(%q) = %v, want the no-address state", raw, reason)
		}
	}

	// Every other refusal is Sanitise's, by name.
	if _, reason := ValidateURL("https://10.0.0.114"); reason == nil || reason.Code != ReasonScheme {
		t.Fatalf("ValidateURL of an https address = %v, want url-scheme", reason)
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
