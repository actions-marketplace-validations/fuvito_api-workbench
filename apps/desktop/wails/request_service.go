package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/fuvito/api-workbench/packages/core/domain"
	"github.com/fuvito/api-workbench/packages/core/executor"
	"github.com/fuvito/api-workbench/packages/core/history"
	"github.com/fuvito/api-workbench/packages/core/variables"
)

// ---- Wails-serializable I/O types ----

type HeaderIO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	// Extensions are the item's x- keys, which the editors carry back unread.
	Extensions string `json:"extensions,omitempty"`
}

type QueryParamIO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
	// Extensions are the item's x- keys, which the editors carry back unread.
	Extensions string `json:"extensions,omitempty"`
}

type BodyIO struct {
	Type    string `json:"type"`
	Content string `json:"content"`
	// Extensions are the item's x- keys, which the editors carry back unread.
	Extensions string `json:"extensions,omitempty"`
}

type AuthIO struct {
	Type     string `json:"type"`
	Token    string `json:"token"`    // bearer
	Username string `json:"username"` // basic
	Password string `json:"password"` // basic
	Key      string `json:"key"`      // apikey
	Value    string `json:"value"`    // apikey
	Location string `json:"location"` // apikey: header|query
	// Extensions are the item's x- keys, which the editors carry back unread.
	Extensions string `json:"extensions,omitempty"`
}

type RequestInput struct {
	Method      string         `json:"method"`
	URL         string         `json:"url"`
	Headers     []HeaderIO     `json:"headers"`
	QueryParams []QueryParamIO `json:"queryParams"`
	Body        *BodyIO        `json:"body"`
	Auth        *AuthIO        `json:"auth"`
	TimeoutMs   int64          `json:"timeoutMs"` // 0 means use executor default
	// NoFollowRedirects returns a 3xx response instead of following it.
	NoFollowRedirects bool `json:"noFollowRedirects,omitempty"`
}

type TimingIO struct {
	DNSMs      int64 `json:"dnsMs"`
	ConnectMs  int64 `json:"connectMs"`
	TLSMs      int64 `json:"tlsMs"`
	TTFBMs     int64 `json:"ttfbMs"`
	TransferMs int64 `json:"transferMs"`
}

// ExplanationIO says in plain language why a request got no response, and what to check.
type ExplanationIO struct {
	ID    string   `json:"id"`
	Kind  string   `json:"kind"`
	What  string   `json:"what"`
	Check []string `json:"check"`
}

func explanationIO(err error) *ExplanationIO { return toExplanationIO(executor.Explain(err)) }

func toExplanationIO(e *executor.Explanation) *ExplanationIO {
	if e == nil {
		return nil
	}
	return &ExplanationIO{ID: e.ID, Kind: e.Kind, What: e.What, Check: e.Check}
}

type ResponseOutput struct {
	StatusCode int        `json:"statusCode"`
	Status     string     `json:"status"`
	Headers    []HeaderIO `json:"headers"`
	Body       string     `json:"body"`
	DurationMs int64      `json:"durationMs"`
	Size       int64      `json:"size"`
	Timing     TimingIO   `json:"timing"`
	Error      string     `json:"error,omitempty"`
	// ErrorKind says what sort of Error it is: not-sent (nothing went to the network), cancelled,
	// or empty for a request that failed on the network.
	ErrorKind   string         `json:"errorKind,omitempty"`
	Explanation *ExplanationIO `json:"explanation,omitempty"`
	// The request as it was sent (variables and dynamic values filled in), with credentials
	// masked by exchangeRequest. The UI shows it; it is never written to history or the cache.
	RequestMethod  string     `json:"requestMethod,omitempty"`
	RequestURL     string     `json:"requestUrl,omitempty"`
	RequestHeaders []HeaderIO `json:"requestHeaders,omitempty"`
	RequestBody    string     `json:"requestBody,omitempty"`
}

