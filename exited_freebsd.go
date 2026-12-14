//go:build freebsd

package ffmpeg

import "golang.org/x/sys/unix"

// P_PID is the first idtype_t in FreeBSD sys/sys/wait.h, so its value is 0.
// The next enumerator is P_PPID. WNOWAIT observes the child without reaping it,
// so cmd.Wait can still collect the status.
const freebsdPidType = 0

func exitedFromWait(result uintptr, errno unix.Errno) bool {
	if errno != 0 {
		return errno == unix.ECHILD
	}

	return result != 0
}
