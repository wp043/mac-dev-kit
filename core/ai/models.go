package ai

import "time"

// Plan represents an AI-generated setup plan.
type Plan struct {
	ID           string    `json:"id"`
	Intent       string    `json:"intent"`
	GeneratedAt  time.Time `json:"generated_at"`
	Steps        []Step    `json:"steps"`
	Verification []string  `json:"verification"`
}

// Step is a single action in a plan.
type Step struct {
	Type         string `json:"type"` // brew_install, cask_install, npm_install, config_edit, docker_pull
	Package      string `json:"package,omitempty"`
	Action       string `json:"action"` // install, unlink, link
	ConfigPath   string `json:"config_path,omitempty"`
	ConfigSnippet string `json:"config_snippet,omitempty"`
	Reason       string `json:"reason"`
}
