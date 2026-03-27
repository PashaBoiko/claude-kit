package registry

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/PashaBoiko/claudekit/internal/types"
	"gopkg.in/yaml.v3"
)

var registryFS fs.FS

// SetFS sets the registry filesystem (called from main package where go:embed lives).
func SetFS(f fs.FS) {
	registryFS = f
}

// FS returns the registry filesystem for use by the installer.
func FS() fs.FS {
	return registryFS
}

// LoadIndex parses registry.yaml from the registry filesystem.
func LoadIndex() (*types.RegistryIndex, error) {
	data, err := fs.ReadFile(registryFS, "registry.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to read registry.yaml: %w", err)
	}

	var index types.RegistryIndex
	if err := yaml.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("failed to parse registry.yaml: %w", err)
	}

	return &index, nil
}

// FindByName finds a registry item by its exact name.
// If multiple items share the same name (different types), all are returned.
func FindByName(index *types.RegistryIndex, name string) []types.RegistryItem {
	var results []types.RegistryItem
	for _, item := range index.Items {
		if item.Name == name {
			results = append(results, item)
		}
	}
	return results
}

// FindByTypeAndName finds a specific item by type and name.
func FindByTypeAndName(index *types.RegistryIndex, itemType types.ItemType, name string) (*types.RegistryItem, error) {
	for _, item := range index.Items {
		if item.Type == itemType && item.Name == name {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("item not found: %s:%s", itemType, name)
}

// FindByType returns all items of a given type.
func FindByType(index *types.RegistryIndex, itemType types.ItemType) []types.RegistryItem {
	var results []types.RegistryItem
	for _, item := range index.Items {
		if item.Type == itemType {
			results = append(results, item)
		}
	}
	return results
}

// FindByTags returns items that match any of the given tags.
func FindByTags(index *types.RegistryIndex, tags []string) []types.RegistryItem {
	tagSet := make(map[string]bool, len(tags))
	for _, tag := range tags {
		tagSet[tag] = true
	}

	var results []types.RegistryItem
	for _, item := range index.Items {
		for _, itemTag := range item.Tags {
			if tagSet[itemTag] {
				results = append(results, item)
				break
			}
		}
	}
	return results
}

// FindCompatible returns items whose compatible-with field overlaps with the
// given languages, or items with a wildcard ("*") compatible-with.
func FindCompatible(index *types.RegistryIndex, languages []string) []types.RegistryItem {
	langSet := make(map[string]bool, len(languages))
	for _, lang := range languages {
		langSet[strings.ToLower(lang)] = true
	}

	var results []types.RegistryItem
	for _, item := range index.Items {
		for _, compat := range item.CompatibleWith {
			if compat == "*" || langSet[strings.ToLower(compat)] {
				results = append(results, item)
				break
			}
		}
	}
	return results
}

// ParseQualifiedName parses an input like "skill:code-review" into (type, name).
// If no type prefix is given, returns empty type and the bare name.
func ParseQualifiedName(input string) (types.ItemType, string) {
	parts := strings.SplitN(input, ":", 2)
	if len(parts) == 2 {
		itemType := types.ItemType(parts[0])
		if itemType.IsValid() {
			return itemType, parts[1]
		}
	}
	return "", input
}

// GetItemFiles returns a sub-filesystem rooted at the item's path within the registry.
func GetItemFiles(item *types.RegistryItem) (fs.FS, error) {
	return fs.Sub(FS(), item.Path)
}

// ResolveDependencies returns the item plus all its transitive dependencies in install order.
func ResolveDependencies(index *types.RegistryIndex, item *types.RegistryItem) ([]types.RegistryItem, error) {
	visited := make(map[string]bool)
	var result []types.RegistryItem

	var resolve func(currentItem *types.RegistryItem) error
	resolve = func(currentItem *types.RegistryItem) error {
		key := string(currentItem.Type) + ":" + currentItem.Name
		if visited[key] {
			return nil
		}
		visited[key] = true

		for _, depName := range currentItem.Dependencies {
			depItems := FindByName(index, depName)
			if len(depItems) == 0 {
				return fmt.Errorf("dependency not found: %s (required by %s)", depName, currentItem.Name)
			}
			if err := resolve(&depItems[0]); err != nil {
				return err
			}
		}

		result = append(result, *currentItem)
		return nil
	}

	if err := resolve(item); err != nil {
		return nil, err
	}
	return result, nil
}
