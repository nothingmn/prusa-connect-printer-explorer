package gcode

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"strconv"
	"strings"
)

// The .bgcode envelope, as the published format states it.
const (
	// magicBytes is the four bytes at offset 0 of every .bgcode file.
	magicBytes = "GCDE"
	// fileHeaderBytes is magic, the format version and the checksum type.
	fileHeaderBytes = 10
	// blockHeaderBytes is the header without a compressed size, and with one. The
	// difference is the one rule a reader gets wrong.
	blockHeaderBytes      = 8
	blockHeaderCompressed = 12

	formatVersion = 1

	checksumNone  = 0
	checksumCRC32 = 1

	compressionNone         = 0
	compressionDeflate      = 1
	compressionHeatshrink   = 2
	compressionHeatshrinkV3 = 3
	maxCompression          = 3

	// maxBlockType is the last block type this reader understands.
	maxBlockType = 5

	// paramBytesMetadata is the parameter width of block types 0 to 4: one
	// encoding, INI or JSON.
	paramBytesMetadata = 2
	// paramBytesThumbnail is the parameter width of a thumbnail block: format,
	// width and height, two bytes each.
	paramBytesThumbnail = 6

	// maxMetadataBytes caps one metadata block's payload. The measured chain of a
	// real file ends at 9,406 bytes and the largest tail seen is 89,702, so a block
	// claiming more than this is not metadata this module wants.
	maxMetadataBytes = 4 << 20
)

// The six block types this reader walks. Only the four metadata types are kept,
// and their merge order is the precedence rule below.
const (
	blockFileMetadata    = 0
	blockGCode           = 1
	blockSlicerMetadata  = 2
	blockPrinterMetadata = 3
	blockPrintMetadata   = 4
	blockThumbnail       = 5
)

// The two payload encodings a metadata block may declare.
const (
	encodingINI  = 0
	encodingJSON = 1
)

// mergeOrder is the precedence a key is taken in when several blocks carry it:
// print over printer over file over slicer, because a real 2.6.0 file carries the
// statistics in both its printer and its print metadata.
//
//nolint:gochecknoglobals // a fixed order the merge reads.
var mergeOrder = []uint16{blockSlicerMetadata, blockFileMetadata, blockPrinterMetadata, blockPrintMetadata}

// block is one metadata block as the walker found it.
type block struct {
	payload     []byte
	compression uint16
	encoding    uint16
}

// ReadBGCode walks the block prefix of a .bgcode file and stops at the first block that is not
// metadata: a picture, or the G-code block.
//
// Nothing this reader wants can appear after a G-code block, and nothing after a picture is
// metadata, so the walk is over the prefix: on a real file the five metadata and thumbnail blocks
// end at byte 9,406 of 149,258, and a real print's chain ends at 42,257 — both inside the 64 KiB
// head a head read fetches. A picture's payload is not read at all: on a real stick its size was
// what pushed most files' settings past that 64 KiB.
//
// The one rule that looks wrong and is not: a block's compressed size is present
// **only when the block is compressed**. Reading it unconditionally desynchronises
// the rest of the stream, which is why the published table misleads and the
// reference implementation's own get_size() is the truth.
func ReadBGCode(r io.ReaderAt, size int64) (RawDocument, error) {
	doc := NewRawDocument("", "", "")

	if size < fileHeaderBytes {
		return doc, fmt.Errorf("gcode: %d bytes cannot hold a .bgcode header", size)
	}

	header, err := readAt(r, 0, fileHeaderBytes)
	if err != nil {
		return doc, err
	}

	if string(header[:4]) != magicBytes {
		return doc, fmt.Errorf("gcode: the file does not start with %s", magicBytes)
	}

	if version := binary.LittleEndian.Uint32(header[4:8]); version != formatVersion {
		return doc, fmt.Errorf("gcode: .bgcode format version %d is not %d", version, formatVersion)
	}

	checksum := binary.LittleEndian.Uint16(header[8:10])

	blocks := map[uint16][]block{}

	at := int64(fileHeaderBytes)

	for at < size {
		head, err := readAt(r, at, blockHeaderBytes)
		if err != nil {
			doc.Complete = false

			break
		}

		blockType := binary.LittleEndian.Uint16(head[0:2])
		compression := binary.LittleEndian.Uint16(head[2:4])
		uncompressed := binary.LittleEndian.Uint32(head[4:8])

		width := int64(blockHeaderBytes)

		if compression != compressionNone {
			more, err := readAt(r, at+blockHeaderBytes, blockHeaderCompressed-blockHeaderBytes)
			if err != nil {
				doc.Complete = false

				break
			}

			head = append(head, more...)
			width = blockHeaderCompressed
		}

		// The first G-code block ends the walk, before its payload is touched: a
		// print's payload is the print. Reaching it is what makes the metadata prefix
		// whole, and it is recorded because a reader of a 64 KiB head has no other way
		// to tell "the chain ended" from "the bytes ran out".
		if blockType == blockGCode {
			doc.SawGCode = true
			doc.PrefixWhole = true

			break
		}

		// A picture ends the metadata prefix too, and the walk stops at its header rather
		// than reading it: the four metadata types are written before the pictures, nothing
		// after a picture is metadata, and a thumbnail is the one block in the chain that can
		// be larger than everything around it. Reading one spent the head read's whole 64 KiB
		// on an image this module stores nothing of, and then the walk could not reach the
		// G-code block that used to be the only proof the prefix was whole — which on a real
		// stick was most of the files (PMC-08).
		if blockType == blockThumbnail {
			doc.PrefixWhole = true

			break
		}

		// A block this reader has never heard of, or a compression the format does
		// not define, stops the walk. It is not an error: the document keeps what it
		// has already read.
		if blockType > maxBlockType || compression > maxCompression {
			break
		}

		paramBytes := int64(paramBytesMetadata)

		params, err := readAt(r, at+width, paramBytes)
		if err != nil {
			doc.Complete = false

			break
		}

		payloadBytes := int64(uncompressed)
		if compression != compressionNone {
			payloadBytes = int64(binary.LittleEndian.Uint32(head[blockHeaderBytes:blockHeaderCompressed]))
		}

		if payloadBytes > maxMetadataBytes {
			// A metadata block this large is not one this module reads: the document keeps what
			// it already has, and it says the read stopped short rather than that it finished.
			doc.Complete = false

			break
		}

		payload, err := readAt(r, at+width+paramBytes, payloadBytes)
		if err != nil {
			doc.Complete = false

			break
		}

		at += width + paramBytes + payloadBytes

		if checksum == checksumCRC32 {
			stored, err := readAt(r, at, 4)
			if err != nil {
				doc.Complete = false

				break
			}

			at += 4

			sum := crc32.NewIEEE()
			_, _ = sum.Write(head)
			_, _ = sum.Write(params)
			_, _ = sum.Write(payload)

			if sum.Sum32() != binary.LittleEndian.Uint32(stored) {
				// A block that does not match its own checksum is marked and skipped, and
				// the walk continues: one damaged thumbnail must not cost the metadata
				// beside it.
				doc.Complete = false

				continue
			}
		}

		blocks[blockType] = append(blocks[blockType], block{
			payload:     payload,
			compression: compression,
			encoding:    binary.LittleEndian.Uint16(params),
		})
	}

	doc.ReadBytes = at

	for _, blockType := range mergeOrder {
		for _, held := range blocks[blockType] {
			decoded, err := decodeBlock(held)
			if err != nil {
				doc.Complete = false

				continue
			}

			if err = doc.mergePayload(decoded, held.encoding); err != nil {
				doc.Complete = false
			}
		}
	}

	return doc, nil
}