type HistoryEntryIO struct {
	ID          int64      `json:"id"`
	ExecutedAt  string     `json:"executedAt"`
	Method      string     `json:"method"`
	URL         string     `json:"url"`
	StatusCode  int        `json:"statusCode"`
	StatusText  string     `json:"statusText"`
	DurationMs  int64      `json:"durationMs"`
	SizeBytes   int64      `json:"sizeBytes"`
	Headers     []HeaderIO `json:"headers"`
	BodyType    string     `json:"bodyType"`
	BodyContent string     `json:"bodyContent"`
	Auth        *AuthIO    `json:"auth,omitempty"`
}

// ---- Service ----

type RequestService struct {
	ctx        context.Context
	exec       *executor.Executor
	store      *history.Store
	workspace  *WorkspaceService
	settings   *SettingsService
	mu         sync.Mutex
	cancelLast context.CancelFunc
	execGen    uint64
}

func NewRequestService(ws *WorkspaceService, ss *SettingsService) *RequestService {
	store, err := openHistory()
	if err != nil {
		log.Printf("history store unavailable: %v", err)
	}
	return &RequestService{
		ctx:       context.Background(),
		exec:      buildExecutor(ss),
		store:     store,
		workspace: ws,
		settings:  ss,
	}
}

func buildExecutor(ss *SettingsService) *executor.Executor {
	return buildExecutorOpts(ss, false)
}

func buildExecutorWithCookies(ss *SettingsService) *executor.Executor {
	return buildExecutorOpts(ss, true)
}

func buildExecutorOpts(ss *SettingsService, withCookies bool) *executor.Executor {
	if ss == nil {
		return executor.New(executor.Options{WithCookies: withCookies})
	}
	cfg := ss.GetSettings()
	opts := executor.Options{
		TLSSkipVerify: cfg.TLSSkipVerify,
		ProxyURL:      cfg.ProxyURL,
		WithCookies:   withCookies,
		TLS:           executor.TLSFiles{ClientCertFile: cfg.ClientCertFile, ClientKeyFile: cfg.ClientKeyFile, CAFile: cfg.CAFile},
	}
	if cfg.DefaultTimeoutMs > 0 {
		opts.DefaultTimeout = time.Duration(cfg.DefaultTimeoutMs) * time.Millisecond
	}
	return executor.New(opts)
}

func openHistory() (*history.Store, error) {
	path, err := history.DefaultPath()
	if err != nil {
		return nil, err
	}
	return history.Open(path)
}

func (s *RequestService) setContext(ctx context.Context) {
	s.ctx = ctx
}

// RebuildExecutor recreates the HTTP client with fresh settings (called after SaveSettings).
func (s *RequestService) RebuildExecutor() {
	s.exec = buildExecutor(s.settings)
}

func (s *RequestService) close() {
	if s.store != nil {
		s.store.Close()
	}
}

const (
	errorNotSent   = "not-sent"
	errorCancelled = "cancelled"
)

func errorKind(err error) string {
	var notSent *executor.NotSentError
	switch {
	case errors.As(err, &notSent):
		return errorNotSent
	case errors.Is(err, context.Canceled):
		return errorCancelled
	}
	return ""
}

// howToGiveAValue ends the message about a request that was not sent.
const howToGiveAValue = "add it to the environment chosen in the status bar, or choose one that has it"

