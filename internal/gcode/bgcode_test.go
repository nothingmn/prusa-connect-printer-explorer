package gcode

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"strings"
	"testing"
)

// This file's fixtures are built from bytes inside the test, and nothing from a printer
// is committed to this repository. The design's §12.4 saves one real .bgcode from
// cirello-io/bgcodego (BSD-3-Clause) as test data; that file is not in this tree, so
// every fixture here is synthesised by the builder below, which writes the blocks the
// published format describes and computes the CRC with hash/crc32. A fixture that has to
// be replaced is replaced by a call, not by a download.

// testBlock is one block for the builder: a type, a compression, its parameter bytes and
// its payload. For an uncompressed block the payload is stored as given; for a deflated
// one it is the content, and the builder compresses it and fills in both sizes.
type testBlock struct {
	kind        uint16
	compression uint16
	params      []byte
	payload     []byte
}

// build writes one synthetic .bgcode file: the 10-byte file header, then each block's
// header — 8 bytes uncompressed and 12 compressed — then its parameters, its payload and,
// when the file declares CRC-32, the checksum over exactly those bytes.
func build(t *testing.T, checksum uint16, blocks []testBlock) []byte {
	t.Helper()

	var held bytes.Buffer

	held.WriteString(magicBytes)

	if err := binary.Write(&held, binary.LittleEndian, uint32(formatVersion)); err != nil {
		t.Fatalf("write the version: %v", err)
	}

	if err := binary.Write(&held, binary.LittleEndian, checksum); err != nil {
		t.Fatalf("write the checksum type: %v", err)
	}

	for at, block := range blocks {
		stored := block.payload
		uncompressed := uint32(len(block.payload))

		if block.compression == compressionDeflate {
			var compressed bytes.Buffer

			writer := zlib.NewWriter(&compressed)
			if _, err := writer.Write(block.payload); err != nil {
				t.Fatalf("block %d: compress: %v", at, err)
			}

			if err := writer.Close(); err != nil {
				t.Fatalf("block %d: close the compressor: %v", at, err)
			}

			stored = compressed.Bytes()
		}

		header := &bytes.Buffer{}

		for _, field := range []any{block.kind, block.compression, uncompressed} {
			if err := binary.Write(header, binary.LittleEndian, field); err != nil {
				t.Fatalf("block %d: write the header: %v", at, err)
			}
		}

		if block.compression != compressionNone {
			if err := binary.Write(header, binary.LittleEndian, uint32(len(stored))); err != nil {
				t.Fatalf("block %d: write the compressed size: %v", at, err)
			}
		}

		held.Write(header.Bytes())
		held.Write(block.params)
		held.Write(stored)

		if checksum == checksumCRC32 {
			sum := crc32.NewIEEE()
			_, _ = sum.Write(header.Bytes())
			_, _ = sum.Write(block.params)
			_, _ = sum.Write(stored)

			if err := binary.Write(&held, binary.LittleEndian, sum.Sum32()); err != nil {
				t.Fatalf("block %d: write the checksum: %v", at, err)
			}
		}
	}

	return held.Bytes()
}

// iniParams is a metadata block's two parameter bytes for an INI encoding.
func iniParams() []byte {
	return []byte{byte(encodingINI), 0}
}

// jsonParams is the same for a JSON encoding.
func jsonParams() []byte {
	return []byte{byte(encodingJSON), 0}
}

// thumbnailParams is a thumbnail block's six parameter bytes: format, width and height.
func thumbnailParams() []byte {
	held := make([]byte, paramBytesThumbnail)
	binary.LittleEndian.PutUint16(held[0:2], 1)
	binary.LittleEndian.PutUint16(held[2:4], 16)
	binary.LittleEndian.PutUint16(held[4:6], 16)

	return held
}

