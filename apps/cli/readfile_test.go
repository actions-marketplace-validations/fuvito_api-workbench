package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadNamedFile_SaysInItsOwnWordsThatAFileIsNotThere(t *testing.T) {
	dir := t.TempDir()
	_, err := readNamedFile("scenario file", filepath.Join(dir, "nofile.yaml"))
	if err == nil || !strings.HasPrefix(err.Error(), "scenario file not found: ") || !strings.HasSuffix(err.Error(), "nofile.yaml") {
		t.Fatalf("want %q, got %v", "scenario file not found: …nofile.yaml", err)
	}
	if strings.Contains(err.Error(), "cannot find") || strings.Contains(err.Error(), "no such file") {
		t.Errorf("the operating system's text must not reach the user: %v", err)
	}

	// Something else that stops a read keeps its reason: a folder cannot be read as a file.
	if _, err := readNamedFile("scenario file", dir); err == nil || !strings.HasPrefix(err.Error(), "reading scenario file: ") {
		t.Errorf("a folder: want %q, got %v", "reading scenario file: …", err)
	}

	path := filepath.Join(dir, "ok.yaml")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if data, err := readNamedFile("scenario file", path); err != nil || string(data) != "x" {
		t.Errorf("a file that is there is read as it is: %q, %v", data, err)
	}
}

// What a person sees when the path is wrong, for each command that takes a file.
func TestCommandsNameTheMissingFileInTheirOwnWords(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nofile.yaml")
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"run", missing}, "scenario file not found: "},
		{[]string{"request", missing}, "request file not found: "},
		{[]string{"bundle", "validate", missing}, "bundle file not found: "},
		{[]string{"import", "postman", missing}, "export file not found: "},
		{[]string{"diff", missing, missing}, "spec file not found: "},
		{[]string{"generate", missing}, "spec file not found: "},
	}
	for _, c := range cases {
		root := newRootCmd()
		root.SetArgs(c.args)
		root.SetOut(&bytes.Buffer{})
		root.SetErr(&bytes.Buffer{})
		err := root.Execute()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("clrsig %s: want an error with %q, got %v", strings.Join(c.args[:len(c.args)-1], " "), c.want, err)
		}
	}
}
