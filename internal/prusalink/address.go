// Package prusalink is the module's one connection outside the server: the
// printer's own PrusaLink on port 80, declared as the operator-entered
// prusalink_url option and declared again in module.yaml's single egress entry.
//
// This file holds the address rule, which is enforced where the connection is made
// and in two stages, because one of its rules needs data that does not exist yet at
// start: the address's shape is refused before the first dial, and its host is
// checked against the address Connect reports for a printer once a device answer
// exists.
package prusalink

import (
	"net/url"
	"strings"
)

// The reasons an address is refused, or enrichment is off. Each is a short code a
// log line and a status answer can name, and each carries the sentence a person
// reads.
const (
	// ReasonScheme is a scheme other than http.
	ReasonScheme = "url-scheme"
	// ReasonPort is a port other than 80.
	ReasonPort = "url-port"
	// ReasonUserinfo is a username in the URL.
	ReasonUserinfo = "url-userinfo"
	// ReasonHost is a host that is not a printer this server reports.
	ReasonHost = "url-host"
	// ReasonPath is a path, query or fragment on the URL.
	ReasonPath = "url-path"
	// ReasonLogin is a Digest login PrusaLink refused.
	ReasonLogin = "login-failed"
	// ReasonNoAddress is no address set at all, which is the default and not a
	// fault.
	ReasonNoAddress = "no-address"
)

// The sentences a person reads, one per reason. They say what is wrong in the
// operator's own terms and never which code was raised.
const (
	sentenceScheme   = "the address must be a plain http address, such as http://10.0.0.114"
	sentencePort     = "the address names a port other than 80, and PrusaLink answers on port 80 alone"
	sentenceUserinfo = "the address carries a username, and the username and password are their own settings"
	sentenceHost     = "the address is not the address this server reports for any printer it can see"
	sentencePath     = "the address carries a path, a query or a fragment, and PrusaLink is read at the address alone"
	sentenceLogin    = "PrusaLink refused the username and password"
	sentenceNoAddr   = "no PrusaLink address is set, so the settings inside files are not read"
)

// OffReason is why enrichment is off. It is a value and not an error: a refused
// address never stops the module, and every screen renders the sentence as one
// line.
type OffReason struct {
	Code     string
	Sentence string
}

// Error makes an OffReason loggable without turning it into a failure a caller has
// to handle.
func (o OffReason) Error() string {
	return o.Code + ": " + o.Sentence
}

// Address is one validated PrusaLink address. The port is always 80, so it is not
// a field: an address that carries another port is refused rather than normalised.
type Address struct {
	host string
}

// Host is the host as the operator typed it, without a port.
func (a Address) Host() string { return a.host }

// IsZero reports whether this address names nothing.
func (a Address) IsZero() bool { return a.host == "" }

// Base is the address as a URL prefix: http://host. It is what a read appends a
// path to and nothing else.
func (a Address) Base() string {
	if a.host == "" {
		return ""
	}

	return "http://" + a.host
}

// URL is one path on this printer, with its leading slash added when it has none.
func (a Address) URL(path string) string {
	if a.host == "" {
		return ""
	}

	return a.Base() + "/" + strings.TrimPrefix(path, "/")
}

// Claims reports whether this address is the one a printer reports as its own.
//
// One address serves one printer: the option is single while the module indexes a
// fleet, so the address belongs to the printer whose reported address equals it,
// and every other printer has enrichment off with a reason that says so.
func (a Address) Claims(reported string) bool {
	return a.host != "" && strings.EqualFold(strings.TrimSpace(reported), a.host)
}

// ValidateURL applies the address rule's start-stage half: the scheme, the port,
// the userinfo, the path and the host's shape. None of those needs a device, so
// every one of them is refused before the first dial and before any pass.
//
// An empty address is not a failure: it is ReasonNoAddress, the default state of a
// module nobody configured, and the module serves.
func ValidateURL(raw string) (Address, *OffReason) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Address{}, &OffReason{Code: ReasonNoAddress, Sentence: sentenceNoAddr}
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return Address{}, &OffReason{Code: ReasonScheme, Sentence: sentenceScheme}
	}

	if parsed.Opaque != "" || !strings.EqualFold(parsed.Scheme, "http") {
		return Address{}, &OffReason{Code: ReasonScheme, Sentence: sentenceScheme}
	}

	if parsed.User != nil {
		return Address{}, &OffReason{Code: ReasonUserinfo, Sentence: sentenceUserinfo}
	}

	if parsed.Host == "" {
		return Address{}, &OffReason{Code: ReasonHost, Sentence: sentenceHost}
	}

	if port := parsed.Port(); port != "" && port != "80" {
		return Address{}, &OffReason{Code: ReasonPort, Sentence: sentencePort}
	}

	if (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.ForceQuery ||
		parsed.Fragment != "" || parsed.RawFragment != "" {
		return Address{}, &OffReason{Code: ReasonPath, Sentence: sentencePath}
	}

	host := parsed.Hostname()
	if host == "" || strings.Contains(host, ":") {
		// A bare IPv6 literal is a host shape this address does not accept: the
		// address an operator types is the one Connect reports, and a colon in it is a
		// port or a form nobody tested.
		return Address{}, &OffReason{Code: ReasonHost, Sentence: sentenceHost}
	}

	return Address{host: host}, nil
}

// Bind is the address rule's second stage: the host must be the address Connect
// reports for a printer it can see.
//
// It runs on the first fleet answer, again before every pass and on every
// device.record.changed, and a match **clears** the reason — so an address refused
// while no printer had answered starts working as soon as one does.
func Bind(address Address, reported string) *OffReason {
	if address.IsZero() {
		return &OffReason{Code: ReasonNoAddress, Sentence: sentenceNoAddr}
	}

	if address.Claims(reported) {
		return nil
	}

	return &OffReason{Code: ReasonHost, Sentence: sentenceHost}
}
