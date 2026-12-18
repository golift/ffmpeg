//go:build unix

package ffmpeg

import (
	"errors"
	"os/exec"
	"syscall"
)

// isOurKillErr reports whether waitErr is the SIGKILL os.Process.Kill sends.
// SIGTERM, SIGSEGV, and a normal non-zero exit are failures even when Kill is
// called afterward: kill(2) succeeds on a zombie and leaves its status alone.
func isOurKillErr(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ProcessState == nil {
		return false
	}

	status, ok := exitErr.Sys().(syscall.WaitStatus)

	return ok && status.Signaled() && status.Signal() == syscall.SIGKILL
}
