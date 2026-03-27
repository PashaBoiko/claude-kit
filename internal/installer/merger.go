package installer

import (
	"encoding/json"
	"fmt"
)

// MergeMCPConfig merges a new MCP server entry into an existing .mcp.json content.
// The newServerName is the key and newServerConfig is the value to add under "mcpServers".
func MergeMCPConfig(existing []byte, newServerName string, newServerConfig json.RawMessage) ([]byte, error) {
	var root map[string]json.RawMessage

	if len(existing) == 0 {
		root = make(map[string]json.RawMessage)
	} else {
		if err := json.Unmarshal(existing, &root); err != nil {
			return nil, fmt.Errorf("failed to parse existing .mcp.json: %w", err)
		}
	}

	var servers map[string]json.RawMessage
	if raw, ok := root["mcpServers"]; ok {
		if err := json.Unmarshal(raw, &servers); err != nil {
			return nil, fmt.Errorf("failed to parse mcpServers: %w", err)
		}
	} else {
		servers = make(map[string]json.RawMessage)
	}

	servers[newServerName] = newServerConfig

	serversBytes, err := json.Marshal(servers)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal mcpServers: %w", err)
	}
	root["mcpServers"] = serversBytes

	result, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal .mcp.json: %w", err)
	}
	return append(result, '\n'), nil
}

// RemoveMCPServer removes a server entry from .mcp.json by name.
func RemoveMCPServer(existing []byte, serverName string) ([]byte, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(existing, &root); err != nil {
		return nil, fmt.Errorf("failed to parse .mcp.json: %w", err)
	}

	var servers map[string]json.RawMessage
	if raw, ok := root["mcpServers"]; ok {
		if err := json.Unmarshal(raw, &servers); err != nil {
			return nil, fmt.Errorf("failed to parse mcpServers: %w", err)
		}
	}

	delete(servers, serverName)

	serversBytes, err := json.Marshal(servers)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal mcpServers: %w", err)
	}
	root["mcpServers"] = serversBytes

	result, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal .mcp.json: %w", err)
	}
	return append(result, '\n'), nil
}

// HookEntry represents a single hook configuration entry.
type HookEntry struct {
	Matcher string          `json:"matcher"`
	Hooks   json.RawMessage `json:"hooks"`
}

// MergeHooks merges new hook entries into existing settings.json content.
// The newHooks map is keyed by event name (e.g., "PreToolUse") with arrays of hook entries.
func MergeHooks(existing []byte, newHooks map[string][]HookEntry) ([]byte, error) {
	var root map[string]json.RawMessage

	if len(existing) == 0 {
		root = make(map[string]json.RawMessage)
	} else {
		if err := json.Unmarshal(existing, &root); err != nil {
			return nil, fmt.Errorf("failed to parse settings.json: %w", err)
		}
	}

	var hooksSection map[string]json.RawMessage
	if raw, ok := root["hooks"]; ok {
		if err := json.Unmarshal(raw, &hooksSection); err != nil {
			return nil, fmt.Errorf("failed to parse hooks section: %w", err)
		}
	} else {
		hooksSection = make(map[string]json.RawMessage)
	}

	for eventName, newEntries := range newHooks {
		var existingEntries []HookEntry
		if raw, ok := hooksSection[eventName]; ok {
			if err := json.Unmarshal(raw, &existingEntries); err != nil {
				return nil, fmt.Errorf("failed to parse hooks.%s: %w", eventName, err)
			}
		}

		// Deduplicate by matcher value
		existingMatchers := make(map[string]bool, len(existingEntries))
		for _, entry := range existingEntries {
			existingMatchers[entry.Matcher] = true
		}

		for _, newEntry := range newEntries {
			if !existingMatchers[newEntry.Matcher] {
				existingEntries = append(existingEntries, newEntry)
			}
		}

		entryBytes, err := json.Marshal(existingEntries)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal hooks.%s: %w", eventName, err)
		}
		hooksSection[eventName] = entryBytes
	}

	hooksSectionBytes, err := json.Marshal(hooksSection)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal hooks: %w", err)
	}
	root["hooks"] = hooksSectionBytes

	result, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal settings.json: %w", err)
	}
	return append(result, '\n'), nil
}

// RemoveHooksByMatcher removes hook entries with matching matcher values from settings.json.
func RemoveHooksByMatcher(existing []byte, matchers []string) ([]byte, error) {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(existing, &root); err != nil {
		return nil, fmt.Errorf("failed to parse settings.json: %w", err)
	}

	var hooksSection map[string]json.RawMessage
	if raw, ok := root["hooks"]; ok {
		if err := json.Unmarshal(raw, &hooksSection); err != nil {
			return nil, fmt.Errorf("failed to parse hooks section: %w", err)
		}
	} else {
		return existing, nil
	}

	matcherSet := make(map[string]bool, len(matchers))
	for _, m := range matchers {
		matcherSet[m] = true
	}

	for eventName, raw := range hooksSection {
		var entries []HookEntry
		if err := json.Unmarshal(raw, &entries); err != nil {
			continue
		}

		filtered := make([]HookEntry, 0, len(entries))
		for _, entry := range entries {
			if !matcherSet[entry.Matcher] {
				filtered = append(filtered, entry)
			}
		}

		entryBytes, err := json.Marshal(filtered)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal hooks.%s: %w", eventName, err)
		}
		hooksSection[eventName] = entryBytes
	}

	hooksSectionBytes, err := json.Marshal(hooksSection)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal hooks: %w", err)
	}
	root["hooks"] = hooksSectionBytes

	result, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal settings.json: %w", err)
	}
	return append(result, '\n'), nil
}
