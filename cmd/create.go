package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/PashaBoiko/claudekit/internal/types"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create <type> <name>",
	Short: "Scaffold a new skill, agent, or command",
	Long: `Create a skeleton template for a new skill, agent, or command in the
current project's .claude/ directory.`,
	Example: `  claudekit create skill my-custom-skill
  claudekit create agent my-agent
  claudekit create command my-command`,
	Args: cobra.ExactArgs(2),
	RunE: runCreate,
}

func init() {
	rootCmd.AddCommand(createCmd)
}

func runCreate(_ *cobra.Command, args []string) error {
	itemType := types.ItemType(args[0])
	name := args[1]

	if !itemType.IsValid() {
		return fmt.Errorf("invalid type: %s (must be one of: skill, agent, command, mcp, hook)", args[0])
	}

	projectRoot, err := resolveProjectDir()
	if err != nil {
		return fmt.Errorf("failed to resolve project directory: %w", err)
	}

	switch itemType {
	case types.ItemSkill:
		return createSkill(projectRoot, name)
	case types.ItemAgent:
		return createAgent(projectRoot, name)
	case types.ItemCommand:
		return createCommand(projectRoot, name)
	default:
		return fmt.Errorf("scaffolding not supported for type: %s", itemType)
	}
}

func createSkill(projectRoot string, name string) error {
	skillDir := filepath.Join(projectRoot, ".claude", "skills", name)
	skillFile := filepath.Join(skillDir, "SKILL.md")

	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		return fmt.Errorf("failed to create skill directory: %w", err)
	}

	content := fmt.Sprintf(`---
name: %s
description: Describe when Claude should use this skill
version: 1.0.0
---

# %s

Describe what this skill does and how Claude should use it.

## Guidelines

- Add your guidelines here
`, name, name)

	if err := os.WriteFile(skillFile, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to write SKILL.md: %w", err)
	}

	// Create references directory
	refsDir := filepath.Join(skillDir, "references")
	if err := os.MkdirAll(refsDir, 0o755); err != nil {
		return fmt.Errorf("failed to create references directory: %w", err)
	}

	fmt.Printf("  Created: %s\n", skillFile)
	fmt.Printf("  Created: %s/\n", refsDir)
	return nil
}

func createAgent(projectRoot string, name string) error {
	agentDir := filepath.Join(projectRoot, ".claude", "agents")
	agentFile := filepath.Join(agentDir, name+".md")

	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		return fmt.Errorf("failed to create agents directory: %w", err)
	}

	content := fmt.Sprintf(`---
name: %s
description: Describe what this agent specializes in
model: sonnet
---

You are a specialized agent for %s.

## Guidelines

- Add your guidelines here
`, name, name)

	if err := os.WriteFile(agentFile, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to write agent file: %w", err)
	}

	fmt.Printf("  Created: %s\n", agentFile)
	return nil
}

func createCommand(projectRoot string, name string) error {
	commandDir := filepath.Join(projectRoot, ".claude", "commands")
	commandFile := filepath.Join(commandDir, name+".md")

	if err := os.MkdirAll(commandDir, 0o755); err != nil {
		return fmt.Errorf("failed to create commands directory: %w", err)
	}

	content := fmt.Sprintf(`---
title: %s
description: Describe what this command does
allowed-tools: ["Bash", "Read", "Grep", "Glob"]
---

Describe what this command should do when invoked.
`, name)

	if err := os.WriteFile(commandFile, []byte(content), 0o644); err != nil {
		return fmt.Errorf("failed to write command file: %w", err)
	}

	fmt.Printf("  Created: %s\n", commandFile)
	return nil
}
