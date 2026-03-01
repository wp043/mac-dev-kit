package main

import (
	"context"
	"fmt"
	"os"

	"github.com/macdevkit/macdevkit/cli/commands"
)

func main() {
	ctx := context.Background()
	if err := commands.Root.ExecuteContext(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
