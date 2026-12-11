package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/application"
	"github.com/fuvito/api-workbench/packages/core/checks"
	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/coverage"
	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/projectconfig"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scenario"
	"github.com/fuvito/api-workbench/packages/core/serialization"
	"github.com/spf13/cobra"
)

func mcpCmd() *cobra.Command {
	var allowWrites bool
	var rootFlag string
	var allowHosts, allowEnv []string
	cmd := &cobra.Command{
		Use:   "mcp",
		Short: "Start an MCP tool server over stdio",
		Long: `Start a Model Context Protocol (MCP) server over stdio. AI agents (Claude
Desktop, Cursor, etc.) can call clrsig tools — conform, run_scenario, diff,
and coverage — without leaving their workflow.

The conform and run_scenario tools are read-only: only GET and HEAD are sent. conform skips the
other operations; run_scenario runs nothing at all when a step uses another method. To allow
writes, start the server with --allow-writes; the agent must then also ask for it on the call
(allowWrites: true). A project file with conform.readOnly: true (the one found from this folder
or --config, or the one beside the scenario or the spec) still forbids writes; --no-config ignores
project files. A multipart file field may attach a file only from the folder the server started in
or the folder of --config, and from no folder as broad as your home folder. This does not make an
agent safe: a GET can change data, or carry a secret or a file from those folders to any address.

Every file a tool is given (scenario, envFile, specFile, spec, baseSpec, revisionSpec, a request
file named by a step, the coverage workspace) must lie inside one folder: the folder the server
starts in, or the one --root names. A path that leads outside it, by "..", an absolute path or a
link, reads nothing. A server started in a home folder, a folder that contains it, or the top of a
drive refuses to start unless --root names the folder. Only the person who starts the server can
set --root: an agent cannot widen it.

Requests, redirects and spec downloads connect only to this machine (localhost, 127.0.0.0/8, ::1) and
to the hosts named with --allow-host, without a proxy. ${NAME} in an environment file reads only the
process variables named with --allow-env; any other counts as not available, and the request that
uses it is not sent.

Connect via stdio transport (newline-delimited JSON-RPC 2.0).`,
		RunE: func(cmd *cobra.Command, args []string) error {
			srv, err := newMCPServer(cmd, mcpOptions{allowWrites: allowWrites, root: rootFlag, hosts: allowHosts, env: allowEnv}, os.Stdin, os.Stdout)
			if err != nil {
				return err
			}
			return srv.serve()
		},
	}
	cmd.Flags().BoolVar(&allowWrites, "allow-writes", false, "Let conform and run_scenario send POST, PUT, PATCH, DELETE and other writes when a call asks for it")
	cmd.Flags().StringVar(&rootFlag, "root", "", "The one folder the tools may read files from (default: the folder the server starts in; refused if that is a home folder or the top of a drive)")
	cmd.Flags().StringArrayVar(&allowHosts, "allow-host", nil, "A host or host:port the tools may connect to besides this machine (repeatable; no wildcards)")
	cmd.Flags().StringArrayVar(&allowEnv, "allow-env", nil, "A process variable that ${NAME} in an environment file may read (repeatable; none by default)")
	return cmd
}

// mcpOptions is what the person who starts the server chose. An agent cannot change any of it.
type mcpOptions struct {
	allowWrites bool
	root        string
	hosts, env  []string
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// newMCPServer builds the server with its limits, which are always set. The root is the folder named by
// --root, or else the folder the server starts in, which must not be as broad as a home folder.
func newMCPServer(cmd *cobra.Command, opts mcpOptions, in io.Reader, out io.Writer) (*mcpServer, error) {
	hosts, err := executor.NewDestinations(opts.hosts)
	if err != nil {
		return nil, fmt.Errorf("--allow-host: %w", err)
	}
	vars := map[string]bool{}
	for _, name := range opts.env {
		if !envName.MatchString(name) {
			return nil, fmt.Errorf("--allow-env: %q is not a variable name (give the name only, not ${NAME} or NAME=value)", name)
		}
		vars[name] = true
	}
	home, _ := os.UserHomeDir()
	root := opts.root
	if root == "" {
		start, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("the server cannot tell which folder it started in: %w. Name the folder with --root", err)
		}
		if executor.FolderTooBroad(start, home) {
			return nil, fmt.Errorf("refusing to start: the folder it starts in (%s) is a home folder, contains it, or is the top of a drive, so \"inside it\" would mean nearly every file. Start it in a project folder, or name the folder with --root", filepath.ToSlash(start))
		}
		root = start
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("--root %s is not a folder", filepath.ToSlash(root))
	}
	srv := &mcpServer{
		scanner: bufio.NewScanner(in),
		enc:     json.NewEncoder(out),
		writes:  mcpWritePolicy{allowed: opts.allowWrites, cmd: cmd, root: abs, hosts: hosts, vars: vars},
	}
	srv.scanner.Buffer(make([]byte, 4*1024*1024), 4*1024*1024)
	return srv, nil
}

