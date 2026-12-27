package prusalink

// The two tests the live defect left behind. A head read of a real .bgcode file answered
// one or two keys, because the parse that decided when to stop closed the body as soon as
// *any* block had decoded: the file metadata block is two keys and sits in the first
// kilobyte, so every read stopped there while the slicer, printer and print blocks — some
// 40 KB of settings — sat unread inside the same head window.
//
// These fixtures are synthesised from the key set the measured files carry (data-model
// §7.1 and §7.2): no file of the operator's, and no credential, is committed here.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nothingmn/prusa-connect-printer-explorer/internal/gcode"
)

// metadataBlocks is the block chain the measured files carry, in the order they are
// written: file metadata, slicer metadata, printer metadata, print metadata, a thumbnail,
// then the G-code block.
//
// The slicer block is padded with comments, which a real 2.6 file is full of, so the whole
// chain is deliberately larger than one 8 KiB read chunk: that is what makes the early
// close visible.
func metadataBlocks() []struct {
	kind        uint16
	compression uint16
	payload     string
} {
	var slicer strings.Builder

	slicer.WriteString("layer_height=0.2\nfirst_layer_height=0.2\nperimeters=2\nfill_pattern=grid\n")
	slicer.WriteString("support_material=0\nsupport_material_type=grid\nbrim_width=0\nfuzzy_skin=none\n")
	slicer.WriteString("temperature=215\nfirst_layer_temperature=215\nbed_temperature=60\n")
	slicer.WriteString("filament_type=PLA\nfilament_settings_id=\"Generic PLA @MK4IS\"\n")

	// The padding is what a real slicer block carries: several hundred keys, and enough of
	// them that the block cannot be mistaken for something a single read chunk holds.
	for at := 0; at < 700; at++ {
		slicer.WriteString("padding_key_")
		slicer.WriteString(itoa(at))
		slicer.WriteString("=")
		slicer.WriteString(pseudoText(at, 48))
		slicer.WriteString("\n")
	}

	// The slicer block is stored uncompressed on purpose, so the fixture's size is a
	// property of the fixture rather than of how well its padding happens to deflate.
	return []struct {
		kind        uint16
		compression uint16
		payload     string
	}{
		{0, 1, "file_format_version=1\n"},
		{2, 0, slicer.String()},
		{3, 1, "printer_model=MK4IS\nnozzle_diameter=0.4\nmmu_single_color_print=0\n"},
		{4, 1, "estimated printing time (normal mode)=8h 44m 12s\nfilament used [g]=3.12\n" +
			"filament used [mm]=1043.22\ntotal filament used [g]=3.12\nlayer_height=0.25\n"},
	}
}

// pseudoText is one deterministic string of letters and digits, seeded from a number, so a
// fixture is the same bytes on every run and is not compressible into nothing.
func pseudoText(seed, length int) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789"

	held := make([]byte, 0, length)
	state := seed*2654435761 + 1

	for len(held) < length {
		state = (state*1103515245 + 12345) & 0x7fffffff
		held = append(held, alphabet[state%len(alphabet)])
	}

	return string(held)
}

// bgcodeChain writes one .bgcode file from those blocks, then a thumbnail and a G-code
// block whose header alone ends the walk.
func bgcodeChain(t *testing.T) []byte {
	t.Helper()

	body := []byte("GCDE")
	body = append(body, 1, 0, 0, 0) // version 1
	body = append(body, 0, 0)       // checksum type: none

	for _, block := range metadataBlocks() {
		stored := []byte(block.payload)

		header := make([]byte, 0, 12)
		header = append(header, u16(block.kind)...)
		header = append(header, u16(block.compression)...)
		header = append(header, u32(uint32(len(block.payload)))...)

		if block.compression != 0 {
			stored = deflate(t, stored)
			header = append(header, u32(uint32(len(stored)))...)
		}

		body = append(body, header...)
		body = append(body, u16(0)...) // the encoding parameter: 0 is INI
		body = append(body, stored...)
	}

	// A thumbnail, discarded by the reader.
	thumbnail := strings.Repeat("\x00", 256)
	body = append(body, u16(5)...)
	body = append(body, u16(0)...)
	body = append(body, u32(uint32(len(thumbnail)))...)
	body = append(body, u16(0)...)
	body = append(body, u16(16)...)
	body = append(body, u16(16)...)
	body = append(body, thumbnail...)

	// The G-code block, whose header alone ends the walk.
	body = append(body, u16(1)...)
	body = append(body, u16(0)...)
	body = append(body, u32(4096)...)
	body = append(body, make([]byte, 512)...)

	return body
}

