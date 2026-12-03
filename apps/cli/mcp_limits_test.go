package main

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const envSecret = "value-of-a-process-variable-that-must-stay"

// serverPolicy is the policy a real server gets when started with these options in dir.
func serverPolicy(t *testing.T, dir string, opts mcpOptions) mcpWritePolicy {
	t.Helper()
	opts.root = dir
	srv, err := newMCPServer(nil, opts, strings.NewReader(""), &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	return srv.writes
}

func writeFile(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func getScenario(url string) string {
	return "schemaVersion: \"1\"\ntitle: s\nsteps:\n  - label: read\n    request:\n      method: GET\n      url: \"" + url + "\"\n"
}

func replyOf(out string, err error) string {
	if err != nil {
		return out + err.Error()
	}
	return out
}

// B-167 phase 2b (CS-RUN-046): ${NAME} reads only the process variables the person who starts the server
// allowed. Every case looks at what reached the server and at the reply.
func TestMCPReadsOnlyAllowedProcessVariables(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.URL.String()+" "+r.Header.Get("X-Key"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	t.Setenv("CLRSIG_TEST_SECRET", envSecret)
	t.Setenv("CLRSIG_TEST_ALLOWED", "an-allowed-value")
	os.Unsetenv("CLRSIG_TEST_UNSET")

	envWith := func(name string) string {
		return writeFile(t, dir, "env-"+name+".yaml", "schemaVersion: \"1\"\nname: e\nvariables:\n  - name: key\n    value: ${"+name+"}\n    secret: false\n")
	}
	scen := writeFile(t, dir, "s.yaml", getScenario(srv.URL+"/p?k={{key}}"))
	// the same without an environment file: the scenario defines the variable itself
	own := writeFile(t, dir, "own.yaml", "schemaVersion: \"1\"\ntitle: own\nvariables:\n  - name: key\n    value: ${CLRSIG_TEST_SECRET}\nsteps:\n  - label: read\n    request:\n      method: GET\n      url: \""+srv.URL+"/p?k={{key}}\"\n")
	spec := writeFile(t, dir, "spec.yaml", "openapi: 3.0.0\ninfo: {title: T, version: '1'}\npaths:\n  /p:\n    get:\n      parameters:\n        - {name: k, in: query, required: true, schema: {type: string}, example: '{{key}}'}\n      responses:\n        '200': {description: ok}\n")
	baseEnv := writeFile(t, dir, "base.yaml", "schemaVersion: \"1\"\nname: b\nvariables:\n  - name: baseUrl\n    value: "+srv.URL+"/${CLRSIG_TEST_SECRET}\n")

	policy := serverPolicy(t, dir, mcpOptions{env: []string{"CLRSIG_TEST_ALLOWED"}})
	run := func(t *testing.T, text string) (string, []string) {
		t.Helper()
		mu.Lock()
		defer mu.Unlock()
		sent := got
		got = nil
		if all := text + strings.Join(sent, " "); strings.Contains(all, envSecret) {
			t.Errorf("the value left the process:\n%s", all)
		}
		return text, sent
	}
	scenarioRun := func(args map[string]any) string { return replyOf(mcpRunScenario(toJSON(t, args), policy)) }

	t.Run("not allowed: nothing is sent and the reply says what the person can do", func(t *testing.T) {
		for _, args := range []map[string]any{{"scenario": scen, "envFile": envWith("CLRSIG_TEST_SECRET")}, {"scenario": own}} {
			text, sent := run(t, scenarioRun(args))
			if len(sent) != 0 || !strings.Contains(text, "not allowed") || !strings.Contains(text, "--allow-env CLRSIG_TEST_SECRET") || strings.Contains(text, "--var") {
				t.Errorf("sent %v\n%s", sent, text)
			}
		}
	})
	t.Run("not allowed reads the same whether the variable is set or not", func(t *testing.T) {
		set, _ := run(t, scenarioRun(map[string]any{"scenario": scen, "envFile": envWith("CLRSIG_TEST_SECRET")}))
		unset, _ := run(t, scenarioRun(map[string]any{"scenario": scen, "envFile": envWith("CLRSIG_TEST_UNSET")}))
		norm := func(s, name string) string { return withoutTimes(strings.ReplaceAll(s, name, "NAME")) }
		if norm(set, "CLRSIG_TEST_SECRET") != norm(unset, "CLRSIG_TEST_UNSET") {
			t.Errorf("an agent could tell whether a variable exists:\n%s\n---\n%s", set, unset)
		}
	})
	t.Run("allowed: the value is used", func(t *testing.T) {
		text, sent := run(t, scenarioRun(map[string]any{"scenario": scen, "envFile": envWith("CLRSIG_TEST_ALLOWED")}))
		if len(sent) != 1 || !strings.Contains(sent[0], "an-allowed-value") {
			t.Errorf("sent %v\n%s", sent, text)
		}
	})
	t.Run("conform", func(t *testing.T) {
		for _, args := range []map[string]any{
			{"spec": spec, "baseUrl": srv.URL, "envFile": envWith("CLRSIG_TEST_SECRET")},
			{"spec": spec, "envFile": baseEnv},
		} {
			run(t, replyOf(mcpConform(toJSON(t, args), policy)))
		}
	})
}

// B-167 phase 2c (CS-RUN-047): a host that is not allowed receives no connection.
func TestMCPConnectsOnlyToAllowedHosts(t *testing.T) {
	// listening beyond this computer makes Windows ask about the firewall for every test build
	if runtime.GOOS == "windows" && os.Getenv("CI") == "" && os.Getenv("CLRSIG_TEST_LAN") == "" {
		t.Skip("needs a network address; on Windows set CLRSIG_TEST_LAN=1 to run it here")
	}
	address := notLoopback(t)
	var hits atomic.Int32
	listener, err := net.Listen("tcp", net.JoinHostPort(address, "0"))
	if err != nil {
		t.Skipf("cannot listen on %s: %v", address, err)
	}
	spec := "openapi: 3.0.0\ninfo: {title: T, version: '1'}\npaths:\n  /p:\n    get:\n      responses:\n        '200': {description: ok}\n"
	elsewhere := &httptest.Server{Listener: &countingListener{listener, &hits}, Config: &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(spec))
	})}}
	elsewhere.Start()
	defer elsewhere.Close()
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, elsewhere.URL+"/p", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte(spec))
	}))
	defer local.Close()

	dir := t.TempDir()
	specFile := writeFile(t, dir, "spec.yaml", spec)
	away := writeFile(t, dir, "away.yaml", getScenario(elsewhere.URL+"/p"))
	redirected := writeFile(t, dir, "redirect.yaml", getScenario(local.URL+"/redirect"))
	near := writeFile(t, dir, "near.yaml", getScenario(local.URL+"/p"))
	named := writeFile(t, dir, "named.yaml", getScenario("http://a-secret.clrsig.invalid/p"))

	closed := serverPolicy(t, dir, mcpOptions{})
	refused := func(t *testing.T, text string) {
		t.Helper()
		if hits.Load() != 0 {
			t.Errorf("a connection reached the host that is not allowed:\n%s", text)
		}
		if !strings.Contains(text, "not an allowed destination") || !strings.Contains(text, "--allow-host") {
			t.Errorf("the reply should say why, and what the person can do:\n%s", text)
		}
	}
	scenarioRun := func(p mcpWritePolicy, path string) string {
		return replyOf(mcpRunScenario(toJSON(t, map[string]any{"scenario": path}), p))
	}

	t.Run("this machine works", func(t *testing.T) {
		if text := scenarioRun(closed, near); !strings.Contains(text, "PASSED") {
			t.Errorf("%s", text)
		}
		byName := writeFile(t, dir, "localhost.yaml", getScenario(strings.Replace(local.URL, "127.0.0.1", "localhost", 1)+"/p"))
		if text := scenarioRun(closed, byName); !strings.Contains(text, "PASSED") {
			t.Errorf("localhost: %s", text)
		}
	})
	t.Run("a step to another host", func(t *testing.T) { refused(t, scenarioRun(closed, away)) })
	t.Run("a redirect to another host", func(t *testing.T) { refused(t, scenarioRun(closed, redirected)) })
	t.Run("a spec address", func(t *testing.T) {
		refused(t, replyOf(mcpDiff(toJSON(t, map[string]any{"baseSpec": elsewhere.URL + "/s.yaml", "revisionSpec": specFile}), closed)))
		refused(t, replyOf(mcpConform(toJSON(t, map[string]any{"spec": elsewhere.URL + "/s.yaml"}), closed)))
		refused(t, replyOf(mcpRunScenario(toJSON(t, map[string]any{"scenario": near, "specFile": elsewhere.URL + "/s.yaml"}), closed)))
		refused(t, replyOf(mcpDiff(toJSON(t, map[string]any{"baseSpec": local.URL + "/redirect", "revisionSpec": specFile}), closed)))
	})
	t.Run("the base address of conform, given or declared by the spec", func(t *testing.T) {
		refused(t, replyOf(mcpConform(toJSON(t, map[string]any{"spec": specFile, "baseUrl": elsewhere.URL}), closed)))
		declared := writeFile(t, dir, "declared.yaml", strings.Replace(spec, "paths:", "servers:\n  - url: "+elsewhere.URL+"\npaths:", 1))
		refused(t, replyOf(mcpConform(toJSON(t, map[string]any{"spec": declared}), closed)))
	})
	t.Run("a name that is not allowed is not even looked up", func(t *testing.T) {
		if text := scenarioRun(closed, named); !strings.Contains(text, "not an allowed destination") || strings.Contains(text, "no such host") {
			t.Errorf("%s", text)
		}
	})
	t.Run("another port of an allowed host", func(t *testing.T) {
		refused(t, scenarioRun(serverPolicy(t, dir, mcpOptions{hosts: []string{net.JoinHostPort(address, "1")}}), away))
	})
	t.Run("allowed by host, and by host and port", func(t *testing.T) {
		for _, entry := range []string{address, strings.TrimPrefix(elsewhere.URL, "http://")} {
			before := hits.Load()
			text := scenarioRun(serverPolicy(t, dir, mcpOptions{hosts: []string{entry}}), away)
			if !strings.Contains(text, "PASSED") || hits.Load() == before {
				t.Errorf("--allow-host %s: %s", entry, text)
			}
		}
	})
}

