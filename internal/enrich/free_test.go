package enrich

import "testing"

// TestFreeBytesAnswersTheVolume is the one call that has to exist on every platform the
// manifest declares: it answers a positive number for a directory that exists, and fails
// for one that does not rather than answering zero.
func TestFreeBytesAnswersTheVolume(t *testing.T) {
	t.Parallel()

	free, err := freeBytes(t.TempDir())
	if err != nil {
		t.Fatalf("read the free space of a real directory: %v", err)
	}

	if free <= 0 {
		t.Fatalf("free space = %d, want a positive number", free)
	}

	if _, err = freeBytes(t.TempDir() + "/does-not-exist"); err == nil {
		t.Fatal("a directory that does not exist answered a free-space figure")
	}
}

// TestRefusesWithoutTwiceTheSpace is NFR-14's rule, on fixed figures so the answer does
// not depend on what else is writing to the volume this suite runs on.
func TestRefusesWithoutTwiceTheSpace(t *testing.T) {
	t.Parallel()

	free := int64(1_000_000)

	if !fitsInRoom(free, free/2) {
		t.Fatalf("a file of half the free space (%d of %d) was refused", free/2, free)
	}

	if fitsInRoom(free, free) {
		t.Fatalf("a file of the whole free space (%d of %d) was accepted, and the rule is twice its size", free, free)
	}

	if !fitsInRoom(free, 0) {
		t.Fatal("a zero-length file was refused room on a volume with room")
	}

	if fitsInRoom(0, 1) {
		t.Fatal("a one-byte file was accepted on a full volume")
	}

	if fitsInRoom(free, free/2+1) {
		t.Fatalf("a file one byte over half the free space was accepted on %d free", free)
	}
}

// TestHasRoomAnswersOnARealVolume is the wired path: the platform's own freeBytes, one
// live read, and a size no volume this could run on would refuse. The boundary above is
// arithmetic on fixed numbers because a live read is answerable only for the instant it
// is taken.
func TestHasRoomAnswersOnARealVolume(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	if ok, err := hasRoom(dir, 1); err != nil || !ok {
		t.Fatalf("one byte was refused room on %s: %v %v", dir, ok, err)
	}

	if _, err := hasRoom(dir, -1); err == nil {
		t.Fatal("a negative size answered")
	}
}
