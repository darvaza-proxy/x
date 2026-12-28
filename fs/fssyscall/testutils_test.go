package fssyscall_test

import (
	"os"
	"testing"

	"darvaza.org/core"
	"darvaza.org/x/fs/fssyscall"
)

// newTestFile creates an empty file and returns its name.
func newTestFile(t *testing.T) string {
	t.Helper()

	file, err := os.CreateTemp(t.TempDir(), "syscall_test_*.tmp")
	core.AssertMustNoError(t, err, "create file")
	core.AssertMustNoError(t, file.Close(), "close file")
	return file.Name()
}

// openTestHandle opens the file until the test ends.
func openTestHandle(t *testing.T, filename string) fssyscall.Handle {
	t.Helper()

	handle, err := fssyscall.Open(filename, os.O_RDONLY, 0)
	core.AssertMustNoError(t, err, "open handle")
	t.Cleanup(func() { _ = handle.Close() })
	return handle
}
