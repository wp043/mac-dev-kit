package brew

// Formula represents a Homebrew formula (from brew info --json).
type Formula struct {
	Name          string          `json:"name"`
	FullName      string          `json:"full_name"`
	Version       string          `json:"version"`
	Desc          string          `json:"desc"`
	Dependencies  []string        `json:"dependencies"`
	ConflictsWith []string        `json:"conflicts_with"`
	KegOnly       bool            `json:"keg_only"`
	Installed     []InstalledInfo `json:"installed"`
}

// InstalledInfo describes an installed version.
type InstalledInfo struct {
	Version           string   `json:"version"`
	RuntimeDependencies []string `json:"runtime_dependencies"`
}

// Cask represents a Homebrew cask (from v2 schema).
type Cask struct {
	Name       string `json:"name"`
	Version    string `json:"version"`
	Deprecated bool   `json:"deprecated"`
}

// BrewInfoV2 is the top-level array from brew info --json=v2 --installed.
// It can contain both formulae and casks; we use type assertion to distinguish.
type BrewInfoV2 []brewInfoItem

type brewInfoItem struct {
	Name       string   `json:"name"`
	FullName   string   `json:"full_name"`
	Version    string   `json:"version"`
	Desc       string   `json:"desc"`
	Deprecated bool     `json:"deprecated,omitempty"`
	Dependencies []string `json:"dependencies,omitempty"`
	ConflictsWith []string `json:"conflicts_with,omitempty"`
	KegOnly    bool     `json:"keg_only,omitempty"`
	Installed  []InstalledInfo `json:"installed,omitempty"`
	Token      string   `json:"token,omitempty"` // for casks
}

// BrewStatus is the analyzer output.
type BrewStatus struct {
	OutdatedCount    int      `json:"outdated_count"`
	OrphanCount      int      `json:"orphan_count"`
	ConflictCount    int      `json:"conflict_count"`
	DeprecatedCount  int      `json:"deprecated_count"`
	TotalDiskBytes   int64    `json:"total_disk_bytes"`
	Orphans          []string `json:"orphans,omitempty"`
	Conflicts        []string `json:"conflicts,omitempty"`
	Deprecated       []string `json:"deprecated,omitempty"`
	Outdated         []string `json:"outdated,omitempty"`
}
