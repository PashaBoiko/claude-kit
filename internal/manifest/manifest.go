package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/PashaBoiko/claudekit/internal/types"
	"gopkg.in/yaml.v3"
)

const (
	manifestDir  = ".claude"
	manifestFile = ".claudekit.yaml"
	manifestVer  = "1.0"
)

// ManifestPath returns the full path to the manifest file for a project.
func ManifestPath(projectRoot string) string {
	return filepath.Join(projectRoot, manifestDir, manifestFile)
}

// Load reads the install manifest from the project's .claude/.claudekit.yaml.
// Returns an empty manifest if the file does not exist.
func Load(projectRoot string) (*types.InstallManifest, error) {
	path := ManifestPath(projectRoot)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &types.InstallManifest{
				Version: manifestVer,
			}, nil
		}
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	var m types.InstallManifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}
	return &m, nil
}

// Save writes the install manifest to the project's .claude/.claudekit.yaml.
func Save(projectRoot string, m *types.InstallManifest) error {
	dir := filepath.Join(projectRoot, manifestDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create .claude directory: %w", err)
	}

	data, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("failed to marshal manifest: %w", err)
	}

	path := ManifestPath(projectRoot)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write manifest: %w", err)
	}
	return nil
}

// FindItem looks up an installed item by name and type.
func FindItem(m *types.InstallManifest, name string, itemType types.ItemType) *types.InstalledItem {
	for i := range m.Items {
		if m.Items[i].Name == name && m.Items[i].Type == itemType {
			return &m.Items[i]
		}
	}
	return nil
}

// FindItemByName looks up an installed item by name only (any type).
func FindItemByName(m *types.InstallManifest, name string) *types.InstalledItem {
	for i := range m.Items {
		if m.Items[i].Name == name {
			return &m.Items[i]
		}
	}
	return nil
}

// AddItem adds a new installed item to the manifest.
func AddItem(m *types.InstallManifest, item types.InstalledItem) {
	item.InstalledAt = time.Now().UTC().Format(time.RFC3339)
	m.Items = append(m.Items, item)
	m.InstalledAt = time.Now().UTC().Format(time.RFC3339)
}

// RemoveItem removes an installed item from the manifest by name and type.
func RemoveItem(m *types.InstallManifest, name string, itemType types.ItemType) {
	filtered := make([]types.InstalledItem, 0, len(m.Items))
	for _, item := range m.Items {
		if !(item.Name == name && item.Type == itemType) {
			filtered = append(filtered, item)
		}
	}
	m.Items = filtered
}
