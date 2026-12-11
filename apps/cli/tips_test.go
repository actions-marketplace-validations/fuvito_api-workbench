package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// The desktop app shows tips with clrsig commands. Each must be a command this program accepts:
// a tip that teaches a flag that does not exist is worse than no tip.
func TestDesktopTipCommandsAreRealCommands(t *testing.T) {
	data, err := os.ReadFile("../desktop/frontend/src/lib/tips.json")
	if err != nil {
		t.Fatal(err)
	}
	var tips []struct {
		ID       string   `json:"id"`
		Commands []string `json:"commands"`
	}
	if err := json.Unmarshal(data, &tips); err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, tip := range tips {
		for _, line := range tip.Commands {
			if err := checkCommandLine(line); err != "" {
				t.Errorf("tip %s: %q: %s", tip.ID, line, err)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("no command was found, so nothing was checked")
	}
}

// checkCommandLine parses a command as clrsig would, without running it. It returns what is wrong.
func checkCommandLine(line string) string {
	words := strings.Fields(line)
	if len(words) < 2 || words[0] != "clrsig" {
		return "not a clrsig command"
	}
	cmd, rest, err := newRootCmd().Find(words[1:])
	if err != nil {
		return err.Error()
	}
	if !cmd.Runnable() {
		return cmd.CommandPath() + " runs nothing by itself"
	}
	if err := cmd.ParseFlags(rest); err != nil {
		return err.Error()
	}
	if err := cmd.ValidateArgs(cmd.Flags().Args()); err != nil {
		return err.Error()
	}
	if err := cmd.ValidateRequiredFlags(); err != nil {
		return err.Error()
	}
	return ""
}

func TestCheckCommandLine_CatchesWhatATipCouldGetWrong(t *testing.T) {
	for _, line := range []string{
		"clrsig", "clrsig nosuchcommand a.yaml", "clrsig conform openapi.yaml --no-such-flag",
		"clrsig diff only-one.yaml", "clrsig coverage", "other run a.yaml",
	} {
		if checkCommandLine(line) == "" {
			t.Errorf("%q passed", line)
		}
	}
}
