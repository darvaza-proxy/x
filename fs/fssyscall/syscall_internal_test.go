package fssyscall

import (
	"io/fs"
	"syscall"
	"testing"

	"darvaza.org/core"
)

var _ core.TestCase = syscallModeTestCase{}

// syscallModeTestCase converts a file mode into the system's bits.
type syscallModeTestCase struct {
	name string
	mode fs.FileMode
	want uint32
}

func (tc syscallModeTestCase) Name() string { return tc.name }

func (tc syscallModeTestCase) Test(t *testing.T) {
	core.AssertEqual(t, tc.want, syscallMode(tc.mode), "mode")
}

func newSyscallModeTestCase(name string, mode fs.FileMode, want uint32) syscallModeTestCase {
	return syscallModeTestCase{
		name: name,
		mode: mode,
		want: want,
	}
}

func TestSyscallMode(t *testing.T) {
	core.RunTestCases(t, []syscallModeTestCase{
		newSyscallModeTestCase("none", 0, 0),
		newSyscallModeTestCase("permissions", 0754, 0754),
		newSyscallModeTestCase("octal setuid", 04755, 0755),
		newSyscallModeTestCase("setuid", fs.ModeSetuid|0750, 04750),
		newSyscallModeTestCase("setgid", fs.ModeSetgid|0750, 02750),
		newSyscallModeTestCase("sticky", fs.ModeSticky|0750, 01750),
	})
}

func TestRetryInterrupted(t *testing.T) {
	results := core.S[error](syscall.EINTR, syscall.EINTR, syscall.EBADF)
	calls := 0

	err := retryInterrupted(func() error {
		calls++
		return results[calls-1]
	})

	core.AssertErrorIs(t, err, syscall.EBADF, "error")
	core.AssertEqual(t, len(results), calls, "calls")
}
