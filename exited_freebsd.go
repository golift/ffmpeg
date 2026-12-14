//go:build freebsd

package ffmpeg

import "golang.org/x/sys/unix"

// P_PID is idtype_t in FreeBSD sys/wait.h. WNOWAIT observes the child without
// reaping it, so cmd.Wait can still collect the status.
const freebsdPidType = 1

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
	if errno != 0 {
		return errno == unix.ECHILD
	}

	return result != 0
}
