package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const contractWorkspacePrefix = "clrsig-contract-"

//go:embed all:contract_workspace
var contractWorkspaceFS embed.FS

// ContractServerService runs the Contract Validation Server and opens its temporary workspace.
type ContractServerService struct {
	mu            sync.Mutex
	ws            *WorkspaceService
	server        *http.Server
	port          int
	tempDir       string
	prevWorkspace string
	prevEnvPath   string
}

func NewContractServerService(ws *WorkspaceService) *ContractServerService {
	return &ContractServerService{ws: ws}
}

// ContractServerResult is returned to the frontend by OpenWorkspace.
type ContractServerResult struct {
	Port          int    `json:"port"`
	WorkspacePath string `json:"workspacePath,omitempty"`
	Error         string `json:"error,omitempty"`
}

// OpenWorkspace starts the server and opens a temporary workspace with its scenarios, requests and
// the environments "before" and "after". Stop removes it and reopens the previous workspace.
func (c *ContractServerService) OpenWorkspace() ContractServerResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tempDir != "" {
		return ContractServerResult{Port: c.port, WorkspacePath: c.tempDir}
	}
	if c.ws != nil && isTempWorkspace(c.ws.workspacePath) {
		return ContractServerResult{Error: "stop the other dev server first: its workspace is open"}
	}
	port, err := choosePort(0, 8140, "")
	if err != nil {
		return ContractServerResult{Error: err.Error()}
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		return ContractServerResult{Error: "could not bind port: " + err.Error()}
	}
	dir, err := os.MkdirTemp("", contractWorkspacePrefix+"*")
	if err == nil {
		claimTempWorkspace(dir)
		err = writeContractWorkspace(dir, port)
	}
	if err != nil {
		ln.Close()
		if dir != "" {
			os.RemoveAll(dir)
		}
		return ContractServerResult{Error: "could not create the workspace: " + err.Error()}
	}
	srv := &http.Server{Handler: newContractMux(), ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second}
	go srv.Serve(ln) //nolint:errcheck
	c.server, c.port, c.tempDir = srv, port, dir
	if c.ws != nil {
		c.prevWorkspace, c.prevEnvPath = c.ws.workspacePath, c.ws.activeEnvPath
		c.ws.openWorkspaceDirect(dir)
		path := filepath.Join(dir, "environments", "before.yaml")
		if env, err := c.ws.loadEnvFile(path); err == nil {
			c.ws.activeEnvPath, c.ws.activeEnv, c.ws.activeEnvSource = path, env, envSourceTemporary
		}
	}
	return ContractServerResult{Port: port, WorkspacePath: dir}
}

// Stop shuts the server down, removes its workspace and reopens the previous one.
func (c *ContractServerService) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		c.server.Shutdown(ctx) //nolint:errcheck
		c.server, c.port = nil, 0
	}
	if c.tempDir == "" {
		return
	}
	os.RemoveAll(c.tempDir)
	c.tempDir = ""
	if c.ws == nil {
		return
	}
	c.ws.workspacePath = c.prevWorkspace
	c.ws.activeEnvPath = c.prevEnvPath
	c.ws.activeEnv = nil
	if c.prevEnvPath != "" {
		if env, err := c.ws.loadEnvFile(c.prevEnvPath); err == nil {
			c.ws.activeEnv = env
		}
	}
	c.ws.syncTitle()
	c.prevWorkspace, c.prevEnvPath = "", ""
}

// writeContractWorkspace copies the embedded workspace to dir, with the server's port in it.
func writeContractWorkspace(dir string, port int) error {
	err := fs.WalkDir(contractWorkspaceFS, "contract_workspace", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(path, "contract_workspace")))
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := contractWorkspaceFS.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, []byte(strings.ReplaceAll(string(data), "CONTRACT_PORT", strconv.Itoa(port))), 0o644)
	})
	if err != nil {
		return err
	}
	// written here, not kept in contract_workspace: in the repository it would keep the environment
	// files themselves out of Git
	return os.WriteFile(filepath.Join(dir, "environments", ".gitignore"), []byte("*\n"), 0o644)
}
