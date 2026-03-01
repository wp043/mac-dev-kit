package system

import (
	"runtime"
)

// DetectArch returns the current CPU architecture (arm64 or x86_64).
func DetectArch() string {
	return runtime.GOARCH
}
