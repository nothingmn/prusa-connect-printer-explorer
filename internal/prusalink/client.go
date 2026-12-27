package prusalink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// The limits of one connection, measured and then fixed.
const (
	// Timeout bounds one request end to end. A printer that has not answered 256 KiB in
	// twenty seconds is not going to, and a background worker must never hold its only
	// slot for longer than a person would wait.
	Timeout = 20 * time.Second

	// ChallengeTTL is how long a digest challenge is reused before the printer is asked
	// for another. The measured firmware keeps a nonce for far longer than this; five
	// minutes keeps a stale nonce from becoming a failed read.
	ChallengeTTL = 5 * time.Minute

	// MaxPictureBytes bounds one thumbnail relay. The measured picture is 68,527 bytes;
	// a megabyte is the ceiling routes.serve would refuse anyway, so nothing larger can
	// reach a caller.
	MaxPictureBytes = 1 << 20
)

// The refusals a read can come back with. A caller branches on these with errors.Is.
var (
	// ErrNotFound is the printer answering 404: this path, or this picture, is not there.
	ErrNotFound = errors.New("prusalink: the printer has no such path")
	// ErrRefused is the printer answering 401 or 403: the credentials were refused, or the
	// file is not readable by that account.
	ErrRefused = errors.New("prusalink: the printer refused the credentials")
	// ErrOffline is a printer that did not answer at all.
	ErrOffline = errors.New("prusalink: the printer did not answer")
	// ErrTooLarge is an answer past the cap this read carries.
	ErrTooLarge = errors.New("prusalink: the printer answered more than this read allows")
)

// Options is how a client is built.
type Options struct {
	// Timeout replaces Timeout. Zero takes the measured one.
	Timeout time.Duration
	// Transport replaces the one this client dials through. It exists for a test, which cannot
	// bind the port this address carries: the request URL stays the operator's address and the
	// transport decides where it goes. A production call leaves it nil, and its transport has no
	// proxy lookup, so no environment variable can route a printer read through something else.
	Transport http.RoundTripper
}

// Client is the module's one connection outside the server: one printer's PrusaLink, read
// with Digest over plain HTTP on port 80.
//
// It is one http.Client with every redirect refused, so a bounce to another host never
// happens; a Transport with no proxy lookup, so no environment variable can route a
// printer read through something else; and one held challenge, re-read on any 401.
type Client struct {
	address  Address
	user     string
	password string
	http     *http.Client

	mu         sync.Mutex
	challenge  Challenge
	challenged time.Time

	requests int
	bytes    int64
	lastErr  string
}

// New validates the option and builds the client, or answers why enrichment is off.
//
// The error, when there is one, is an *OffReason: a refused address never stops the module,
// and every screen renders its sentence as one line. Validation here is the **shape** only
// — whether the host belongs to a printer needs a device answer, so it is the second stage
// and it is asked by the worker that knows a fleet.
func New(rawURL, user, password string, options Options) (*Client, error) {
	address, reason := ValidateURL(rawURL)
	if reason != nil {
		return nil, reason
	}

	timeout := options.Timeout
	if timeout <= 0 {
		timeout = Timeout
	}

	transport := options.Transport
	if transport == nil {
		transport = &http.Transport{
			Proxy:               nil,
			MaxIdleConns:        2,
			IdleConnTimeout:     30 * time.Second,
			TLSHandshakeTimeout: timeout,
		}
	}

	held := &Client{
		address:  address,
		user:     strings.TrimSpace(user),
		password: password,
		http: &http.Client{
			Timeout: timeout,
			// Every 3xx is refused, not only 302: a redirect is the one way a declared
			// address could reach a host the operator never approved.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Transport:     transport,
		},
	}

	if held.user == "" || held.password == "" {
		return nil, &OffReason{Code: ReasonLogin, Sentence: sentenceNoCredentials}
	}

	return held, nil
}

