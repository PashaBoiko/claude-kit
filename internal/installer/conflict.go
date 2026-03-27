package installer

import (
	"os"
	"path/filepath"

	"github.com/PashaBoiko/claudekit/internal/manifest"
	"github.com/PashaBoiko/claudekit/internal/types"
)

// ConflictKind describes the type of conflict detected.
type ConflictKind string

const (
	ConflictExists          ConflictKind = "exists"
	ConflictManualInstall   ConflictKind = "manual"
	ConflictVersionMismatch ConflictKind = "version_mismatch"
)

// Conflict describes a file or entry that would be overwritten by an install.
type Conflict struct {
	FilePath string
	Kind     ConflictKind
	Message  string
}

// DetectConflicts checks whether installing the given item would overwrite existing files.
func DetectConflicts(item *types.RegistryItem, projectRoot string, m *types.InstallManifest) []Conflict {
	var conflicts []Conflict

	targetPaths := predictTargetPaths(item, projectRoot)

	installedItem := manifest.FindItem(m, item.Name, item.Type)

	for _, targetPath := range targetPaths {
		if _, err := os.Stat(targetPath); err == nil {
			if installedItem != nil {
				if installedItem.Version != item.Version {
					conflicts = append(conflicts, Conflict{
						FilePath: targetPath,
						Kind:     ConflictVersionMismatch,
						Message:  "installed version " + installedItem.Version + " differs from registry version " + item.Version,
					})
				}
			} else {
				conflicts = append(conflicts, Conflict{
					FilePath: targetPath,
					Kind:     ConflictManualInstall,
					Message:  "file exists but was not installed by claudekit",
				})
			}
		}
	}

	return conflicts
}

// predictTargetPaths returns the file paths that would be created for an item.
func predictTargetPaths(item *types.RegistryItem, projectRoot string) []string {
	switch item.Type {
	case types.ItemSkill:
		return []string{filepath.Join(projectRoot, ".claude", "skills", item.Name, "SKILL.md")}
	case types.ItemAgent:
		return []string{filepath.Join(projectRoot, ".claude", "agents", item.Name+".md")}
	case types.ItemCommand:
		return []string{filepath.Join(projectRoot, ".claude", "commands", item.Name+".md")}
	case types.ItemMCP:
		return []string{filepath.Join(projectRoot, ".mcp.json")}
	case types.ItemHook:
		return []string{filepath.Join(projectRoot, ".claude", "settings.json")}
	default:
		return nil
	}
}
