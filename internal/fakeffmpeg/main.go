// Command fakeffmpeg is the ffmpeg stand-in used by the stream Close tests.
// GetVideoContext runs it as the ffmpeg binary. The input argument selects the behavior:
//
//	sleep          write "chunk" and stay running
//	exit1|<path>   write "chunk", publish the pid to path, and exit 1
//	sigterm|<path> write "chunk", publish the pid to path, and die from SIGTERM
package main

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	chunk     = "chunk"
	modeSleep = "sleep"
	modeExit1 = "exit1"
	modeTerm  = "sigterm"
	windowsOS = "windows"
	holdTime  = 30 * time.Second
	readyPerm = 0o600
)

func main() {
	mode, ready := modeFromArgs(os.Args)

	_, err := os.Stdout.WriteString(chunk)
	if err != nil {
		os.Exit(1)
	}

	if ready != "" {
		writeReady(ready)
	}

	switch mode {
	case modeExit1:
		os.Exit(1)
	case modeTerm:
		stopWithSignal()
	default:
		time.Sleep(holdTime)
	}
}

func modeFromArgs(args []string) (string, string) {
	for index, arg := range args {
		if arg != "-i" || index+1 >= len(args) {
			continue
		}

		mode, ready, _ := strings.Cut(args[index+1], "|")

		return mode, ready
	}

	return modeSleep, ""
}

func writeReady(path string) {
	// The path is chosen by the test and passed in as the ffmpeg input.
	//nolint:gosec // G304: test-supplied path, not an external user path.
	err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), readyPerm)
	if err != nil {
		os.Exit(1)
	}
}

func stopWithSignal() {
	if runtime.GOOS == windowsOS {
		os.Exit(1)
	}

	proc, err := os.FindProcess(os.Getpid())
	if err != nil {
		os.Exit(1)
	}

	err = proc.Signal(syscall.SIGTERM)
	if err != nil {
		os.Exit(1)
	}

	time.Sleep(holdTime)
	os.Exit(1)
}
