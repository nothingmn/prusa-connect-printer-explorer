package prusalink

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
)

// The windows a read takes, in bytes (design §11.3, §12.1).
const (
	// HeadCap is the most a .bgcode head read pulls: 1 MiB (FR-88, NFR-12 as amended by
	// PMC-11).
	//
	// It was 64 KiB, then 256 KiB, and each measurement said the ceiling was still smaller
	// than the layout PrusaSlicer writes. The writer puts the pictures **before** the slicer
	// block, so a chain is file + printer + print metadata, then the thumbnails, then the
	// slicer settings, then the G-code block — each file's own prefix, not a fixed size. At
	// 64 KiB 7 of 659 versions fit; at 256 KiB 445 of 661 did, and 213 of the remaining 216
	// stopped exactly on the cap, which says their chains sit just past it. The ceiling is
	// therefore raised to 1 MiB, four times the measured longest chain rather than a guess at
	// the next one.
	//
	// It is a **ceiling, not a cost**: the read still closes at the first G-code block, so a
	// file pays its own prefix and a tree of files that fit costs what it cost before. Only a
	// file whose prefix is longer than the old cap is read further than it used to be, and its
	// page then carries every key its blocks hold rather than 24 of them. A version whose
	// prefix is longer even than this is still marked, not half-read, and is recorded as
	// skipped with the sentence its own page shows (FR-83, PMC-08).
	HeadCap = 1 << 20

	// HeadChunk is how much a head read takes before it asks whether the block chain has
	// already yielded what it wants. Eight kilobytes is the granularity of the early close,
	// so a real file closes when its own chain ends rather than at the cap.
	HeadChunk = 8 << 10

	// HeadWindow is the first slice of a .gcode file the ASCII reader wants: the generator
	// line and every thumbnail base64 block live there. It is read **from disk** after the
	// stream, by rewinding the temporary file, so the printer is asked for the file once.
	HeadWindow = 1 << 20

	// TailWindow is the last slice of a .gcode file the ASCII reader wants: the statistics
	// block, objects_info and the whole prusaslicer_config block.
	TailWindow = 1 << 20
)

// Head reads the start of one .bgcode file and stops as soon as the block chain has yielded
// the text metadata it carries.
//
// It reads at most HeadCap bytes whatever happens, and it closes the body the moment a parse
// of what has arrived reached the first G-code block, so the read costs the printer each file's
// own metadata prefix (42 KB to 256 KB measured, median 177 KB) of a file that may be 150 MB.
// The returned document carries no SHA-256 and no tools: those need the whole file, and this
// read never sees it.
func (c *Client) Head(ctx context.Context, filePath string, size int64, version string) (gcode.RawDocument, int64, error) {
	uri, err := readPath(filePath)
	if err != nil {
		return gcode.RawDocument{}, 0, err
	}

	response, err := c.get(ctx, uri)
	if err != nil {
		return gcode.RawDocument{}, 0, err
	}

	defer func() { _ = response.Body.Close() }()

	body := make([]byte, 0, HeadCap)
	chunk := make([]byte, HeadChunk)

	for len(body) < HeadCap {
		want := len(chunk)
		if left := HeadCap - len(body); left < want {
			want = left
		}

		read, readErr := response.Body.Read(chunk[:want])

		if read > 0 {
			body = append(body, chunk[:read]...)

			if document, ok := parseHead(body); ok {
				c.addBytes(int64(len(body)))

				document.Path = filePath
				document.Source = gcode.SourceHead
				document.ReadBytes = int64(len(body))
				// The version is the record's own, not a hash of what this read saw: the store
				// keys a raw document by it, and a document filed under a key the index does not
				// know is deleted by the next finished pass — which is what happened to every head
				// read this module made before the version was carried.
				document.Version = version

				return document, int64(len(body)), nil
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}

			c.note(readErr)

			return gcode.RawDocument{}, int64(len(body)), fmt.Errorf("%w: %w", ErrOffline, readErr)
		}
	}

	c.addBytes(int64(len(body)))

	// The cap was reached, or the printer stopped early: the file is parsed as it stands and
	// marked incomplete rather than presented as whole.
	document, err := gcode.ReadBGCode(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		c.note(err)

		return gcode.RawDocument{}, int64(len(body)), fmt.Errorf("prusalink: read the metadata of %s: %w", filePath, err)
	}

	document.Path = filePath
	document.Source = gcode.SourceHead
	document.ReadBytes = int64(len(body))
	// The record's version, on this path as well as the one above: the store keys a raw
	// document by it, and a read that stopped short is still a document about this version. It
	// was missing here, so every cut-short read was refused by the store and recorded as a
	// failure with an attempt spent — a printer asked three times for a file whose answer this
	// module would not keep.
	document.Version = version
	document.Complete = false

	return document, int64(len(body)), nil
}