// mcpWritePolicy says whether a call may send requests that change data. The zero value
// allows none. The call's own argument is not enough: the agent writes that, and only the person
// who starts the server can write the flag.
type mcpWritePolicy struct {
	allowed bool
	cmd     *cobra.Command // for --config and --no-config; nil in a server built without them
	// root is the one folder the tools read files from. A server always has one (newMCPServer); an empty
	// root, in a policy built by hand, means no limit and is only for tests of other things.
	root string
	// hosts and vars are where the tools may connect and which process variables ${NAME} may read. A
	// server always has both; nil, in a policy built by hand, is no limit.
	hosts *executor.Destinations
	vars  map[string]bool
}

// readFile reads a file a tool was given. The reason it gives for a refusal is the same whether the file
// exists or not, so an agent cannot use it to find out what is outside the root.
func (p mcpWritePolicy) readFile(path string) ([]byte, error) {
	if p.root == "" {
		return os.ReadFile(path)
	}
	data, err := executor.ReadInside(p.root, path)
	if err == nil {
		return data, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &fs.PathError{Op: "open", Path: path, Err: fs.ErrNotExist}
	}
	return nil, fmt.Errorf("%s is outside the folder this server may read, or a link leads out of it (%s). Only the person who starts the server can change that, with --root", filepath.ToSlash(path), filepath.ToSlash(p.root))
}

// readNamed is readNamedFile through the root.
func (p mcpWritePolicy) readNamed(kind, path string) ([]byte, error) {
	data, err := p.readFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s not found: %s", kind, path)
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", kind, err)
	}
	return data, nil
}

func (p mcpWritePolicy) fetchSpec(src string) ([]byte, string, error) {
	client := &http.Client{Timeout: specFetchTimeout}
	if p.hosts != nil {
		client = p.hosts.Client(specFetchTimeout)
	}
	return fetchSpecWith(src, p.readNamed, client)
}

func (p mcpWritePolicy) readSpec(src string) (*openapi.Spec, error) {
	return readSpecWith(src, p.fetchSpec)
}

// checkDir is readFile's rule for a folder a tool was given.
func (p mcpWritePolicy) checkDir(path string) error {
	if p.root == "" {
		return nil
	}
	if err := executor.DirInside(p.root, path); err != nil {
		return fmt.Errorf("%s is outside the folder this server may read (%s). Only the person who starts the server can change that, with --root", filepath.ToSlash(path), filepath.ToSlash(p.root))
	}
	return nil
}

func (p mcpWritePolicy) loadEnv(envFile string) (*domain.Environment, error) {
	if envFile == "" {
		if p.vars == nil {
			return nil, nil
		}
		// the limit travels with the environment, so a run always has one
		return &domain.Environment{SchemaVersion: domain.CurrentSchemaVersion, AllowedProcessVars: p.vars}, nil
	}
	data, err := p.readFile(envFile)
	if err != nil {
		return nil, fmt.Errorf("reading env file: %w", err)
	}
	env, err := serialization.ParseEnvironmentFile(data, envFile)
	if err != nil {
		return nil, fmt.Errorf("parsing env file: %w", err)
	}
	env.AllowedProcessVars = p.vars
	return env, nil
}

var errNoWriteFlag = errors.New("writes are not allowed: this server was started without --allow-writes, which only the person who configures it can add. Nothing was sent")

