package mcp

import (
	"os"
	"path/filepath"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

// MCPServerDef describes a known MCP server that can be injected into agent configurations.
//
// Project context schema (.gentle-ai/context.yaml):
//
//	mcp_servers:
//	  - context7
//	  - supabase
//	auto_prune_tools: true
//	project_profile: backend  # web | backend | go | minimal
type MCPServerDef struct {
	ID             model.MCPServerID
	Name           string
	AlwaysActive   bool     // true for servers that should always be injected (context7)
	DetectPatterns []string // file glob patterns for auto-detection (e.g., "supabase.toml")
	OverlayFn      func(agentID model.AgentID) []byte // returns agent-specific config overlay
}

// osStat is the function used to check file existence for auto-detection.
// Package-level var for testability.
var osStat = func(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

// registry holds all known MCP server definitions.
// Engram is intentionally excluded — it has its own specialized Inject() in the engram package
// due to binary resolution, TOML config, and instruction file complexity.
var registry = []MCPServerDef{
	{
		ID:           model.MCPServerContext7,
		Name:         "Context7",
		AlwaysActive: true,
		OverlayFn:    context7Overlay,
	},
	{
		ID:             model.MCPServerSupabase,
		Name:           "Supabase",
		DetectPatterns: []string{"supabase/config.toml", "supabase.toml", ".supabase"},
		OverlayFn:      supabaseOverlay,
	},
	{
		ID:             model.MCPServerFirebase,
		Name:           "Firebase",
		DetectPatterns: []string{"firebase.json", ".firebaserc"},
		OverlayFn:      firebaseOverlay,
	},
	{
		ID:           model.MCPServerNotebook,
		Name:         "NotebookLM",
		OverlayFn:    notebookOverlay,
	},
}

// Registry returns a copy of all known MCP server definitions.
func Registry() []MCPServerDef {
	result := make([]MCPServerDef, len(registry))
	copy(result, registry)
	return result
}

// Resolve filters the registry to only include the requested server IDs.
// Unknown IDs are silently skipped. If ids is empty, returns only AlwaysActive servers.
func Resolve(ids []model.MCPServerID) []MCPServerDef {
	if len(ids) == 0 {
		return alwaysActive()
	}

	wanted := make(map[model.MCPServerID]bool, len(ids))
	for _, id := range ids {
		wanted[id] = true
	}

	// Always include AlwaysActive servers regardless of the explicit list.
	result := make([]MCPServerDef, 0, len(ids))
	for _, def := range registry {
		if wanted[def.ID] || def.AlwaysActive {
			result = append(result, def)
		}
	}
	return result
}

// alwaysActive returns servers with AlwaysActive=true.
func alwaysActive() []MCPServerDef {
	result := make([]MCPServerDef, 0, 2)
	for _, def := range registry {
		if def.AlwaysActive {
			result = append(result, def)
		}
	}
	return result
}

// DetectProjectMCPs scans the workspace directory for marker files and returns
// the IDs of MCP servers whose DetectPatterns match. Always-active servers are
// NOT included — use Resolve() to combine detected servers with always-active ones.
func DetectProjectMCPs(workspaceDir string) []model.MCPServerID {
	if workspaceDir == "" {
		return nil
	}

	var detected []model.MCPServerID
	for _, def := range registry {
		if def.AlwaysActive || len(def.DetectPatterns) == 0 {
			continue
		}
		for _, pattern := range def.DetectPatterns {
			path := filepath.Join(workspaceDir, pattern)
			if _, err := osStat(path); err == nil {
				detected = append(detected, def.ID)
				break // One match is enough for this server.
			}
		}
	}
	return detected
}

// context7Overlay delegates to the existing overlay functions based on agent ID.
func context7Overlay(agentID model.AgentID) []byte {
	switch agentID {
	case model.AgentOpenCode:
		return OpenCodeContext7OverlayJSON()
	case model.AgentVSCodeCopilot:
		return VSCodeContext7OverlayJSON()
	case model.AgentAntigravity:
		return AntigravityContext7OverlayJSON()
	default:
		return DefaultContext7OverlayJSON()
	}
}

// supabaseOverlay returns the Supabase MCP server config for each agent.
func supabaseOverlay(agentID model.AgentID) []byte {
	switch agentID {
	case model.AgentOpenCode:
		return []byte("{\n  \"mcp\": {\n    \"supabase\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"@supabase/mcp-server-supabase@latest\"],\n      \"type\": \"local\"\n    }\n  }\n}\n")
	case model.AgentVSCodeCopilot:
		return []byte("{\n  \"servers\": {\n    \"supabase\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"@supabase/mcp-server-supabase@latest\"]\n    }\n  }\n}\n")
	default:
		return []byte("{\n  \"mcpServers\": {\n    \"supabase\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"@supabase/mcp-server-supabase@latest\"]\n    }\n  }\n}\n")
	}
}

// firebaseOverlay returns the Firebase MCP server config for each agent.
func firebaseOverlay(agentID model.AgentID) []byte {
	switch agentID {
	case model.AgentOpenCode:
		return []byte("{\n  \"mcp\": {\n    \"firebase\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"firebase-mcp-server\"],\n      \"type\": \"local\"\n    }\n  }\n}\n")
	case model.AgentVSCodeCopilot:
		return []byte("{\n  \"servers\": {\n    \"firebase\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"firebase-mcp-server\"]\n    }\n  }\n}\n")
	default:
		return []byte("{\n  \"mcpServers\": {\n    \"firebase\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"firebase-mcp-server\"]\n    }\n  }\n}\n")
	}
}

// notebookOverlay returns the NotebookLM MCP server config for each agent.
func notebookOverlay(agentID model.AgentID) []byte {
	switch agentID {
	case model.AgentOpenCode:
		return []byte("{\n  \"mcp\": {\n    \"notebooklm\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"notebooklm-mcp\"],\n      \"type\": \"local\"\n    }\n  }\n}\n")
	case model.AgentVSCodeCopilot:
		return []byte("{\n  \"servers\": {\n    \"notebooklm\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"notebooklm-mcp\"]\n    }\n  }\n}\n")
	default:
		return []byte("{\n  \"mcpServers\": {\n    \"notebooklm\": {\n      \"command\": \"npx\",\n      \"args\": [\"-y\", \"notebooklm-mcp\"]\n    }\n  }\n}\n")
	}
}
