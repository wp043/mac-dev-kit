package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/macdevkit/macdevkit/core/brew"
	"github.com/macdevkit/macdevkit/core/storage"
	"github.com/spf13/cobra"
)

var doctorOutputJSON bool

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Run diagnostics (brew, database, project dir)",
	RunE:  runDoctor,
}

func init() {
	doctorCmd.Flags().BoolVar(&doctorOutputJSON, "json", false, "Output as JSON")
}

type DoctorResult struct {
	OK     bool          `json:"ok"`
	Checks []DoctorCheck `json:"checks"`
}

type DoctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"` // "ok" or "fail"
	Detail string `json:"detail,omitempty"`
}

func runDoctor(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	var checks []DoctorCheck

	// 1. Brew in PATH and runnable
	if _, err := brew.Run(ctx, "--version"); err != nil {
		checks = append(checks, DoctorCheck{Name: "brew", Status: "fail", Detail: err.Error()})
	} else {
		checks = append(checks, DoctorCheck{Name: "brew", Status: "ok"})
	}

	// 2. Database path writable
	dbPath := storage.DefaultDBPath()
	absPath, _ := filepath.Abs(dbPath)
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		checks = append(checks, DoctorCheck{Name: "database_dir", Status: "fail", Detail: fmt.Sprintf("cannot create %s: %v", dir, err)})
	} else {
		db, err := storage.Open(dbPath)
		if err != nil {
			checks = append(checks, DoctorCheck{Name: "database", Status: "fail", Detail: err.Error()})
		} else {
			db.Close()
			checks = append(checks, DoctorCheck{Name: "database", Status: "ok", Detail: absPath})
		}
	}

	// 3. .env optional
	if _, err := os.Stat(".env"); err == nil {
		checks = append(checks, DoctorCheck{Name: ".env", Status: "ok", Detail: "found"})
	} else {
		checks = append(checks, DoctorCheck{Name: ".env", Status: "ok", Detail: "optional, not present"})
	}

	ok := true
	for _, c := range checks {
		if c.Status != "ok" {
			ok = false
			break
		}
	}

	result := DoctorResult{OK: ok, Checks: checks}

	if doctorOutputJSON {
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	if ok {
		fmt.Println("All checks passed.")
	} else {
		fmt.Println("Some checks failed:")
	}
	for _, c := range checks {
		sym := "✓"
		if c.Status != "ok" {
			sym = "✗"
		}
		if c.Detail != "" {
			fmt.Printf("  %s %s: %s\n", sym, c.Name, c.Detail)
		} else {
			fmt.Printf("  %s %s\n", sym, c.Name)
		}
	}
	if !ok {
		return fmt.Errorf("doctor found issues")
	}
	return nil
}
