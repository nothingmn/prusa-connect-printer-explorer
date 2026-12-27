// Package prusalink is the module's one connection outside the server: the
// printers' own PrusaLink on port 80, declared as the operator-entered
// prusalink_url option (and its four further slots) and declared again in
// module.yaml's five egress entries.
//
// # The address rule, in two stages
//
// The address an operator types is sanitised before it is used, and the answer is a
// value rather than an error: trimming, a leading http://, a trailing slash and any
// path are what a person pastes out of a browser or copies off a printer's screen, so
// they are removed rather than refused. What cannot be removed safely — https, a port
// other than 80, a username inside the URL, a query or a fragment, a host that is
// neither an address nor a hostname — is refused **by name**, before the first dial
// (PMC-04).
//
// The second stage needs data that does not exist at start: a slot's host must be the
// address Connect reports for a printer, so it is checked against every device answer
// the module sees, and a match that arrives later clears a refusal that came earlier.
package prusalink

import (
	"net"
	"strings"
)

// The reasons an address is refused, or enrichment is off. Each is a short code a log
// line, a status answer and a bridge slot can name, and each carries the sentence a
// person reads.
const (
	// ReasonEmpty is a value that names nothing at all after trimming.
	ReasonEmpty = "url-empty"
	// ReasonScheme is a scheme other than http — https included, which is refused
	// rather than stripped: a printer that does not answer TLS would look like a
	// printer that is broken.
	ReasonScheme = "url-scheme"
	// ReasonPort is a port other than 80.
	ReasonPort = "url-port"
	// ReasonUserinfo is a username in the URL.
	ReasonUserinfo = "url-userinfo"
	// ReasonQuery is a query string on the URL.
	ReasonQuery = "url-query"
	// ReasonFragment is a fragment on the URL.
	ReasonFragment = "url-fragment"
	// ReasonHost is a host that is neither an IPv4 literal nor a DNS hostname.
	ReasonHost = "url-host"
	// ReasonDuplicate is a host a second slot names, which only one slot may hold.
	ReasonDuplicate = "url-duplicate"
	// ReasonLogin is a Digest login PrusaLink refused.
	ReasonLogin = "login-failed"
	// ReasonNoAddress is no address set at all, which is the default and not a
	// fault.
	ReasonNoAddress = "no-address"
)

// The sentences a person reads, one per reason. They say what is wrong in the
// operator's own terms and never which code was raised.
const (
	sentenceEmpty    = "no address is set for this slot"
	sentenceScheme   = "the address must be a plain http address, such as http://10.0.0.114: https is not read"
	sentencePort     = "the address names a port other than 80, and PrusaLink answers on port 80 alone"
	sentenceUserinfo = "the address carries a username, and the username and password are their own settings"
	sentenceQuery    = "the address carries a query, which names no printer"
	sentenceFragment = "the address carries a fragment, which names no printer"
	sentenceHost     = "the address is not an address a printer can have: use its IPv4 address or its host name"
	sentenceLogin    = "PrusaLink refused the username and password"
	sentenceNoAddr   = "no PrusaLink address is set, so the settings inside files are not read"
)

// The two character classes the hostname rule allows, as bounds rather than as a
// regular expression: DNS-1123 labels are letters, digits and hyphens, 1 to 63
// characters, beginning and ending with a letter or a digit.
const (
	labelMax = 63
	hostMax  = 253
)

// OffReason is why enrichment is off, or why one slot is refused. It is a value and not
// an error: a refused address never stops the module, and every screen renders the
// sentence as one line.
type OffReason struct {
	Code     string `json:"code"`
	Sentence string `json:"sentence"`
}

// Error makes an OffReason loggable without turning it into a failure a caller has
// to handle.
func (o OffReason) Error() string {
	return o.Code + ": " + o.Sentence
}

// Address is one sanitised PrusaLink address. The port is always 80, so it is not a
// field: an address that carries another port is refused rather than normalised.
type Address struct {
	host string
}

// Host is the host as the address was sanitised: lower-case, no scheme, no port, no
// path.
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

