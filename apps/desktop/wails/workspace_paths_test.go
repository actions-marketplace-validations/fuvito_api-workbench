package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// One folder written with either separator is one recent workspace, shown in the system's own style.
func TestRecentWorkspacePathsUseOneSpelling(t *testing.T) {
	isolateHome(t)
	dir := t.TempDir()
	slashed := filepath.ToSlash(dir) + "/"
	env := filepath.Join("environments", "local.yaml")
	saveConfig(workspaceConfig{
		RecentWorkspaces: []string{slashed, dir},
		WorkspaceEnvs:    map[string]string{slashed: env},
	})

	ws := NewWorkspaceService()
	if got := ws.GetRecentWorkspaces(); len(got) != 1 || got[0] != dir {
		t.Fatalf("saved list: %q, want only %q", got, dir)
	}
	if ws.workspaceEnvs[dir] != env {
		t.Errorf("remembered environment was lost: %v", ws.workspaceEnvs)
	}

	opened, err := ws.OpenWorkspaceByPath(slashed)
	if err != nil {
		t.Fatal(err)
	}
	if got := ws.GetRecentWorkspaces(); opened != dir || len(got) != 1 || strings.HasSuffix(got[0], "/") {
		t.Errorf("opened %q, listed %q, want %q once", opened, got, dir)
	}
}
