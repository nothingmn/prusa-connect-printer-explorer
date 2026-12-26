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

// TestRefusesWithoutTwiceTheSpace is NFR-14's rule through the build-tagged freeBytes, so
// the same test runs against statfs here and against GetDiskFreeSpaceEx in the Windows
// cross-build.
func TestRefusesWithoutTwiceTheSpace(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	free, err := freeBytes(dir)
	if err != nil {
		t.Fatalf("read the free space: %v", err)
	}

	if ok, err := hasRoom(dir, free/2); err != nil || !ok {
		t.Fatalf("a file of half the free space was refused: %v %v", ok, err)
	}

	if ok, err := hasRoom(dir, free); err != nil || ok {
		t.Fatalf("a file of the whole free space was accepted, and the rule is twice its size: %v %v", ok, err)
	}

	if _, err := hasRoom(dir, -1); err == nil {
		t.Fatal("a negative size answered")
	}
}
