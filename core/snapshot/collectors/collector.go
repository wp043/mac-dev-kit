package collectors

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
)

// runCommand runs a command and returns stdout, stderr, and error.
func runCommand(ctx context.Context, name string, args ...string) (stdout, stderr []byte, err error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	if err = cmd.Run(); err != nil {
		return nil, errBuf.Bytes(), fmt.Errorf("%s %v: %w", name, args, err)
	}
	return outBuf.Bytes(), errBuf.Bytes(), nil
}
