package enrich

import "fmt"

// RoomFactor is how much free space a download needs before it starts: twice the
// file's own size (NFR-14, OQ-10).
//
// Twice, and not once: the copy being written is one file, and the extraction that
// follows it may need a second, so a volume with exactly the file's size free would
// fail halfway through the larger files on the tree. The rule is a refusal rather than
// a warning, because a download that fills the volume takes the host's own storage
// with it.
const RoomFactor = 2

// hasRoom reports whether a file of size bytes may be downloaded into dir: the volume
// must carry RoomFactor times its size free.
//
// It asks the platform's own freeBytes, so the answer is the same question on unix and
// on Windows, and a filesystem that cannot answer is a refusal rather than an
// assumption: a download starts only on a volume that said how much room it has.
func hasRoom(dir string, size int64) (bool, error) {
	if size < 0 {
		return false, fmt.Errorf("enrich: a file cannot be %d bytes", size)
	}

	free, err := freeBytes(dir)
	if err != nil {
		return false, fmt.Errorf("enrich: read the free space of %s: %w", dir, err)
	}

	return fitsInRoom(free, size), nil
}

// fitsInRoom is the rule itself, as arithmetic on two figures: the room a volume has
// reported, and the size of the file that would be written into it.
//
// It is a function of its arguments rather than a second statfs call so that the rule
// can be tested on fixed numbers. A test that asked a live volume for its free space
// and then asked again was asserting on a moving answer — the volume this suite runs on
// carries other writers, so a few kilobytes arriving between the two reads turned the
// half-the-free-space case into a refusal and reddened the gate at random. The
// comparison is written as a division so that an absurd size cannot overflow the
// multiplication.
func fitsInRoom(free, size int64) bool {
	return size <= free/RoomFactor
}
