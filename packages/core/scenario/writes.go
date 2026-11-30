package scenario

import (
	"fmt"
	"net/http"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

// WritingSteps names the enabled steps whose request is not a read, as `"label" (METHOD)`. Only GET
// and HEAD count as reads, so a method nobody thought of counts as a write. A step that failPolicy
// might skip is listed too: the answer must not depend on what a server replies. Call
// ResolveRequestRefs first; a step whose requestRef did not load has no request and is not sent.
func WritingSteps(s *domain.Scenario) []string {
	var out []string
	for _, step := range s.Steps {
		if step.Disabled || step.Request == nil {
			continue
		}
		switch method := string(step.Request.Method); method {
		case "", http.MethodGet, http.MethodHead:
		default:
			out = append(out, fmt.Sprintf("%q (%s)", step.Label, method))
		}
	}
	return out
}
