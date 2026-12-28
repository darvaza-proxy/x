//go:build unix

package fssyscall

// cspell:words unconvert

import (
	"syscall"

	"darvaza.org/core"
)

// ZeroHandle represents a closed [Handle]
const ZeroHandle Handle = -1

// Handle represents an OS-specific file descriptor
type Handle int

// Sys returns the underlying type for syscall operations
func (h Handle) Sys() int { return int(h) }

// LockEx attempts to create an advisory exclusive lock on
// the file associated to the given [Handle].
// It returns [syscall.EBADF] if the [Handle] is zero.
func LockEx(h Handle) error {
	return flock(h, syscall.LOCK_EX)
}

// UnlockEx releases an advisory lock on the file associated with the given Handle.
// It returns [syscall.EBADF] if the [Handle] is zero.
func UnlockEx(h Handle) error {
	return flock(h, syscall.LOCK_UN)
}

// TryLockEx attempts to create an advisory exclusive lock on
// the file associated to the given [Handle] without blocking.
// Returns syscall.EBUSY if the lock cannot be acquired immediately,
// and [syscall.EBADF] if the [Handle] is zero.
func TryLockEx(h Handle) error {
	err := flock(h, syscall.LOCK_EX|syscall.LOCK_NB)
	if core.IsError(err, syscall.EAGAIN, syscall.EWOULDBLOCK) {
		return syscall.EBUSY
	}
	return err
}

func flock(h Handle, how int) error {
	return retryInterrupted(func() error {
		return syscall.Flock(h.Sys(), how)
	})
}

// addModeBits adds bits to the mode of the file associated to the [Handle],
// keeping those it has.
func addModeBits(h Handle, bits uint32) error {
	return retryInterrupted(func() error {
		var st syscall.Stat_t
		if err := syscall.Fstat(h.Sys(), &st); err != nil {
			return err
		}
		//nolint:unconvert // Mode is 16 bits long on macOS.
		mode := uint32(st.Mode) & 07777
		return syscall.Fchmod(h.Sys(), mode|bits)
	})
}
