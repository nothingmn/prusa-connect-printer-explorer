package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A print starts behind one confirmation, and the confirmation is a signed, single-use
// nonce (FR-57, design §10.2).
//
// # What it binds
//
// The nonce is a base64url HMAC over `principal \x00 printer_id \x00 path \x00 version \x00
// issued_unix`, with a 32-byte key generated at start. So a confirmation opened by one person
// cannot be pressed by another, a confirmation for one row cannot print another, and a file
// re-uploaded between the dialog and the press is refused rather than printed as something
// else. A restart invalidates every outstanding confirmation, because the key goes with the
// process — which is the correct behaviour for a dialog that no longer exists.
//
// # Single use
//
// The nonce's digest is recorded in a bounded set with its expiry and is **burned before the
// command is sent**, so one confirmation yields at most one command and a double press cannot
// produce a second. A refusal does not restore it: a refusal ends that confirmation.

const (
	// NonceLifetime is how long one confirmation is usable. The dialog states it when it
	// lapses.
	NonceLifetime = 5 * time.Minute

	// maxUsedNonces bounds the spent set. At 25 rows a page and five minutes of life, a
	// dozen people pressing every row cannot fill it; the bound exists so a caller cannot
	// grow the module's memory by asking for confirmations it never spends.
	maxUsedNonces = 4096

	// nonceKeyBytes is the HMAC key's length.
	nonceKeyBytes = 32
)

// errNonceStale is every way a confirmation fails: spent, expired, or issued for another
// caller, printer, path or version. A person pressing an old dialog is told one thing, because
// the same act fixes all five.
var errNonceStale = errors.New("print: the confirmation is no longer usable")

// nonceStore holds the one key and the set of spent digests.
//
//nolint:gochecknoglobals // one key per running process, written once at start.
type nonceStore struct {
	key []byte
	now func() time.Time

	mu   sync.Mutex
	used map[string]time.Time
	// refusing marks a start whose key could not be read: every confirmation it would issue is
	// refused, which is the safe side of a printer command nobody can check.
	refusing bool
}

// nonceStoreRefusing answers a store that issues nothing, for a start with no key.
func nonceStoreRefusing() *nonceStore {
	return &nonceStore{now: time.Now, used: map[string]time.Time{}, refusing: true}
}

// newNonceStore builds the key. A key that cannot be read from the platform's randomness is a
// start that cannot offer a print at all, so it is an error rather than a weaker key.
func newNonceStore() (*nonceStore, error) {
	key := make([]byte, nonceKeyBytes)

	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	return &nonceStore{key: key, now: time.Now, used: map[string]time.Time{}}, nil
}

// nonceFields is what one confirmation binds.
type nonceFields struct {
	Principal string
	PrinterID string
	Path      string
	Version   string
	Issued    time.Time
}

// payload is the message the HMAC is taken over. The five fields are separated by a NUL, which
// neither a principal, a device id, a path nor a version string carries, so no two different
// tuples can produce one message.
func (f nonceFields) payload() []byte {
	var held strings.Builder

	held.WriteString(f.Principal)
	held.WriteByte(0)
	held.WriteString(f.PrinterID)
	held.WriteByte(0)
	held.WriteString(f.Path)
	held.WriteByte(0)
	held.WriteString(f.Version)
	held.WriteByte(0)
	held.WriteString(strconv.FormatInt(f.Issued.Unix(), 10))

	return []byte(held.String())
}

// Issue answers one confirmation for one file version, and the empty string for a start with no
// key: a confirmation nobody can verify is not one, and the route prints no dialog for it.
func (n *nonceStore) Issue(fields nonceFields) string {
	if n == nil || n.refusing {
		return ""
	}

	if fields.Issued.IsZero() {
		fields.Issued = n.now().UTC()
	}

	mac := hmac.New(sha256.New, n.key)
	mac.Write(fields.payload())

	body := mac.Sum(nil)

	// The issue instant travels beside the signature, inside the same encoding, so a verifier
	// can check the expiry without a second store. It is covered by the MAC as well, so a
	// caller cannot move it.
	stamp := make([]byte, 8)
	binary.BigEndian.PutUint64(stamp, uint64(fields.Issued.Unix()))

	return base64.RawURLEncoding.EncodeToString(append(stamp, body...))
}

// Spend verifies one confirmation and burns it, in that order, and answers errNonceStale for a
// nonce that is spent, expired, or was issued for anything other than these four values.
//
// It is the whole of the check the print route makes: a route calls Spend before it reads the
// printer's state, so a double press is refused before it can cost the printer a look.
func (n *nonceStore) Spend(token string, fields nonceFields) error {
	if n == nil || n.refusing {
		return errNonceStale
	}

	decoded, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(token))
	if err != nil || len(decoded) != 8+sha256.Size {
		return errNonceStale
	}

	issued := time.Unix(int64(binary.BigEndian.Uint64(decoded[:8])), 0).UTC()
	body := decoded[8:]

	fields.Issued = issued

	mac := hmac.New(sha256.New, n.key)
	mac.Write(fields.payload())

	if !hmac.Equal(mac.Sum(nil), body) {
		// Another caller, printer, path or version — or a token signed by a process that has
		// since restarted, which is the same refusal and the same act: open the file again.
		return errNonceStale
	}

	now := n.now().UTC()
	if issued.After(now) || now.Sub(issued) > NonceLifetime {
		return errNonceStale
	}

	digest := sha256.Sum256(decoded)

	n.mu.Lock()
	defer n.mu.Unlock()

	key := base64.RawURLEncoding.EncodeToString(digest[:16])

	if _, spent := n.used[key]; spent {
		return errNonceStale
	}

	n.prune(now)

	if len(n.used) >= maxUsedNonces {
		// The set is full of live confirmations, which at 25 rows a page and five minutes of
		// life means far more presses than a page can produce. Refusing is the safe side: a
		// confirmation nobody can check is not one.
		return errNonceStale
	}

	n.used[key] = issued.Add(NonceLifetime)

	return nil
}

// prune drops every spent digest whose confirmation would have expired anyway.
func (n *nonceStore) prune(now time.Time) {
	for key, until := range n.used {
		if now.After(until) {
			delete(n.used, key)
		}
	}
}

// Spent is how many digests the set holds, which a test reads and /status does not print.
func (n *nonceStore) Spent() int {
	n.mu.Lock()
	defer n.mu.Unlock()

	return len(n.used)
}

// expiresAt is the instant one confirmation stops being usable, which the dialog shows.
func expiresAt(issued time.Time) time.Time { return issued.UTC().Add(NonceLifetime) }
