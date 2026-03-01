package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/macdevkit/macdevkit/core/ai"
	"github.com/macdevkit/macdevkit/core/storage"
	"github.com/spf13/cobra"
)

var aiCmd = &cobra.Command{
	Use:   "ai",
	Short: "AI setup recommender",
}

var (
	aiIntent    string
	aiPlanFile  string
	aiConfirm   bool
	aiOutputJSON bool
)

func init() {
	Root.AddCommand(aiCmd)
	aiCmd.PersistentFlags().BoolVar(&aiOutputJSON, "json", false, "Output as JSON")

	aiCmd.AddCommand(aiRecommendCmd)
	aiCmd.AddCommand(aiRunPlanCmd)

	aiRecommendCmd.Flags().StringVar(&aiIntent, "intent", "", "User intent (e.g. 'build Go web service with Postgres')")

	aiRunPlanCmd.Flags().StringVar(&aiPlanFile, "file", "", "Plan JSON file")
	aiRunPlanCmd.Flags().BoolVar(&aiConfirm, "confirm", false, "Actually execute (default: dry-run)")
}

var aiRecommendCmd = &cobra.Command{
	Use:   "recommend",
	Short: "Generate install plan from intent",
	RunE:  runAIRecommend,
}

func runAIRecommend(cmd *cobra.Command, args []string) error {
	intent := aiIntent
	if intent == "" && len(args) > 0 {
		intent = args[0]
	}
	if intent == "" {
		return fmt.Errorf("provide intent as argument or --intent")
	}

	ctx := context.Background()
	rec := ai.NewRecommender()
	plan, err := rec.Recommend(ctx, intent)
	if err != nil {
		return err
	}

	if aiOutputJSON {
		data, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Println("Plan for:", intent)
	for i, s := range plan.Steps {
		fmt.Printf("  %d. [%s] %s: %s\n", i+1, s.Type, s.Package, s.Reason)
	}
	return nil
}

var aiRunPlanCmd = &cobra.Command{
	Use:   "run-plan",
	Short: "Execute a plan (default: dry-run)",
	RunE:  runAIRunPlan,
}

func runAIRunPlan(cmd *cobra.Command, args []string) error {
	if aiPlanFile == "" {
		return fmt.Errorf("--file is required")
	}

	data, err := os.ReadFile(aiPlanFile)
	if err != nil {
		return err
	}

	var plan ai.Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return fmt.Errorf("parse plan: %w", err)
	}

	ctx := context.Background()
	result, err := ai.Run(ctx, &plan, !aiConfirm)
	if err != nil {
		return err
	}

	if aiOutputJSON {
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Println("Executed:", result.Executed)
	if len(result.Skipped) > 0 {
		fmt.Println("Skipped:", result.Skipped)
	}
	if len(result.Errors) > 0 {
		fmt.Println("Errors:", result.Errors)
	}

	// Save to history
	if dbPath := storage.DefaultDBPath(); dbPath != "" {
		db, err := storage.Open(dbPath)
		if err == nil {
			defer db.Close()
			planJSON, _ := json.Marshal(plan)
			_ = db.SaveAIPlan(ctx, plan.ID, plan.Intent, planJSON)
		}
	}

	return nil
}
