package system

import (
	"os"
	"path/filepath"
	"os/exec"
)

// HomeDir returns the user's home directory.
func HomeDir() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return dir
}

// ShellConfigPaths returns common shell config file paths to check.
func ShellConfigPaths() []string {
	home := HomeDir()
	if home == "" {
		return nil
	}
	return []string{
		filepath.Join(home, ".zshrc"),
		filepath.Join(home, ".bash_profile"),
		filepath.Join(home, ".bashrc"),
	}
}

// FindShellConfig returns the first existing shell config path.
func FindShellConfig() string {
	for _, p := range ShellConfigPaths() {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// CodeCLIPath returns the path to the `code` CLI. Tries common locations.
func CodeCLIPath() string {
	paths := []string{
		"/usr/local/bin/code",
		"/opt/homebrew/bin/code",
		"/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code",
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "code"
}

// NodeInPath checks if node/npm is available.
func NodeInPath() bool {
	_, err := exec.LookPath("npm")
	return err == nil
}

// PythonInPath checks if python/pip is available.
func PythonInPath() bool {
	for _, name := range []string{"pip", "pip3"} {
		if _, err := exec.LookPath(name); err == nil {
			return true
		}
	}
	return false
}