// TestHeadReadReadsEveryMetadataBlock is the defect's own test: the chain is larger than
// one read chunk, so a reader that closed the body at the first decoded block answers two
// keys — and the document this one answers carries every key of every block.
func TestHeadReadReadsEveryMetadataBlock(t *testing.T) {
	file := bgcodeChain(t)

	if len(file) < 2*HeadChunk {
		t.Fatalf("the fixture is %d bytes, and it exists to be larger than two read chunks", len(file))
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", itoa(len(file)))
		_, _ = w.Write(file)
	}))
	defer server.Close()

	document, read, err := at(t, server).Head(context.Background(), "usb/part.bgcode", int64(len(file)), "v1")
	if err != nil {
		t.Fatalf("read the head: %v", err)
	}

	if read <= HeadChunk {
		t.Fatalf("the read stopped after %d bytes, and the metadata chain is longer than one %d-byte chunk", read, HeadChunk)
	}

	if !document.SawGCode {
		t.Fatal("the document does not record that the walk reached the G-code block")
	}

	if !document.Complete {
		t.Fatal("a read whose block chain ended at a G-code block is complete")
	}

	for _, key := range []string{
		"printer_model", "nozzle_diameter", "filament_type", "filament used [g]",
		"estimated printing time (normal mode)", "perimeters", "fill_pattern", "padding_key_699",
	} {
		if _, present := document.Config[key]; !present {
			t.Errorf("%q is missing from a head read of the whole metadata prefix", key)
		}
	}

	// The documented precedence: the print block's layer_height wins over the slicer's.
	if got := document.Config["layer_height"]; got != "0.25" {
		t.Fatalf("layer_height = %q, want the print block's 0.25 over the slicer's 0.2", got)
	}
}

// TestATruncatedChainIsNotAWholePrefix holds the rule the early close broke: a parse of the
// bytes that happened to arrive is not a parse of the metadata. The prefix of the same file,
// cut before the G-code block, carries keys and does not carry the walk's own answer.
func TestATruncatedChainIsNotAWholePrefix(t *testing.T) {
	file := bgcodeChain(t)

	// Cut in the middle of the slicer block: far enough in to have keys, nowhere near the
	// end of the chain.
	cut := file[:HeadChunk/2]

	document, err := gcode.ReadBGCode(strings.NewReader(string(cut)), int64(len(cut)))
	if err != nil {
		t.Fatalf("read the truncated chain: %v", err)
	}

	if document.Keys() == 0 {
		t.Fatal("the fixture is meant to parse a few keys before it runs out")
	}

	if document.SawGCode {
		t.Fatal("a truncated chain reported that it reached the G-code block")
	}

	if _, ok := parseHead(cut); ok {
		t.Fatal("a truncated chain was accepted as a whole metadata prefix, which is the defect")
	}
}

// itoa renders one small number without importing strconv twice.
func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}

	return itoa(n/10) + itoa(n%10)
}