// sentenceNoCredentials is the reason a client with no credential answers: the head read
// needs the address and both halves of the credential, and with any of the three missing no
// file is read at all.
const sentenceNoCredentials = "no PrusaLink username and password are set, so the settings inside files are not read"

// Address is the address this client reads.
func (c *Client) Address() Address {
	if c == nil {
		return Address{}
	}

	return c.address
}

// Counts is what /status reports about this client: requests made and bytes read, per
// source. It carries no path and no credential.
func (c *Client) Counts() (requests int, bytes int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.requests, c.bytes
}

// LastError is the last failure's own words, and empty when nothing has failed.
func (c *Client) LastError() string {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.lastErr
}

// get makes one request, answering the response with its body still open.
//
// It sends no credential until the printer asks for one, and it answers a 401 by reading
// the challenge, holding it, and asking once more. A second 401 is ErrRefused: the printer
// said no twice, and a third attempt is a module hammering a printer's login.
func (c *Client) get(ctx context.Context, uri string) (*http.Response, error) {
	response, err := c.send(ctx, uri, "")
	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusUnauthorized {
		return c.classify(response)
	}

	challenge, header := response.Header.Get("WWW-Authenticate"), ""

	_ = response.Body.Close()

	parsed, parseErr := ParseChallenge(challenge)
	if parseErr != nil {
		c.note(parseErr)

		return nil, fmt.Errorf("%w: %w", ErrRefused, parseErr)
	}

	c.hold(parsed)

	header, err = Authorization(c.user, c.password, http.MethodGet, uri, parsed)
	if err != nil {
		c.note(err)

		return nil, fmt.Errorf("%w: %w", ErrRefused, err)
	}

	response, err = c.send(ctx, uri, header)
	if err != nil {
		return nil, err
	}

	return c.classify(response)
}

// send makes one request with an optional Authorization header.
func (c *Client) send(ctx context.Context, uri, authorization string) (*http.Response, error) {
	if c == nil || c.address.IsZero() {
		return nil, errors.New("prusalink: this client names no printer")
	}

	target := c.address.Base() + uri

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("prusalink: build the request for %s: %w", uri, err)
	}

	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}

	c.mu.Lock()
	c.requests++
	c.mu.Unlock()

	response, err := c.http.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		c.note(err)

		return nil, fmt.Errorf("%w: %w", ErrOffline, err)
	}

	return response, nil
}

// classify turns one response into either a usable answer or this package's refusal.
func (c *Client) classify(response *http.Response) (*http.Response, error) {
	switch {
	case response.StatusCode == http.StatusOK:
		return response, nil
	case response.StatusCode == http.StatusNotFound:
		_ = response.Body.Close()

		return nil, ErrNotFound
	case response.StatusCode == http.StatusUnauthorized, response.StatusCode == http.StatusForbidden:
		_ = response.Body.Close()

		return nil, ErrRefused
	case response.StatusCode >= 300 && response.StatusCode < 400:
		_ = response.Body.Close()

		// A redirect is refused rather than followed, and it is a refusal rather than an
		// outage: the printer answered, and what it answered with is a bounce this
		// module does not take.
		return nil, fmt.Errorf("%w: the printer answered %d", ErrRefused, response.StatusCode)
	default:
		_ = response.Body.Close()

		return nil, fmt.Errorf("prusalink: the printer answered %d", response.StatusCode)
	}
}

// hold keeps one challenge for its own five minutes.
func (c *Client) hold(challenge Challenge) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.challenge = challenge
	c.challenged = time.Now()
}

// held is the challenge this client is using, and whether it is still one.
func (c *Client) held() (Challenge, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.challenge.Nonce == "" || time.Since(c.challenged) > ChallengeTTL {
		return Challenge{}, false
	}

	return c.challenge, true
}

// note keeps one failure's words for /status, and the counters it was counted in.
func (c *Client) note(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if err != nil {
		c.lastErr = err.Error()
	}
}

