package collectors

import (
	"context"
	"strings"

	"github.com/macdevkit/macdevkit/core/snapshot/types"
)

// CollectBrew collects brew formulae, casks, and taps.
func CollectBrew(ctx context.Context) (types.BrewSnapshot, error) {
	var out types.BrewSnapshot

	// brew list --formula
	stdout, _, err := runCommand(ctx, "brew", "list", "--formula")
	if err != nil {
		return out, err
	}
	out.Formulae = parseLines(string(stdout))

	// brew list --cask
	stdout, _, err = runCommand(ctx, "brew", "list", "--cask")
	if err != nil {
		return out, err
	}
	out.Casks = parseLines(string(stdout))

	// brew tap
	stdout, _, err = runCommand(ctx, "brew", "tap")
	if err != nil {
		return out, err
	}
	out.Taps = parseLines(string(stdout))

	// Optional: versions via brew info --json=v1 --installed
	out.FormulaeVersions, out.CasksVersions = collectBrewVersions(ctx)

	return out, nil
}

func collectBrewVersions(ctx context.Context) (formulae, casks map[string]string) {
	formulae = make(map[string]string)
	casks = make(map[string]string)

	stdout, _, err := runCommand(ctx, "brew", "info", "--json=v2", "--installed")
	if err != nil {
		return formulae, casks
	}

	// v2 schema returns [formula1, formula2, ..., cask1, cask2, ...]
	// Each formula has "name" and "versions"."stable"
	// We parse naively: look for "name" and "version" or "versions"
	// For robustness, use encoding/json - but the structure varies between formula and cask
	// Simpler: run brew list --versions for formulae
	stdout, _, err = runCommand(ctx, "brew", "list", "--formula", "--versions")
	if err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(stdout)), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				formulae[parts[0]] = parts[1]
			} else if len(parts) == 1 {
				formulae[parts[0]] = ""
			}
		}
	}

	stdout, _, err = runCommand(ctx, "brew", "list", "--cask", "--versions")
	if err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(stdout)), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) >= 2 {
				casks[parts[0]] = parts[1]
			} else if len(parts) == 1 {
				casks[parts[0]] = ""
			}
		}
	}

	return formulae, casks
}

func parseLines(s string) []string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	var out []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
