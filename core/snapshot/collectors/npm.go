package collectors

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/macdevkit/macdevkit/core/snapshot/types"
	"github.com/macdevkit/macdevkit/core/system"
)

// CollectNpm collects npm global packages.
func CollectNpm(ctx context.Context) types.NpmSnapshot {
	if !system.NodeInPath() {
		return types.NpmSnapshot{Packages: make(map[string]string)}
	}

	stdout, _, err := runCommand(ctx, "npm", "list", "-g", "--depth=0", "--json")
	if err != nil {
		return types.NpmSnapshot{Packages: make(map[string]string)}
	}

	var data struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(stdout, &data); err != nil {
		return types.NpmSnapshot{Packages: make(map[string]string)}
	}

	packages := make(map[string]string)
	for name, dep := range data.Dependencies {
		if strings.HasPrefix(name, "npm") {
			continue
		}
		packages[name] = dep.Version
	}
	return types.NpmSnapshot{Packages: packages}
}
