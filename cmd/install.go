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

var installCmd = &cobra.Command{
	Use:   "install <name> [name...]",
	Short: "Install skills, agents, MCP servers, or commands",
	Long: `Install items from the bundled registry into your project.

Accepts qualified names (skill:code-review, mcp:context7) or bare names.
Dependencies are automatically resolved and installed.`,
	Example: `  claudekit install code-review
  claudekit install skill:go-best-practices mcp:context7
  claudekit install --global agent:debugger`,
	Args: cobra.MinimumNArgs(1),
	RunE: runInstall,
}

func init() {
	rootCmd.AddCommand(installCmd)
}

func runInstall(_ *cobra.Command, args []string) error {
	projectRoot, err := resolveProjectDir()
	if err != nil {
		return fmt.Errorf("failed to resolve project directory: %w", err)
	}

	index, err := registry.LoadIndex()
	if err != nil {
		return err
	}

	m, err := manifest.Load(projectRoot)
	if err != nil {
		return err
	}

	for _, arg := range args {
		item, resolveErr := resolveItem(index, arg)
		if resolveErr != nil {
			return resolveErr
		}

		// Resolve dependencies
		allItems, depErr := registry.ResolveDependencies(index, item)
		if depErr != nil {
			return depErr
		}

		for _, toInstall := range allItems {
			if err := installSingleItem(&toInstall, projectRoot, m); err != nil {
				return err
			}
		}
	}

	if err := manifest.Save(projectRoot, m); err != nil {
		return fmt.Errorf("failed to save manifest: %w", err)
	}

	return nil
}

func resolveItem(index *types.RegistryIndex, arg string) (*types.RegistryItem, error) {
	itemType, name := registry.ParseQualifiedName(arg)

	if itemType != "" {
		item, err := registry.FindByTypeAndName(index, itemType, name)
		if err != nil {
			return nil, fmt.Errorf("not found: %s", arg)
		}
		return item, nil
	}

	found := registry.FindByName(index, name)
	if len(found) == 0 {
		return nil, fmt.Errorf("not found: %s", arg)
	}
	if len(found) > 1 {
		fmt.Printf("Multiple items named '%s':\n", name)
		for _, f := range found {
			fmt.Printf("  %s:%s - %s\n", f.Type, f.Name, f.Description)
		}
		return nil, fmt.Errorf("use qualified name (e.g., skill:%s) to disambiguate", name)
	}
	return &found[0], nil
}

func installSingleItem(item *types.RegistryItem, projectRoot string, m *types.InstallManifest) error {
	conflicts := installer.DetectConflicts(item, projectRoot, m)
	if len(conflicts) > 0 && !forceInstall {
		for _, c := range conflicts {
			fmt.Printf("  Warning: %s - %s\n", c.FilePath, c.Message)
		}
		confirmed, confirmErr := tui.RunConfirm(fmt.Sprintf("Overwrite existing files for %s?", item.Name))
		if confirmErr != nil || !confirmed {
			fmt.Printf("  Skipped: %s\n", item.Name)
			return nil
		}
	}

	installed, err := installer.Install(item, projectRoot, globalInstall)
	if err != nil {
		return fmt.Errorf("failed to install %s: %w", item.Name, err)
	}

	existing := manifest.FindItem(m, item.Name, item.Type)
	if existing != nil {
		manifest.RemoveItem(m, item.Name, item.Type)
	}
	manifest.AddItem(m, *installed)

	fmt.Printf("  Installed: %s (%s)\n", item.Name, item.Type)
	return nil
}
