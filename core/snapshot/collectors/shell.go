package collectors

import (
	"crypto/sha256"
	"encoding/hex"
	"os"

	"github.com/macdevkit/macdevkit/core/snapshot/types"
	"github.com/macdevkit/macdevkit/core/system"
)

// CollectShell collects shell config reference (path + checksum).
func CollectShell() types.ShellSnapshot {
	path := system.FindShellConfig()
	if path == "" {
		return types.ShellSnapshot{}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return types.ShellSnapshot{ConfigPath: path}
	}

	sum := sha256.Sum256(data)
	return types.ShellSnapshot{
		ConfigPath: path,
		Checksum:   hex.EncodeToString(sum[:]),
	}
}
