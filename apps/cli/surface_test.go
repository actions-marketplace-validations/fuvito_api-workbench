package main

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var updateSnapshots = flag.Bool("update", false, "rewrite the frozen-surface snapshots under testdata")

const breaksScripts = "this breaks scripts: update the snapshot (go test -update, in apps/cli) only if you mean it, and a removal or rename needs a deprecation first (docs/process/path-to-1.0.md)"

type flagSurface struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand,omitempty"`
	Type      string `json:"type"`
	Default   string `json:"default"`
	Hidden    bool   `json:"hidden,omitempty"`
}

type commandSurface struct {
	Path   string        `json:"path"`
	Hidden bool          `json:"hidden,omitempty"`
	Flags  []flagSurface `json:"flags"`
}

func surfaceOf(root *cobra.Command) []commandSurface {
	var out []commandSurface
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		cs := commandSurface{Path: c.CommandPath(), Hidden: c.Hidden, Flags: []flagSurface{}}
		c.Flags().VisitAll(func(f *pflag.Flag) {
			cs.Flags = append(cs.Flags, flagSurface{f.Name, f.Shorthand, f.Value.Type(), f.DefValue, f.Hidden})
		})
		sort.Slice(cs.Flags, func(i, j int) bool { return cs.Flags[i].Name < cs.Flags[j].Name })
		out = append(out, cs)
		subs := c.Commands()
		sort.Slice(subs, func(i, j int) bool { return subs[i].Name() < subs[j].Name() })
		for _, s := range subs {
			walk(s)
		}
	}
	walk(root)
	return out
}

func compareSnapshot(t *testing.T, path string, live any) {
	t.Helper()
	data, err := json.MarshalIndent(live, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, '\n')
	if *updateSnapshots {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (record it with go test -update, in apps/cli)", err)
	}
	want := lf(raw)
	if want != string(data) {
		t.Errorf("%s differs from the live surface; %s\n%s", path, breaksScripts, lineDiff(want, string(data)))
	}
}

// lf drops the carriage returns that Git for Windows may add when it checks a file out.
func lf(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") }

func lineDiff(want, got string) string {
	w := map[string]int{}
	for _, l := range strings.Split(want, "\n") {
		w[l]++
	}
	g := map[string]int{}
	for _, l := range strings.Split(got, "\n") {
		g[l]++
	}
	var b strings.Builder
	for _, l := range strings.Split(want, "\n") {
		if g[l] == 0 && strings.TrimSpace(l) != "" {
			b.WriteString("- " + l + "\n")
		}
	}
	for _, l := range strings.Split(got, "\n") {
		if w[l] == 0 && strings.TrimSpace(l) != "" {
			b.WriteString("+ " + l + "\n")
		}
	}
	return b.String()
}

// TestSurface freezes every command, flag, flag type and default that a script can use.
func TestSurface(t *testing.T) {
	compareSnapshot(t, filepath.Join("testdata", "surface.json"), surfaceOf(newRootCmd()))
}

// wantExitCodes names, for each row of the exit-code table in reference.md, the codes that
// command returns. The table and this list must agree, so neither drifts.
var wantExitCodes = map[string]string{
	"conform":              "0,1,2",
	"conform --list":       "0,2",
	"run":                  "0,1,2",
	"validate":             "0,1,2",
	"request":              "0,1,2",
	"generate":             "0,2",
	"diff":                 "0,1,2",
	"impact":               "0,1,2",
	"import":               "0,1,2",
	"coverage list, reset": "0,2",
	"coverage quality":     "0,1,2",
	"bundle validate":      "0,1,2",
	"bundle run":           "0,1,2",
	"bundle import":        "0,2",
	"config show, init":    "0,2",
}

func TestExitCodeTableMatchesTheTest(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "cli", "reference.md"))
	if err != nil {
		t.Fatal(err)
	}
	section := lf(doc)
	if i := strings.Index(section, "## Exit codes"); i >= 0 {
		section = section[i:]
	}
	if i := strings.Index(section[3:], "\n## "); i >= 0 {
		section = section[:i+3]
	}
	got := map[string]string{}
	for _, line := range strings.Split(section, "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if len(cells) != 4 {
			continue
		}
		name := strings.ReplaceAll(strings.TrimSpace(cells[0]), "`", "")
		if name == "Command" || strings.HasPrefix(name, "---") {
			continue
		}
		var codes []string
		for i, cell := range cells[1:] {
			if strings.TrimSpace(cell) != "" {
				codes = append(codes, string(rune('0'+i)))
			}
		}
		got[name] = strings.Join(codes, ",")
	}
	for name, want := range wantExitCodes {
		if got[name] != want {
			t.Errorf("exit codes of %q: reference.md has %q, the test has %q; exit codes are a promise to scripts: change the document and the test together, only if you mean it", name, got[name], want)
		}
	}
	for name := range got {
		if _, ok := wantExitCodes[name]; !ok {
			t.Errorf("reference.md has a row %q the exit-code test does not know", name)
		}
	}
}
