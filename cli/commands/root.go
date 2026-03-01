package commands

import (
	"github.com/spf13/cobra"
)

var Root = &cobra.Command{
	Use:   "macdevkit",
	Short: "Mac Dev Toolkit - Brew intelligence, env snapshot, AI setup",
}

func init() {
	Root.AddCommand(snapshotCmd)
	Root.AddCommand(doctorCmd)
}
