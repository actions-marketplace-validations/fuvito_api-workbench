package variables

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/domain"
)

// varPattern matches {{variableName}} references, allowing internal whitespace.
var varPattern = regexp.MustCompile(`\{\{\s*([^}]+?)\s*\}\}`)

// Resolver substitutes {{variable}} references from a merged set of values.
// Environment values may refer to process environment variables as ${NAME}; they are expanded
// here, when a run starts. Environment variables are loaded first; runtime variables (from scenario
// extractions) can be added with Set and take precedence.
type Resolver struct {
	allowed map[string]bool // the process variables ${NAME} may read; nil is all of them
	vars    map[string]string
	eng     *Engine
	errs    []error
	// unset holds, for each variable whose value rests on an unset ${NAME}, those references.
	// used collects the ones substituted since it was last cleared, and inRequest those that the
	// last request filled in uses.
	unset map[string][]EnvRef
	// failed holds, for each variable whose value a dynamic function could not make (its own, or
	// that of a value it is built from), why; everFailed keeps them all, in the order of
	// definition. A failure is reported where the value is used, not where it was defined.
	failed     map[string][]error
	everFailed []error
	used       []EnvRef
	inRequest  []EnvRef
}

// NewResolver builds a resolver whose dynamic values ({{$guid}}, {{$randomInt 1 9}}, …) use a
// fresh random seed.
func NewResolver(env *domain.Environment) *Resolver {
	return NewResolverWith(env, nil)
}

// NewResolverWith is NewResolver with a chosen engine (and so a chosen seed). A nil engine means
// a fresh random one. Environment values are evaluated here, once, in order: a value may use
// functions and the environment variables defined before it.
func NewResolverWith(env *domain.Environment, eng *Engine) *Resolver {
	if eng == nil {
		eng = NewEngine(RandomSeed())
	}
	r := &Resolver{vars: make(map[string]string), eng: eng, unset: map[string][]EnvRef{}, failed: map[string][]error{}}
	if env != nil {
		r.allowed = env.AllowedProcessVars
		for _, v := range env.Variables {
			if v.IsPlaceholder() {
				continue
			}
			r.define(v)
		}
	}
	return r
}

// define gives a variable its value and remembers the unset references it rests on: its own, and
// those of the variables its value is built from.
func (r *Resolver) define(v domain.EnvironmentVariable) {
	if v.Literal {
		r.vars[v.Name] = v.Value
		delete(r.unset, v.Name)
		delete(r.failed, v.Name)
		return
	}
	text, refs := v.Value, append([]EnvRef(nil), v.Unset...)
	if !v.Expanded {
		var names, refused []string
		text, names, refused = expandEnv(v.Value, r.allowed)
		for _, name := range names {
			refs = append(refs, EnvRef{Name: name, Var: v.Name})
		}
		for _, name := range refused {
			refs = append(refs, EnvRef{Name: name, Var: v.Name, NotAllowed: true})
		}
	}
	before, errsBefore := len(r.used), len(r.errs)
	r.vars[v.Name] = r.evaluate(text)
	var failures []error
	for _, e := range r.errs[errsBefore:] {
		// a failure of a value this one is built from already says which value it is
		if _, named := e.(valueError); !named {
			e = valueError{fmt.Errorf("the value of {{%s}} could not be made: %w", v.Name, e)}
			r.everFailed = append(r.everFailed, e)
		}
		failures = append(failures, e)
	}
	r.errs = r.errs[:errsBefore]
	if len(failures) > 0 {
		r.failed[v.Name] = failures
	} else {
		delete(r.failed, v.Name)
	}
	refs = append(refs, r.used[before:]...)
	r.used = r.used[:before]
	if len(refs) > 0 {
		r.unset[v.Name] = refs
	} else {
		delete(r.unset, v.Name)
	}
}

// lookup is Get for a value that is about to be used, so that what it rests on is noted.
func (r *Resolver) lookup(name string) (string, bool) {
	v, ok := r.vars[name]
	if ok {
		r.used = append(r.used, r.unset[name]...)
		r.errs = append(r.errs, r.failed[name]...)
	}
	return v, ok
}

// TakeUnset returns the unset ${NAME} references that the last request filled in by
// InterpolateRequest uses, each once, and clears them. Assertions filled in afterwards do not count.
func (r *Resolver) TakeUnset() []EnvRef {
	var out []EnvRef
	seen := map[EnvRef]bool{}
	for _, ref := range r.inRequest {
		if !seen[ref] {
			seen[ref] = true
			out = append(out, ref)
		}
	}
	r.inRequest = nil
	return out
}