// Execute is the Wails-bound method called by the frontend.
// Network errors and validation failures are returned in ResponseOutput.Error
// rather than as Go errors, so the frontend always receives a consistent type.
func (s *RequestService) Execute(input RequestInput) ResponseOutput {
	req, err := inputToDomain(input)
	if err != nil {
		return ResponseOutput{Error: err.Error(), ErrorKind: errorNotSent}
	}

	var env *domain.Environment
	if s.workspace != nil {
		env = s.workspace.ActiveEnvironment()
	}
	resolver := variables.NewResolver(env)
	resolved := resolver.InterpolateRequest(req)
	sent := func(out ResponseOutput) ResponseOutput {
		out.RequestMethod, out.RequestURL, out.RequestHeaders, out.RequestBody = exchangeRequest(resolved, variables.SecretValues(env))
		return out
	}

	if err := variables.NotSendable(resolver, env, resolved, howToGiveAValue); err != nil {
		return sent(ResponseOutput{Error: err.Error(), ErrorKind: errorNotSent})
	}

	// Per-request cancellable context so CancelRequest() can abort in-flight calls.
	// Store only the most recent cancel so the Cancel button in the UI works for the
	// last-sent request; prior in-flight requests run to completion independently.
	ctx, cancel := context.WithCancel(s.ctx)
	s.mu.Lock()
	s.cancelLast = cancel
	s.execGen++
	gen := s.execGen
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		if s.execGen == gen {
			s.cancelLast = nil
		}
		s.mu.Unlock()
	}()

	resp, err := s.exec.Execute(ctx, resolved)
	if err != nil {
		out := ResponseOutput{Error: err.Error(), ErrorKind: errorKind(err), Explanation: explanationIO(err)}
		// A request that was not sent is not part of the history.
		if out.ErrorKind != errorNotSent {
			s.recordHistory(input, out)
		}
		return sent(out)
	}

	out := domainToOutput(resp)
	s.recordHistory(input, out)
	// after the history entry, which keeps only what the server sent
	out.Explanation = toExplanationIO(executor.ExplainResponse(resolved, resp))
	return sent(out)
}

// GetHistory returns the most recent history entries (up to 100).
func (s *RequestService) GetHistory() []HistoryEntryIO {
	if s.store == nil {
		return nil
	}
	wsPath := ""
	if s.workspace != nil {
		wsPath = s.workspace.GetWorkspacePath()
	}
	entries, err := s.store.Recent(wsPath, 100)
	if err != nil {
		log.Printf("reading history: %v", err)
		return nil
	}
	out := make([]HistoryEntryIO, len(entries))
	for i, e := range entries {
		headers := make([]HeaderIO, len(e.Headers))
		for j, h := range e.Headers {
			headers[j] = HeaderIO{Name: h.Name, Value: h.Value}
		}
		var auth *AuthIO
		if e.AuthJSON != "" {
			var a AuthIO
			if json.Unmarshal([]byte(e.AuthJSON), &a) == nil {
				auth = &a
			}
		}
		out[i] = HistoryEntryIO{
			ID:          e.ID,
			ExecutedAt:  e.ExecutedAt.Format(time.RFC3339),
			Method:      e.Method,
			URL:         e.URL,
			StatusCode:  e.StatusCode,
			StatusText:  e.StatusText,
			DurationMs:  e.DurationMs,
			SizeBytes:   e.SizeBytes,
			Headers:     headers,
			BodyType:    e.BodyType,
			BodyContent: e.BodyContent,
			Auth:        auth,
		}
	}
	return out
}

// CancelRequest aborts the currently in-flight Execute call, if any.
func (s *RequestService) CancelRequest() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancelLast != nil {
		s.cancelLast()
		s.cancelLast = nil
	}
}

// ClearHistory deletes all entries from the request history.
func (s *RequestService) ClearHistory() {
	if s.store == nil {
		return
	}
	wsPath := ""
	if s.workspace != nil {
		wsPath = s.workspace.GetWorkspacePath()
	}
	if err := s.store.Clear(wsPath); err != nil {
		log.Printf("clearing history: %v", err)
	}
}

