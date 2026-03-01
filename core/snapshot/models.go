package snapshot

// Re-export types for backward compatibility.
import "github.com/macdevkit/macdevkit/core/snapshot/types"

type (
	Snapshot       = types.Snapshot
	BrewSnapshot   = types.BrewSnapshot
	NpmSnapshot    = types.NpmSnapshot
	PipSnapshot    = types.PipSnapshot
	VSCodeSnapshot = types.VSCodeSnapshot
	ShellSnapshot  = types.ShellSnapshot
)
