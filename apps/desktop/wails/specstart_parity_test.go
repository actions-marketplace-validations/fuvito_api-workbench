package main

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Desktop and CLI make the same files from the same spec.
func TestStartFromASpecAndInitSmokeMakeTheSameFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the CLI")
	}
	spec, err := filepath.Abs("help/demo-openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cli := filepath.Join(t.TempDir(), "clrsig.exe")
	build := exec.Command("go", "build", "-o", cli, ".")
	build.Dir = filepath.Join("..", "..", "cli")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	fromCLI := filepath.Join(t.TempDir(), "cli")
	if out, err := exec.Command(cli, "init", fromCLI, "--smoke", "--spec", spec, "--base-url", "http://localhost:8080").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	isolateHome(t)
	fromApp := filepath.Join(t.TempDir(), "app")
	made := NewSpecStartService(NewWorkspaceService()).Create(SpecStartInputIO{Source: spec, Folder: fromApp, Server: "http://localhost:8080", Smoke: true})
	if made.Error != "" || made.SmokeSteps == 0 || len(made.Scenarios) == 0 || len(made.LeftOut) == 0 {
		t.Fatalf("%+v", made)
	}
	files := func(root string) map[string]string {
		out := map[string]string{}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			rel, _ := filepath.Rel(root, path)
			out[filepath.ToSlash(rel)] = string(data)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	app, command := files(fromApp), files(fromCLI)
	if len(app) != len(command) {
		t.Errorf("the app made %d files, the CLI %d", len(app), len(command))
	}
	for name, content := range app {
		if command[name] != content {
			t.Errorf("%s differs", name)
		}
	}
}
