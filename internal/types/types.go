package types

// ItemType represents the category of a registry item.
type ItemType string

const (
	ItemSkill   ItemType = "skill"
	ItemAgent   ItemType = "agent"
	ItemMCP     ItemType = "mcp"
	ItemHook    ItemType = "hook"
	ItemCommand ItemType = "command"
)

// AllItemTypes returns all valid item types for iteration and validation.
func AllItemTypes() []ItemType {
	return []ItemType{ItemSkill, ItemAgent, ItemMCP, ItemHook, ItemCommand}
}

// IsValid checks whether the ItemType is a recognized type.
func (t ItemType) IsValid() bool {
	for _, valid := range AllItemTypes() {
		if t == valid {
			return true
		}
	}
	return false
}

// String returns the string representation of the ItemType.
func (t ItemType) String() string {
	return string(t)
}

// RegistryItem represents one installable item from registry.yaml.
type RegistryItem struct {
	Name           string   `yaml:"name"`
	Type           ItemType `yaml:"type"`
	Description    string   `yaml:"description"`
	Tags           []string `yaml:"tags"`
	CompatibleWith []string `yaml:"compatible-with"`
	Dependencies   []string `yaml:"dependencies"`
	Version        string   `yaml:"version"`
	Path           string   `yaml:"path"`
	Scope          string   `yaml:"scope"` // "project", "global", or "both"
}

// RegistryIndex is the top-level registry.yaml structure.
type RegistryIndex struct {
	Version string         `yaml:"version"`
	Items   []RegistryItem `yaml:"items"`
}

// ProjectInfo holds detected project metadata from the analyzer.
type ProjectInfo struct {
	RootDir        string
	Languages      []string
	Frameworks     []string
	BuildTools     []string
	HasDocker      bool
	HasCI          bool
	PackageManager string
}

// InstallManifest tracks what claudekit has installed in a project.
// Stored at .claude/.claudekit.yaml.
type InstallManifest struct {
	Version     string          `yaml:"version"`
	InstalledAt string          `yaml:"installed_at"`
	Items       []InstalledItem `yaml:"items"`
}

// InstalledItem records a single installed registry item.
type InstalledItem struct {
	Name        string   `yaml:"name"`
	Type        ItemType `yaml:"type"`
	Version     string   `yaml:"version"`
	InstalledAt string   `yaml:"installed_at"`
	Files       []string `yaml:"files"`
}
