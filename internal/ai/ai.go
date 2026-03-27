package ai

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/PashaBoiko/claudekit/internal/types"
)

// AnalysisResult holds the structured analysis returned by Claude.
type AnalysisResult struct {
	Languages       []string          `json:"languages"`
	Frameworks      []string          `json:"frameworks"`
	BuildTools      []string          `json:"build_tools"`
	Architecture    string            `json:"architecture"`
	Description     string            `json:"description"`
	Recommendations []RecommendedItem `json:"recommendations"`
}

// RecommendedItem is a single recommendation from Claude.
type RecommendedItem struct {
	Name   string `json:"name"`
	Type   string `json:"type"`
	Reason string `json:"reason"`
}

// claudeResponse is the JSON output from `claude -p --output-format json`.
type claudeResponse struct {
	Result           string          `json:"result"`
	StructuredOutput json.RawMessage `json:"structured_output"`
	SessionID        string          `json:"session_id"`
}

// jsonSchema is the schema we pass to --json-schema for structured output.
const jsonSchema = `{
  "type": "object",
  "properties": {
    "languages": {
      "type": "array",
      "items": {"type": "string"},
      "description": "Programming languages detected in the project"
    },
    "frameworks": {
      "type": "array",
      "items": {"type": "string"},
      "description": "Frameworks and libraries detected"
    },
    "build_tools": {
      "type": "array",
      "items": {"type": "string"},
      "description": "Build tools and package managers detected"
    },
    "architecture": {
      "type": "string",
      "description": "Project architecture pattern (monorepo, microservice, CLI, library, web app, API, etc.)"
    },
    "description": {
      "type": "string",
      "description": "One-line description of what this project does"
    },
    "recommendations": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "name": {"type": "string", "description": "Registry item name to install"},
          "type": {"type": "string", "description": "Item type: skill, agent, mcp, command"},
          "reason": {"type": "string", "description": "Why this item is recommended for this project"}
        },
        "required": ["name", "type", "reason"]
      }
    }
  },
  "required": ["languages", "frameworks", "build_tools", "architecture", "description", "recommendations"]
}`

// IsAvailable checks whether the claude CLI is on PATH.
func IsAvailable() bool {
	_, err := exec.LookPath("claude")
	return err == nil
}

// AnalyzeProject uses the Claude Code CLI to analyze a project and return structured recommendations.
func AnalyzeProject(projectRoot string, registryItems []types.RegistryItem) (*AnalysisResult, error) {
	if !IsAvailable() {
		return nil, fmt.Errorf("claude CLI not found on PATH")
	}

	projectContext, err := collectProjectContext(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to collect project context: %w", err)
	}

	registryDescription := formatRegistryForPrompt(registryItems)
	prompt := buildAnalysisPrompt(projectContext, registryDescription)

	cmd := exec.Command("claude",
		"-p", prompt,
		"--output-format", "json",
		"--json-schema", jsonSchema,
		"--model", "sonnet",
		"--max-turns", "1",
		"--bare",
	)
	cmd.Dir = projectRoot

	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("claude CLI failed: %s", string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("failed to run claude CLI: %w", err)
	}

	var resp claudeResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse claude response: %w", err)
	}

	// Prefer structured_output (from --json-schema), fall back to parsing result
	var result AnalysisResult
	if len(resp.StructuredOutput) > 0 {
		if err := json.Unmarshal(resp.StructuredOutput, &result); err != nil {
			return nil, fmt.Errorf("failed to parse structured output: %w", err)
		}
	} else if resp.Result != "" {
		if err := json.Unmarshal([]byte(resp.Result), &result); err != nil {
			return nil, fmt.Errorf("failed to parse result as JSON: %w", err)
		}
	} else {
		return nil, fmt.Errorf("empty response from claude CLI")
	}

	return &result, nil
}

