package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// GitHub's published spec is about 15 MB: the lists left it out without a word, and Start from a
// spec refused it (CS-SPEC-010).
func TestLargeSpecsAreListedAndRead(t *testing.T) {
	root := t.TempDir()
	head := "openapi: 3.0.3\ninfo: {title: big, version: '1'}\npaths:\n  /a: {get: {responses: {'200': {description: ok}}}}\n#"
	large := filepath.Join(root, "specs", "large.yaml")
	if err := os.MkdirAll(filepath.Dir(large), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(large, []byte(head+strings.Repeat("x", 11<<20)), 0o600); err != nil {
		t.Fatal(err)
	}
	huge := filepath.Join(root, "specs", "huge.yaml")
	if err := os.WriteFile(huge, []byte(head), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(huge, 64<<20+1); err != nil {
		t.Fatal(err)
	}
	// a large file that is no spec is not worth a word
	other := filepath.Join(root, "specs", "data.json")
	if err := os.WriteFile(other, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(other, 64<<20+1); err != nil {
		t.Fatal(err)
	}

	ws := NewWorkspaceService()
	ws.workspacePath = root
	ctx := NewConformanceService(ws, nil).GetConformContext()
	if len(ctx.Specs) != 1 || ctx.Specs[0].Label != "specs/large.yaml" {
		t.Errorf("listed: %+v", ctx.Specs)
	}
	if len(ctx.SpecsTooLarge) != 1 || ctx.SpecsTooLarge[0] != "specs/huge.yaml" {
		t.Errorf("left out: %q", ctx.SpecsTooLarge)
	}
	if info := NewSpecStartService(ws).Inspect(large); info.Error != "" || info.Operations != 1 {
		t.Errorf("start from a spec: %+v", info)
	}
}
