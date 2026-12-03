package reporting_test

import (
	"strings"
	"testing"

	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/reporting"
)

func TestSpecReportInHTMLAndMarkdown(t *testing.T) {
	refused := openapi.Inspect([]byte("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths:\n  /a:\n    get:\n      responses: {'200': {}}\ncomponents:\n  schemas:\n    S: {type: string, default: 4, description: '<script>x</script>'}\n    T: {type: object, required: [gone], properties: {a: {type: string}}}\n    U: {type: object, required: [lost], properties: {a: {type: string}}}\n"), "yaml")
	html, err := reporting.SpecHTML("https://user:hunter22pass@example.com/<spec>.yaml", &refused)
	if err != nil {
		t.Fatal(err)
	}
	md := string(reporting.SpecMarkdown("https://user:hunter22pass@example.com/<spec>.yaml", &refused))
	for name, out := range map[string]string{"html": string(html), "markdown": md} {
		for _, want := range []string{"DOES NOT LOAD", "there may be more", "CS-SPEC-006", "CS-SPEC-002", "CS-SPEC-003", "line 5", "gone", "lost", "example.com"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: no %q in\n%s", name, want, out)
			}
		}
		for _, never := range []string{"hunter22pass", "<spec>", "Extracted variable values"} {
			if strings.Contains(out, never) {
				t.Errorf("%s: holds %q", name, never)
			}
		}
	}
	fine := openapi.Inspect([]byte("openapi: 3.0.3\ninfo: {title: Fine, version: '1'}\npaths:\n  /a:\n    get:\n      operationId: a\n      responses: {'200': {description: ok}}\n"), "yaml")
	out := string(reporting.SpecMarkdown("fine.yaml", &fine))
	if !strings.Contains(out, "**LOADS**") || !strings.Contains(out, "0 errors, 0 warnings") || strings.Contains(out, "there may be more") {
		t.Errorf("%s", out)
	}
}