// collectProjectContext gathers relevant project files and structure for analysis.
func collectProjectContext(projectRoot string) (string, error) {
	var parts []string

	// 1. File tree (up to 3 levels deep, skip hidden/vendor dirs)
	tree, err := buildFileTree(projectRoot, 3)
	if err != nil {
		return "", err
	}
	parts = append(parts, "## File Tree\n```\n"+tree+"```")

	// 2. Read key configuration files
	configFiles := []string{
		"go.mod",
		"package.json", "tsconfig.json",
		"pyproject.toml", "requirements.txt", "Pipfile",
		"Cargo.toml",
		"pom.xml", "build.gradle", "build.gradle.kts",
		"Gemfile",
		"Makefile", "Dockerfile", "docker-compose.yml", "docker-compose.yaml",
		".gitlab-ci.yml",
		"README.md", "readme.md",
		".claude/CLAUDE.md",
	}

	for _, configFile := range configFiles {
		fullPath := filepath.Join(projectRoot, configFile)
		info, statErr := os.Stat(fullPath)
		if statErr != nil {
			continue
		}

		if info.IsDir() {
			entries, readErr := os.ReadDir(fullPath)
			if readErr != nil {
				continue
			}
			var names []string
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			parts = append(parts, fmt.Sprintf("## %s/ (directory)\nContains: %s", configFile, strings.Join(names, ", ")))
			continue
		}

		data, readErr := os.ReadFile(fullPath)
		if readErr != nil {
			continue
		}
		content := string(data)
		if len(content) > 2000 {
			content = content[:2000] + "\n... (truncated)"
		}
		parts = append(parts, fmt.Sprintf("## %s\n```\n%s\n```", configFile, content))
	}

	// 3. Check for CI workflows directory
	ghWorkflows := filepath.Join(projectRoot, ".github", "workflows")
	if entries, err := os.ReadDir(ghWorkflows); err == nil {
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		parts = append(parts, fmt.Sprintf("## .github/workflows/\nContains: %s", strings.Join(names, ", ")))
	}

	// 4. Sample source files (first 3 source files found)
	sampleExtensions := map[string]bool{
		".go": true, ".py": true, ".ts": true, ".tsx": true,
		".js": true, ".jsx": true, ".rs": true, ".java": true,
		".kt": true, ".rb": true,
	}
	samplesFound := 0
	maxSamples := 3

	_ = filepath.WalkDir(projectRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || samplesFound >= maxSamples {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" ||
				name == "__pycache__" || name == "target" || name == "build" || name == "dist" {
				return filepath.SkipDir
			}
			return nil
		}

		if !sampleExtensions[filepath.Ext(path)] {
			return nil
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		content := string(data)
		if len(content) > 1500 {
			content = content[:1500] + "\n... (truncated)"
		}
		relPath, _ := filepath.Rel(projectRoot, path)
		parts = append(parts, fmt.Sprintf("## Sample: %s\n```\n%s\n```", relPath, content))
		samplesFound++
		return nil
	})

	return strings.Join(parts, "\n\n"), nil
}

// buildFileTree returns a tree-like representation of the project structure.
func buildFileTree(root string, maxDepth int) (string, error) {
	var lines []string

	var walk func(dir string, prefix string, depth int) error
	walk = func(dir string, prefix string, depth int) error {
		if depth > maxDepth {
			return nil
		}

		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}

		var visible []os.DirEntry
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") && name != ".github" && name != ".claude" {
				continue
			}
			if name == "node_modules" || name == "vendor" || name == "__pycache__" ||
				name == "target" || name == "build" || name == "dist" {
				continue
			}
			visible = append(visible, entry)
		}

		for i, entry := range visible {
			connector := "├── "
			childPrefix := prefix + "│   "
			if i == len(visible)-1 {
				connector = "└── "
				childPrefix = prefix + "    "
			}

			lines = append(lines, prefix+connector+entry.Name())

			if entry.IsDir() {
				if err := walk(filepath.Join(dir, entry.Name()), childPrefix, depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}

	lines = append(lines, filepath.Base(root)+"/")
	if err := walk(root, "", 1); err != nil {
		return "", err
	}

	return strings.Join(lines, "\n") + "\n", nil
}

func formatRegistryForPrompt(items []types.RegistryItem) string {
	var lines []string
	lines = append(lines, "Available items in the registry:\n")

	for _, item := range items {
		compat := strings.Join(item.CompatibleWith, ", ")
		lines = append(lines, fmt.Sprintf("- %s (type: %s, compatible-with: [%s]): %s",
			item.Name, item.Type, compat, item.Description))
	}
	return strings.Join(lines, "\n")
}

func buildAnalysisPrompt(projectContext string, registryDescription string) string {
	return fmt.Sprintf(`Analyze this project and recommend which Claude Code items to install.

# Project Context

%s

# Available Registry Items

%s

# Instructions

1. Identify the programming languages, frameworks, build tools, and architecture of this project.
2. From the registry items above, select ONLY the ones that are genuinely useful for this specific project. Don't recommend items just because they're compatible — they should add real value.
3. For each recommendation, explain in one sentence WHY it's relevant to this specific project.`, projectContext, registryDescription)
}
