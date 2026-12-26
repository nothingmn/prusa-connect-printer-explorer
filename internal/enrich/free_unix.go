//go:build unix

package enrich

import "syscall"

// freeBytes is the unix answer: statfs on the directory, available blocks times
// block size.
//
// Bavail is the count reserved for unprivileged users rather than Bfree, because
// the process runs as an ordinary user inside the host's container and the figure
// it acts on has to be the room it can actually use.
func freeBytes(dir string) (int64, error) {
	var held syscall.Statfs_t

	if err := syscall.Statfs(dir, &held); err != nil {
		return 0, err
	}

	return int64(held.Bavail) * int64(held.Bsize), nil
}
