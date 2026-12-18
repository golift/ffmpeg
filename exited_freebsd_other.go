//go:build freebsd && !amd64 && !arm64 && !riscv64 && !386 && !arm

package ffmpeg

// processExited reports whether pid has already exited without reaping it.
// Architectures without a checked wait6 layout keep the kill fallback.
func processExited(int) bool {
	return false
}
