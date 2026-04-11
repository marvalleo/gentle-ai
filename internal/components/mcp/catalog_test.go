package mcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/internal/model"
)

func TestRegistry_ReturnsAllKnownServers(t *testing.T) {
	reg := Registry()
	if len(reg) == 0 {
		t.Fatal("Registry() returned empty slice")
	}

	ids := make(map[model.MCPServerID]bool)
	for _, def := range reg {
		ids[def.ID] = true
	}

	// Verify known servers are present.
	for _, want := range []model.MCPServerID{
		model.MCPServerContext7,
		model.MCPServerSupabase,
		model.MCPServerFirebase,
		model.MCPServerNotebook,
	} {
		if !ids[want] {
			t.Errorf("Registry() missing server %q", want)
		}
	}
}

func TestRegistry_ReturnsCopy(t *testing.T) {
	reg1 := Registry()
	reg2 := Registry()
	if &reg1[0] == &reg2[0] {
		t.Error("Registry() returned same backing array — should return a copy")
	}
}

func TestResolve_EmptyIDs_ReturnsAlwaysActive(t *testing.T) {
	result := Resolve(nil)
	for _, def := range result {
		if !def.AlwaysActive {
			t.Errorf("Resolve(nil) returned non-AlwaysActive server %q", def.ID)
		}
	}
	if len(result) == 0 {
		t.Error("Resolve(nil) returned empty slice — should have AlwaysActive servers")
	}
}

func TestResolve_ExplicitIDs_FiltersCorrectly(t *testing.T) {
	result := Resolve([]model.MCPServerID{model.MCPServerSupabase})

	ids := make(map[model.MCPServerID]bool)
	for _, def := range result {
		ids[def.ID] = true
	}

	// Must include the requested server.
	if !ids[model.MCPServerSupabase] {
		t.Error("Resolve([supabase]) should include supabase")
	}

	// Must also include AlwaysActive servers.
	if !ids[model.MCPServerContext7] {
		t.Error("Resolve([supabase]) should still include AlwaysActive context7")
	}

	// Must NOT include unrequested non-AlwaysActive servers.
	if ids[model.MCPServerFirebase] {
		t.Error("Resolve([supabase]) should not include firebase")
	}
}

func TestResolve_UnknownID_Skipped(t *testing.T) {
	result := Resolve([]model.MCPServerID{"nonexistent"})

	// Should still return AlwaysActive servers.
	if len(result) == 0 {
		t.Error("Resolve([nonexistent]) should still return AlwaysActive servers")
	}

	for _, def := range result {
		if def.ID == "nonexistent" {
			t.Error("Resolve() should skip unknown IDs")
		}
	}
}

func TestResolve_OverlayFn_NotNil(t *testing.T) {
	for _, def := range Registry() {
		if def.OverlayFn == nil {
			t.Errorf("Server %q has nil OverlayFn", def.ID)
		}
	}
}

func TestOverlayFunctions_ReturnNonEmpty(t *testing.T) {
	agents := []model.AgentID{
		model.AgentClaudeCode,
		model.AgentOpenCode,
		model.AgentVSCodeCopilot,
		model.AgentAntigravity,
	}

	for _, def := range Registry() {
		for _, agent := range agents {
			overlay := def.OverlayFn(agent)
			if len(overlay) == 0 {
				t.Errorf("OverlayFn for server %q, agent %q returned empty", def.ID, agent)
			}
		}
	}
}

func TestDetectProjectMCPs_EmptyDir(t *testing.T) {
	result := DetectProjectMCPs("")
	if result != nil {
		t.Errorf("DetectProjectMCPs(\"\") = %v, want nil", result)
	}
}

func TestDetectProjectMCPs_NoMarkerFiles(t *testing.T) {
	dir := t.TempDir()
	result := DetectProjectMCPs(dir)
	if len(result) != 0 {
		t.Errorf("DetectProjectMCPs(empty dir) = %v, want empty", result)
	}
}

func TestDetectProjectMCPs_DetectsSupabase(t *testing.T) {
	dir := t.TempDir()

	// Create supabase marker directory.
	supabaseDir := filepath.Join(dir, "supabase")
	if err := os.MkdirAll(supabaseDir, 0o755); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(supabaseDir, "config.toml")
	if err := os.WriteFile(configPath, []byte("[api]\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	result := DetectProjectMCPs(dir)

	found := false
	for _, id := range result {
		if id == model.MCPServerSupabase {
			found = true
		}
	}
	if !found {
		t.Errorf("DetectProjectMCPs should detect supabase, got %v", result)
	}
}

func TestDetectProjectMCPs_DetectsFirebase(t *testing.T) {
	dir := t.TempDir()

	// Create firebase marker file.
	if err := os.WriteFile(filepath.Join(dir, "firebase.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	result := DetectProjectMCPs(dir)

	found := false
	for _, id := range result {
		if id == model.MCPServerFirebase {
			found = true
		}
	}
	if !found {
		t.Errorf("DetectProjectMCPs should detect firebase, got %v", result)
	}
}

func TestDetectProjectMCPs_DoesNotIncludeAlwaysActive(t *testing.T) {
	dir := t.TempDir()

	// Create all marker files.
	if err := os.WriteFile(filepath.Join(dir, "firebase.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	result := DetectProjectMCPs(dir)
	for _, id := range result {
		if id == model.MCPServerContext7 {
			t.Error("DetectProjectMCPs should not include AlwaysActive server context7")
		}
	}
}
