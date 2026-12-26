//go:build windows

package enrich

import (
	"syscall"
	"unsafe"
)

// The Windows answer.
//
// The design names syscall.GetDiskFreeSpaceEx, and Go's standard library does not
// export it: syscall has the lazy-DLL loader and nothing wrapped around this
// call. So the one standard-library way in is the DLL's own entry point, which is
// what this does — still standard library, no dependency, and the same call the
// design names.
//
// GetDiskFreeSpaceEx is used rather than the older GetDiskFreeSpace because the
// older call reports in 32-bit cluster counts and a volume with more than 4 GiB free
// overflows it, which is every volume this module will ever run on.
//
//nolint:gochecknoglobals // the DLL handle and its procedure, resolved once.
var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	getDiskFreeSpaceEx = kernel32.NewProc("GetDiskFreeSpaceExW")
)

// freeBytes is the free space available to the calling user on the volume that holds
// dir, in bytes.
//
// The first out-parameter is the space available to this user rather than the
// volume's total free space, which is the same distinction unix makes between Bavail
// and Bfree: the figure has to be the room this process can actually use.
func freeBytes(dir string) (int64, error) {
	path, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}

	var available, total, totalFree uint64

	ok, _, callErr := getDiskFreeSpaceEx.Call(
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(&available)),
		uintptr(unsafe.Pointer(&total)),
		uintptr(unsafe.Pointer(&totalFree)),
	)
	if ok == 0 {
		return 0, callErr
	}

	return int64(available), nil
}
