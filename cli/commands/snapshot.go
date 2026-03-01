package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/macdevkit/macdevkit/core/snapshot"
	"github.com/macdevkit/macdevkit/core/storage"
	"github.com/spf13/cobra"
)

var snapshotCmd = &cobra.Command{
	Use:   "snapshot",
	Short: "Create, restore, and diff environment snapshots",
}

var (
	snapshotName string
	snapshotFile string
	dryRun       bool
	snapshotA    string
	snapshotB    string
	outputJSON   bool
)

func init() {
	snapshotCmd.AddCommand(snapshotCreateCmd)
	snapshotCmd.AddCommand(snapshotListCmd)
	snapshotCmd.AddCommand(snapshotDeleteCmd)
	snapshotCmd.AddCommand(snapshotRestoreCmd)
	snapshotCmd.AddCommand(snapshotDiffCmd)

	snapshotCreateCmd.Flags().StringVar(&snapshotName, "name", "", "Optional name/label for the snapshot")
	snapshotCreateCmd.Flags().StringVar(&snapshotFile, "file", "", "Write snapshot to file (default: stdout)")
	snapshotCreateCmd.Flags().BoolVar(&outputJSON, "json", false, "Output as JSON (always true for snapshot)")

	snapshotRestoreCmd.Flags().StringVar(&snapshotFile, "file", "", "Snapshot JSON file to restore from")
	snapshotRestoreCmd.Flags().BoolVar(&dryRun, "dry-run", true, "Show restore plan without executing")
	snapshotRestoreCmd.Flags().BoolVar(&outputJSON, "json", false, "Output plan as JSON")

	snapshotListCmd.Flags().BoolVar(&outputJSON, "json", false, "Output as JSON")

	snapshotDiffCmd.Flags().StringVar(&snapshotA, "a", "", "First snapshot file (or 'current' for current state)")
	snapshotDiffCmd.Flags().StringVar(&snapshotB, "b", "", "Second snapshot file (or 'current' for current state)")
	snapshotDiffCmd.Flags().BoolVar(&outputJSON, "json", false, "Output diff as JSON")
}

var snapshotCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new environment snapshot",
	RunE:  runSnapshotCreate,
}

func runSnapshotCreate(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	s, err := snapshot.Create(ctx, snapshotName)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	// Always store in SQLite
	dbPath := storage.DefaultDBPath()
	db, err := storage.Open(dbPath)
	if err == nil {
		defer db.Close()
		_ = db.SaveSnapshot(ctx, s)
	}

	if snapshotFile != "" {
		if err := os.WriteFile(snapshotFile, data, 0644); err != nil {
			return err
		}
		if !outputJSON {
			fmt.Fprintf(os.Stderr, "Snapshot saved to %s\n", snapshotFile)
		}
	}
	fmt.Println(string(data))

	return nil
}

var snapshotListCmd = &cobra.Command{
	Use:   "list",
	Short: "List stored snapshots",
	RunE:  runSnapshotList,
}

func runSnapshotList(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	dbPath := storage.DefaultDBPath()
	db, err := storage.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	list, err := db.ListSnapshots(ctx)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

var snapshotDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a stored snapshot by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runSnapshotDelete,
}

func runSnapshotDelete(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	id := args[0]
	dbPath := storage.DefaultDBPath()
	db, err := storage.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	return db.DeleteSnapshot(ctx, id)
}

var snapshotRestoreCmd = &cobra.Command{
	Use:   "restore",
	Short: "Restore environment from a snapshot",
	RunE:  runSnapshotRestore,
}

func runSnapshotRestore(cmd *cobra.Command, args []string) error {
	if snapshotFile == "" {
		return fmt.Errorf("--file is required")
	}

	ctx := context.Background()

	target, err := snapshot.LoadSnapshot(snapshotFile)
	if err != nil {
		return fmt.Errorf("load snapshot: %w", err)
	}

	current, err := snapshot.Create(ctx, "")
	if err != nil {
		return fmt.Errorf("gather current state: %w", err)
	}

	plan, err := snapshot.PlanRestore(ctx, target, current)
	if err != nil {
		return err
	}

	if outputJSON {
		data, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	// Human-readable plan
	fmt.Println("Restore plan:")
	if len(plan.BrewTap) > 0 {
		fmt.Println("  Brew taps:", plan.BrewTap)
	}
	if len(plan.BrewInstall) > 0 {
		fmt.Println("  Brew formulae:", plan.BrewInstall)
	}
	if len(plan.CaskInstall) > 0 {
		fmt.Println("  Brew casks:", plan.CaskInstall)
	}
	if len(plan.NpmInstall) > 0 {
		fmt.Println("  NPM packages:", len(plan.NpmInstall))
	}
	if len(plan.PipInstall) > 0 {
		fmt.Println("  Pip packages:", len(plan.PipInstall))
	}
	if len(plan.VSCodeInstall) > 0 {
		fmt.Println("  VSCode extensions:", plan.VSCodeInstall)
	}

	if dryRun {
		fmt.Println("\n(dry-run: use --dry-run=false to execute)")
		return nil
	}

	opts := snapshot.RestoreOptions{Brew: true, Npm: true, Pip: true, VSCode: true}
	result, err := snapshot.ExecuteRestore(ctx, plan, opts, false)
	if err != nil {
		return err
	}

	fmt.Println("\nExecuted:")
	for _, e := range result.Executed {
		fmt.Println("  ", e)
	}
	if len(result.Errors) > 0 {
		fmt.Println("\nErrors:")
		for _, e := range result.Errors {
			fmt.Println("  ", e)
		}
	}

	return nil
}

var snapshotDiffCmd = &cobra.Command{
	Use:   "diff",
	Short: "Compare two snapshots",
	RunE:  runSnapshotDiff,
}

func runSnapshotDiff(cmd *cobra.Command, args []string) error {
	if snapshotA == "" || snapshotB == "" {
		return fmt.Errorf("--a and --b are required (use 'current' for current state)")
	}

	ctx := context.Background()

	loadSnap := func(path string) (*snapshot.Snapshot, error) {
		if path == "current" {
			return snapshot.Create(ctx, "")
		}
		return snapshot.LoadSnapshot(path)
	}

	a, err := loadSnap(snapshotA)
	if err != nil {
		return fmt.Errorf("load snapshot A: %w", err)
	}

	b, err := loadSnap(snapshotB)
	if err != nil {
		return fmt.Errorf("load snapshot B: %w", err)
	}

	diff := snapshot.Diff(a, b)

	if outputJSON {
		data, _ := json.MarshalIndent(diff, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Println("Diff (B - A):")
	fmt.Println("  Brew formulae added:", diff.Brew.FormulaeAdded)
	fmt.Println("  Brew formulae removed:", diff.Brew.FormulaeRemoved)
	fmt.Println("  Brew casks added:", diff.Brew.CasksAdded)
	fmt.Println("  Brew casks removed:", diff.Brew.CasksRemoved)
	fmt.Println("  NPM added:", len(diff.Npm.Added))
	fmt.Println("  NPM removed:", len(diff.Npm.Removed))
	fmt.Println("  VSCode added:", diff.VSCode.Added)
	fmt.Println("  VSCode removed:", diff.VSCode.Removed)

	return nil
}