func (s *RequestService) recordHistory(input RequestInput, out ResponseOutput) {
	if s.store == nil {
		return
	}
	headers := make([]history.Header, len(input.Headers))
	for i, h := range input.Headers {
		headers[i] = history.Header{Name: h.Name, Value: h.Value}
	}
	bodyType, bodyContent := "none", ""
	if input.Body != nil {
		bodyType = input.Body.Type
		bodyContent = input.Body.Content
	}
	wsPath := ""
	if s.workspace != nil {
		wsPath = s.workspace.GetWorkspacePath()
	}
	authJSON := authJSONForHistory(input.Auth)
	if _, err := s.store.Record(wsPath, input.Method, input.URL, out.StatusCode, out.Status, out.DurationMs, out.Size, headers, bodyType, bodyContent, authJSON); err != nil {
		log.Printf("writing history: %v", err)
	}
}

// isVarRef reports whether s contains a {{…}} variable placeholder.
func isVarRef(s string) bool {
	return strings.Contains(s, "{{") && strings.Contains(s, "}}")
}

// authJSONForHistory serializes auth only when at least one sensitive field is a
// {{var}} reference — literal tokens are never written to the history database.
func authJSONForHistory(auth *AuthIO) string {
	if auth == nil || auth.Type == "none" || auth.Type == "" {
		return ""
	}
	hasRef := false
	switch auth.Type {
	case "bearer":
		hasRef = isVarRef(auth.Token)
	case "basic":
		hasRef = isVarRef(auth.Username) || isVarRef(auth.Password)
	case "apikey":
		hasRef = isVarRef(auth.Value)
	}
	if !hasRef {
		return ""
	}
	b, err := json.Marshal(auth)
	if err != nil {
		return ""
	}
	return string(b)
}

// ---- mapping helpers ----

func inputToDomain(in RequestInput) (*domain.Request, error) {
	req := &domain.Request{
		Method: domain.HTTPMethod(in.Method),
		URL:    in.URL,
	}

	for _, h := range in.Headers {
		req.Headers = append(req.Headers, domain.Header{Name: h.Name, Value: h.Value})
	}
	for _, p := range in.QueryParams {
		req.QueryParams = append(req.QueryParams, domain.QueryParam{Name: p.Name, Value: p.Value})
	}
	if in.Body != nil {
		req.Body = &domain.RequestBody{
			Type:    domain.BodyType(in.Body.Type),
			Content: in.Body.Content,
		}
	}
	if in.Auth != nil {
		req.Auth = inputAuthToDomain(in.Auth)
	}
	if in.TimeoutMs > 0 {
		req.Timeout = time.Duration(in.TimeoutMs) * time.Millisecond
	}
	req.NoFollowRedirects = in.NoFollowRedirects

	if err := req.Validate(); err != nil {
		return nil, err
	}
	return req, nil
}

func inputAuthToDomain(a *AuthIO) *domain.Auth {
	auth := &domain.Auth{Type: domain.AuthType(a.Type), Extensions: domain.Extensions(a.Extensions)}
	switch auth.Type {
	case domain.AuthBearer:
		auth.Bearer = &domain.BearerAuth{Token: a.Token}
	case domain.AuthBasic:
		auth.Basic = &domain.BasicAuth{Username: a.Username, Password: a.Password}
	case domain.AuthAPIKey:
		auth.APIKey = &domain.APIKeyAuth{
			Key:      a.Key,
			Value:    a.Value,
			Location: domain.APIKeyLocation(a.Location),
		}
	}
	return auth
}

func domainToOutput(r *domain.Response) ResponseOutput {
	headers := make([]HeaderIO, 0, len(r.Headers))
	for _, h := range r.Headers {
		headers = append(headers, HeaderIO{Name: h.Name, Value: h.Value})
	}
	return ResponseOutput{
		StatusCode: r.StatusCode,
		Status:     r.Status,
		Headers:    headers,
		Body:       r.BodyString(),
		DurationMs: r.Duration.Milliseconds(),
		Size:       r.Size,
		Timing: TimingIO{
			DNSMs:      r.Timing.DNSMs,
			ConnectMs:  r.Timing.ConnectMs,
			TLSMs:      r.Timing.TLSMs,
			TTFBMs:     r.Timing.TTFBMs,
			TransferMs: r.Timing.TransferMs,
		},
	}
}
