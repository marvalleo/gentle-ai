package mcp

import (
	"fmt"
	"os"

	"github.com/gentleman-programming/gentle-ai/internal/agents"
	"github.com/gentleman-programming/gentle-ai/internal/components/filemerge"
	"github.com/gentleman-programming/gentle-ai/internal/model"
)

type InjectionResult struct {
	Changed bool
	Files   []string
}

// Inject is the backward-compatible entry point that injects only Context7.
// New code should use InjectAll with a resolved catalog instead.
func Inject(homeDir string, adapter agents.Adapter) (InjectionResult, error) {
	return InjectAll(homeDir, adapter, Resolve(nil))
}

// InjectServers injects the specified MCP servers for the given adapter.
// This is the preferred entry point when the caller has a list of server IDs.
func InjectServers(homeDir string, adapter agents.Adapter, serverIDs []model.MCPServerID) (InjectionResult, error) {
	return InjectAll(homeDir, adapter, Resolve(serverIDs))
}

// InjectAll is the catalog-driven injection function. It iterates over the
// given server definitions and injects each one using the adapter's strategy.
// TOML-based agents (Codex) are skipped — they receive MCP config through
// their system prompt, not via MCP config files.
func InjectAll(homeDir string, adapter agents.Adapter, servers []MCPServerDef) (InjectionResult, error) {
	if !adapter.SupportsMCP() {
		return InjectionResult{}, nil
	}

	if adapter.MCPStrategy() == model.StrategyTOMLFile {
		// TOML-based agents (Codex) don't support MCP server injection via config files.
		return InjectionResult{}, nil
	}

	allFiles := make([]string, 0, len(servers))
	anyChanged := false

	for _, server := range servers {
		result, err := injectServer(homeDir, adapter, server)
		if err != nil {
			return InjectionResult{}, fmt.Errorf("inject MCP server %q for agent %q: %w", server.ID, adapter.Agent(), err)
		}
		anyChanged = anyChanged || result.Changed
		allFiles = append(allFiles, result.Files...)
	}

	return InjectionResult{Changed: anyChanged, Files: allFiles}, nil
}

// injectServer injects a single MCP server using the adapter's strategy.
func injectServer(homeDir string, adapter agents.Adapter, server MCPServerDef) (InjectionResult, error) {
	overlay := server.OverlayFn(adapter.Agent())

	switch adapter.MCPStrategy() {
	case model.StrategySeparateMCPFiles:
		return injectSeparateFile(homeDir, adapter, string(server.ID), overlay)
	case model.StrategyMergeIntoSettings:
		return injectMergeIntoSettings(homeDir, adapter, overlay)
	case model.StrategyMCPConfigFile:
		return injectMCPConfigFile(homeDir, adapter, string(server.ID), overlay)
	default:
		return InjectionResult{}, fmt.Errorf("mcp injector does not support MCP strategy %d for agent %q", adapter.MCPStrategy(), adapter.Agent())
	}
}

// injectSeparateFile writes a standalone JSON file per MCP server (Claude Code pattern).
func injectSeparateFile(homeDir string, adapter agents.Adapter, serverName string, overlay []byte) (InjectionResult, error) {
	path := adapter.MCPConfigPath(homeDir, serverName)
	writeResult, err := filemerge.WriteFileAtomic(path, overlay, 0o644)
	if err != nil {
		return InjectionResult{}, err
	}

	return InjectionResult{Changed: writeResult.Changed, Files: []string{path}}, nil
}

// injectMergeIntoSettings merges MCP servers into a config file (OpenCode opencode.json, Gemini settings.json).
func injectMergeIntoSettings(homeDir string, adapter agents.Adapter, overlay []byte) (InjectionResult, error) {
	settingsPath := adapter.SettingsPath(homeDir)
	if settingsPath == "" {
		return InjectionResult{}, nil
	}

	settingsWrite, err := mergeJSONFile(settingsPath, overlay)
	if err != nil {
		return InjectionResult{}, err
	}

	return InjectionResult{Changed: settingsWrite.Changed, Files: []string{settingsPath}}, nil
}

// injectMCPConfigFile writes to a dedicated mcp.json config file (Cursor pattern).
func injectMCPConfigFile(homeDir string, adapter agents.Adapter, serverName string, overlay []byte) (InjectionResult, error) {
	path := adapter.MCPConfigPath(homeDir, serverName)
	if path == "" {
		return InjectionResult{}, nil
	}

	// For mcp.json pattern, merge the server config as a named entry.
	settingsWrite, err := mergeJSONFile(path, overlay)
	if err != nil {
		return InjectionResult{}, err
	}

	return InjectionResult{Changed: settingsWrite.Changed, Files: []string{path}}, nil
}

func mergeJSONFile(path string, overlay []byte) (filemerge.WriteResult, error) {
	baseJSON, err := osReadFile(path)
	if err != nil {
		return filemerge.WriteResult{}, err
	}

	merged, err := filemerge.MergeJSONObjects(baseJSON, overlay)
	if err != nil {
		return filemerge.WriteResult{}, err
	}

	return filemerge.WriteFileAtomic(path, merged, 0o644)
}

var osReadFile = func(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read json file %q: %w", path, err)
	}

	return content, nil
}

