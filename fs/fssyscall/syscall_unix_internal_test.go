//go:build unix

package fssyscall

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"darvaza.org/core"
)

func TestAddModeBits(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "file")
	core.AssertMustNoError(t, os.WriteFile(filename, nil, 0600), "create file")

	handle, err := Open(filename, os.O_RDONLY, 0)
	core.AssertMustNoError(t, err, "open")
	defer func() { _ = handle.Close() }()

	core.AssertMustNoError(t, addModeBits(handle, syscall.S_ISUID), "add setuid")
	core.AssertMustNoError(t, addModeBits(handle, syscall.S_ISGID), "add setgid")

	info, err := os.Stat(filename)
	core.AssertMustNoError(t, err, "stat")
	core.AssertEqual(t, fs.ModeSetuid|fs.ModeSetgid|0600, info.Mode(), "mode")
}

func TestAddModeBitsZeroHandle(t *testing.T) {
	core.AssertErrorIs(t, addModeBits(ZeroHandle, syscall.S_ISUID), syscall.EBADF, "error")
}
