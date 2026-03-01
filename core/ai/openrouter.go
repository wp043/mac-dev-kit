package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const openRouterURL = "https://openrouter.ai/api/v1/chat/completions"

// openRouterRequest matches the OpenRouter/OpenAI chat completions API.
type openRouterRequest struct {
	Model          string          `json:"model"`
	Messages       []openRouterMsg `json:"messages"`
	ResponseFormat *struct {
		Type string `json:"type"`
	} `json:"response_format,omitempty"`
	MaxTokens int `json:"max_tokens,omitempty"`
}

type openRouterMsg struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openRouterResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

const planPrompt = `You are a Mac developer environment setup assistant. Given the user's intent, output a JSON plan for installing packages.

Output ONLY valid JSON in this exact structure (no markdown, no explanation):
{
  "steps": [
    {
      "type": "brew_install",
      "package": "package-name",
      "action": "install",
      "reason": "brief reason"
    }
  ],
  "verification": ["command1", "command2"]
}

Allowed step types: brew_install, cask_install, npm_install, vscode_extension.
For Homebrew formulae use brew_install, for casks (GUI apps) use cask_install.
For VSCode extensions use type "vscode_extension" and package as extension id (e.g. "golang.go").
Include verification commands to check installs (e.g. "go version", "psql --version").
Keep steps minimal and relevant. Use postgresql@14 or postgresql@16 for Postgres.`

// RecommendViaOpenRouter calls the OpenRouter free model to generate a plan.
func RecommendViaOpenRouter(ctx context.Context, cfg *Config, intent string) (*Plan, error) {
	reqBody := openRouterRequest{
		Model: cfg.Model,
		Messages: []openRouterMsg{
			{Role: "system", Content: planPrompt},
			{Role: "user", Content: "User intent: " + intent},
		},
		ResponseFormat: &struct {
			Type string `json:"type"`
		}{Type: "json_object"},
		MaxTokens: 1024,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", openRouterURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("HTTP-Referer", "https://github.com/macdevkit/macdevkit")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apiResp openRouterResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if apiResp.Error != nil {
		return nil, fmt.Errorf("openrouter: %s", apiResp.Error.Message)
	}
	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("openrouter: no response")
	}

	content := apiResp.Choices[0].Message.Content
	content = extractJSON(content)
	return parsePlanFromLLM(content, intent)
}

// extractJSON pulls out a JSON object from markdown code blocks if present.
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, "```json"); idx >= 0 {
		s = s[idx+7:]
		if end := strings.Index(s, "```"); end >= 0 {
			s = s[:end]
		}
	} else if idx := strings.Index(s, "```"); idx >= 0 {
		s = s[idx+3:]
		if end := strings.Index(s, "```"); end >= 0 {
			s = s[:end]
		}
	}
	// Fallback: find first { ... }
	re := regexp.MustCompile(`\{[\s\S]*\}`)
	if m := re.FindString(s); m != "" {
		return m
	}
	return s
}

func parsePlanFromLLM(content, intent string) (*Plan, error) {
	var parsed struct {
		Steps        []Step  `json:"steps"`
		Verification []string `json:"verification"`
	}
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return nil, fmt.Errorf("parse plan JSON: %w", err)
	}
	for i := range parsed.Steps {
		if parsed.Steps[i].Action == "" {
			parsed.Steps[i].Action = "install"
		}
	}
	return &Plan{
		ID:           newPlanID(),
		Intent:       intent,
		GeneratedAt:  time.Now().UTC(),
		Steps:        parsed.Steps,
		Verification: parsed.Verification,
	}, nil
}
