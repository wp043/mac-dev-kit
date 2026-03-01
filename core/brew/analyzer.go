package brew

import (
	"bytes"
	"context"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// ConflictPattern matches versioned formulae like postgresql@14, python@3.12.
var conflictPattern = regexp.MustCompile(`^([a-z0-9_-]+)@[\d.]+$`)

// Status computes BrewStatus from current brew state.
func Status(ctx context.Context) (*BrewStatus, error) {
	formulae, casks, err := InfoInstalled(ctx)
	if err != nil {
		return nil, err
	}

	outdated, _ := Outdated(ctx)

	// Build reverse dependency map: dep -> formulae that need it
	neededBy := make(map[string]bool)
	for _, f := range formulae {
		for _, dep := range f.Dependencies {
			neededBy[dep] = true
		}
	}

	// Orphans: installed but not needed by any other formula
	var orphans []string
	installed := make(map[string]bool)
	for _, f := range formulae {
		installed[f.Name] = true
	}
	for name := range installed {
		if !neededBy[name] {
			orphans = append(orphans, name)
		}
	}

	// Conflicts: multiple versions of same base (postgresql@14, postgresql@15)
	versionGroups := make(map[string][]string)
	for _, f := range formulae {
		if m := conflictPattern.FindStringSubmatch(f.Name); len(m) > 0 {
			base := m[1]
			versionGroups[base] = append(versionGroups[base], f.Name)
		}
	}
	var conflicts []string
	for base, names := range versionGroups {
		if len(names) > 1 {
			conflicts = append(conflicts, base+" ("+join(names)+")")
		}
	}

	var deprecated []string
	for _, c := range casks {
		if c.Deprecated {
			deprecated = append(deprecated, c.Name)
		}
	}

	diskBytes, _ := diskUsage(ctx)

	return &BrewStatus{
		OutdatedCount:   len(outdated),
		OrphanCount:    len(orphans),
		ConflictCount:  len(conflicts),
		DeprecatedCount: len(deprecated),
		TotalDiskBytes: diskBytes,
		Orphans:        orphans,
		Conflicts:      conflicts,
		Deprecated:     deprecated,
		Outdated:       outdated,
	}, nil
}

func join(s []string) string {
	if len(s) == 0 {
		return ""
	}
	out := s[0]
	for i := 1; i < len(s); i++ {
		out += ", " + s[i]
	}
	return out
}

func diskUsage(ctx context.Context) (int64, error) {
	// Use du on Cellar; fallback to 0 if brew --prefix fails
	data, err := Run(ctx, "--prefix")
	if err != nil {
		return 0, err
	}
	prefix := strings.TrimSpace(string(data))
	if prefix == "" {
		return 0, nil
	}
	return diskUsageExec(ctx, prefix)
}

func diskUsageExec(ctx context.Context, prefix string) (int64, error) {
	cmd := exec.CommandContext(ctx, "du", "-sk", prefix+"/Cellar")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return 0, err
	}
	parts := strings.Fields(string(out.Bytes()))
	if len(parts) < 1 {
		return 0, nil
	}
	k, _ := strconv.ParseInt(parts[0], 10, 64)
	return k * 1024, nil
}