package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/startspec"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const maxSpecBytes = 10 << 20

// SpecStartService is "Start from a spec": a workspace made from an OpenAPI spec. What is made is decided in
// the core (startspec); this reads the spec the user named and shows the outcome.
type SpecStartService struct {
	ctx context.Context
	ws  *WorkspaceService
}

func NewSpecStartService(ws *WorkspaceService) *SpecStartService {
	return &SpecStartService{ws: ws}
}

func (s *SpecStartService) setContext(ctx context.Context) { s.ctx = ctx }

// SpecStartInfoIO is what a spec holds, shown before anything is made.
type SpecStartInfoIO struct {
	Title      string   `json:"title"`
	Version    string   `json:"version"`
	Operations int      `json:"operations"`
	Reads      int      `json:"reads"`
	Servers    []string `json:"servers"`
	Error      string   `json:"error,omitempty"`
}

// SpecStartInputIO is what the user chose.
type SpecStartInputIO struct {
	// Source is a file path or an http(s) address of the spec.
	Source string `json:"source"`
	Folder string `json:"folder"`
	Server string `json:"server"`
}

// SpecStartNeededIO is a value the requests take that the new environment does not have yet.
type SpecStartNeededIO struct {
	Name   string   `json:"name"`
	Secret bool     `json:"secret"`
	UsedBy []string `json:"usedBy"`
}

// SpecStartResultIO is what would be made, or what was made.
type SpecStartResultIO struct {
	Folder   string              `json:"folder"`
	Spec     string              `json:"spec"`
	Requests int                 `json:"requests"`
	Created  []string            `json:"created"`
	Kept     []string            `json:"kept"`
	Needed   []SpecStartNeededIO `json:"needed"`
	Error    string              `json:"error,omitempty"`
}

// PickSpecFile opens a file dialog; empty when cancelled.
func (s *SpecStartService) PickSpecFile() (string, error) {
	return runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{
		Title: "Select OpenAPI Specification",
		Filters: []runtime.FileFilter{
			{DisplayName: "OpenAPI Spec (*.yaml, *.yml, *.json)", Pattern: "*.yaml;*.yml;*.json"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
}

// PickFolder opens a folder dialog; empty when cancelled.
func (s *SpecStartService) PickFolder() (string, error) {
	return runtime.OpenDirectoryDialog(s.ctx, runtime.OpenDialogOptions{Title: "Folder for the new workspace", CanCreateDirectories: true})
}

// Inspect reads the spec and says what it holds.
func (s *SpecStartService) Inspect(source string) SpecStartInfoIO {
	out := SpecStartInfoIO{Servers: []string{}}
	src, err := readSpecSource(source)
	if err == nil {
		var info startspec.Info
		if info, err = startspec.Inspect(src); err == nil {
			out.Title, out.Version, out.Operations, out.Reads = info.Title, info.Version, info.Operations, info.Reads
			out.Servers = append(out.Servers, info.Servers...)
		}
	}
	if err != nil {
		out.Error = err.Error()
	}
	return out
}

// Preview says what Create would make and keep. It writes nothing.
func (s *SpecStartService) Preview(input SpecStartInputIO) SpecStartResultIO {
	return s.run(input, true)
}

// Create makes the workspace. A file that is there already is kept. The local environment becomes the one
// the app uses when the folder is opened, unless the folder has a remembered choice.
func (s *SpecStartService) Create(input SpecStartInputIO) SpecStartResultIO {
	out := s.run(input, false)
	if out.Error != "" || s.ws == nil || isTempWorkspace(out.Folder) {
		return out
	}
	if _, chosen := s.ws.workspaceEnvs[out.Folder]; !chosen {
		if s.ws.workspaceEnvs == nil {
			s.ws.workspaceEnvs = map[string]string{}
		}
		s.ws.workspaceEnvs[out.Folder] = filepath.Join("environments", "local.yaml")
		s.ws.persistConfig()
	}
	return out
}

func (s *SpecStartService) run(input SpecStartInputIO, dryRun bool) SpecStartResultIO {
	out := SpecStartResultIO{Created: []string{}, Kept: []string{}, Needed: []SpecStartNeededIO{}}
	fail := func(err error) SpecStartResultIO {
		out.Error = err.Error()
		return out
	}
	folder := strings.TrimSpace(input.Folder)
	if folder != "" {
		folder = filepath.Clean(folder)
	}
	out.Folder = folder
	if info, err := os.Stat(folder); folder != "" && err == nil && !info.IsDir() {
		return fail(fmt.Errorf("%s is a file, not a folder", folder))
	}
	src, err := readSpecSource(input.Source)
	if err != nil {
		return fail(err)
	}
	plan, err := startspec.Build(src, input.Server)
	if err != nil {
		return fail(err)
	}
	made, err := startspec.Apply(folder, plan, dryRun)
	out.Spec, out.Requests = plan.Spec, plan.Requests
	out.Created = append(out.Created, made.Created...)
	out.Kept = append(out.Kept, made.Kept...)
	for _, v := range plan.Needed {
		out.Needed = append(out.Needed, SpecStartNeededIO{Name: v.Name, Secret: v.Secret, UsedBy: append([]string{}, v.UsedBy...)})
	}
	if err != nil {
		return fail(err)
	}
	return out
}

// readSpecSource reads the spec from the file or address the user gave.
func readSpecSource(source string) (startspec.Source, error) {
	source = strings.TrimSpace(source)
	if source == "" {
		return startspec.Source{}, errors.New("choose a spec file or give its address")
	}
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		client := &http.Client{Timeout: 30 * time.Second}
		resp, err := client.Get(source)
		if err != nil {
			return startspec.Source{}, fmt.Errorf("the spec could not be fetched: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return startspec.Source{}, fmt.Errorf("the spec could not be fetched: the server answered %d", resp.StatusCode)
		}
		data, err := readLimited(resp.Body)
		if err != nil {
			return startspec.Source{}, err
		}
		format := "yaml"
		if strings.Contains(resp.Header.Get("Content-Type"), "json") || strings.HasSuffix(strings.ToLower(source), ".json") {
			format = "json"
		}
		return startspec.Source{Data: data, Format: format, URL: source}, nil
	}
	f, err := os.Open(source)
	if errors.Is(err, fs.ErrNotExist) {
		return startspec.Source{}, fmt.Errorf("spec file not found: %s", source)
	}
	if err != nil {
		return startspec.Source{}, fmt.Errorf("the spec file cannot be read: %w", err)
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return startspec.Source{}, fmt.Errorf("%s is not a file", source)
	}
	data, err := readLimited(f)
	if err != nil {
		return startspec.Source{}, err
	}
	format := "yaml"
	if strings.EqualFold(filepath.Ext(source), ".json") {
		format = "json"
	}
	return startspec.Source{Data: data, Format: format, Path: source}, nil
}

func readLimited(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxSpecBytes+1))
	if err != nil {
		return nil, fmt.Errorf("the spec could not be read: %w", err)
	}
	if len(data) > maxSpecBytes {
		return nil, fmt.Errorf("the spec is larger than %d MB", maxSpecBytes>>20)
	}
	return data, nil
}
