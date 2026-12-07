//go:build !unix && !windows

package ffmpeg

import (
	"errors"
	"os/exec"
)

// isOurKillErr reports a signaled death on platforms without a specific
// kill status. Callers still require that this Close's Kill succeeded.
func isOurKillErr(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}

	return exitErr.ExitCode() == -1
}