// addBytes counts the bytes one read pulled off the printer.
func (c *Client) addBytes(n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.bytes += n
}

// Resolve asks the printer for one file's own entry and answers the thumbnail path it names.
//
// It exists for the one case the design takes seriously: a 404 on the path this module
// guessed is not "no picture" until the printer has had its say, so the route resolves the
// entry and fetches the path the printer itself names — `/thumb/l/usb/SKULL-~1.GCO` on the
// reference printer. A resolve that fails is a failure, never an absence (FR-91).
func (c *Client) Resolve(ctx context.Context, storage, name string) (string, error) {
	uri := apiFilesPath(storage, name)

	response, err := c.get(ctx, uri)
	if err != nil {
		return "", err
	}

	defer func() { _ = response.Body.Close() }()

	var held struct {
		Refs struct {
			Thumbnail string `json:"thumbnail"`
		} `json:"refs"`
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrOffline, err)
	}

	if err = json.Unmarshal(body, &held); err != nil {
		return "", fmt.Errorf("prusalink: read the entry of %s: %w", uri, err)
	}

	if !strings.HasPrefix(held.Refs.Thumbnail, "/") {
		return "", fmt.Errorf("prusalink: the entry of %s names no thumbnail", uri)
	}

	return held.Refs.Thumbnail, nil
}

// Picture fetches one thumbnail path the printer named and streams it to w. It answers the
// content type the printer sent, and stores nothing: the bytes exist only for the in-flight
// response.
func (c *Client) Picture(ctx context.Context, thumbnailPath string, w io.Writer) (string, error) {
	response, err := c.get(ctx, thumbnailPath)
	if err != nil {
		return "", err
	}

	defer func() { _ = response.Body.Close() }()

	written, err := io.Copy(w, io.LimitReader(response.Body, MaxPictureBytes))
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrOffline, err)
	}

	c.addBytes(written)

	contentType := response.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/png"
	}

	return contentType, nil
}

// ThumbnailPath is the path this module guesses for one file's picture: the record's first
// path segment as the storage and the rest of the path with its last segment replaced by the
// printer's own name for the file.
func ThumbnailPath(storage, folder, shortName string) string {
	folder = strings.Trim(strings.TrimSpace(folder), "/")

	held := "/thumb/l/" + url.PathEscape(strings.Trim(storage, "/"))
	if folder != "" {
		held += "/" + escapePath(folder)
	}

	return held + "/" + url.PathEscape(strings.TrimSpace(shortName))
}

// apiFilesPath is the printer's own file entry, which is where refs.thumbnail comes from.
func apiFilesPath(storage, name string) string {
	return "/api/v1/files/" + url.PathEscape(strings.Trim(storage, "/")) + "/" + escapePath(name)
}

// escapePath escapes one storage-prefixed path segment by segment, so a folder's slashes stay
// separators and every other character is escaped exactly once.
func escapePath(held string) string {
	parts := strings.Split(strings.Trim(strings.TrimSpace(held), "/"), "/")
	out := make([]string, 0, len(parts))

	for _, part := range parts {
		if part == "" {
			continue
		}

		out = append(out, url.PathEscape(part))
	}

	return strings.Join(out, "/")
}

// StoragePath is one file's path as the printer addresses it, for a read: the storage and the
// path inside it, with a leading slash.
func StoragePath(filePath string) (storage, inside string, err error) {
	cleaned := strings.Trim(strings.TrimSpace(filePath), "/")
	if cleaned == "" {
		return "", "", errors.New("prusalink: the path names no file")
	}

	storage, inside, found := strings.Cut(cleaned, "/")
	if !found || inside == "" {
		return "", "", fmt.Errorf("prusalink: %q carries no storage and file", filePath)
	}

	if strings.Contains(cleaned, "..") {
		return "", "", fmt.Errorf("prusalink: %q walks out of the printer's storage", filePath)
	}

	return storage, inside, nil
}
