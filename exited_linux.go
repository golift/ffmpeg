//go:build linux

package ffmpeg

import (
	"bytes"
	"os"
	"strconv"
)

// processExited reports whether pid has already exited. It does not reap the
// process; /proc keeps a zombie visible as state Z until Wait collects it.
func processExited(pid int) bool {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		if !os.IsNotExist(err) {
			return false
		}

		// /proc/self/stat exists only when procfs is mounted. An empty /proc
		// directory does not, so a missing child entry there is not proof
		// the process has exited.
		_, selfErr := os.Stat("/proc/self/stat")

		return selfErr == nil
	}

	// comm is wrapped in parentheses and may itself contain ')'.
	closeParen := bytes.LastIndexByte(data, ')')

	const stateOffset = 2
	if closeParen < 0 || closeParen+stateOffset >= len(data) {
		return false
	}

	return data[closeParen+stateOffset] == 'Z'
}
