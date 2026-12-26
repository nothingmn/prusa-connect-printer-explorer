package index

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// A file's identity is printer_id + path + size_bytes + modified (data-model §9).
// The two strings below are how this module names one version of one file: Version
// is the three joined for display and comparison, and VersionKey is the same three
// hashed into a path-safe document name.
//
// Neither is a field of the record. Both are derived from the record at the moment
// they are needed, which is what keeps FileRecord exactly data-model §2's table: a
// stored key in the document is a second copy of an identity that already exists,
// and the two could disagree.

// Version is a file's version as one string: its path, its size and its modified
// instant, joined. A listing answers these three for every entry, so a record whose
// Version differs from the one published is a new version of that file, its raw
// document is dropped and its settings are queued to be read again.
func Version(record FileRecord) string {
	return record.Path + "\x00" + strconv.FormatInt(record.SizeBytes, 10) + "\x00" +
		record.Modified.UTC().Format(time.RFC3339)
}

// VersionKeyOfVersion hashes one Version string into the name of a raw document:
// lower-case hex of the SHA-256, cut to its first 32 characters. It is stable across
// runs, safe as a file name, and exact to the version.
func VersionKeyOfVersion(version string) string {
	sum := sha256.Sum256([]byte(version))

	return hex.EncodeToString(sum[:])[:32]
}

// VersionKey is the raw document's name for one file record.
func VersionKey(record FileRecord) string {
	return VersionKeyOfVersion(Version(record))
}

// VersionFor is the version string of the three identity fields, for a caller that
// holds them apart — a listing folds into a record, and a test builds both without
// building a record first.
func VersionFor(path string, size int64, modified time.Time) string {
	return Version(FileRecord{Path: path, SizeBytes: size, Modified: modified})
}

// SplitVersion reads a version string back into its three parts. It exists for a
// document written by an older build, and it answers false rather than guessing at a
// string it did not produce.
func SplitVersion(version string) (path string, size int64, modified time.Time, ok bool) {
	parts := strings.Split(version, "\x00")
	if len(parts) != 3 {
		return "", 0, time.Time{}, false
	}

	parsed, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return "", 0, time.Time{}, false
	}

	at, err := time.Parse(time.RFC3339, parts[2])
	if err != nil {
		return "", 0, time.Time{}, false
	}

	return parts[0], parsed, at.UTC(), true
}

// Stamp renders one instant the way every document and answer carries it: UTC, to
// the second, RFC 3339. Nothing here formats a duration from a formatted string.
func Stamp(at time.Time) string {
	return at.UTC().Format(time.RFC3339)
}
