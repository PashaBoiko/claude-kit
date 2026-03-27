package cmd

import (
	"fmt"
	"strings"

	"github.com/PashaBoiko/claudekit/internal/ai"
	"github.com/PashaBoiko/claudekit/internal/analyzer"
	"github.com/PashaBoiko/claudekit/internal/installer"
	"github.com/PashaBoiko/claudekit/internal/manifest"
	"github.com/PashaBoiko/claudekit/internal/registry"
	"github.com/PashaBoiko/claudekit/internal/tui"
	"github.com/PashaBoiko/claudekit/internal/types"
	"github.com/spf13/cobra"
)

var (
	noInteractive bool
	noAI          bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Auto-detect project stack and install recommended items",
	Long: `Analyze the current project to detect the technology stack, then
suggest and install relevant skills, agents, MCP servers, and commands.

By default, uses Claude AI to deeply analyze your project structure,
code patterns, and architecture to make smart recommendations.
Falls back to static file-based detection if claude CLI is not available.`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().BoolVar(&noInteractive, "no-interactive", false, "skip interactive selection, install all suggestions")
	initCmd.Flags().BoolVar(&noAI, "no-ai", false, "skip AI analysis, use static file-based detection only")
	rootCmd.AddCommand(initCmd)
}

func runInit(_ *cobra.Command, _ []string) error {
	projectRoot, err := resolveProjectDir()
	if err != nil {
		return fmt.Errorf("failed to resolve project directory: %w", err)
	}

	index, err := registry.LoadIndex()
	if err != nil {
		return err
	}

	var suggested []types.RegistryItem

	// Try AI analysis first (uses claude CLI), fall back to static
	if !noAI && ai.IsAvailable() {
		suggested, err = runAIAnalysis(projectRoot, index)
		if err != nil {
			fmt.Printf("  AI analysis failed: %v\n", err)
			fmt.Println("  Falling back to static analysis...")
			fmt.Println()
			suggested, err = runStaticAnalysis(projectRoot, index)
			if err != nil {
				return err
			}
		}
	} else {
		if !noAI {
			fmt.Println(tui.DescriptionStyle.Render("  Tip: Install Claude Code CLI for AI-powered analysis"))
			fmt.Println()
		}
		suggested, err = runStaticAnalysis(projectRoot, index)
		if err != nil {
			return err
		}
	}

	if len(suggested) == 0 {
		fmt.Println("No items found for your project.")
		return nil
	}

	// Select items
	var selectedItems []types.RegistryItem
	if noInteractive {
		selectedItems = suggested
	} else {
		selected, selectErr := tui.RunMultiSelect("Select items to install", suggested)
		if selectErr != nil {
			return selectErr
		}
		if selected == nil {
			fmt.Println("Installation cancelled.")
			return nil
		}
		selectedItems = selected
	}

	if len(selectedItems) == 0 {
		fmt.Println("No items selected.")
		return nil
	}

	// Install selected items
	return installItems(selectedItems, projectRoot, index)
}

func runAIAnalysis(projectRoot string, index *types.RegistryIndex) ([]types.RegistryItem, error) {
	fmt.Println(tui.TitleStyle.Render("Analyzing project with Claude AI..."))
	fmt.Println()

	result, err := ai.AnalyzeProject(projectRoot, index.Items)
	if err != nil {
		return nil, err
	}

	// Print AI analysis
	fmt.Println(tui.SectionStyle.Render("  Project Analysis"))
	if result.Description != "" {
		fmt.Printf("  %s\n", result.Description)
	}
	fmt.Println()
	if len(result.Languages) > 0 {
		fmt.Printf("  Languages:    %s\n", strings.Join(result.Languages, ", "))
	}
	if len(result.Frameworks) > 0 {
		fmt.Printf("  Frameworks:   %s\n", strings.Join(result.Frameworks, ", "))
	}
	if len(result.BuildTools) > 0 {
		fmt.Printf("  Build Tools:  %s\n", strings.Join(result.BuildTools, ", "))
	}
	if result.Architecture != "" {
		fmt.Printf("  Architecture: %s\n", result.Architecture)
	}

	// Map AI recommendations to registry items
	fmt.Println()
	fmt.Println(tui.SectionStyle.Render("  Recommendations"))
	var items []types.RegistryItem
	for _, rec := range result.Recommendations {
		itemType := types.ItemType(rec.Type)
		found, findErr := registry.FindByTypeAndName(index, itemType, rec.Name)
		if findErr != nil {
			// Try bare name search
			byName := registry.FindByName(index, rec.Name)
			if len(byName) > 0 {
				found = &byName[0]
			} else {
				if verbose {
					fmt.Printf("  Skipped: %s (not in registry)\n", rec.Name)
				}
				continue
			}
		}
		fmt.Printf("  %s %s:%s — %s\n", tui.SuccessStyle.Render("+"), found.Type, found.Name, rec.Reason)
		items = append(items, *found)
	}
	fmt.Printf("\n  AI recommended %d items.\n\n", len(items))

	return items, nil
}

func runStaticAnalysis(projectRoot string, index *types.RegistryIndex) ([]types.RegistryItem, error) {
	fmt.Println(tui.TitleStyle.Render("Analyzing project..."))

	info, err := analyzer.Analyze(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze project: %w", err)
	}

	printProjectInfo(info)

	suggested := analyzer.SuggestItems(info, index)
	fmt.Printf("\nFound %d compatible items.\n\n", len(suggested))

	return suggested, nil
}

func installItems(selectedItems []types.RegistryItem, projectRoot string, index *types.RegistryIndex) error {
	m, err := manifest.Load(projectRoot)
	if err != nil {
		return err
	}

	fmt.Println()
	for _, item := range selectedItems {
		allItems, depErr := registry.ResolveDependencies(index, &item)
		if depErr != nil {
			fmt.Printf("  Error resolving dependencies for %s: %v\n", item.Name, depErr)
			continue
		}

		for _, toInstall := range allItems {
			if manifest.FindItem(m, toInstall.Name, toInstall.Type) != nil {
				continue
			}

			installed, installErr := installer.Install(&toInstall, projectRoot, false)
			if installErr != nil {
				fmt.Printf("  Error installing %s: %v\n", toInstall.Name, installErr)
				continue
			}

			manifest.AddItem(m, *installed)
			fmt.Printf("  Installed: %s (%s)\n", toInstall.Name, toInstall.Type)
		}
	}

	if err := manifest.Save(projectRoot, m); err != nil {
		return fmt.Errorf("failed to save manifest: %w", err)
	}

	fmt.Printf("\n%s\n", tui.SuccessStyle.Render("Done! Your project is now configured with Claude Code skills and tools."))
	return nil
}

func printProjectInfo(info *types.ProjectInfo) {
	fmt.Println()
	if len(info.Languages) > 0 {
		fmt.Printf("  Languages:  %s\n", strings.Join(info.Languages, ", "))
	}
	if len(info.Frameworks) > 0 {
		fmt.Printf("  Frameworks: %s\n", strings.Join(info.Frameworks, ", "))
	}
	if len(info.BuildTools) > 0 {
		fmt.Printf("  Build:      %s\n", strings.Join(info.BuildTools, ", "))
	}
	if info.PackageManager != "" {
		fmt.Printf("  Pkg Mgr:    %s\n", info.PackageManager)
	}
	if info.HasDocker {
		fmt.Println("  Docker:     yes")
	}
	if info.HasCI {
		fmt.Println("  CI/CD:      yes")
	}
}
