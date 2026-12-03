package openapi

import (
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// SmokeOperation is one operation as a read-only smoke check would send it.
type SmokeOperation struct {
	GeneratedRequest
	// Success are the 2xx responses the operation declares: codes such as "200", or "2XX".
	Success []string
	// Refused says why the operation can never be a smoke check, whatever values there are. Request
	// is then not to be sent.
	Refused string
}

// SmokeOperations lists every operation of the spec for a read-only smoke check. A request carries the
// spec's own example, default or first enum value for a required parameter, in the path too, and a
// {{name}} where the spec gives none. It has no body.
func SmokeOperations(s *Spec, baseURL string) ([]SmokeOperation, error) {
	requests, err := GenerateRequests(s, baseURL)
	if err != nil {
		return nil, err
	}
	out := make([]SmokeOperation, 0, len(requests))
	for _, gr := range requests {
		item := s.doc.Paths.Value(gr.Path)
		op := item.GetOperation(string(gr.Request.Method))
		so := SmokeOperation{GeneratedRequest: gr}
		so.Refused = smokeRequest(s.doc, &so, withPathParameters(item, op))
		out = append(out, so)
	}
	return out, nil
}

func smokeRequest(doc *openapi3.T, so *SmokeOperation, op *openapi3.Operation) string {
	method := string(so.Request.Method)
	if method != http.MethodGet && method != http.MethodHead {
		return "not a GET or HEAD, so it may change data"
	}
	if op.RequestBody != nil && op.RequestBody.Value != nil && op.RequestBody.Value.Required {
		return "needs a request body"
	}
	so.Request.Body = nil
	if op.Responses != nil {
		for status := range op.Responses.Map() {
			if strings.HasPrefix(status, "2") {
				so.Success = append(so.Success, strings.ToUpper(status))
			}
		}
	}
	sort.Strings(so.Success)
	if len(so.Success) == 0 {
		return "declares no 2xx response"
	}
	if needsSignIn(doc, op) {
		if auth, cookie := authFor(doc, op); auth == nil && cookie == "" {
			return "needs a sign-in that cannot be made from the spec"
		}
	}
	for _, ref := range op.Parameters {
		if ref == nil || ref.Value == nil {
			continue
		}
		p := ref.Value
		if p.In != openapi3.ParameterInPath && !p.Required {
			continue
		}
		values := parameterValues(p)
		placeholder := "{{" + p.Name + "}}"
		if slices.Equal(values, []string{placeholder}) {
			continue
		}
		// the values are text from the spec: one that reads as a variable would send an environment value
		if slices.ContainsFunc(values, func(v string) bool { return strings.Contains(v, "{{") }) {
			return "the spec's example for " + p.Name + " looks like a variable"
		}
		if p.In != openapi3.ParameterInPath {
			continue
		}
		value := strings.Join(values, ",")
		// and one that changes the path would call another operation
		if value == "" || value == "." || value == ".." || strings.ContainsAny(value, "/\\?#%") {
			return "the spec's example for " + p.Name + " cannot be put into a path"
		}
		so.Request.URL = strings.ReplaceAll(so.Request.URL, placeholder, url.PathEscape(value))
	}
	return ""
}

func needsSignIn(doc *openapi3.T, op *openapi3.Operation) bool {
	reqs := securityRequirements(doc, op)
	return len(reqs) > 0 && !slices.ContainsFunc(reqs, func(r openapi3.SecurityRequirement) bool { return len(r) == 0 })
}

// MatchedPath is the path of the spec's operation that a response to method and path would be checked
// against. A literal path wins over a template, so it need not be the operation the request was made for.
func (s *Spec) MatchedPath(method, path string) (string, bool) {
	router, err := s.pathRouter()
	if err != nil {
		return "", false
	}
	httpReq, err := http.NewRequest(method, s.relativePath(path), nil)
	if err != nil {
		return "", false
	}
	route, _, err := router.FindRoute(httpReq)
	if err != nil {
		return "", false
	}
	return route.Path, true
}
