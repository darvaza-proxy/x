// Package fssyscall abstracts file descriptors, and the locks on their
// files, across platforms.
package fssyscall

import (
	"errors"
	"io/fs"
	"syscall"
)

// Open performs [syscall.Open] returning a [Handle].
// Child processes don't inherit it.
// It takes the setuid, setgid and sticky bits of perm as [fs.ModeSetuid],
// [fs.ModeSetgid] and [fs.ModeSticky], and sets them on a file it creates.
// If the system refuses them, it returns the error and the new file stays.
// Linux clears the setgid bit, without an error, for an unprivileged
// process outside the file's group. macOS can drop the three bits from a
// file created through a symbolic link, or in place of one removed during
// the call. Windows ignores them.
func Open(filename string, mode int, perm fs.FileMode) (Handle, error) {
	bits := syscallMode(perm &^ fs.ModePerm)
	if bits == 0 || mode&syscall.O_CREAT == 0 {
		return openHandle(filename, mode, perm)
	}

	// O_EXCL tells a file created here, which takes the bits, from one
	// that exists, which keeps its mode.
	h, err := openHandle(filename, mode|syscall.O_EXCL, perm)
	switch {
	case err == nil:
		return withModeBits(h, bits)
	case errors.Is(err, fs.ErrExist):
		return openHandle(filename, mode, perm)
	default:
		return ZeroHandle, err
	}
}

func openHandle(filename string, mode int, perm fs.FileMode) (Handle, error) {
	h := ZeroHandle
	err := retryInterrupted(func() error {
		fd, err := syscall.Open(filename, mode|syscall.O_CLOEXEC, syscallMode(perm))
		if err == nil {
			h = Handle(fd)
		}
		return err
	})
	return h, err
}

// withModeBits adds bits to the mode of a file just created, as the system
// can drop them when creating it. It closes the [Handle] if that fails.
func withModeBits(h Handle, bits uint32) (Handle, error) {
	if err := addModeBits(h, bits); err != nil {
		_ = h.Close()
		return ZeroHandle, err
	}
	return h, nil
}

// Close attempts to close the file associated to the [Handle].
// It returns [syscall.EBADF] if the [Handle] is zero.
func (h Handle) Close() error {
	if h.IsZero() {
		return syscall.EBADF
	}
	// Not retried if interrupted: the descriptor may be closed already,
	// and its number given to another file.
	return syscall.Close(h.Sys())
}

// IsZero indicates the [Handle] doesn't refer to a possibly valid
// descriptor
func (h Handle) IsZero() bool {
	return h <= ZeroHandle
}

// syscallMode converts the permissions, setuid, setgid and sticky bits of
// a file mode into the system's.
func syscallMode(mode fs.FileMode) uint32 {
	out := uint32(mode.Perm())
	if mode&fs.ModeSetuid != 0 {
		out |= syscall.S_ISUID
	}
	if mode&fs.ModeSetgid != 0 {
		out |= syscall.S_ISGID
	}
	if mode&fs.ModeSticky != 0 {
		out |= syscall.S_ISVTX
	}
	return out
}

// retryInterrupted calls fn again for as long as a signal interrupts it.
func retryInterrupted(fn func() error) error {
	for {
		err := fn()
		if err != syscall.EINTR {
			return err
		}
	}
}
