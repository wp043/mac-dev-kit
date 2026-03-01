package snapshot

import (
	"context"
	"os/exec"
	"strings"

	"github.com/macdevkit/macdevkit/core/system"
)

// RestoreOptions controls which components to restore.
type RestoreOptions struct {
	Brew   bool
	Npm    bool
	Pip    bool
	VSCode bool
}

// RestoreResult reports what was executed and any errors.
type RestoreResult struct {
	Executed []string
	Errors   []string
}

// ExecuteRestore runs the restore plan. If dryRun is true, only returns the plan without executing.
func ExecuteRestore(ctx context.Context, plan *RestorePlan, opts RestoreOptions, dryRun bool) (*RestoreResult, error) {
	result := &RestoreResult{}

	if dryRun {
		if opts.Brew {
			for _, t := range plan.BrewTap {
				result.Executed = append(result.Executed, "brew tap "+t)
			}
			for _, f := range plan.BrewInstall {
				result.Executed = append(result.Executed, "brew install "+f)
			}
			for _, c := range plan.CaskInstall {
				result.Executed = append(result.Executed, "brew install --cask "+c)
			}
		}
		if opts.Npm {
			for pkg, ver := range plan.NpmInstall {
				if ver != "" {
					result.Executed = append(result.Executed, "npm install -g "+pkg+"@"+ver)
				} else {
					result.Executed = append(result.Executed, "npm install -g "+pkg)
				}
			}
		}
		if opts.Pip {
			for pkg, ver := range plan.PipInstall {
				if ver != "" {
					result.Executed = append(result.Executed, "pip3 install "+pkg+"=="+ver)
				} else {
					result.Executed = append(result.Executed, "pip3 install "+pkg)
				}
			}
		}
		if opts.VSCode {
			codePath := system.CodeCLIPath()
			for _, ext := range plan.VSCodeInstall {
				result.Executed = append(result.Executed, codePath+" --install-extension "+ext)
			}
		}
		return result, nil
	}

	// Actually execute
	if opts.Brew {
		for _, t := range plan.BrewTap {
			if err := run(ctx, "brew", "tap", t); err != nil {
				result.Errors = append(result.Errors, "brew tap "+t+": "+err.Error())
			} else {
				result.Executed = append(result.Executed, "brew tap "+t)
			}
		}
		if len(plan.BrewInstall) > 0 {
			if err := run(ctx, "brew", append([]string{"install"}, plan.BrewInstall...)...); err != nil {
				result.Errors = append(result.Errors, "brew install: "+err.Error())
			} else {
				result.Executed = append(result.Executed, "brew install "+strings.Join(plan.BrewInstall, " "))
			}
		}
		for _, c := range plan.CaskInstall {
			if err := run(ctx, "brew", "install", "--cask", c); err != nil {
				result.Errors = append(result.Errors, "brew install --cask "+c+": "+err.Error())
			} else {
				result.Executed = append(result.Executed, "brew install --cask "+c)
			}
		}
	}

	if opts.Npm && len(plan.NpmInstall) > 0 {
		for pkg, ver := range plan.NpmInstall {
			arg := pkg
			if ver != "" {
				arg = pkg + "@" + ver
			}
			if err := run(ctx, "npm", "install", "-g", arg); err != nil {
				result.Errors = append(result.Errors, "npm install -g "+arg+": "+err.Error())
			} else {
				result.Executed = append(result.Executed, "npm install -g "+arg)
			}
		}
	}

	if opts.Pip && len(plan.PipInstall) > 0 {
		for pkg, ver := range plan.PipInstall {
			arg := pkg
			if ver != "" {
				arg = pkg + "==" + ver
			}
			if err := run(ctx, "pip3", "install", arg); err != nil {
				if err2 := run(ctx, "pip", "install", arg); err2 != nil {
					result.Errors = append(result.Errors, "pip install "+arg+": "+err.Error())
				} else {
					result.Executed = append(result.Executed, "pip install "+arg)
				}
			} else {
				result.Executed = append(result.Executed, "pip3 install "+arg)
			}
		}
	}

	if opts.VSCode && len(plan.VSCodeInstall) > 0 {
		codePath := system.CodeCLIPath()
		for _, ext := range plan.VSCodeInstall {
			if err := run(ctx, codePath, "--install-extension", ext); err != nil {
				result.Errors = append(result.Errors, "code --install-extension "+ext+": "+err.Error())
			} else {
				result.Executed = append(result.Executed, codePath+" --install-extension "+ext)
			}
		}
	}

	return result, nil
}

func run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.Run()
}
