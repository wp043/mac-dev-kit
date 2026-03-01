package collectors

import (
	"context"
	"encoding/json"

	"github.com/macdevkit/macdevkit/core/snapshot/types"
	"github.com/macdevkit/macdevkit/core/system"
)

// CollectPip collects pip global packages.
func CollectPip(ctx context.Context) types.PipSnapshot {
	packages := make(map[string]string)

	for _, cmd := range []string{"pip3", "pip"} {
		if !system.PythonInPath() {
			continue
		}
		stdout, _, err := runCommand(ctx, cmd, "list", "--format=json")
		if err != nil {
			continue
		}

		var data []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		}
		if err := json.Unmarshal(stdout, &data); err != nil {
			continue
		}
		for _, p := range data {
			packages[p.Name] = p.Version
		}
		break
	}

	return types.PipSnapshot{Packages: packages}
}
