package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Version is set at build time via ldflags.
	Version = "dev"

	// Global flags
	projectDir    string
	globalInstall bool
	forceInstall  bool
	verbose       bool
)

var rootCmd = &cobra.Command{
	Use:   "claudekit",
	Short: "Manage Claude Code skills, agents, MCP servers, hooks, and commands",
	Long: `claudekit is a CLI tool that installs and manages Claude Code configurations
directly in your project. It auto-detects your project's tech stack and suggests
relevant skills, agents, MCP servers, and more.

Usage:
  claudekit init              Auto-detect stack and install recommended items
  claudekit install <name>    Install a specific item
  claudekit list              List available and installed items
  claudekit remove <name>     Remove an installed item
  claudekit update [name]     Update installed items
  claudekit create <type>     Scaffold a new skill/agent/command`,
	Version: Version,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&projectDir, "project-dir", "p", "", "project directory (default: current directory)")
	rootCmd.PersistentFlags().BoolVarP(&globalInstall, "global", "g", false, "install to ~/.claude/ instead of project")
	rootCmd.PersistentFlags().BoolVarP(&forceInstall, "force", "f", false, "overwrite existing files without prompting")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")
}

// resolveProjectDir returns the project directory from the flag or cwd.
func resolveProjectDir() (string, error) {
	if projectDir != "" {
		return projectDir, nil
	}
	return os.Getwd()
}
