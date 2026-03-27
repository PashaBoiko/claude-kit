package installer

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/PashaBoiko/claudekit/internal/registry"
	"github.com/PashaBoiko/claudekit/internal/types"
)

// Install installs a registry item into the target project or global location.
func Install(item *types.RegistryItem, projectRoot string, global bool) (*types.InstalledItem, error) {
	switch item.Type {
	case types.ItemSkill:
		return installSkill(item, projectRoot)
	case types.ItemAgent:
		return installAgent(item, projectRoot, global)
	case types.ItemCommand:
		return installCommand(item, projectRoot)
	case types.ItemMCP:
		return installMCP(item, projectRoot, global)
	case types.ItemHook:
		return installHook(item, projectRoot, global)
	default:
		return nil, fmt.Errorf("unknown item type: %s", item.Type)
	}
}

// Remove removes an installed item from the project.
func Remove(installed *types.InstalledItem, projectRoot string) error {
	switch installed.Type {
	case types.ItemSkill, types.ItemAgent, types.ItemCommand:
		return removeFiles(installed, projectRoot)
	case types.ItemMCP:
		return removeMCP(installed, projectRoot)
	case types.ItemHook:
		return removeHook(installed, projectRoot)
	default:
		return fmt.Errorf("unknown item type: %s", installed.Type)
	}
}

func installSkill(item *types.RegistryItem, projectRoot string) (*types.InstalledItem, error) {
	itemFS, err := registry.GetItemFiles(item)
	if err != nil {
		return nil, fmt.Errorf("failed to get skill files: %w", err)
	}

	targetDir := filepath.Join(projectRoot, ".claude", "skills", item.Name)
	var installedFiles []string

	err = fs.WalkDir(itemFS, ".", func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == "." {
			return nil
		}

		targetPath := filepath.Join(targetDir, path)

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0o755)
		}

		data, readErr := fs.ReadFile(itemFS, path)
		if readErr != nil {
			return fmt.Errorf("failed to read %s: %w", path, readErr)
		}

		if mkdirErr := os.MkdirAll(filepath.Dir(targetPath), 0o755); mkdirErr != nil {
			return fmt.Errorf("failed to create directory for %s: %w", targetPath, mkdirErr)
		}

		if writeErr := os.WriteFile(targetPath, data, 0o644); writeErr != nil {
			return fmt.Errorf("failed to write %s: %w", targetPath, writeErr)
		}

		relPath, _ := filepath.Rel(projectRoot, targetPath)
		installedFiles = append(installedFiles, relPath)
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &types.InstalledItem{
		Name:    item.Name,
		Type:    item.Type,
		Version: item.Version,
		Files:   installedFiles,
	}, nil
}

func installAgent(item *types.RegistryItem, projectRoot string, global bool) (*types.InstalledItem, error) {
	data, err := fs.ReadFile(registry.FS(), item.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read agent file: %w", err)
	}

	var targetPath string
	if global {
		homeDir, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", homeErr)
		}
		targetPath = filepath.Join(homeDir, ".claude", "agents", item.Name+".md")
	} else {
		targetPath = filepath.Join(projectRoot, ".claude", "agents", item.Name+".md")
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create agents directory: %w", err)
	}

	if err := os.WriteFile(targetPath, data, 0o644); err != nil {
		return nil, fmt.Errorf("failed to write agent file: %w", err)
	}

	relPath, _ := filepath.Rel(projectRoot, targetPath)
	return &types.InstalledItem{
		Name:    item.Name,
		Type:    item.Type,
		Version: item.Version,
		Files:   []string{relPath},
	}, nil
}

func installCommand(item *types.RegistryItem, projectRoot string) (*types.InstalledItem, error) {
	data, err := fs.ReadFile(registry.FS(), item.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read command file: %w", err)
	}

	targetPath := filepath.Join(projectRoot, ".claude", "commands", item.Name+".md")

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create commands directory: %w", err)
	}

	if err := os.WriteFile(targetPath, data, 0o644); err != nil {
		return nil, fmt.Errorf("failed to write command file: %w", err)
	}

	relPath, _ := filepath.Rel(projectRoot, targetPath)
	return &types.InstalledItem{
		Name:    item.Name,
		Type:    item.Type,
		Version: item.Version,
		Files:   []string{relPath},
	}, nil
}

// MCPServerEntry represents the bundled MCP server config file format.
type MCPServerEntry struct {
	ServerName string          `json:"serverName"`
	Config     json.RawMessage `json:"config"`
}