// TestReadBGCodeSynthetic walks a synthetic file that carries all four metadata types, a
// thumbnail, a zlib-compressed block and a G-code block: every key is read, the
// thumbnail is discarded, the merge takes print over printer over file over slicer, and
// the walk stops at the G-code block.
func TestReadBGCodeSynthetic(t *testing.T) {
	t.Parallel()

	blocks := []testBlock{
		{blockFileMetadata, compressionNone, iniParams(), []byte("printer_model=MK4F\nfilament_type=PLA\n")},
		{blockSlicerMetadata, compressionDeflate, iniParams(), []byte("layer_height=0.2\nfilament_type=PETG\nperimeters=2\n")},
		{blockPrinterMetadata, compressionNone, iniParams(), []byte("estimated printing time (normal mode)=8h 44m 12s\n")},
		{blockPrintMetadata, compressionNone, iniParams(), []byte("layer_height=0.25\n")},
		{blockThumbnail, compressionNone, thumbnailParams(), []byte(strings.Repeat("\x00", 64))},
		{blockGCode, compressionHeatshrink, nil, []byte(strings.Repeat("\xff", 32))},
	}

	file := build(t, checksumCRC32, blocks)

	doc, err := ReadBGCode(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("read the file: %v", err)
	}

	if !doc.Complete {
		t.Fatalf("a file whose every checksum matches read as incomplete: %v", err)
	}

	if got := doc.Config["layer_height"]; got != "0.25" {
		t.Fatalf("layer_height = %q, want the print block's value", got)
	}

	if got := doc.Config["filament_type"]; got != "PLA" {
		t.Fatalf("filament_type = %q, want the file block's value over the slicer's", got)
	}

	if got := doc.Config["printer_model"]; got != "MK4F" {
		t.Fatalf("printer_model = %q", got)
	}

	if got := doc.Config["estimated printing time (normal mode)"]; got != "8h 44m 12s" {
		t.Fatalf("estimated printing time = %q", got)
	}

	if got := doc.Config["perimeters"]; got != "2" {
		t.Fatalf("a deflated block was not inflated: perimeters = %q", got)
	}

	// The stop is the first block that is not metadata — here the picture, whose payload is not
	// read at all — and nothing of the G-code block is read either.
	prefix := build(t, checksumCRC32, blocks[:4])
	if doc.ReadBytes != int64(len(prefix)) {
		t.Fatalf("read_bytes = %d, want the offset of the picture %d", doc.ReadBytes, len(prefix))
	}

	if !doc.PrefixWhole {
		t.Fatal("a chain that reached the picture does not record a whole metadata prefix")
	}

	if doc.SawGCode {
		t.Fatal("the walk stopped at the picture, so it never reached the G-code block")
	}

	if doc.ReadBytes > 64<<10 {
		t.Fatalf("the walk read %d bytes, and a head is 64 KiB", doc.ReadBytes)
	}

	if doc.SchemaVersion != SchemaVersion {
		t.Fatalf("schema = %d", doc.SchemaVersion)
	}
}

// TestCompressedSizeFieldOnlyWhenCompressed is the one rule that needs its fixture: an
// uncompressed block followed by a compressed one. A reader that takes the compressed
// size unconditionally desynchronises and loses the second block.
func TestCompressedSizeFieldOnlyWhenCompressed(t *testing.T) {
	t.Parallel()

	blocks := []testBlock{
		{blockSlicerMetadata, compressionNone, iniParams(), []byte("first=1\n")},
		{blockSlicerMetadata, compressionDeflate, iniParams(), []byte("second=2\n")},
	}

	file := build(t, checksumCRC32, blocks)

	doc, err := ReadBGCode(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("read the file: %v", err)
	}

	if got := doc.Config["first"]; got != "1" {
		t.Fatalf("first = %q, want the uncompressed block read", got)
	}

	if got := doc.Config["second"]; got != "2" {
		t.Fatalf("second = %q, want the block after an uncompressed one read: the compressed size is present only when the block is compressed", got)
	}

	if !doc.Complete {
		t.Fatal("a two-block file read as incomplete")
	}
}

// TestCRC32IEEE holds the checksum to the documented arithmetic — CRC-32 IEEE over the
// block header as written, the parameter bytes and the payload as stored — and marks a
// block that does not match while the walk continues.
func TestCRC32IEEE(t *testing.T) {
	t.Parallel()

	blocks := []testBlock{
		{blockSlicerMetadata, compressionNone, iniParams(), []byte("layer_height=0.2\n")},
		{blockPrintMetadata, compressionNone, iniParams(), []byte("perimeters=2\n")},
	}

	file := build(t, checksumCRC32, blocks)

	// The first block's payload begins at the file header, its block header and its two
	// parameter bytes.
	payloadAt := fileHeaderBytes + blockHeaderBytes + paramBytesMetadata
	file[payloadAt] ^= 0xff

	doc, err := ReadBGCode(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("read the file: %v", err)
	}

	if doc.Complete {
		t.Fatal("a block whose CRC does not match read as complete")
	}

	if _, present := doc.Config["layer_height"]; present {
		t.Fatal("the damaged block was merged anyway")
	}

	if got := doc.Config["perimeters"]; got != "2" {
		t.Fatalf("perimeters = %q, want the undamaged block read after the damaged one", got)
	}
}

