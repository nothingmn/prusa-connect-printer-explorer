package prusalink

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// The errors this file raises. A challenge this client cannot answer is refused
// before a request is built, never approximated: a header the printer would
// silently reject is worse than a sentence in the log.
var (
	// ErrNoChallenge is a response whose WWW-Authenticate is not a Digest challenge.
	ErrNoChallenge = errors.New("prusalink: the answer carries no digest challenge")
	// ErrChallengeIncomplete is a challenge missing the realm or the nonce.
	ErrChallengeIncomplete = errors.New("prusalink: the digest challenge is incomplete")
	// ErrQOPUnsupported is a challenge that asks for qop. The measured challenge
	// carries none, so this client is RFC 2069 — five fields and an optional
	// algorithm — and a qop challenge is refused rather than half-answered.
	ErrQOPUnsupported = errors.New("prusalink: the challenge asks for qop, which this client does not implement")
	// ErrBadValue is a username, a realm or a URI that cannot go inside a quoted
	// header value.
	ErrBadValue = errors.New("prusalink: a digest field carries a quote or a control character")
)

// Challenge is one Digest challenge as PrusaLink sends it:
//
//	Digest realm="Printer API", nonce="…", stale=false
//
// The measured challenge carries no qop and no algorithm. Both are read when a
// printer does send them: an algorithm is copied into the answer, and a qop is
// refused.
type Challenge struct {
	Realm     string
	Nonce     string
	Opaque    string
	Algorithm string
	QOP       string
	Stale     bool
}

// ParseChallenge reads one WWW-Authenticate header value.
func ParseChallenge(header string) (Challenge, error) {
	trimmed := strings.TrimSpace(header)
	if len(trimmed) < len("Digest") || !strings.EqualFold(trimmed[:len("Digest")], "Digest") {
		return Challenge{}, ErrNoChallenge
	}

	held := Challenge{}

	for _, field := range splitFields(trimmed[len("Digest"):]) {
		name, value, ok := cutPair(field)
		if !ok {
			continue
		}

		switch strings.ToLower(name) {
		case "realm":
			held.Realm = value
		case "nonce":
			held.Nonce = value
		case "opaque":
			held.Opaque = value
		case "algorithm":
			held.Algorithm = value
		case "qop":
			held.QOP = value
		case "stale":
			held.Stale = strings.EqualFold(value, "true")
		}
	}

	if held.Realm == "" || held.Nonce == "" {
		return Challenge{}, ErrChallengeIncomplete
	}

	return held, nil
}

// UsesQOP reports whether the challenge asks for qop, which this client does not
// implement.
func (c Challenge) UsesQOP() bool { return strings.TrimSpace(c.QOP) != "" }

// Authorization builds the Authorization header one request carries:
//
//	Digest username="maker", realm="Printer API", nonce="…",
//	       uri="/usb/rich/fence/FENCEP~1.GCO", response="<hex digest>"
//
// Six fields at most, and exactly why those: username, realm, nonce, uri and
// response are what RFC 2069 requires; algorithm is copied when the challenge
// carries one; and cnonce and nc are absent because the measured challenge carries
// no qop. The password never appears in the header — only inside the digest it is
// hashed into.
func Authorization(user, password, method, uri string, challenge Challenge) (string, error) {
	if challenge.UsesQOP() {
		return "", ErrQOPUnsupported
	}

	if challenge.Realm == "" || challenge.Nonce == "" {
		return "", ErrChallengeIncomplete
	}

	for _, field := range []string{user, challenge.Realm, challenge.Nonce, uri, method} {
		if !headerSafe(field) {
			return "", ErrBadValue
		}
	}

	response := DigestResponse(user, password, method, uri, challenge)

	var held strings.Builder

	held.WriteString(`Digest username="`)
	held.WriteString(user)
	held.WriteString(`", realm="`)
	held.WriteString(challenge.Realm)
	held.WriteString(`", nonce="`)
	held.WriteString(challenge.Nonce)
	held.WriteString(`", uri="`)
	held.WriteString(uri)
	held.WriteString(`", response="`)
	held.WriteString(response)
	held.WriteString(`"`)

	if challenge.Algorithm != "" {
		if !headerSafe(challenge.Algorithm) {
			return "", ErrBadValue
		}

		held.WriteString(", algorithm=")
		held.WriteString(challenge.Algorithm)
	}

	return held.String(), nil
}

// DigestResponse is RFC 2069's response value:
//
//	MD5( MD5(user:realm:password) : nonce : MD5(method:uri) )
//
// It is exported so a test can check the arithmetic against a vector computed
// outside the module, rather than against itself.
func DigestResponse(user, password, method, uri string, challenge Challenge) string {
	first := md5Hex(user + ":" + challenge.Realm + ":" + password)
	second := md5Hex(method + ":" + uri)

	return md5Hex(first + ":" + challenge.Nonce + ":" + second)
}

// md5Hex is one hex-encoded MD5. Digest's "MD5" is the algorithm PrusaLink
// answers, and nothing in this module's own identity depends on it.
func md5Hex(text string) string {
	sum := md5.Sum([]byte(text))

	return hex.EncodeToString(sum[:])
}

// headerSafe reports whether a value can go inside a quoted header field.
func headerSafe(value string) bool {
	for _, char := range value {
		if char == '"' || char < 0x20 || char == 0x7f {
			return false
		}
	}

	return true
}

// splitFields splits a challenge's comma-separated fields, respecting the quoted
// values a realm or a nonce may carry.
func splitFields(text string) []string {
	var (
		held    []string
		current strings.Builder
		quoted  bool
	)

	for _, char := range text {
		switch {
		case char == '"':
			quoted = !quoted
			current.WriteRune(char)
		case char == ',' && !quoted:
			held = append(held, current.String())
			current.Reset()
		default:
			current.WriteRune(char)
		}
	}

	if trimmed := strings.TrimSpace(current.String()); trimmed != "" {
		held = append(held, trimmed)
	}

	return held
}

// cutPair splits one `name=value` field, unquoting the value.
func cutPair(field string) (name, value string, ok bool) {
	at := strings.IndexByte(field, '=')
	if at <= 0 {
		return "", "", false
	}

	name = strings.TrimSpace(field[:at])
	value = strings.TrimSpace(field[at+1:])
	value = strings.Trim(value, `"`)

	if name == "" {
		return "", "", false
	}

	return name, value, true
}

// HeaderURI is one path on the printer as the digest header carries it. It is a small
// helper so a caller never passes a path with a quote or a control character in it.
func HeaderURI(storage, name string) (string, error) {
	path := "/" + strings.TrimPrefix(storage, "/") + "/" + strings.TrimPrefix(name, "/")
	if !headerSafe(path) {
		return "", fmt.Errorf("prusalink: %s cannot go in a digest header", path)
	}

	return path, nil
}
