package cmd

import (
	"fmt"

	"github.com/PashaBoiko/claudekit/internal/installer"
	"github.com/PashaBoiko/claudekit/internal/manifest"
	"github.com/PashaBoiko/claudekit/internal/registry"
	"github.com/PashaBoiko/claudekit/internal/tui"
	"github.com/PashaBoiko/claudekit/internal/types"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove <name> [name...]",
	Aliases: []string{"rm", "uninstall"},
	Short:   "Remove installed items",
	Long:    "Remove previously installed skills, agents, MCP servers, hooks, or commands.",
	Example: `  claudekit remove code-review
  claudekit remove mcp:context7 agent:debugger`,
	Args: cobra.MinimumNArgs(1),
	RunE: runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)
}

func runRemove(_ *cobra.Command, args []string) error {
	projectRoot, err := resolveProjectDir()
	if err != nil {
		return fmt.Errorf("failed to resolve project directory: %w", err)
	}

	m, err := manifest.Load(projectRoot)
	if err != nil {
		return err
	}

	for _, arg := range args {
		itemType, name := registry.ParseQualifiedName(arg)

		var installed *types.InstalledItem
		if itemType != "" {
			installed = manifest.FindItem(m, name, itemType)
		} else {
			installed = manifest.FindItemByName(m, name)
		}

		if installed == nil {
			return fmt.Errorf("not installed: %s", arg)
		}

		if !forceInstall {
			confirmed, confirmErr := tui.RunConfirm(fmt.Sprintf("Remove %s (%s)?", installed.Name, installed.Type))
			if confirmErr != nil || !confirmed {
				fmt.Printf("  Skipped: %s\n", installed.Name)
				continue
			}
		}

		if err := installer.Remove(installed, projectRoot); err != nil {
			return fmt.Errorf("failed to remove %s: %w", installed.Name, err)
		}

		manifest.RemoveItem(m, installed.Name, installed.Type)
		fmt.Printf("  Removed: %s (%s)\n", installed.Name, installed.Type)
	}

	if err := manifest.Save(projectRoot, m); err != nil {
		return fmt.Errorf("failed to save manifest: %w", err)
	}

	return nil
}
