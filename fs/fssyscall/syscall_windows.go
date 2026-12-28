//go:build windows

package fssyscall

import (
	"syscall"

	"golang.org/x/sys/windows"
)

const (
	// Windows file locking constants
	reserved = 0
	allBytes = ^uint32(0)
)

// ZeroHandle represents a closed Handle
const ZeroHandle Handle = 0

// Handle represents an OS-specific file descriptor
type Handle syscall.Handle

// Sys returns the underlying type for syscall operations
func (h Handle) Sys() syscall.Handle { return syscall.Handle(h) }

// LockEx attempts to create an exclusive lock on
// the file associated to the given [Handle].
// It returns [syscall.EBADF] if the [Handle] is zero.
func LockEx(h Handle) error {
	if h.IsZero() {
		return syscall.EBADF
	}

	ol := &windows.Overlapped{}
	err := windows.LockFileEx(
		windows.Handle(h.Sys()),
		windows.LOCKFILE_EXCLUSIVE_LOCK,
		reserved,
		allBytes,
		allBytes,
		ol,
	)
	return err
}

// UnlockEx releases a lock on the file associated with the given Handle.
// It returns [syscall.EBADF] if the [Handle] is zero.
func UnlockEx(h Handle) error {
	if h.IsZero() {
		return syscall.EBADF
	}

	ol := &windows.Overlapped{}
	err := windows.UnlockFileEx(
		windows.Handle(h.Sys()),
		reserved,
		allBytes,
		allBytes,
		ol,
	)
	return err
}

// TryLockEx attempts to create an exclusive lock on
// the file associated to the given [Handle] without blocking.
// Returns syscall.EBUSY if the lock cannot be acquired immediately,
// and [syscall.EBADF] if the [Handle] is zero.
func TryLockEx(h Handle) error {
	if h.IsZero() {
		return syscall.EBADF
	}

	ol := &windows.Overlapped{}
	err := windows.LockFileEx(
		windows.Handle(h.Sys()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY,
		reserved,
		allBytes,
		allBytes,
		ol,
	)
	if err != nil {
		// Convert Windows lock violation to EBUSY for consistency with Linux
		if err == windows.ERROR_LOCK_VIOLATION {
			return syscall.EBUSY
		}
	}
	return err
}

// addModeBits does nothing, as Windows has no setuid, setgid or sticky bits.
func addModeBits(_ Handle, _ uint32) error {
	return nil
}
