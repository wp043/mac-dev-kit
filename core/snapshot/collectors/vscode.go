package collectors

import (
	"context"
	"strings"

	"github.com/macdevkit/macdevkit/core/snapshot/types"
	"github.com/macdevkit/macdevkit/core/system"
)

// CollectVSCode collects VSCode/Cursor extensions.
func CollectVSCode(ctx context.Context) types.VSCodeSnapshot {
	codePath := system.CodeCLIPath()

	stdout, _, err := runCommand(ctx, codePath, "--list-extensions")
	if err != nil {
		return types.VSCodeSnapshot{Extensions: nil}
	}

	extensions := parseLines(string(stdout))
	return types.VSCodeSnapshot{Extensions: extensions}
}

// CollectVSCodeFromOutput parses VSCode extensions from raw output (for testing).
func CollectVSCodeFromOutput(s string) types.VSCodeSnapshot {
	return types.VSCodeSnapshot{Extensions: parseLines(strings.TrimSpace(s))}
}
