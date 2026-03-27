package cmd

import (
	"fmt"

	"github.com/PashaBoiko/claudekit/internal/installer"
	"github.com/PashaBoiko/claudekit/internal/manifest"
	"github.com/PashaBoiko/claudekit/internal/registry"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update [name]",
	Short: "Update installed items to latest bundled versions",
	Long: `Update installed items by re-installing them from the current binary's
bundled registry. If no name is given, all installed items are updated.`,
	Example: `  claudekit update
  claudekit update code-review`,
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(_ *cobra.Command, args []string) error {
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

	if len(m.Items) == 0 {
		fmt.Println("No items installed.")
		return nil
	}

	var toUpdate []string
	if len(args) > 0 {
		toUpdate = args
	} else {
		for _, item := range m.Items {
			toUpdate = append(toUpdate, item.Name)
		}
	}

	updatedCount := 0
	for _, name := range toUpdate {
		installed := manifest.FindItemByName(m, name)
		if installed == nil {
			fmt.Printf("  Skipped: %s (not installed)\n", name)
			continue
		}

		registryItem, err := registry.FindByTypeAndName(index, installed.Type, installed.Name)
		if err != nil {
			fmt.Printf("  Skipped: %s (not in registry)\n", name)
			continue
		}

		if installed.Version == registryItem.Version {
			if verbose {
				fmt.Printf("  Up to date: %s (%s)\n", name, installed.Version)
			}
			continue
		}

		// Remove old files
		if err := installer.Remove(installed, projectRoot); err != nil {
			return fmt.Errorf("failed to remove old version of %s: %w", name, err)
		}

		// Install new version
		newInstalled, err := installer.Install(registryItem, projectRoot, globalInstall)
		if err != nil {
			return fmt.Errorf("failed to install new version of %s: %w", name, err)
		}

		manifest.RemoveItem(m, installed.Name, installed.Type)
		manifest.AddItem(m, *newInstalled)

		fmt.Printf("  Updated: %s (%s -> %s)\n", name, installed.Version, registryItem.Version)
		updatedCount++
	}

	if err := manifest.Save(projectRoot, m); err != nil {
		return fmt.Errorf("failed to save manifest: %w", err)
	}

	if updatedCount == 0 {
		fmt.Println("Everything is up to date.")
	} else {
		fmt.Printf("\n  Updated %d item(s).\n", updatedCount)
	}

	return nil
}
