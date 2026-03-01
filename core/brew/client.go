package brew

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// Run runs a brew command and returns stdout.
func Run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "brew", args...)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("brew %v: %w (stderr: %s)", args, err, errOut.String())
	}
	return out.Bytes(), nil
}