// decodeBlock answers a block's payload as it was written: identity for an
// uncompressed block and a zlib stream for a deflated one. Heatshrink appears only
// in G-code blocks, which this reader never touches, so a metadata block that
// claims it is a block this reader cannot read and the document is marked partial.
func decodeBlock(held block) ([]byte, error) {
	switch held.compression {
	case compressionNone:
		return held.payload, nil
	case compressionDeflate:
		return inflate(held.payload)
	case compressionHeatshrink, compressionHeatshrinkV3:
		return nil, fmt.Errorf("gcode: a metadata block compressed with heatshrink is not readable here")
	default:
		return nil, fmt.Errorf("gcode: compression %d is not one this reader knows", held.compression)
	}
}

// mergePayload folds one metadata block's payload into the document: INI as
// key=value lines, JSON as one whole document whose top-level keys become the same
// key-to-value map.
func (d *RawDocument) mergePayload(payload []byte, encoding uint16) error {
	if encoding == encodingJSON {
		var decoded map[string]any
		if err := json.Unmarshal(payload, &decoded); err != nil {
			return fmt.Errorf("gcode: the metadata block is not JSON: %w", err)
		}

		for key, value := range decoded {
			d.setConfig(key, scalar(value))
		}

		return nil
	}

	for _, raw := range bytes.Split(payload, []byte("\n")) {
		line := strings.TrimRight(string(raw), "\r")
		if line == "" {
			continue
		}

		key, value, ok := iniPair(line)
		if !ok {
			// A line with no '=' is skipped rather than failing the block.
			continue
		}

		d.setConfig(key, value)
	}

	return nil
}

// iniPair reads one `key=value` line of a .bgcode metadata block. Unlike the ASCII
// form there are no spaces around the '='; a line that carries them anyway is read
// with them trimmed, because a slicer release that changed its spacing should not
// cost every key.
func iniPair(line string) (key, value string, ok bool) {
	at := strings.IndexByte(line, '=')
	if at <= 0 {
		return "", "", false
	}

	key = strings.TrimSpace(line[:at])
	if key == "" {
		return "", "", false
	}

	return key, strings.TrimSpace(line[at+1:]), true
}

// scalar renders one JSON value as the string a key-to-value map holds. A nested
// object or array is kept as its own JSON text rather than dropped, because the
// model keeps what the file carried.
func scalar(value any) string {
	switch held := value.(type) {
	case string:
		return held
	case json.Number:
		return held.String()
	case float64:
		return strconv.FormatFloat(held, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(held)
	case nil:
		return ""
	default:
		rendered, err := json.Marshal(held)
		if err != nil {
			return ""
		}

		return string(rendered)
	}
}

// readAt reads exactly length bytes at offset, and answers a short read as an
// error: a truncated block is a read that did not land.
func readAt(r io.ReaderAt, offset, length int64) ([]byte, error) {
	if length <= 0 {
		return nil, nil
	}

	held := make([]byte, length)

	if _, err := io.ReadFull(io.NewSectionReader(r, offset, length), held); err != nil {
		return nil, fmt.Errorf("gcode: read %d bytes at %d: %w", length, offset, err)
	}

	return held, nil
}

// inflate is zlib, not raw deflate: a .bgcode block at compression 1 is a zlib
// stream, which is the difference between a payload that decodes and one that does
// not.
func inflate(payload []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("gcode: the block is not a zlib stream: %w", err)
	}

	defer func() { _ = reader.Close() }()

	decoded, err := io.ReadAll(io.LimitReader(reader, maxMetadataBytes))
	if err != nil {
		return nil, fmt.Errorf("gcode: read the inflated block: %w", err)
	}

	return decoded, nil
}
