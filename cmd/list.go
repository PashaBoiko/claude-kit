package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/PashaBoiko/claudekit/internal/manifest"
	"github.com/PashaBoiko/claudekit/internal/registry"
	"github.com/PashaBoiko/claudekit/internal/tui"
	"github.com/PashaBoiko/claudekit/internal/types"
	"github.com/spf13/cobra"
)

var (
	listType      string
	listInstalled bool
	listAvailable bool
	listJSON      bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List available and installed items",
	Long:  "List all skills, agents, MCP servers, hooks, and commands in the registry.",
	RunE:  runList,
}

func init() {
	listCmd.Flags().StringVarP(&listType, "type", "t", "", "filter by type (skill, agent, mcp, hook, command)")
	listCmd.Flags().BoolVar(&listInstalled, "installed", false, "show only installed items")
	listCmd.Flags().BoolVar(&listAvailable, "available", false, "show only not-installed items")
	listCmd.Flags().BoolVar(&listJSON, "json", false, "output as JSON")
	rootCmd.AddCommand(listCmd)
}

type listEntry struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Status      string `json:"status"`
}

func runList(_ *cobra.Command, _ []string) error {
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

	var entries []listEntry
	for _, item := range index.Items {
		if listType != "" && string(item.Type) != listType {
			continue
		}

		status := "available"
		installed := manifest.FindItem(m, item.Name, item.Type)
		if installed != nil {
			if installed.Version != item.Version {
				status = "outdated"
			} else {
				status = "installed"
			}
		}

		if listInstalled && status == "available" {
			continue
		}
		if listAvailable && status != "available" {
			continue
		}

		entries = append(entries, listEntry{
			Name:        item.Name,
			Type:        string(item.Type),
			Description: item.Description,
			Version:     item.Version,
			Status:      status,
		})
	}

	if listJSON {
		return outputJSON(entries)
	}

	return outputTable(entries)
}

func outputJSON(entries []listEntry) error {
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputTable(entries []listEntry) error {
	if len(entries) == 0 {
		fmt.Println("No items found.")
		return nil
	}

	// Calculate column widths
	nameWidth := 4
	typeWidth := 4
	versionWidth := 7
	statusWidth := 6

	for _, e := range entries {
		if len(e.Name) > nameWidth {
			nameWidth = len(e.Name)
		}
		if len(e.Type) > typeWidth {
			typeWidth = len(e.Type)
		}
		if len(e.Version) > versionWidth {
			versionWidth = len(e.Version)
		}
		if len(e.Status) > statusWidth {
			statusWidth = len(e.Status)
		}
	}

	format := fmt.Sprintf("  %%-%ds  %%-%ds  %%-%ds  %%-%ds  %%s\n", nameWidth, typeWidth, versionWidth, statusWidth)

	// Header
	header := fmt.Sprintf(format, "NAME", "TYPE", "VERSION", "STATUS", "DESCRIPTION")
	fmt.Print(tui.SectionStyle.Render(header))
	fmt.Println(strings.Repeat("-", nameWidth+typeWidth+versionWidth+statusWidth+40))

	for _, e := range entries {
		var statusStyled string
		switch e.Status {
		case "installed":
			statusStyled = tui.StatusInstalled.Render(e.Status)
		case "outdated":
			statusStyled = tui.StatusOutdated.Render(e.Status)
		default:
			statusStyled = tui.StatusAvailable.Render(e.Status)
		}

		// Truncate description
		desc := e.Description
		if len(desc) > 50 {
			desc = desc[:47] + "..."
		}

		fmt.Fprintf(os.Stdout, "  %-*s  %-*s  %-*s  %-*s  %s\n",
			nameWidth, e.Name,
			typeWidth, e.Type,
			versionWidth, e.Version,
			statusWidth+10, statusStyled, // extra width to account for ANSI codes
			desc,
		)
	}

	// Summary
	installed := 0
	for _, e := range entries {
		if e.Status == "installed" || e.Status == "outdated" {
			installed++
		}
	}
	fmt.Printf("\n  %d items total, %d installed\n", len(entries), installed)

	return nil
}

// itemTypeFromString converts a string to ItemType, used for flag validation.
func itemTypeFromString(s string) (types.ItemType, bool) {
	t := types.ItemType(s)
	return t, t.IsValid()
}
