package ai

import (
	"context"
	"os/exec"
)

// RunResult captures the outcome of running a plan.
type RunResult struct {
	Executed []string `json:"executed"`
	Skipped  []string `json:"skipped"`
	Errors   []string `json:"errors"`
}

// Run executes the plan. If dryRun is true, only returns what would be done.
func Run(ctx context.Context, plan *Plan, dryRun bool) (*RunResult, error) {
	result := &RunResult{}

	for _, step := range plan.Steps {
		desc := step.Type + " " + step.Package
		if dryRun {
			result.Executed = append(result.Executed, desc)
			continue
		}

		var err error
		switch step.Type {
		case "brew_install":
			err = run(ctx, "brew", "install", step.Package)
		case "cask_install":
			err = run(ctx, "brew", "install", "--cask", step.Package)
		case "npm_install":
			err = run(ctx, "npm", "install", "-g", step.Package)
		case "vscode_extension":
			err = run(ctx, "code", "--install-extension", step.Package)
		default:
			result.Skipped = append(result.Skipped, desc+" (unknown type)")
			continue
		}

		if err != nil {
			result.Errors = append(result.Errors, desc+": "+err.Error())
		} else {
			result.Executed = append(result.Executed, desc)
		}
	}
	return result, nil
}

func run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.Run()
}