// Get returns the current value of a variable.
func (r *Resolver) Get(name string) (string, bool) {
	v, ok := r.vars[name]
	return v, ok
}

// Engine returns the engine behind the resolver's dynamic values.
func (r *Resolver) Engine() *Engine { return r.eng }

// Define evaluates scenario variables in order and makes them available as {{name}}. Each value is
// generated once, here, and stays the same for the rest of the run. A value may use functions,
// environment variables and the scenario variables defined before it.
func (r *Resolver) Define(vars []domain.EnvironmentVariable) {
	for _, v := range vars {
		r.define(v)
	}
}

// TakeErrors returns the dynamic-value errors of what was filled in since the last call (an
// unknown function, a bad argument, …), each once, and clears them. They include those of the
// values that were used; one that no text used is not among them (see TakeAllErrors). A value that
// failed is left as written.
func (r *Resolver) TakeErrors() []error {
	errs := once(r.errs)
	r.errs = nil
	return errs
}

// TakeAllErrors is TakeErrors together with every value that could not be made, used or not, for
// a caller that sends nothing when anything is wrong.
func (r *Resolver) TakeAllErrors() []error {
	errs := once(append(append([]error(nil), r.everFailed...), r.errs...))
	r.errs, r.everFailed = nil, nil
	return errs
}

// valueError is a failure that already names the variable whose value could not be made.
type valueError struct{ error }

func once(errs []error) []error {
	var out []error
	seen := map[string]bool{}
	for _, e := range errs {
		if !seen[e.Error()] {
			seen[e.Error()] = true
			out = append(out, e)
		}
	}
	return out
}

func (r *Resolver) evaluate(s string) string {
	if !strings.Contains(s, "{{") {
		return s
	}
	return r.Interpolate(s)
}

// Set adds or overrides a runtime variable (e.g. extracted from a scenario step).
func (r *Resolver) Set(name, value string) {
	r.vars[name] = value
	delete(r.unset, name)
	delete(r.failed, name)
}

// Interpolate replaces all {{name}} references in s with their resolved values.
// Unresolved references are left unchanged.
func (r *Resolver) Interpolate(s string) string {
	return varPattern.ReplaceAllStringFunc(s, func(match string) string {
		name := strings.TrimSpace(match[2 : len(match)-2])
		if strings.HasPrefix(name, "$") {
			out, err := r.eng.CallWith(name, r.lookup)
			if err != nil {
				r.errs = append(r.errs, err)
				return match
			}
			return out
		}
		if val, ok := r.lookup(name); ok {
			return val
		}
		return match
	})
}

// InterpolateRequest returns a shallow copy of req with all string fields interpolated.
// The original request is not modified.
func (r *Resolver) InterpolateRequest(req *domain.Request) *domain.Request {
	resolved := *req
	before := len(r.used)
	defer func() {
		r.inRequest = append([]EnvRef(nil), r.used[before:]...)
		r.used = r.used[:before]
	}()

	resolved.URL = r.Interpolate(req.URL)

	if len(req.Headers) > 0 {
		resolved.Headers = make([]domain.Header, len(req.Headers))
		for i, h := range req.Headers {
			resolved.Headers[i] = domain.Header{
				Name:  h.Name,
				Value: r.Interpolate(h.Value),
			}
		}
	}

	if len(req.QueryParams) > 0 {
		resolved.QueryParams = make([]domain.QueryParam, len(req.QueryParams))
		for i, p := range req.QueryParams {
			resolved.QueryParams[i] = domain.QueryParam{
				Name:  p.Name,
				Value: r.Interpolate(p.Value),
			}
		}
	}

	if req.Body != nil {
		body := *req.Body
		body.Content = r.Interpolate(req.Body.Content)
		resolved.Body = &body
	}

	if req.Auth != nil {
		resolved.Auth = r.interpolateAuth(req.Auth)
	}

	return &resolved
}

func (r *Resolver) interpolateAuth(auth *domain.Auth) *domain.Auth {
	out := *auth
	switch auth.Type {
	case domain.AuthBearer:
		if auth.Bearer != nil {
			b := *auth.Bearer
			b.Token = r.Interpolate(auth.Bearer.Token)
			out.Bearer = &b
		}
	case domain.AuthBasic:
		if auth.Basic != nil {
			b := *auth.Basic
			b.Username = r.Interpolate(auth.Basic.Username)
			b.Password = r.Interpolate(auth.Basic.Password)
			out.Basic = &b
		}
	case domain.AuthAPIKey:
		if auth.APIKey != nil {
			a := *auth.APIKey
			a.Value = r.Interpolate(auth.APIKey.Value)
			out.APIKey = &a
		}
	}
	return &out
}
