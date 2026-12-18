//go:build freebsd && (amd64 || arm64 || riscv64)

package ffmpeg

import "golang.org/x/sys/unix"

// processExited reports whether pid has already exited without reaping it.
func processExited(pid int) bool {
	result, _, errno := unix.Syscall6(
		unix.SYS_WAIT6,
		uintptr(freebsdPidType),
		uintptr(pid),
		0,
		uintptr(unix.WEXITED|unix.WNOHANG|unix.WNOWAIT),
		0,
		0,
	)

	return exitedFromWait(result, errno)
}
