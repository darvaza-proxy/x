//go:build unix

package fssyscall_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"

	"darvaza.org/core"
	"darvaza.org/x/fs/fssyscall"
)

var _ core.TestCase = openCreateModeTestCase{}

// A child process that inherited the descriptor would keep the file
// locked after its parent closed it.
func TestOpenCloseOnExec(t *testing.T) {
	handle := openTestHandle(t, newTestFile(t))

	flags, err := unix.FcntlInt(uintptr(handle.Sys()), unix.F_GETFD, 0)
	core.AssertMustNoError(t, err, "get flags")
	core.AssertEqual(t, unix.FD_CLOEXEC, flags&unix.FD_CLOEXEC, "close-on-exec")
}

// openCreateModeTestCase creates a file with the given mode.
type openCreateModeTestCase struct {
	name string
	mode fs.FileMode
}

func (tc openCreateModeTestCase) Name() string { return tc.name }

func (tc openCreateModeTestCase) Test(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "created")

	handle, err := fssyscall.Open(filename, os.O_CREATE|os.O_WRONLY, tc.mode)
	core.AssertMustNoError(t, err, "create")
	core.AssertNoError(t, handle.Close(), "close")
	assertFileMode(t, tc.mode, filename)
}

func newOpenCreateModeTestCase(name string, mode fs.FileMode) openCreateModeTestCase {
	return openCreateModeTestCase{
		name: name,
		mode: mode,
	}
}

func assertFileMode(t *testing.T, want fs.FileMode, filename string) {
	t.Helper()

	info, err := os.Stat(filename)
	core.AssertMustNoError(t, err, "stat")
	core.AssertEqual(t, want, info.Mode(), "mode")
}

func TestOpenCreateMode(t *testing.T) {
	core.RunTestCases(t, []openCreateModeTestCase{
		newOpenCreateModeTestCase("permissions", 0700),
		newOpenCreateModeTestCase("setuid", fs.ModeSetuid|0700),
		newOpenCreateModeTestCase("setgid", fs.ModeSetgid|0700),
		newOpenCreateModeTestCase("sticky", fs.ModeSticky|0700),
	})
}

func TestOpenExistingMode(t *testing.T) {
	filename := newTestFile(t)
	core.AssertMustNoError(t, os.Chmod(filename, 0640), "chmod")

	handle, err := fssyscall.Open(filename, os.O_CREATE|os.O_WRONLY, fs.ModeSetuid|0700)
	core.AssertMustNoError(t, err, "open")
	core.AssertNoError(t, handle.Close(), "close")
	assertFileMode(t, 0640, filename)
}

func TestOpenExclusiveMode(t *testing.T) {
	filename := newTestFile(t)

	handle, err := fssyscall.Open(filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, fs.ModeSetuid|0700)
	core.AssertErrorIs(t, err, fs.ErrExist, "error")
	core.AssertEqual(t, fssyscall.ZeroHandle, handle, "handle")
}

func TestOpenCreateThroughLink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	link := filepath.Join(dir, "link")
	core.AssertMustNoError(t, os.Symlink(target, link), "link")

	handle, err := fssyscall.Open(link, os.O_CREATE|os.O_WRONLY, fs.ModeSetuid|0700)
	core.AssertMustNoError(t, err, "open")
	core.AssertNoError(t, handle.Close(), "close")

	// Whether the target keeps the setuid bit depends on the system, as
	// Open doesn't add it afterwards to a file created through a link.
	info, err := os.Stat(target)
	core.AssertMustNoError(t, err, "stat")
	core.AssertEqual(t, fs.FileMode(0700), info.Mode().Perm(), "permissions")
}
