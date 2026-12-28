//go:build windows

package fssyscall_test

import (
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"

	"darvaza.org/core"
	"darvaza.org/x/fs/fssyscall"
)

// getHandleFlags returns the flags of the handle. It calls the system
// directly, as x/sys/windows has no GetHandleInformation.
func getHandleFlags(t *testing.T, h fssyscall.Handle) uint32 {
	t.Helper()

	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetHandleInformation")
	core.AssertMustNoError(t, proc.Find(), "find GetHandleInformation")

	var flags uint32
	ok, _, err := proc.Call(uintptr(h.Sys()), uintptr(unsafe.Pointer(&flags)))
	if ok == 0 {
		// err is set on success too
		core.AssertMustNoError(t, err, "get flags")
	}
	return flags
}

// A child process that inherited the handle would keep the file open
// after its parent closed it.
func TestOpenNotInherited(t *testing.T) {
	handle := openTestHandle(t, newTestFile(t))

	flags := getHandleFlags(t, handle)
	core.AssertEqual(t, uint32(0), flags&windows.HANDLE_FLAG_INHERIT, "inherit flag")
}