// parseHead tries one parse of what has arrived, and answers whether the block chain has
// already given everything it will give.
//
// The question is not "did anything parse" but "did the walk reach the first G-code block". A
// parse of a truncated stream yields whatever blocks happened to fit — the file metadata block is
// two keys and lands in the first kilobyte — and accepting that closed every live head read after
// 8 KiB with one or two keys while 89 KB of slicer metadata sat unread in the same file. The
// walker records where it stopped, and only a stop at a G-code block is a whole metadata prefix:
// the slicer block, which carries the settings this module exists for, comes after the pictures,
// so nothing short of the G-code block proves it was read.
func parseHead(body []byte) (gcode.RawDocument, bool) {
	document, err := gcode.ReadBGCode(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return gcode.RawDocument{}, false
	}

	if document.Keys() == 0 || !document.SawGCode {
		return gcode.RawDocument{}, false
	}

	return document, true
}

// Full streams one whole .gcode file once, into dst, and reads its metadata from the two
// windows the ASCII reader wants.
//
// The transfer is one request. The tail window is kept in a ring buffer as the bytes pass and
// the SHA-256 is computed on the same pass; afterwards the temporary file is rewound and its
// first HeadWindow bytes read from **disk**, which costs the printer nothing and is what puts
// the generator line and the thumbnail blocks in the document. A file under two mebibytes is
// read once, whole.
func (c *Client) Full(ctx context.Context, filePath string, size int64, dst *os.File, version string) (gcode.RawDocument, int64, error) {
	uri, err := readPath(filePath)
	if err != nil {
		return gcode.RawDocument{}, 0, err
	}

	response, err := c.get(ctx, uri)
	if err != nil {
		return gcode.RawDocument{}, 0, err
	}

	defer func() { _ = response.Body.Close() }()

	held := newTail(TailWindow)
	digest := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(dst, digest, held), response.Body)

	c.addBytes(written)

	if copyErr != nil {
		c.note(copyErr)

		return gcode.RawDocument{}, written, fmt.Errorf("%w: %w", ErrOffline, copyErr)
	}

	if response.ContentLength > 0 && written != response.ContentLength {
		err = fmt.Errorf("prusalink: %s answered %d bytes of the %d it declared", filePath, written, response.ContentLength)
		c.note(err)

		return gcode.RawDocument{}, written, err
	}

	head, err := headOf(dst, written)
	if err != nil {
		return gcode.RawDocument{}, written, err
	}

	document, err := gcode.ReadASCII(head, held.Bytes(), written)
	if err != nil {
		c.note(err)

		return gcode.RawDocument{}, written, fmt.Errorf("prusalink: read the metadata of %s: %w", filePath, err)
	}

	document.Path = filePath
	document.Source = gcode.SourceFile
	document.ReadBytes = written
	// The record's own version, so the document is filed under the key the index knows.
	document.Version = version

	sum := hex.EncodeToString(digest.Sum(nil))
	document.SHA256 = &sum

	return document, written, nil
}

// headOf rewinds the temporary file and reads its first HeadWindow bytes.
func headOf(dst *os.File, written int64) ([]byte, error) {
	if written == 0 {
		return nil, nil
	}

	if _, err := dst.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("prusalink: rewind the temporary file: %w", err)
	}

	want := int64(HeadWindow)
	if written < want {
		want = written
	}

	head := make([]byte, want)

	read, err := io.ReadFull(dst, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("prusalink: read the head window: %w", err)
	}

	return head[:read], nil
}

// readPath is one storage-prefixed file path as the printer's own file read wants it.
func readPath(filePath string) (string, error) {
	storage, inside, err := StoragePath(filePath)
	if err != nil {
		return "", err
	}

	return "/" + escapePath(storage) + "/" + escapePath(inside), nil
}

// tail keeps the last n bytes of a stream in a ring, so a 690 MiB file costs one mebibyte of
// memory rather than a copy of itself.
type tail struct {
	ring  []byte
	at    int
	full  bool
	limit int
}

// newTail returns a ring holding at most limit bytes.
func newTail(limit int) *tail {
	return &tail{ring: make([]byte, 0, limit), limit: limit}
}

// Write appends, dropping whatever no longer fits in the window.
//
// It always answers the whole chunk: the ring is a window, and a window that refused a write would
// be a stream that could not be read past its own length.
func (t *tail) Write(chunk []byte) (int, error) {
	written := len(chunk)

	if written >= t.limit {
		t.ring = append(t.ring[:0], chunk[written-t.limit:]...)
		t.full = true
		t.at = 0

		return written, nil
	}

	if room := t.limit - len(t.ring); room > 0 {
		take := min(room, written)

		t.ring = append(t.ring, chunk[:take]...)
		chunk = chunk[take:]
	}

	if len(chunk) > 0 {
		// The ring is full: the oldest bytes are overwritten from the front.
		t.full = true

		if t.at >= len(t.ring) {
			t.at = 0
		}

		copied := copy(t.ring[t.at:], chunk)
		if copied < len(chunk) {
			copy(t.ring, chunk[copied:])
		}

		t.at = (t.at + len(chunk)) % len(t.ring)
	}

	return written, nil
}

// Bytes answers the window in stream order.
func (t *tail) Bytes() []byte {
	if !t.full {
		return t.ring
	}

	out := make([]byte, 0, len(t.ring))
	out = append(out, t.ring[t.at:]...)
	out = append(out, t.ring[:t.at]...)

	return out
}