func TestMCPServerRefusesLimitsItCannotRead(t *testing.T) {
	dir := t.TempDir()
	for _, bad := range []mcpOptions{
		{hosts: []string{"http://api.example.com"}}, {hosts: []string{"*.example.com"}}, {hosts: []string{""}}, {hosts: []string{"a/b"}},
		{env: []string{"${TOKEN}"}}, {env: []string{"TOKEN=abc"}}, {env: []string{""}},
	} {
		bad.root = dir
		if _, err := newMCPServer(nil, bad, strings.NewReader(""), &bytes.Buffer{}); err == nil {
			t.Errorf("%+v should not start", bad)
		}
	}
	policy := serverPolicy(t, dir, mcpOptions{hosts: []string{"api.example.com", "db.internal:8080", "::1", "[fd00::1]:443"}, env: []string{"API_TOKEN"}})
	if policy.hosts == nil || !policy.vars["API_TOKEN"] || len(policy.vars) != 1 {
		t.Errorf("%+v", policy)
	}
	if plain := serverPolicy(t, dir, mcpOptions{}); plain.hosts == nil || plain.vars == nil || len(plain.vars) != 0 {
		t.Error("a server started with no flags still has both limits")
	}
}

// notLoopback is an address of this machine that is not loopback, to stand for "another host".
func notLoopback(t *testing.T) string {
	t.Helper()
	addrs, err := net.InterfaceAddrs()
	if err == nil {
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
				return n.IP.String()
			}
		}
	}
	t.Skip("this machine has no address besides loopback")
	return ""
}

type countingListener struct {
	net.Listener
	accepted *atomic.Int32
}

func (l *countingListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err == nil {
		l.accepted.Add(1)
	}
	return conn, err
}

var durations = regexp.MustCompile(`[0-9.]+ ?(ms|µs|s)\b`)

func withoutTimes(text string) string { return durations.ReplaceAllString(text, "T") }