// Sanitise applies the address rule's start-stage half to one operator value: trim the
// whitespace, strip one leading http:// (https is refused, never stripped), drop a
// trailing slash and any path, lowercase the host, accept an optional :80 and strip it,
// and refuse — by name — everything that cannot be removed without changing which
// printer the operator meant (PMC-04).
//
// The order is the order the reasons are checked in, and it is part of the rule: an
// empty value is empty before anything else can be wrong with it, a query is a query
// whether or not the host is also malformed, and the host's shape is judged last
// because it is the only check that needs the rest to be gone.
func Sanitise(raw string) (Address, *OffReason) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return Address{}, &OffReason{Code: ReasonEmpty, Sentence: sentenceEmpty}
	}

	// A scheme is stripped only when it is exactly http. Any other scheme — https,
	// ftp, file — is a promise this module does not keep, so it is refused rather
	// than dropped: silently turning https://printer into http://printer would tell
	// the operator their TLS address works.
	lowered := strings.ToLower(trimmed)

	switch {
	case strings.HasPrefix(lowered, "http://"):
		trimmed = trimmed[len("http://"):]
	case strings.Contains(lowered, "://"):
		return Address{}, &OffReason{Code: ReasonScheme, Sentence: sentenceScheme}
	case strings.HasPrefix(lowered, "http:") || strings.HasPrefix(lowered, "https:"):
		return Address{}, &OffReason{Code: ReasonScheme, Sentence: sentenceScheme}
	}

	// A fragment and a query are checked before anything is cut, because both can sit
	// before or after a path and either one means the value is a page address rather
	// than a printer's.
	if at := strings.IndexByte(trimmed, '#'); at >= 0 {
		return Address{}, &OffReason{Code: ReasonFragment, Sentence: sentenceFragment}
	}

	if at := strings.IndexByte(trimmed, '?'); at >= 0 {
		// The one shape a query takes inside a URL we still accept is nothing: a
		// printer address has no query, and dropping it would hide a wrong address.
		return Address{}, &OffReason{Code: ReasonQuery, Sentence: sentenceQuery}
	}

	// A trailing slash and any path are what a paste out of a browser carries, so they
	// are dropped: the address is the printer, and every path this module reads is one
	// it builds itself.
	at := len(trimmed)
	if slash := strings.IndexByte(trimmed, '/'); slash >= 0 {
		at = slash
	}

	hostPort := trimmed[:at]

	if at := strings.LastIndexByte(hostPort, '@'); at >= 0 {
		return Address{}, &OffReason{Code: ReasonUserinfo, Sentence: sentenceUserinfo}
	}

	// The port: a single colon introduces it, and it must be 80. Two colons is an IPv6
	// literal written without brackets, which is a host shape this rule does not
	// accept — the address an operator types is the IPv4 address Connect reports.
	host := hostPort

	if colon := strings.LastIndexByte(hostPort, ':'); colon >= 0 {
		if strings.Count(hostPort, ":") > 1 {
			return Address{}, &OffReason{Code: ReasonHost, Sentence: sentenceHost}
		}

		if port := hostPort[colon+1:]; port != "80" {
			return Address{}, &OffReason{Code: ReasonPort, Sentence: sentencePort}
		}

		host = hostPort[:colon]
	}

	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return Address{}, &OffReason{Code: ReasonHost, Sentence: sentenceHost}
	}

	if !isIPv4(host) && !isHostname(host) {
		return Address{}, &OffReason{Code: ReasonHost, Sentence: sentenceHost}
	}

	return Address{host: host}, nil
}

// ValidateURL applies the address rule to one option value and answers the module-level
// question: is there an address to dial at all. An empty value is ReasonNoAddress, the
// default state of a module nobody configured; every other refusal is Sanitise's.
func ValidateURL(raw string) (Address, *OffReason) {
	if strings.TrimSpace(raw) == "" {
		return Address{}, &OffReason{Code: ReasonNoAddress, Sentence: sentenceNoAddr}
	}

	address, reason := Sanitise(raw)
	if reason != nil {
		return Address{}, reason
	}

	return address, nil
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

// isIPv4 reports whether one host is a dotted quad: four decimal parts, each 0 to 255,
// written without leading zeros. A host that net.ParseIP reads as IPv6 is not this
// rule's host shape.
func isIPv4(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) != 4 {
		return false
	}

	for _, part := range parts {
		if part == "" || len(part) > 3 {
			return false
		}

		if len(part) > 1 && part[0] == '0' {
			return false
		}

		value := 0

		for _, char := range part {
			if char < '0' || char > '9' {
				return false
			}

			value = value*10 + int(char-'0')
		}

		if value > 255 {
			return false
		}
	}

	return net.ParseIP(host) != nil
}

// isHostname reports whether one host is a DNS-1123 host name: dot-separated labels of
// letters, digits and hyphens, each 1 to 63 characters, each beginning and ending with
// a letter or a digit, and the whole under 253 characters.
func isHostname(host string) bool {
	if host == "" || len(host) > hostMax {
		return false
	}

	for _, label := range strings.Split(host, ".") {
		if label == "" || len(label) > labelMax {
			return false
		}

		if !isAlnum(label[0]) || !isAlnum(label[len(label)-1]) {
			return false
		}

		for at := range len(label) {
			char := label[at]
			if !isAlnum(char) && char != '-' {
				return false
			}
		}
	}

	return true
}

// isAlnum reports whether one byte is a letter or a digit.
func isAlnum(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9')
}

// The rule reads the string as a person typed it rather than through net/url on
// purpose: url.Parse accepts shapes — an opaque path, a bracketed IPv6 host — that this
// rule must refuse by name, and a parser that normalises before the rules run makes the
// refusal list impossible to state.