// TestACutShortHeadReadNamesItsVersion is the defect PMC-08's rule walked into. The store keys a
// raw document by the record's version, and the path a head read takes when it never reached the
// metadata prefix lost it: `store: a raw document names no version` refused every one, the printer
// was asked again for a file whose answer this module would not keep, and the read counted as a
// failure. A document that stopped short is a document about this version all the same.
func TestACutShortHeadReadNamesItsVersion(t *testing.T) {
	file := bgcodeChain(t)

	// A third of the file: the chain ends inside the slicer block, so the prefix is not whole.
	cut := file[:len(file)/3]

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", itoa(len(cut)))
		_, _ = w.Write(cut)
	}))
	defer server.Close()

	document, _, err := at(t, server).Head(context.Background(), "usb/part.bgcode", int64(len(cut)), "v1")
	if err != nil {
		t.Fatalf("read the head: %v", err)
	}

	if document.SawGCode {
		t.Fatal("a chain cut inside the slicer block read as a whole metadata prefix")
	}

	if document.Complete {
		t.Fatal("a chain cut inside the slicer block read as complete")
	}

	if document.Version != "v1" {
		t.Fatalf("the cut-short document carries version %q, want the record's %q: the store refuses a document that names none", document.Version, "v1")
	}
}

// TestAChainPastTheCeilingIsNotAWholeRead is the limit the live run measured. The writer puts
// the pictures **before** the slicer block, so a print's settings sit behind its thumbnails: on
// the reference stick a chain ran 42 KB to 256 KB, median 177 KB, and 213 of the 216 versions
// over the old 256 KiB cap stopped exactly on it. FR-88's ceiling is therefore 1 MiB (PMC-11).
//
// A file whose chain is longer even than that is still not a file this build can read, and it must
// say so rather than count as read: `saw_gcode` is false, the document is stored and marked, and the
// version is recorded as skipped with its page's own sentence.
func TestAChainPastTheCeilingIsNotAWholeRead(t *testing.T) {
	slicer := "layer_height=0.2\nperimeters=3\nfill_pattern=grid\n" + strings.Repeat("# padding\n", 2400)
	picture := strings.Repeat("\x00", 1300<<10)

	block := func(kind uint16, compressed bool, params, payload []byte) []byte {
		stored := payload
		header := make([]byte, 0, 12)
		header = append(header, u16(kind)...)

		if compressed {
			stored = deflate(t, payload)
			header = append(header, u16(1)...)
			header = append(header, u32(uint32(len(payload)))...)
			header = append(header, u32(uint32(len(stored)))...)
		} else {
			header = append(header, u16(0)...)
			header = append(header, u32(uint32(len(payload)))...)
		}

		return append(append(header, params...), stored...)
	}

	body := []byte("GCDE")
	body = append(body, 1, 0, 0, 0)
	body = append(body, 0, 0)
	body = append(body, block(0, false, []byte{0, 0}, []byte("Producer=PrusaSlicer 2.9.2\n"))...)
	body = append(body, block(3, true, []byte{0, 0}, []byte("printer_model=MK4IS\nnozzle_diameter=0.4\n"))...)
	body = append(body, block(4, true, []byte{0, 0}, []byte("filament used [g]=41.5\n"))...)
	body = append(body, block(5, false, []byte{1, 0, 16, 0, 16, 0}, []byte(picture))...)
	body = append(body, block(2, true, []byte{0, 0}, []byte(slicer))...)
	body = append(body, block(1, false, nil, make([]byte, 512))...)

	if len(body) <= HeadCap {
		t.Fatalf("the fixture is %d bytes and exists to be larger than the %d-byte ceiling", len(body), HeadCap)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", itoa(len(body)))
		_, _ = w.Write(body)
	}))
	defer server.Close()

	document, read, err := at(t, server).Head(context.Background(), "usb/long.bgcode", int64(len(body)), "v1")
	if err != nil {
		t.Fatalf("read the head: %v", err)
	}

	if read > HeadCap {
		t.Fatalf("the read pulled %d bytes, and the ceiling is %d", read, HeadCap)
	}

	if document.SawGCode {
		t.Fatalf("a chain larger than the ceiling read as a whole prefix after %d bytes", read)
	}

	if document.Whole() {
		t.Fatal("a document that never reached the G-code block counts as a read")
	}

	if _, present := document.Config["layer_height"]; present {
		t.Fatal("the slicer block behind the picture was read, and the ceiling is meant to stop that")
	}
}
