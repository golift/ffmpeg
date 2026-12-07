//go:build windows

package ffmpeg

import (
	"errors"
	"os/exec"
)

// isOurKillErr reports whether waitErr is status 1 from TerminateProcess.
// os.Process.Kill uses that status. A process that already exited keeps its
// own code, and TerminateProcess then fails instead of rewriting it.
func isOurKillErr(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}

	return exitErr.ExitCode() == 1
}
