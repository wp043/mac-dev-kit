package ai

import (
	"bufio"
	"os"
	"strings"
)

// Config holds optional AI/LLM configuration.
type Config struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
	APIKey   string `json:"api_key,omitempty"`
}

// LoadConfig reads AI config. Load order (first wins):
// 1. OPENROUTER_API_KEY env var
// 2. .env in current directory
func LoadConfig() *Config {
	// 1. Env var
	if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
		return &Config{Provider: "openrouter", Model: "openrouter/free", APIKey: strings.TrimSpace(key)}
	}

	// 2. Project .env
	loadEnvFile(".env")
	if key := os.Getenv("OPENROUTER_API_KEY"); key != "" {
		return &Config{Provider: "openrouter", Model: "openrouter/free", APIKey: strings.TrimSpace(key)}
	}

	// 3. Other providers
	if key := os.Getenv("OPENAI_API_KEY"); key != "" {
		return &Config{Provider: "openai", Model: "gpt-4o-mini", APIKey: key}
	}
	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		return &Config{Provider: "anthropic", Model: "claude-3-haiku", APIKey: key}
	}

	return nil
}

// loadEnvFile parses KEY=value lines and sets env vars (only if not already set).
func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, "="); i > 0 {
			key := strings.TrimSpace(line[:i])
			val := strings.TrimSpace(line[i+1:])
			val = strings.Trim(val, `"'`)
			if os.Getenv(key) == "" && val != "" {
				os.Setenv(key, val)
			}
		}
	}
}