// check returns nil when a call may send writes, and otherwise says why not. sources are the files
// the call works on (a scenario, a spec): the project of each counts. An address has no folder, and
// an empty one is left out.
func (p mcpWritePolicy) check(sources ...string) error {
	if !p.allowed {
		return errNoWriteFlag
	}
	var found []*projectconfig.Config
	if p.cmd != nil {
		cfg, ignored, _, err := findProjectConfig(p.cmd)
		if err != nil {
			return fmt.Errorf("writes are not allowed: the project file cannot be read, so it may forbid them (%w). Nothing was sent", err)
		}
		if ignored {
			return nil // --no-config
		}
		if cfg != nil {
			found = append(found, cfg)
		}
	}
	// an agent app may start the server in any folder: the projects of the files count too
	for _, source := range sources {
		if source == "" || strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
			continue
		}
		abs, err := filepath.Abs(source)
		if err != nil {
			return fmt.Errorf("writes are not allowed: %w. Nothing was sent", err)
		}
		home, _ := os.UserHomeDir()
		path, err := projectconfig.Discover(filepath.Dir(abs), home)
		if err == nil && path != "" {
			var cfg *projectconfig.Config
			if cfg, err = projectconfig.Load(path); err == nil {
				found = append(found, cfg)
			}
		}
		if err != nil {
			return fmt.Errorf("writes are not allowed: the project file beside %s cannot be read, so it may forbid them (%w). Nothing was sent", filepath.ToSlash(source), err)
		}
	}
	for _, cfg := range found {
		if cfg.Conform != nil && cfg.Conform.ReadOnly != nil && *cfg.Conform.ReadOnly {
			return fmt.Errorf("writes are not allowed: %s says conform.readOnly: true. Nothing was sent", cfg.Path())
		}
	}
	return nil
}

// executor is the one MCP tools send with. An agent writes the requests, so a file may be attached only
// from the folder the server started in, or the folder of --config: places only the person who
// configures the server chooses. The scenario's own folder does not count, because the agent chooses
// it.
func (p mcpWritePolicy) executor() *executor.Executor {
	start := p.root
	if start == "" {
		start, _ = os.Getwd()
	}
	folders := []string{start}
	if p.cmd != nil {
		if named, _ := p.cmd.Flags().GetString("config"); named != "" {
			folders = append(folders, filepath.Dir(named))
		}
	}
	home, _ := os.UserHomeDir()
	return executor.New(executor.Options{TLS: effectiveTLS(), ReadFile: executor.FilesWithin(home, folders...), Destinations: p.hosts})
}

const mcpReadOnlyNote = "READ-ONLY: only GET and HEAD operations were sent. Operations shown as SKIP were NOT checked.\n\n"

