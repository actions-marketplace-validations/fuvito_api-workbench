package openapi_test

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/openapi"
)

func TestARefOutsideTheDocumentSaysWhatToDo(t *testing.T) {
	for name, ref := range map[string]string{
		"another file":  "./schemas.yaml#/Thing",
		"a web address": "https://example.invalid/schemas.yaml#/Thing",
	} {
		spec := "openapi: 3.0.3\ninfo: {title: t, version: \"1\"}\npaths:\n  /a:\n    get:\n      responses:\n        \"200\":\n          description: ok\n          content:\n            application/json:\n              schema: {$ref: \"" + ref + "\"}\n"
		_, err := openapi.ParseBytes([]byte(spec), "yaml")
		if err == nil {
			t.Fatalf("%s: expected an error", name)
		}
		for _, want := range []string{ref[:strings.Index(ref, "#")], "disallowed external reference", "Combine the spec into one file first", "redocly bundle"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: the error lacks %q: %v", name, want, err)
			}
		}
	}
	if _, err := openapi.ParseBytes([]byte("openapi: ["), "yaml"); err == nil || strings.Contains(err.Error(), "Combine the spec") {
		t.Errorf("another parse error must not talk about splitting: %v", err)
	}
}
