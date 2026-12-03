package openapi

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
)

// A published spec is often not quite valid, and a document nobody here can edit must still be
// usable. Two faults do not change what a request or a response is compared with, so they are
// accepted and reported by lint instead:
//
//   - an example or a default that does not fit its schema (neither is compared with anything a
//     server sends);
//   - two paths that differ only in a parameter name, as long as no method is declared on both, so
//     that every request still has exactly one operation.
//
// Anything else still refuses the document.
func acceptHarmlessFaults(doc *openapi3.T, strict error) (example string, twins [][2]string, err error) {
	rest := doc.Validate(context.Background(), openapi3.DisableExamplesValidation(), openapi3.DisableSchemaDefaultsValidation(), openapi3.EnableMultiError())
	for _, e := range leafErrors(rest) {
		var conflict *openapi3.ConflictingPathsError
		if !errors.As(e, &conflict) || shareAMethod(doc, conflict.Path1, conflict.Path2) {
			return "", nil, e
		}
		twins = append(twins, [2]string{conflict.Path1, conflict.Path2})
	}
	// what is reported with them checked, and not without, is about an example or a default
	all := doc.Validate(context.Background(), openapi3.EnableMultiError())
	if all == nil {
		all = strict
	}
	for _, e := range leafErrors(all) {
		var conflict *openapi3.ConflictingPathsError
		if !errors.As(e, &conflict) {
			example = e.Error()
			break
		}
	}
	return example, twins, nil
}

func leafErrors(err error) []error {
	if err == nil {
		return nil
	}
	var many openapi3.MultiError
	if !errors.As(err, &many) {
		return []error{err}
	}
	var out []error
	for _, e := range many {
		out = append(out, leafErrors(e)...)
	}
	return out
}

func shareAMethod(doc *openapi3.T, a, b string) bool {
	first, second := doc.Paths.Value(a), doc.Paths.Value(b)
	if first == nil || second == nil {
		return true
	}
	other := second.Operations()
	for method := range first.Operations() {
		if other[method] != nil {
			return true
		}
	}
	return false
}

// layeredRouter asks one router after the other. The library's router stops at the first path that
// fits an address, whether or not it declares the method, so of two paths that differ only in a
// parameter name the second would never be found: its requests would pass as "not in the spec".
type layeredRouter []routers.Router

func (l layeredRouter) FindRoute(req *http.Request) (*routers.Route, map[string]string, error) {
	var first error
	for _, r := range l {
		route, params, err := r.FindRoute(req)
		if err == nil {
			return route, params, nil
		}
		if first == nil {
			first = err
		}
	}
	return nil, nil, first
}

// pathRouter matches paths the way the spec declares them: relative to a server's base path and
// whatever the host. Building the router with the servers in place would only match requests to
// the declared host and base path, so a bare path (what a report or a step carries) matched
// nothing and was silently skipped.
func (s *Spec) pathRouter() (routers.Router, error) {
	d := *s.doc
	d.Servers = nil
	if len(s.twinPaths) == 0 {
		return gorillamux.NewRouter(&d)
	}
	var layers []*openapi3.Paths
	placed := map[string][]int{}
	paths := s.doc.Paths.Keys()
	slices.Sort(paths)
	for _, path := range paths {
		shape := pathShape(path)
		n := len(placed[shape])
		placed[shape] = append(placed[shape], n)
		if n == len(layers) {
			layers = append(layers, openapi3.NewPathsWithCapacity(0))
		}
		layers[n].Set(path, s.doc.Paths.Value(path))
	}
	var out layeredRouter
	for _, p := range layers {
		layer := d
		layer.Paths = p
		r, err := gorillamux.NewRouter(&layer)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// pathShape is a path with the names of its parameters left out.
func pathShape(path string) string {
	var b strings.Builder
	inName := false
	for _, c := range path {
		switch {
		case c == '{':
			inName = true
			b.WriteRune(c)
		case c == '}':
			inName = false
			b.WriteRune(c)
		case !inName:
			b.WriteRune(c)
		}
	}
	return b.String()
}
