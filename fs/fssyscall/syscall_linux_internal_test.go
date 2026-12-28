//go:build linux

package fssyscall

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"golang.org/x/sys/unix"

	"darvaza.org/core"
)

// Linux refuses to change the mode through a descriptor opened with O_PATH.
func TestWithModeBitsRefused(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "file")
	core.AssertMustNoError(t, os.WriteFile(filename, nil, 0600), "create file")

	opened, err := Open(filename, unix.O_PATH, 0)
	core.AssertMustNoError(t, err, "open")

	handle, err := withModeBits(opened, syscall.S_ISUID)
	core.AssertErrorIs(t, err, syscall.EBADF, "error")
	core.AssertEqual(t, ZeroHandle, handle, "handle")

	_, err = unix.FcntlInt(uintptr(opened.Sys()), unix.F_GETFD, 0)
	core.AssertErrorIs(t, err, syscall.EBADF, "closed")
}
