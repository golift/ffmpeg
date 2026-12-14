//go:build freebsd && 386

package ffmpeg

import "golang.org/x/sys/unix"

// processExited reports whether pid has already exited without reaping it.
// freebsd32_wait6 takes a 64-bit id, so the pid occupies two argument words.
func processExited(pid int) bool {
	result, _, errno := unix.Syscall9(
		unix.SYS_WAIT6,
		uintptr(freebsdPidType),
		uintptr(pid),
		0,
		0,
		uintptr(unix.WEXITED|unix.WNOHANG|unix.WNOWAIT),
		0,
		0,
		0,
		0,
	)

	return exitedFromWait(result, errno)
}
