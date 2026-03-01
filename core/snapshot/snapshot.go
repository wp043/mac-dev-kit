package snapshot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/macdevkit/macdevkit/core/snapshot/collectors"
	"github.com/macdevkit/macdevkit/core/snapshot/types"
	"github.com/macdevkit/macdevkit/core/system"
)

// Create creates a new snapshot by running all collectors.
func Create(ctx context.Context, name string) (*Snapshot, error) {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}

	id := newID()
	s := &types.Snapshot{
		ID:        id,
		Name:      name,
		CreatedAt: time.Now().UTC(),
		Hostname:  hostname,
		Arch:      system.DetectArch(),
	}

	brew, err := collectors.CollectBrew(ctx)
	if err != nil {
		return nil, fmt.Errorf("brew collector: %w", err)
	}
	s.Brew = brew

	s.VSCode = collectors.CollectVSCode(ctx)
	s.Npm = collectors.CollectNpm(ctx)
	s.Pip = collectors.CollectPip(ctx)
	s.Shell = collectors.CollectShell()

	return s, nil
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// SnapshotDiff represents differences between two snapshots.
type SnapshotDiff struct {
	Brew   BrewDiff   `json:"brew"`
	Npm   NpmDiff   `json:"npm"`
	Pip   PipDiff   `json:"pip"`
	VSCode VSCodeDiff `json:"vscode"`
}

type BrewDiff struct {
	FormulaeAdded   []string `json:"formulae_added"`
	FormulaeRemoved []string `json:"formulae_removed"`
	CasksAdded      []string `json:"casks_added"`
	CasksRemoved    []string `json:"casks_removed"`
	TapsAdded       []string `json:"taps_added"`
	TapsRemoved     []string `json:"taps_removed"`
}

type NpmDiff struct {
	Added   map[string]string `json:"added"`
	Removed map[string]string `json:"removed"`
}

type PipDiff struct {
	Added   map[string]string `json:"added"`
	Removed map[string]string `json:"removed"`
}

type VSCodeDiff struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
}

// Diff compares two snapshots and returns the differences.
func Diff(a, b *types.Snapshot) SnapshotDiff {
	var d SnapshotDiff

	// Brew
	d.Brew.FormulaeAdded = setDiff(b.Brew.Formulae, a.Brew.Formulae)
	d.Brew.FormulaeRemoved = setDiff(a.Brew.Formulae, b.Brew.Formulae)
	d.Brew.CasksAdded = setDiff(b.Brew.Casks, a.Brew.Casks)
	d.Brew.CasksRemoved = setDiff(a.Brew.Casks, b.Brew.Casks)
	d.Brew.TapsAdded = setDiff(b.Brew.Taps, a.Brew.Taps)
	d.Brew.TapsRemoved = setDiff(a.Brew.Taps, b.Brew.Taps)

	// NPM
	d.Npm.Added = mapDiff(b.Npm.Packages, a.Npm.Packages)
	d.Npm.Removed = mapDiff(a.Npm.Packages, b.Npm.Packages)

	// Pip
	d.Pip.Added = mapDiff(b.Pip.Packages, a.Pip.Packages)
	d.Pip.Removed = mapDiff(a.Pip.Packages, b.Pip.Packages)

	// VSCode
	d.VSCode.Added = setDiff(b.VSCode.Extensions, a.VSCode.Extensions)
	d.VSCode.Removed = setDiff(a.VSCode.Extensions, b.VSCode.Extensions)

	return d
}

func setDiff(have, notIn []string) []string {
	notMap := make(map[string]bool)
	for _, s := range notIn {
		notMap[s] = true
	}
	var out []string
	for _, s := range have {
		if !notMap[s] {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

func mapDiff(have, notIn map[string]string) map[string]string {
	out := make(map[string]string)
	for k, v := range have {
		if _, ok := notIn[k]; !ok {
			out[k] = v
		}
	}
	return out
}

// RestorePlan describes what would be done during restore.
type RestorePlan struct {
	BrewInstall   []string          `json:"brew_install"`
	BrewTap       []string          `json:"brew_tap"`
	CaskInstall   []string          `json:"cask_install"`
	NpmInstall    map[string]string `json:"npm_install"`
	PipInstall    map[string]string `json:"pip_install"`
	VSCodeInstall []string          `json:"vscode_install"`
}

// PlanRestore computes what to install to restore from snapshot (vs current state).
// Current state is gathered on the fly; caller can pass nil to compare against empty.
func PlanRestore(ctx context.Context, target *types.Snapshot, current *types.Snapshot) (*RestorePlan, error) {
	if current == nil {
		cur, _ := Create(ctx, "")
		current = cur
	}

	diff := Diff(current, target)
	plan := &RestorePlan{
		BrewInstall:   diff.Brew.FormulaeAdded,
		BrewTap:      diff.Brew.TapsAdded,
		CaskInstall:  diff.Brew.CasksAdded,
		NpmInstall:   diff.Npm.Added,
		PipInstall:   diff.Pip.Added,
		VSCodeInstall: diff.VSCode.Added,
	}
	return plan, nil
}

// LoadSnapshot loads a snapshot from a JSON file.
func LoadSnapshot(path string) (*types.Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s types.Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// SaveSnapshot writes a snapshot to a JSON file.
func SaveSnapshot(s *types.Snapshot, path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
