package main

import (
	"context"
	"fmt"
	"github.com/fuvito/api-workbench/packages/core/importer"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ImportedRequestIO is the Wails-serializable summary of one imported request.
type ImportedRequestIO struct {
	OperationID string   `json:"operationId"`
	Summary     string   `json:"summary"`
	Method      string   `json:"method"`
	URL         string   `json:"url"`
	SavedPath   string   `json:"savedPath"`
	Tags        []string `json:"tags,omitempty"`
}

// ImportResult is returned from ImportOpenAPISpec.
type ImportResult struct {
	SpecTitle   string              `json:"specTitle"`
	SpecVersion string              `json:"specVersion"`
	Imported    []ImportedRequestIO `json:"imported"`
	Error       string              `json:"error,omitempty"`
}

// OpenAPIService handles OpenAPI spec import from the desktop application.
type OpenAPIService struct {
	ctx       context.Context
	workspace *WorkspaceService
}

func NewOpenAPIService(ws *WorkspaceService) *OpenAPIService {
	return &OpenAPIService{workspace: ws}
}

func (s *OpenAPIService) setContext(ctx context.Context) {
	s.ctx = ctx
}

// ImportOpenAPISpec opens a file dialog, parses the selected spec, generates
// request files in the workspace, and returns a summary.
func (s *OpenAPIService) ImportOpenAPISpec(baseURL string) ImportResult {
	path, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{
		Title: "Select OpenAPI Specification",
		Filters: []runtime.FileFilter{
			{DisplayName: "OpenAPI Spec (*.yaml, *.yml, *.json)", Pattern: "*.yaml;*.yml;*.json"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return ImportResult{} // cancelled — no error
	}

	return s.importFromPath(path, baseURL)
}

// ImportOpenAPISpecFromPath imports a spec from an absolute file path.
// Used for testing and CLI-adjacent workflows.
func (s *OpenAPIService) ImportOpenAPISpecFromPath(path, baseURL string) ImportResult {
	return s.importFromPath(path, baseURL)
}

// ImportOpenAPISpecFromURL fetches an OpenAPI spec from a URL and imports it.
func (s *OpenAPIService) ImportOpenAPISpecFromURL(url, baseURL string) ImportResult {
	if url == "" {
		return ImportResult{Error: "URL is required"}
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return ImportResult{Error: fmt.Sprintf("fetching URL: %v", err)}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ImportResult{Error: fmt.Sprintf("server returned %d", resp.StatusCode)}
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return ImportResult{Error: fmt.Sprintf("reading response: %v", err)}
	}
	format := "yaml"
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "json") || strings.HasSuffix(strings.ToLower(url), ".json") {
		format = "json"
	}
	return s.importFromBytes(data, format, baseURL)
}

func (s *OpenAPIService) importFromPath(path, baseURL string) ImportResult {
	data, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{Error: fmt.Sprintf("reading file: %v", err)}
	}

	format := strings.TrimPrefix(filepath.Ext(path), ".")
	return s.importFromBytes(data, format, baseURL)
}

func (s *OpenAPIService) importFromBytes(data []byte, format, baseURL string) ImportResult {
	var title, version string
	var reqs []openapi.GeneratedRequest

	if openapi.IsSwagger2(data) {
		var err error
		title, version, reqs, err = openapi.ParseSwagger2Bytes(data, format, baseURL)
		if err != nil {
			return ImportResult{Error: fmt.Sprintf("parsing Swagger 2.0 spec: %v", err)}
		}
	} else {
		spec, err := openapi.ParseBytes(data, format)
		if err != nil {
			return ImportResult{Error: fmt.Sprintf("parsing spec: %v", err)}
		}
		title, version = spec.Info()
		reqs, err = openapi.GenerateRequests(spec, baseURL)
		if err != nil {
			return ImportResult{Error: fmt.Sprintf("generating requests: %v", err)}
		}
	}

	return s.saveGeneratedRequests(title, version, reqs)
}

func (s *OpenAPIService) saveGeneratedRequests(title, version string, reqs []openapi.GeneratedRequest) ImportResult {
	wsPath := s.workspace.workspacePath
	if wsPath == "" {
		return ImportResult{Error: "no workspace open — open or create a workspace first"}
	}

	result := ImportResult{SpecTitle: title, SpecVersion: version}

	for _, gr := range reqs {
		yamlData, err := serialization.WriteRequest(gr.Request, "yaml")
		if err != nil {
			continue
		}

		stem := importer.RequestStem(title, gr.Tags, string(gr.Request.Method), gr.Path, gr.OperationID, gr.Request.Title)
		savePath := filepath.Join(wsPath, filepath.FromSlash(stem)+".yaml")
		if err := os.MkdirAll(filepath.Dir(savePath), 0755); err != nil {
			return ImportResult{Error: fmt.Sprintf("creating import directory: %v", err)}
		}
		if _, err := os.Stat(savePath); err == nil {
			savePath = findNonConflictingPath(savePath)
		}

		if err := atomicWrite(savePath, yamlData); err != nil {
			continue
		}

		result.Imported = append(result.Imported, ImportedRequestIO{
			OperationID: gr.OperationID,
			Summary:     gr.Summary,
			Method:      string(gr.Request.Method),
			URL:         gr.Request.URL,
			SavedPath:   savePath,
			Tags:        gr.Tags,
		})
	}

	return result
}

func sanitizeDirName(s string) string { return importer.SanitizeDirName(s) }

func sanitizeFilename(s string) string { return importer.SanitizeFilename(s) }
