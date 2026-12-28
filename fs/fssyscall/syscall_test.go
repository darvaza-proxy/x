package fssyscall_test

import (
	"io/fs"
	"os"
	"syscall"
	"testing"

	"darvaza.org/core"
	"darvaza.org/x/fs/fssyscall"
)

// Compile-time verification that test case types implement TestCase interface
var _ core.TestCase = handleTestCase{}
var _ core.TestCase = openTestCase{}

type handleTestCase struct {
	wantErr error
	name    string
	handle  fssyscall.Handle
}

func (tc handleTestCase) Name() string {
	return tc.name
}

func (tc handleTestCase) Test(t *testing.T) {
	err := tc.handle.Close()

	if tc.wantErr != nil {
		core.AssertErrorIs(t, err, tc.wantErr, "close error")
	} else {
		core.AssertNoError(t, err, "close")
	}
}

func newHandleTestCase(name string, handle fssyscall.Handle, wantErr error) handleTestCase {
	return handleTestCase{
		name:    name,
		handle:  handle,
		wantErr: wantErr,
	}
}

type openTestCase struct {
	filename string
	name     string
	mode     int
	perm     fs.FileMode
	wantErr  bool
}

func (tc openTestCase) Name() string {
	return tc.name
}

func (tc openTestCase) Test(t *testing.T) {
	handle, err := fssyscall.Open(tc.filename, tc.mode, tc.perm)

	if tc.wantErr {
		core.AssertError(t, err, "open error")
		core.AssertEqual(t, fssyscall.ZeroHandle, handle, "zero handle on error")
	} else {
		core.AssertNoError(t, err, "open")
		core.AssertNotEqual(t, fssyscall.ZeroHandle, handle, "valid handle")

		// Clean up by closing the handle
		_ = handle.Close()
	}
}

func newOpenTestCase(name, filename string, mode int, perm fs.FileMode, wantErr bool) openTestCase {
	return openTestCase{
		filename: filename,
		mode:     mode,
		perm:     perm,
		name:     name,
		wantErr:  wantErr,
	}
}

func TestHandleClose(t *testing.T) {
	// The row closes the handle, and nothing else may: the system can
	// give its number to another file once it is closed.
	validHandle, err := fssyscall.Open(newTestFile(t), os.O_RDONLY, 0)
	core.AssertMustNoError(t, err, "open handle")

	testCases := []handleTestCase{
		newHandleTestCase("close valid handle", validHandle, nil),
		newHandleTestCase("close zero handle", fssyscall.ZeroHandle, syscall.EBADF),
	}

	core.RunTestCases(t, testCases)
}

func TestOpen(t *testing.T) {
	testCases := []openTestCase{
		newOpenTestCase("open existing file", newTestFile(t), os.O_RDONLY, 0644, false),
		newOpenTestCase("open non-existent file", "/non-existent/file", os.O_RDONLY, 0644, true),
	}

	core.RunTestCases(t, testCases)
}

func TestIsZero(t *testing.T) {
	t.Run("zero handle", runTestIsZeroTrue)
	t.Run("non-zero handle", runTestIsZeroFalse)
}

func runTestIsZeroTrue(t *testing.T) {
	result := fssyscall.ZeroHandle.IsZero()
	core.AssertTrue(t, result, "zero handle is zero")
}

func runTestIsZeroFalse(t *testing.T) {
	// Create a temporary file to get a valid handle
	tempFile := core.Must(os.CreateTemp(t.TempDir(), "syscall_is_zero_test_*.tmp"))
	defer func() {
		_ = tempFile.Close()
	}()

	handle := fssyscall.Handle(tempFile.Fd())
	result := handle.IsZero()
	core.AssertFalse(t, result, "valid handle is not zero")
}

func TestHandleLocking(t *testing.T) {
	t.Run("lock unlock sequence", runTestHandleLockSequence)
	t.Run("try lock on unlocked handle", runTestHandleTryLock)
	t.Run("zero handle", runTestHandleLockZero)
}

func runTestHandleLockSequence(t *testing.T) {
	// Create a temporary file to get a valid handle
	tempFile := core.Must(os.CreateTemp(t.TempDir(), "syscall_lock_test_*.tmp"))
	defer func() {
		_ = tempFile.Close()
	}()

	handle := fssyscall.Handle(tempFile.Fd())

	// Lock the handle
	err := fssyscall.LockEx(handle)
	core.AssertNoError(t, err, "lock handle")

	// Unlock the handle
	err = fssyscall.UnlockEx(handle)
	core.AssertNoError(t, err, "unlock handle")
}

func runTestHandleTryLock(t *testing.T) {
	// Create a temporary file to get a valid handle
	tempFile := core.Must(os.CreateTemp(t.TempDir(), "syscall_trylock_test_*.tmp"))
	defer func() {
		_ = tempFile.Close()
	}()

	handle := fssyscall.Handle(tempFile.Fd())

	// Try lock should succeed on unlocked handle
	err := fssyscall.TryLockEx(handle)
	core.AssertNoError(t, err, "try lock unlocked handle")

	// Clean up by unlocking
	err = fssyscall.UnlockEx(handle)
	core.AssertNoError(t, err, "unlock after try lock")
}

func runTestHandleLockZero(t *testing.T) {
	core.AssertErrorIs(t, fssyscall.LockEx(fssyscall.ZeroHandle),
		syscall.EBADF, "lock error")
	core.AssertErrorIs(t, fssyscall.TryLockEx(fssyscall.ZeroHandle),
		syscall.EBADF, "try lock error")
	core.AssertErrorIs(t, fssyscall.UnlockEx(fssyscall.ZeroHandle),
		syscall.EBADF, "unlock error")
}

func TestConcurrentLocking(t *testing.T) {
	t.Run("try lock on already locked file", runTestConcurrentTryLock)
}

func runTestConcurrentTryLock(t *testing.T) {
	filename := newTestFile(t)
	holder := openTestHandle(t, filename)
	contender := openTestHandle(t, filename)

	core.AssertMustNoError(t, fssyscall.LockEx(holder), "lock")
	core.AssertErrorIs(t, fssyscall.TryLockEx(contender), syscall.EBUSY,
		"try lock on locked file")

	core.AssertMustNoError(t, fssyscall.UnlockEx(holder), "unlock")
	core.AssertNoError(t, fssyscall.TryLockEx(contender), "try lock once unlocked")
}