// --- JSON-RPC types ---

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  interface{}     `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// --- MCP server ---

type mcpServer struct {
	scanner *bufio.Scanner
	enc     *json.Encoder
	writes  mcpWritePolicy
}

func (s *mcpServer) serve() error {
	for s.scanner.Scan() {
		line := s.scanner.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			_ = s.enc.Encode(unreadable(line))
			continue
		}
		// Notifications (no id) expect no response.
		if req.ID == nil {
			continue
		}
		_ = s.enc.Encode(s.dispatch(req))
	}
	return s.scanner.Err()
}

// unreadable answers a message that cannot be understood. It carries no id: the id could not be
// read, and the official MCP library rejects "id": null.
func unreadable(line []byte) rpcResponse {
	failure := &rpcError{Code: -32700, Message: "parse error: the message is not valid JSON"}
	if json.Valid(line) {
		failure = &rpcError{Code: -32600, Message: "invalid request: the message is not a JSON-RPC request object"}
	}
	return rpcResponse{JSONRPC: "2.0", Error: failure}
}

func (s *mcpServer) dispatch(req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]interface{}{"tools": map[string]interface{}{}},
				"serverInfo":      map[string]interface{}{"name": "clrsig", "version": version},
			},
		}

	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{}}

	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]interface{}{"tools": mcpToolList()},
		}

	case "tools/call":
		return s.toolCall(req)

	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func (s *mcpServer) toolCall(req rpcRequest) rpcResponse {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		return rpcResponse{JSONRPC: "2.0", ID: req.ID,
			Error: &rpcError{Code: -32602, Message: "invalid params"}}
	}

	// a client may leave arguments out: the tool then says which one it needs
	if len(params.Arguments) == 0 || string(params.Arguments) == "null" {
		params.Arguments = json.RawMessage("{}")
	}

	var text string
	var toolErr error

	switch params.Name {
	case "conform":
		text, toolErr = mcpConform(params.Arguments, s.writes)
	case "run_scenario":
		text, toolErr = mcpRunScenario(params.Arguments, s.writes)
	case "diff":
		text, toolErr = mcpDiff(params.Arguments, s.writes)
	case "coverage":
		text, toolErr = mcpCoverage(params.Arguments, s.writes)
	default:
		return rpcResponse{JSONRPC: "2.0", ID: req.ID,
			Error: &rpcError{Code: -32602, Message: "unknown tool: " + params.Name}}
	}

	isError := toolErr != nil
	if isError {
		text = toolErr.Error()
	}
	text = forAgent(text)
	return rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]interface{}{
			"content": []map[string]interface{}{{"type": "text", "text": text}},
			"isError": isError,
		},
	}
}

// --- Tool definitions ---

func mcpToolList() []map[string]interface{} {
	prop := func(desc string) map[string]interface{} {
		return map[string]interface{}{"type": "string", "description": desc}
	}
	return []map[string]interface{}{
		{
			"name":        "conform",
			"description": "Check a live server against an OpenAPI spec: send requests built from the spec and validate every response. Read-only unless the call sets allowWrites and the server was started with --allow-writes: only GET and HEAD are sent, and the other operations are reported as SKIP (not checked). Returns a conformance report.",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"spec":               prop("Path or URL to OpenAPI spec (YAML or JSON)"),
					"baseUrl":            prop("Base URL of the API under test, e.g. http://localhost:8080"),
					"envFile":            prop("Path to environment YAML/JSON file for variable resolution (optional)"),
					"allowWrites":        map[string]interface{}{"type": "boolean", "description": "Also send POST, PUT, PATCH and DELETE, which change data on the server (default: false). Refused unless the person who configured the server started it with --allow-writes, and when the project file says conform.readOnly: true. Ask the user before using it."},
					"failOn":             map[string]interface{}{"type": "string", "enum": []string{"failure", "warning"}, "description": "failure (default) or warning: warnings are reported but only fail the run when this is warning"},
					"maxResponseTime":    map[string]interface{}{"type": "integer", "description": "Slowest acceptable response in milliseconds; a slower response is a violation (optional, 0 = off)"},
					"maxResponseTimeFor": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": "Different limits, each as /prefix=ms, tag:name=ms or 'GET /path=ms' (optional; an operation wins over a path prefix, the longest prefix over tags, the strictest tag holds; 0 = no limit)"},
				},
				"required": []string{"spec"},
			},
		},
		{
			"name":        "run_scenario",
			"description": "Execute a multi-step scenario file and return assertion results, extracted variables, and step-by-step pass/fail status. Read-only unless the call sets allowWrites and the server was started with --allow-writes: a scenario with a step that is not GET or HEAD is then not run at all, and nothing is sent. An allowed GET can still change data on a badly built API.",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"scenario":    prop("Path to scenario YAML file"),
					"envFile":     prop("Path to environment file for variable resolution (optional)"),
					"specFile":    prop("Path or URL to an OpenAPI spec to check responses against; it replaces the scenario's own specFile (optional)"),
					"allowWrites": map[string]interface{}{"type": "boolean", "description": "Allow steps that use POST, PUT, PATCH, DELETE or another method that is not GET or HEAD, which change data on the server (default: false). Refused unless the person who configured the server started it with --allow-writes, and when a project file says conform.readOnly: true. Ask the user before using it."},
				},
				"required": []string{"scenario"},
			},
		},
		{
			"name":        "diff",
			"description": "Compare two OpenAPI specs and classify every change as breaking (ERR), potentially breaking (WARN), or informational (INFO).",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"baseSpec":     prop("Path to the base (older) spec"),
					"revisionSpec": prop("Path to the revision (newer) spec"),
					"breakingOnly": map[string]interface{}{"type": "boolean", "description": "Report only breaking changes (default: false)"},
				},
				"required": []string{"baseSpec", "revisionSpec"},
			},
		},
		{
			"name":        "coverage",
			"description": "List accumulated spec coverage for all specs in a workspace directory. Shows how many operations have been exercised across all scenario runs.",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"workspace": prop("Path to workspace directory"),
				},
				"required": []string{"workspace"},
			},
		},
	}
}

// --- Tool handlers ---

func mcpConform(raw json.RawMessage, writes mcpWritePolicy) (string, error) {
	var args struct {
		Spec    string `json:"spec"`
		BaseURL string `json:"baseUrl"`
		EnvFile string `json:"envFile"`

		AllowWrites        bool     `json:"allowWrites"`
		FailOn             string   `json:"failOn"`
		MaxResponseTime    int      `json:"maxResponseTime"`
		MaxResponseTimeFor []string `json:"maxResponseTimeFor"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if args.MaxResponseTime < 0 {
		return "", fmt.Errorf("maxResponseTime must not be negative")
	}
	pathLimits, err := conformance.ParsePathLimits(args.MaxResponseTimeFor)
	if err != nil {
		return "", err
	}
	failOn, err := checks.ParseFailOn(args.FailOn)
	if err != nil {
		return "", fmt.Errorf("failOn: %w", err)
	}
	if args.Spec == "" {
		return "", fmt.Errorf("spec is required")
	}
	if args.AllowWrites {
		if err := writes.check(args.Spec); err != nil {
			if errors.Is(err, errNoWriteFlag) {
				err = fmt.Errorf("%w. Call again without allowWrites to check the GET and HEAD operations", err)
			}
			return "", err
		}
	}

	data, specFmt, err := writes.fetchSpec(args.Spec)
	if err != nil {
		return "", err
	}
	spec, err := openapi.ParseBytes(data, specFmt)
	if err != nil {
		return "", fmt.Errorf("parsing spec: %w", err)
	}

	env, err := writes.loadEnv(args.EnvFile)
	if err != nil {
		return "", err
	}

	out := application.RunConformance(context.Background(), application.ConformInput{
		Exec:    writes.executor(),
		Spec:    spec,
		BaseURL: args.BaseURL,
		Env:     env,

		ReadOnly:          !args.AllowWrites,
		MaxResponseTimeMs: args.MaxResponseTime,
		PathLimits:        pathLimits,
		FailOn:            failOn,
	})
	text := reporting.ConformText(out.Result, nil)
	if !args.AllowWrites {
		text = mcpReadOnlyNote + text
	}
	return text, nil
}

