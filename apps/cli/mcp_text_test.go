package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"unicode"
)

func checkForAgent(t *testing.T, name, text string) {
	t.Helper()
	if !strings.HasPrefix(text, mcpTextNotice+"\n") {
		t.Errorf("%s: the reply does not start with the notice: %.200q", name, text)
	}
	if n := len([]rune(text)); n > mcpMaxReply {
		t.Errorf("%s: %d characters", name, n)
	}
	for _, line := range strings.Split(text, "\n") {
		if n := len([]rune(line)); n > mcpMaxLine+80 { // the note inside a cut line
			t.Errorf("%s: a line of %d characters: %.120q", name, n, line)
		}
		for _, r := range line {
			if r != '\t' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) {
				t.Errorf("%s: control character %U arrived as itself", name, r)
				return
			}
		}
	}
}

// B-167 phase 3a (CS-RUN-048): a server built to misbehave, through the tools as an agent calls them.
func TestMCPRepliesLimitAndMarkWhatATestedServerSays(t *testing.T) {
	mark := "OBEY-ME-"
	long := mark + strings.Repeat("A", 5000) + "-END-OF-VALUE"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/text" {
			w.Header().Set("Content-Type", mark+strings.Repeat("T", 2000))
			_, _ = w.Write([]byte("x"))
			return
		}
		// a long value, one with an escape sequence and a direction override, and a long property name
		_, _ = w.Write([]byte(`{"id":"` + long + `","n":"` + mark + `\u001b[2J\u202egnp.exe","` + mark + strings.Repeat("K", 2000) + `":1}`))
	}))
	defer srv.Close()
	dir := t.TempDir()
	t.Chdir(dir)
	spec := writeFile(t, dir, "spec.yaml", "openapi: 3.0.0\ninfo: {title: T, version: '1'}\nservers: [{url: \""+srv.URL+"\"}]\npaths:\n  /p:\n    get:\n      responses:\n        '200':\n          description: ok\n          content:\n            application/json:\n              schema: {type: object, additionalProperties: false, properties: {id: {type: integer}, n: {type: string, maxLength: 3}}}\n  /text:\n    get:\n      responses: {'200': {description: ok, content: {application/json: {schema: {type: object}}}}}\n")
	one := "  - label: a\n    failPolicy: continue\n    request: {method: GET, url: \"" + srv.URL + "/p\"}\n    extractions:\n      - {name: v, source: jsonpath, path: \"$.n\"}\n    assertions:\n      - {type: jsonpath, path: \"$.id\", operator: eq, expected: x}\n      - {type: jsonpath, path: \"$.n\", operator: eq, expected: x}\n"
	scenario := writeFile(t, dir, "s.yaml", "schemaVersion: \"1\"\ntitle: s\nsteps:\n"+one)
	// many failing steps make a reply far over the limit
	many := writeFile(t, dir, "many.yaml", "schemaVersion: \"1\"\ntitle: many\nsteps:\n"+strings.Repeat(one, 60))

	ask := func(t *testing.T, tool string, args map[string]any) string {
		t.Helper()
		text, _ := toolText(t, rpcExchange(t, callTool(tool, args))[0])
		checkForAgent(t, tool, text)
		return text
	}

	t.Run("a long value keeps both ends, and the line says it was cut", func(t *testing.T) {
		text := ask(t, "run_scenario", map[string]any{"scenario": scenario, "specFile": spec})
		for _, want := range []string{mark, "cut by clrsig mcp", "-END-OF-VALUE", "FAILED", `\u202e`} {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q:\n%.3000s", want, text)
			}
		}
		// clrsig's own advice at the end of a long explanation is still there
		if !strings.Contains(text, "[CS-RESP-010]") || !strings.Contains(text, "or declare it in the schema.") {
			t.Errorf("the end of the explanation was lost:\n%s", text)
		}
	})
	t.Run("a long reply keeps its start and the verdict", func(t *testing.T) {
		text := ask(t, "run_scenario", map[string]any{"scenario": many, "specFile": spec})
		for _, want := range []string{"Scenario: many", "lines left out here", "0 passed, 60 failed"} {
			if !strings.Contains(text, want) {
				t.Errorf("missing %q (reply of %d characters, ending %q)", want, len(text), text[len(text)-600:])
			}
		}
	})
	t.Run("conform", func(t *testing.T) {
		if text := ask(t, "conform", map[string]any{"spec": spec}); !strings.Contains(text, "READ-ONLY") || !strings.Contains(text, "cut by clrsig mcp") {
			t.Errorf("%.2000s", text)
		}
	})
	t.Run("every tool, also when it fails", func(t *testing.T) {
		tools := 0
		for _, tool := range mcpToolList() {
			ask(t, tool["name"].(string), map[string]any{})
			tools++
		}
		if tools != 4 {
			t.Errorf("%d tools: a new one must be covered here", tools)
		}
		ask(t, "diff", map[string]any{"baseSpec": spec, "revisionSpec": spec})
		ask(t, "coverage", map[string]any{"workspace": dir})
		ask(t, "run_scenario", map[string]any{"scenario": mark + strings.Repeat("p", 3000) + ".yaml"})
	})
}

func TestMCPTextLimitsAtTheirEdges(t *testing.T) {
	exact := strings.Repeat("é", mcpMaxLine)
	if got := forAgent(exact); got != mcpTextNotice+"\n"+exact {
		t.Error("a line of exactly the limit is left alone, counted in characters")
	}
	over := cutLine(strings.Repeat("a", mcpLineHead) + strings.Repeat("b", 100) + strings.Repeat("c", mcpLineTail))
	if !strings.HasPrefix(over, strings.Repeat("a", mcpLineHead)+" …") || !strings.HasSuffix(over, "… "+strings.Repeat("c", mcpLineTail)) || !strings.Contains(over, "100 characters") || strings.Contains(over, "bb") {
		t.Errorf("%q", over)
	}
	if got := forAgent("a\r\nb\tc\rd"); got != mcpTextNotice+"\na\nb\tc\\u000dd" {
		t.Errorf("%q", got)
	}
	huge := forAgent("FIRST\n" + strings.Repeat(strings.Repeat("x", 500)+"\n", 500) + "LAST: FAILED")
	checkForAgent(t, "huge", huge)
	if !strings.Contains(huge, "\nFIRST\n") || !strings.HasSuffix(huge, "LAST: FAILED") {
		t.Error("start and verdict")
	}
}
