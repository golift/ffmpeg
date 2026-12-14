//go:build !linux && !darwin && !freebsd

package ffmpeg

// processExited reports whether pid has already exited without reaping it.
// Platforms without a non-reaping status check keep the previous behavior.
func processExited(int) bool {
	return false
}
