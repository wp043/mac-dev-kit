package ai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

// Recommender generates setup plans from user intent.
// Uses OpenRouter free models when API key is set, else rule-based fallback.
type Recommender struct {
	Config *Config
}

// NewRecommender creates a recommender. Loads config from env or project .env.
func NewRecommender() *Recommender {
	return &Recommender{Config: LoadConfig()}
}

// Recommend produces a Plan from intent string.
func (r *Recommender) Recommend(ctx context.Context, intent string) (*Plan, error) {
	// Use OpenRouter when configured
	if r.Config != nil && r.Config.Provider == "openrouter" && r.Config.APIKey != "" {
		plan, err := RecommendViaOpenRouter(ctx, r.Config, intent)
		if err != nil {
			// Fall back to rule-based on API error
			return ruleBasedRecommend(ctx, intent), nil
		}
		return plan, nil
	}

	return ruleBasedRecommend(ctx, intent), nil
}

func ruleBasedRecommend(ctx context.Context, intent string) *Plan {
	intentLower := strings.ToLower(intent)
	steps := []Step{}

	// Rule-based recommendations
	if contains(intentLower, "go", "golang") {
		steps = append(steps, Step{
			Type:   "brew_install",
			Action: "install",
			Package: "go",
			Reason: "Go compiler for backend development",
		})
	}
	if contains(intentLower, "postgres", "postgresql") {
		steps = append(steps, Step{
			Type:   "brew_install",
			Action: "install",
			Package: "postgresql@16",
			Reason: "PostgreSQL database (use @14 or @15 if you need older version)",
		})
	}
	if contains(intentLower, "redis") {
		steps = append(steps, Step{
			Type:   "brew_install",
			Action: "install",
			Package: "redis",
			Reason: "Redis for caching/session store",
		})
	}
	if contains(intentLower, "docker") {
		steps = append(steps, Step{
			Type:   "cask_install",
			Action: "install",
			Package: "docker",
			Reason: "Docker Desktop for containerization",
		})
	}
	if contains(intentLower, "vector search", "vector", "embedding", "pgvector") {
		steps = append(steps, Step{
			Type:   "brew_install",
			Action: "install",
			Package: "pgvector",
			Reason: "Vector similarity search for PostgreSQL",
		})
	}
	if contains(intentLower, "node", "javascript", "npm", "typescript") {
		steps = append(steps, Step{
			Type:   "brew_install",
			Action: "install",
			Package: "node",
			Reason: "Node.js runtime",
		})
	}
	if contains(intentLower, "python", "django", "flask", "fastapi") {
		steps = append(steps, Step{
			Type:   "brew_install",
			Action: "install",
			Package: "python@3.12",
			Reason: "Python 3.12 runtime",
		})
	}

	// VSCode extensions for common stacks
	if contains(intentLower, "vscode", "code", "editor") || len(steps) > 0 {
		if contains(intentLower, "go") {
			steps = append(steps, Step{
				Type:   "vscode_extension",
				Action: "install",
				Package: "golang.go",
				Reason: "Go extension for VSCode",
			})
		}
		if contains(intentLower, "postgres", "postgresql") {
			steps = append(steps, Step{
				Type:   "vscode_extension",
				Action: "install",
				Package: "ms-ossdata.vscode-postgresql-client2",
				Reason: "PostgreSQL client for VSCode",
			})
		}
	}

	verification := []string{}
	if contains(intentLower, "go") {
		verification = append(verification, "go version")
	}
	if contains(intentLower, "postgres") {
		verification = append(verification, "psql --version")
	}
	if contains(intentLower, "redis") {
		verification = append(verification, "redis-cli --version")
	}

	// Deduplicate steps by package
	seen := make(map[string]bool)
	var unique []Step
	for _, s := range steps {
		key := s.Type + ":" + s.Package
		if !seen[key] {
			seen[key] = true
			unique = append(unique, s)
		}
	}

	return &Plan{
		ID:           newPlanID(),
		Intent:       intent,
		GeneratedAt:  time.Now().UTC(),
		Steps:        unique,
		Verification: verification,
	}
}

func contains(s string, keys ...string) bool {
	for _, k := range keys {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

func newPlanID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}
