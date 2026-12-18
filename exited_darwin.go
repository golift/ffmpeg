//go:build darwin

package ffmpeg

import (
	"errors"

	"golang.org/x/sys/unix"
)

// A zombie is awaiting collection by its parent. Stopped processes use SSTOP
// and must still be killed. sysctl does not reap the child.
const darwinZombie = 5

// processExited reports whether pid has already exited without reaping it.
func processExited(pid int) bool {
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return errors.Is(err, unix.EIO) || errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENOENT)
	}

	return info.Proc.P_stat == darwinZombie
}
