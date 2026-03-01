package commands

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/macdevkit/macdevkit/core/brew"
	"github.com/spf13/cobra"
)

var brewCmd = &cobra.Command{
	Use:   "brew",
	Short: "Brew intelligence: status, orphans, conflicts, plan-upgrade",
}

var brewOutputJSON bool

func init() {
	Root.AddCommand(brewCmd)
	brewCmd.PersistentFlags().BoolVar(&brewOutputJSON, "json", false, "Output as JSON")

	brewCmd.AddCommand(brewStatusCmd)
	brewCmd.AddCommand(brewOrphansCmd)
	brewCmd.AddCommand(brewConflictsCmd)
	brewCmd.AddCommand(brewPlanUpgradeCmd)
	brewCmd.AddCommand(brewDiskUsageCmd)
}

var brewStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Summary: outdated, orphans, conflicts, deprecated, disk usage",
	RunE:  runBrewStatus,
}

func runBrewStatus(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	status, err := brew.Status(ctx)
	if err != nil {
		return err
	}

	if brewOutputJSON {
		data, _ := json.MarshalIndent(status, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Printf("Outdated: %d\n", status.OutdatedCount)
	fmt.Printf("Orphans: %d\n", status.OrphanCount)
	fmt.Printf("Conflicts: %d\n", status.ConflictCount)
	fmt.Printf("Deprecated casks: %d\n", status.DeprecatedCount)
	fmt.Printf("Disk usage: %.1f GB\n", float64(status.TotalDiskBytes)/(1024*1024*1024))
	if len(status.Orphans) > 0 {
		fmt.Println("\nOrphaned formulae:", status.Orphans)
	}
	if len(status.Conflicts) > 0 {
		fmt.Println("Version conflicts:", status.Conflicts)
	}
	if len(status.Deprecated) > 0 {
		fmt.Println("Deprecated casks:", status.Deprecated)
	}
	return nil
}

var brewOrphansCmd = &cobra.Command{
	Use:   "orphans",
	Short: "List orphaned formulae (no dependents)",
	RunE:  runBrewOrphans,
}

func runBrewOrphans(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	status, err := brew.Status(ctx)
	if err != nil {
		return err
	}
	if brewOutputJSON {
		data, _ := json.Marshal(status.Orphans)
		fmt.Println(string(data))
		return nil
	}
	for _, name := range status.Orphans {
		fmt.Println(name)
	}
	return nil
}

var brewConflictsCmd = &cobra.Command{
	Use:   "conflicts",
	Short: "Detect version conflicts (e.g. postgresql@14 vs postgresql@15)",
	RunE:  runBrewConflicts,
}

func runBrewConflicts(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	status, err := brew.Status(ctx)
	if err != nil {
		return err
	}
	if brewOutputJSON {
		data, _ := json.Marshal(status.Conflicts)
		fmt.Println(string(data))
		return nil
	}
	for _, c := range status.Conflicts {
		fmt.Println(c)
	}
	return nil
}

var brewPlanUpgradeCmd = &cobra.Command{
	Use:   "plan-upgrade",
	Short: "Simulate brew upgrade - show what would change",
	RunE:  runBrewPlanUpgrade,
}

func runBrewPlanUpgrade(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	status, err := brew.Status(ctx)
	if err != nil {
		return err
	}
	outdated := status.Outdated
	if brewOutputJSON {
		data, _ := json.Marshal(map[string]interface{}{
			"would_upgrade": outdated,
			"count":         len(outdated),
		})
		fmt.Println(string(data))
		return nil
	}
	if len(outdated) == 0 {
		fmt.Println("Nothing to upgrade")
		return nil
	}
	fmt.Println("Would upgrade:", outdated)
	fmt.Println("\nRun 'brew upgrade' to apply")
	return nil
}

var brewDiskUsageCmd = &cobra.Command{
	Use:   "disk-usage",
	Short: "Total Cellar disk usage",
	RunE:  runBrewDiskUsage,
}

func runBrewDiskUsage(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	status, err := brew.Status(ctx)
	if err != nil {
		return err
	}
	if brewOutputJSON {
		data, _ := json.Marshal(map[string]int64{"bytes": status.TotalDiskBytes})
		fmt.Println(string(data))
		return nil
	}
	fmt.Printf("%.2f GB\n", float64(status.TotalDiskBytes)/(1024*1024*1024))
	return nil
}