func installMCP(item *types.RegistryItem, projectRoot string, global bool) (*types.InstalledItem, error) {
	data, err := fs.ReadFile(registry.FS(), item.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read MCP config: %w", err)
	}

	var entry MCPServerEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return nil, fmt.Errorf("failed to parse MCP config: %w", err)
	}

	var targetPath string
	if global {
		homeDir, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", homeErr)
		}
		targetPath = filepath.Join(homeDir, ".claude", ".mcp.json")
	} else {
		targetPath = filepath.Join(projectRoot, ".mcp.json")
	}

	existing, err := os.ReadFile(targetPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read existing .mcp.json: %w", err)
	}

	merged, err := MergeMCPConfig(existing, entry.ServerName, entry.Config)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(targetPath, merged, 0o644); err != nil {
		return nil, fmt.Errorf("failed to write .mcp.json: %w", err)
	}

	relPath, _ := filepath.Rel(projectRoot, targetPath)
	return &types.InstalledItem{
		Name:    item.Name,
		Type:    item.Type,
		Version: item.Version,
		Files:   []string{relPath},
	}, nil
}

// HookDefinition represents the bundled hook config file format.
type HookDefinition struct {
	Events   map[string][]HookEntry `json:"events"`
	Matchers []string               `json:"matchers"` // stored for removal
}

func installHook(item *types.RegistryItem, projectRoot string, global bool) (*types.InstalledItem, error) {
	data, err := fs.ReadFile(registry.FS(), item.Path)
	if err != nil {
		return nil, fmt.Errorf("failed to read hook definition: %w", err)
	}

	var hookDef HookDefinition
	if err := json.Unmarshal(data, &hookDef); err != nil {
		return nil, fmt.Errorf("failed to parse hook definition: %w", err)
	}

	var targetPath string
	if global {
		homeDir, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", homeErr)
		}
		targetPath = filepath.Join(homeDir, ".claude", "settings.json")
	} else {
		targetPath = filepath.Join(projectRoot, ".claude", "settings.json")
	}

	existing, err := os.ReadFile(targetPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read settings.json: %w", err)
	}

	merged, err := MergeHooks(existing, hookDef.Events)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.WriteFile(targetPath, merged, 0o644); err != nil {
		return nil, fmt.Errorf("failed to write settings.json: %w", err)
	}

	// Store matchers in Files field with a prefix so removal knows what to clean up
	var fileEntries []string
	relPath, _ := filepath.Rel(projectRoot, targetPath)
	fileEntries = append(fileEntries, relPath)
	for _, matcher := range hookDef.Matchers {
		fileEntries = append(fileEntries, "hook-matcher:"+matcher)
	}

	return &types.InstalledItem{
		Name:    item.Name,
		Type:    item.Type,
		Version: item.Version,
		Files:   fileEntries,
	}, nil
}

func removeFiles(installed *types.InstalledItem, projectRoot string) error {
	for _, relPath := range installed.Files {
		absPath := filepath.Join(projectRoot, relPath)
		if err := os.Remove(absPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove %s: %w", absPath, err)
		}
	}

	// Clean up empty parent directories
	for _, relPath := range installed.Files {
		dir := filepath.Dir(filepath.Join(projectRoot, relPath))
		cleanEmptyDirs(dir, projectRoot)
	}
	return nil
}

func removeMCP(installed *types.InstalledItem, projectRoot string) error {
	targetPath := filepath.Join(projectRoot, ".mcp.json")
	existing, err := os.ReadFile(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read .mcp.json: %w", err)
	}

	result, err := RemoveMCPServer(existing, installed.Name)
	if err != nil {
		return err
	}

	return os.WriteFile(targetPath, result, 0o644)
}

func removeHook(installed *types.InstalledItem, projectRoot string) error {
	targetPath := filepath.Join(projectRoot, ".claude", "settings.json")
	existing, err := os.ReadFile(targetPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read settings.json: %w", err)
	}

	var matchers []string
	for _, entry := range installed.Files {
		if strings.HasPrefix(entry, "hook-matcher:") {
			matchers = append(matchers, strings.TrimPrefix(entry, "hook-matcher:"))
		}
	}

	if len(matchers) == 0 {
		return nil
	}

	result, err := RemoveHooksByMatcher(existing, matchers)
	if err != nil {
		return err
	}

	return os.WriteFile(targetPath, result, 0o644)
}

// cleanEmptyDirs removes empty directories up to (but not including) the stopAt directory.
func cleanEmptyDirs(dir string, stopAt string) {
	for dir != stopAt && dir != "." && dir != "/" {
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) > 0 {
			return
		}
		os.Remove(dir)
		dir = filepath.Dir(dir)
	}
}
