package types

import "time"

// Snapshot represents a complete environment snapshot.
type Snapshot struct {
	ID        string    `json:"id"`
	Name      string    `json:"name,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	Hostname  string    `json:"hostname"`
	Arch      string    `json:"arch"`
	Brew      BrewSnapshot  `json:"brew"`
	Npm       NpmSnapshot   `json:"npm"`
	Pip       PipSnapshot   `json:"pip"`
	VSCode    VSCodeSnapshot `json:"vscode"`
	Shell     ShellSnapshot `json:"shell"`
}

// BrewSnapshot captures brew state.
type BrewSnapshot struct {
	Formulae         []string          `json:"formulae"`
	Casks            []string          `json:"casks"`
	Taps             []string          `json:"taps"`
	FormulaeVersions map[string]string `json:"formulae_versions,omitempty"`
	CasksVersions    map[string]string `json:"casks_versions,omitempty"`
}

// NpmSnapshot captures npm global packages.
type NpmSnapshot struct {
	Packages map[string]string `json:"packages"`
}

// PipSnapshot captures pip global packages.
type PipSnapshot struct {
	Packages map[string]string `json:"packages"`
}

// VSCodeSnapshot captures VSCode extensions.
type VSCodeSnapshot struct {
	Extensions []string `json:"extensions"`
}

// ShellSnapshot captures shell config reference.
type ShellSnapshot struct {
	ConfigPath string `json:"config_path,omitempty"`
	Checksum   string `json:"checksum,omitempty"`
}
