package main

import (
	"fmt"
	"strings"
	"testing"
)

// A client may ping to see whether the server is alive; MCP says the receiver must answer with an
// empty result.
func TestMCPAnswersPing(t *testing.T) {
	replies := rpcExchange(t, `{"jsonrpc":"2.0","id":7,"method":"ping"}`)
	if len(replies) != 1 || replies[0]["error"] != nil {
		t.Fatalf("replies: %v", replies)
	}
	result, ok := replies[0]["result"].(map[string]any)
	if !ok || len(result) != 0 || replies[0]["id"] != float64(7) {
		t.Errorf("want an empty result for id 7, got %v", replies[0])
	}
}

// A message that cannot be understood is answered, so a broken connection can be diagnosed, and the
// server goes on. The reply has no id member at all: the official MCP library rejects "id": null.
func TestMCPAnswersMessagesItCannotRead(t *testing.T) {
	for line, code := range map[string]float64{
		`{oops`:                               -32700,
		`[]`:                                  -32600,
		`"text"`:                              -32600,
		`{"jsonrpc":"2.0","id":1,"method":5}`: -32600,
	} {
		replies := rpcExchange(t, line, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
		if len(replies) != 2 {
			t.Errorf("%s: want an error and the next reply, got %v", line, replies)
			continue
		}
		failure, _ := replies[0]["error"].(map[string]any)
		if _, hasID := replies[0]["id"]; hasID || failure == nil || failure["code"] != code {
			t.Errorf("%s: want code %v and no id, got %v", line, code, replies[0])
		}
	}
}

// Notifications and blank lines still get no reply.
func TestMCPStaysSilentOnNotifications(t *testing.T) {
	replies := rpcExchange(t, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, ``, `   `,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`)
	if len(replies) != 0 {
		t.Errorf("want no replies, got %v", replies)
	}
}

// A call without arguments names what is missing, not a JSON parser's complaint.
func TestMCPToolCallWithoutArgumentsNamesWhatIsMissing(t *testing.T) {
	for tool, want := range map[string]string{
		"conform": "spec is required", "run_scenario": "scenario is required",
		"diff": "baseSpec and revisionSpec are required", "coverage": "workspace is required",
	} {
		for _, arguments := range []string{"", `,"arguments":null`} {
			replies := rpcExchange(t, fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":%q%s}}`, tool, arguments))
			if got := fmt.Sprint(replies); !strings.Contains(got, want) || !strings.Contains(got, "isError:true") {
				t.Errorf("%s%s: want %q, got %s", tool, arguments, want, got)
			}
		}
	}
}