// TestBGCodeJSONBlock is the JSON encoding: one whole document whose top-level keys become
// the same key-to-value map, and a list kept as its own JSON text rather than dropped.
func TestBGCodeJSONBlock(t *testing.T) {
	t.Parallel()

	payload := []byte(`{"printer_model":"MK4","filament_type":["PLA","PETG"],"layer_height":0.2}`)

	blocks := []testBlock{{blockSlicerMetadata, compressionNone, jsonParams(), payload}}

	file := build(t, checksumCRC32, blocks)

	doc, err := ReadBGCode(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("read the file: %v", err)
	}

	if got := doc.Config["printer_model"]; got != "MK4" {
		t.Fatalf("printer_model = %q", got)
	}

	if got := doc.Config["layer_height"]; got != "0.2" {
		t.Fatalf("layer_height = %q, want the number as its own text", got)
	}

	if got := doc.Config["filament_type"]; got != `["PLA","PETG"]` {
		t.Fatalf("filament_type = %q, want the list kept as its JSON text", got)
	}
}

// TestBGCodeStopsAtAnUnknownBlock holds the two stops that are not errors: a block type
// this reader has never heard of, and a compression the format does not define.
func TestBGCodeStopsAtAnUnknownBlock(t *testing.T) {
	t.Parallel()

	blocks := []testBlock{
		{blockSlicerMetadata, compressionNone, iniParams(), []byte("layer_height=0.2\n")},
		{9, compressionNone, []byte{0, 0}, []byte("unheard of")},
		{blockPrintMetadata, compressionNone, iniParams(), []byte("perimeters=9\n")},
	}

	file := build(t, checksumCRC32, blocks)

	doc, err := ReadBGCode(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("an unknown block type is not an error: %v", err)
	}

	if got := doc.Config["layer_height"]; got != "0.2" {
		t.Fatalf("layer_height = %q, want what the walk read before it stopped", got)
	}

	if _, present := doc.Config["perimeters"]; present {
		t.Fatal("the walk continued past a block it does not know")
	}
}

// TestBGCodeRejectsAnotherFile is the one failure that is an error rather than a stop: a
// file that is not a .bgcode at all.
func TestBGCodeRejectsAnotherFile(t *testing.T) {
	t.Parallel()

	file := []byte("XXDE\x01\x00\x00\x00\x01\x00")

	if _, err := ReadBGCode(bytes.NewReader(file), int64(len(file))); err == nil {
		t.Fatal("a file without the magic read as a .bgcode")
	}

	if _, err := ReadBGCode(bytes.NewReader([]byte("GCDE")), 4); err == nil {
		t.Fatal("four bytes read as a .bgcode header")
	}
}

// TestBGCodeMergePrecedence is the rule the real 2.6.0 file needs: the same key in the
// printer and the print metadata takes the print block's value.
func TestBGCodeMergePrecedence(t *testing.T) {
	t.Parallel()

	blocks := []testBlock{
		{blockPrintMetadata, compressionNone, iniParams(), []byte("layer_height=0.3\n")},
		{blockPrinterMetadata, compressionNone, iniParams(), []byte("layer_height=0.2\n")},
		{blockFileMetadata, compressionNone, iniParams(), []byte("layer_height=0.1\n")},
		{blockSlicerMetadata, compressionNone, iniParams(), []byte("layer_height=0.05\n")},
	}

	file := build(t, checksumCRC32, blocks)

	doc, err := ReadBGCode(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatalf("read the file: %v", err)
	}

	if got := doc.Config["layer_height"]; got != "0.3" {
		t.Fatalf("layer_height = %q, want the print block's value over the other three", got)
	}

	if got := doc.Duplicates["layer_height"]; got != 4 {
		t.Fatalf("duplicates = %d, want 4", got)
	}
}

