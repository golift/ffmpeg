//go:build freebsd && arm

package ffmpeg

import "golang.org/x/sys/unix"

// processExited reports whether pid has already exited without reaping it.
// The 32-bit ARM wait6 argument block has a pad word before the 64-bit id.
func processExited(pid int) bool {
	result, _, errno := unix.Syscall9(
		unix.SYS_WAIT6,
		uintptr(freebsdPidType),
		0,
		uintptr(pid),
		0,
		0,
		uintptr(unix.WEXITED|unix.WNOHANG|unix.WNOWAIT),
		0,
		0,
		0,
	)

	return exitedFromWait(result, errno)
}