func mcpRunScenario(raw json.RawMessage, writes mcpWritePolicy) (string, error) {
	var args struct {
		Scenario string `json:"scenario"`
		EnvFile  string `json:"envFile"`
		SpecFile string `json:"specFile"`

		AllowWrites bool `json:"allowWrites"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if args.Scenario == "" {
		return "", fmt.Errorf("scenario is required")
	}

	data, err := writes.readFile(args.Scenario)
	if err != nil {
		return "", fmt.Errorf("reading scenario: %w", err)
	}
	sc, err := serialization.ParseScenarioFile(data, args.Scenario)
	if err != nil {
		return "", fmt.Errorf("parsing scenario: %w", err)
	}

	env, err := writes.loadEnv(args.EnvFile)
	if err != nil {
		return "", err
	}

	// The same spec as `clrsig run` uses. An agent never sees a warning on stderr, so a spec that
	// cannot be used is an error here: a pass must not come from a check that did not happen.
	specSrc := ""
	switch {
	case args.SpecFile != "":
		specSrc = cwdSpecPath(args.SpecFile)
	case sc.SpecFile != "":
		specSrc = resolveSpecPath(sc.SpecFile, filepath.Dir(args.Scenario))
	}
	var spec *openapi.Spec
	if specSrc != "" {
		if spec, err = writes.readSpec(specSrc); err != nil {
			return "", fmt.Errorf("%w. The scenario was not run, because its responses could not be checked against the spec", err)
		}
	}

	var warnings strings.Builder
	for _, ref := range scenario.ResolveRequestRefsWith(writes.readFile, sc, requestRefDirs(args.Scenario)...) {
		fmt.Fprintf(&warnings, "warning: requestRef %q could not be loaded\n", ref)
	}

	// decided before the first step, so that a scenario is never left half run
	if err := mcpScenarioWrites(writes, args.AllowWrites, scenario.WritingSteps(sc), args.Scenario, specSrc); err != nil {
		return "", err
	}

	result := scenarioRunnerOn(writes.executor(), spec).Run(context.Background(), sc, env)
	return warnings.String() + reporting.Text(result), nil
}

// mcpScenarioWrites applies the write rule to a whole scenario: nil means it may run. writing
// names the steps that are not reads.
func mcpScenarioWrites(policy mcpWritePolicy, asked bool, writing []string, sources ...string) error {
	if !asked && len(writing) == 0 {
		return nil
	}
	refused := policy.check(sources...)
	if refused == nil && asked {
		return nil
	}
	why := "the call did not set allowWrites: true. Ask the user before setting it. Nothing was sent"
	if refused != nil {
		why = refused.Error()
		if !asked {
			why += ". The call must also set allowWrites: true"
		}
	}
	if len(writing) == 0 {
		return fmt.Errorf("the scenario was not run: %s. It only reads, so call again without allowWrites", why)
	}
	return fmt.Errorf("the scenario was not run, because these steps can change data: %s. %s", strings.Join(writing, ", "), why)
}

func mcpDiff(raw json.RawMessage, files mcpWritePolicy) (string, error) {
	var args struct {
		BaseSpec     string `json:"baseSpec"`
		RevisionSpec string `json:"revisionSpec"`
		BreakingOnly bool   `json:"breakingOnly"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if args.BaseSpec == "" || args.RevisionSpec == "" {
		return "", fmt.Errorf("baseSpec and revisionSpec are required")
	}

	baseData, baseFmt, err := files.fetchSpec(args.BaseSpec)
	if err != nil {
		return "", err
	}
	revData, revFmt, err := files.fetchSpec(args.RevisionSpec)
	if err != nil {
		return "", err
	}
	baseSpec, err := openapi.ParseBytes(baseData, baseFmt)
	if err != nil {
		return "", fmt.Errorf("parsing base spec: %w", err)
	}
	revSpec, err := openapi.ParseBytes(revData, revFmt)
	if err != nil {
		return "", fmt.Errorf("parsing revision spec: %w", err)
	}
	result, err := openapi.Diff(baseSpec, revSpec)
	if err != nil {
		return "", fmt.Errorf("diffing specs: %w", err)
	}

	changes := result.Changes
	if args.BreakingOnly {
		filtered := changes[:0]
		for _, c := range changes {
			if c.Breaking {
				filtered = append(filtered, c)
			}
		}
		changes = filtered
	}

	var sb strings.Builder
	if len(changes) == 0 {
		if args.BreakingOnly {
			fmt.Fprintln(&sb, "No breaking changes.")
		} else {
			fmt.Fprintln(&sb, "No changes.")
		}
	} else {
		for _, c := range changes {
			mark := " "
			if c.Breaking {
				mark = "!"
			}
			loc := ""
			if c.Method != "" && c.Path != "" {
				loc = fmt.Sprintf("  %s %s", c.Method, c.Path)
			}
			fmt.Fprintf(&sb, "  [%s] %s %s%s\n", c.Level, mark, c.Text, loc)
		}
		breaking := 0
		for _, c := range changes {
			if c.Breaking {
				breaking++
			}
		}
		fmt.Fprintln(&sb)
		if result.HasBreaking {
			fmt.Fprintf(&sb, "%d change(s)  ·  %d breaking\n", len(changes), breaking)
		} else {
			fmt.Fprintf(&sb, "%d change(s)  ·  no breaking changes\n", len(changes))
		}
	}
	return sb.String(), nil
}

func mcpCoverage(raw json.RawMessage, files mcpWritePolicy) (string, error) {
	var args struct {
		Workspace string `json:"workspace"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}
	if args.Workspace == "" {
		return "", fmt.Errorf("workspace is required")
	}

	if err := files.checkDir(args.Workspace); err != nil {
		return "", err
	}
	reports := coverage.ListAll(args.Workspace)
	if len(reports) == 0 {
		return "No coverage data found in workspace.", nil
	}

	var sb strings.Builder
	for _, r := range reports {
		fmt.Fprintf(&sb, "%s\n  %s\n  scenario runs: %d run(s) · %d passed · %d failed\n\n",
			r.SpecFile, reporting.OutcomesLine(r.Outcomes()), r.TotalRuns, r.PassedRuns, r.FailedRuns)
	}
	return sb.String(), nil
}

func mcpLoadEnv(envFile string) (*domain.Environment, error) {
	return mcpWritePolicy{}.loadEnv(envFile)
}