// TestAPictureBiggerThanTheHeadKeepsTheMetadata is the live defect PMC-08 exposed: a picture's
// payload was read and discarded, so a .bgcode whose thumbnails are larger than its settings spent
// the head read's whole 64 KiB on an image, never reached the G-code block that used to be the only
// proof the prefix was whole, and answered as incomplete with two keys — while every setting sat in
// the bytes it had already been given.
//
// Here the file's picture is 200 KiB and only its first 4 KiB is read: the settings are all there,
// the prefix is recorded whole, and the walk stops at the picture's header.
func TestAPictureBiggerThanTheHeadKeepsTheMetadata(t *testing.T) {
	t.Parallel()

	blocks := []testBlock{
		{blockFileMetadata, compressionNone, iniParams(), []byte("printer_model=MK4F\nfilament_type=PLA\n")},
		{blockSlicerMetadata, compressionDeflate, iniParams(), []byte("layer_height=0.2\nnozzle_diameter=0.4\n")},
		{blockPrintMetadata, compressionNone, iniParams(), []byte("estimated printing time (normal mode)=8h 44m 12s\nfilament used [g]=3.12\n")},
		{blockThumbnail, compressionNone, thumbnailParams(), bytes.Repeat([]byte{0x7f}, 200<<10)},
		{blockGCode, compressionHeatshrink, nil, []byte(strings.Repeat("\xff", 32))},
	}

	file := build(t, checksumCRC32, blocks)

	// Everything up to the picture's own header and parameters, and none of its payload: that is
	// the whole metadata prefix, inside the first kilobyte of a file whose picture is 200 KiB.
	prefix := build(t, checksumCRC32, blocks[:3])
	head := file[:len(prefix)+blockHeaderBytes+paramBytesThumbnail]

	doc, err := ReadBGCode(bytes.NewReader(head), int64(len(head)))
	if err != nil {
		t.Fatalf("read the head: %v", err)
	}

	if !doc.PrefixWhole {
		t.Fatal("a head ending at the picture does not record a whole metadata prefix")
	}

	if !doc.Complete {
		t.Fatal("the walk stopped at the picture by design, so nothing about it was cut short")
	}

	for _, wanted := range []string{"printer_model", "filament_type", "layer_height", "nozzle_diameter", "filament used [g]"} {
		if _, present := doc.Config[wanted]; !present {
			t.Errorf("%q is missing: the picture was read instead of the settings", wanted)
		}
	}

	if doc.ReadBytes >= int64(len(head)) {
		t.Fatalf("read_bytes = %d, want the walk to stop at the picture rather than run out of bytes", doc.ReadBytes)
	}
}

// TestAPrefixCutInsideTheMetadataIsNotWhole is the other side of it: a chain that ends inside a
// metadata block has keys and has not read them all, so the prefix is not whole and the document
// does not count as the read (PMC-08).
func TestAPrefixCutInsideTheMetadataIsNotWhole(t *testing.T) {
	t.Parallel()

	blocks := []testBlock{
		{blockFileMetadata, compressionNone, iniParams(), []byte("printer_model=MK4F\n")},
		{blockSlicerMetadata, compressionNone, iniParams(), []byte(strings.Repeat("key=value\n", 512))},
		{blockGCode, compressionHeatshrink, nil, []byte(strings.Repeat("\xff", 32))},
	}

	file := build(t, checksumCRC32, blocks)

	// Cut inside the slicer block's payload.
	head := file[:fileHeaderBytes+blockHeaderBytes+paramBytesMetadata+len("printer_model=MK4F\n")+8+blockHeaderBytes+paramBytesMetadata+512]

	doc, err := ReadBGCode(bytes.NewReader(head), int64(len(head)))
	if err != nil {
		t.Fatalf("read the head: %v", err)
	}

	if doc.PrefixWhole {
		t.Fatal("a chain cut inside the slicer block recorded a whole metadata prefix")
	}

	if doc.Complete {
		t.Fatal("a chain cut inside a metadata block read as complete")
	}

	if !doc.Whole() {
		return
	}

	t.Fatal("a document whose parse stopped inside the metadata counts as a read")
}
