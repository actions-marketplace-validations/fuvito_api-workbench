package openapi

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/redact"
	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

// Report is everything that can be told about a spec document.
type Report struct {
	// Loads says whether runs and checks can use the spec; LoadError is why not.
	Loads     bool
	LoadError error
	Title     string
	Version   string
	Issues    []SpecIssue
}

// Counts returns how many findings are errors and how many are warnings. Possible problems are
// neither: see Possible.
func (r *Report) Counts() (errs, warns int) {
	for _, i := range r.Issues {
		switch i.Severity {
		case SpecError:
			errs++
		case SpecWarning:
			warns++
		}
	}
	return errs, warns
}

// Possible is how many findings may or may not be errors.
func (r *Report) Possible() (n int) {
	for _, i := range r.Issues {
		if i.Severity == SpecPossible {
			n++
		}
	}
	return n
}

func severityRank(s string) int {
	switch s {
	case SpecError:
		return 0
	case SpecWarning:
		return 1
	}
	return 2
}

// IssueGroup is the findings of one check and severity. Why is said once for all of them; Fix too
// when it is the same for each, and is empty when it is not.
type IssueGroup struct {
	Check    string
	Severity string
	Why      string
	Fix      string
	Issues   []SpecIssue
}

// Groups returns the findings by check, errors first.
func (r *Report) Groups() []IssueGroup {
	var out []IssueGroup
	for _, i := range r.Issues {
		n := len(out) - 1
		if n < 0 || out[n].Check != i.Check || out[n].Severity != i.Severity {
			out = append(out, IssueGroup{Check: i.Check, Severity: i.Severity, Why: i.Why, Fix: i.Fix})
			n++
		}
		if out[n].Fix != i.Fix {
			out[n].Fix = ""
		}
		out[n].Issues = append(out[n].Issues, i)
	}
	return out
}

// Inspect reports on a spec, also one that is refused. Whether it loads is decided by ParseBytes,
// so nothing here changes what a run accepts. A refused document lists every fault found in one
// pass; the OpenAPI library does not find every one everywhere, and a document that cannot be read
// at all stops at its first.
func Inspect(data []byte, format string) Report {
	spec, loadErr := ParseBytes(data, format)
	r := Report{Loads: loadErr == nil, LoadError: loadErr}
	if loadErr == nil {
		r.Title, r.Version = spec.Info()
	}
	if errors.Is(loadErr, ErrWebPage) {
		r.Issues = []SpecIssue{{Check: "CS-SPEC-004", Severity: SpecError, Where: "the document", What: loadErr.Error(),
			Why: "There is no spec to read.", Fix: "Give the address or file of the spec itself."}}
		return r
	}

	faults, doc := validationFaults(data)
	if doc != nil {
		var lint []SpecIssue
		if loadErr == nil {
			lint = spec.Lint()
		} else {
			lint = lintAnyway(doc)
		}
		// lint names only the first wrong example; the faults below name each
		lint = slices.DeleteFunc(lint, func(i SpecIssue) bool {
			return i.Check == "CS-SPEC-003" || i.Check == "CS-SPEC-005"
		})
		r.Issues = append(append(faults, lint...), possibleProblems(data, doc)...)
	} else {
		r.Issues = faults
	}
	if loadErr != nil && !slices.ContainsFunc(r.Issues, func(i SpecIssue) bool { return i.Check == "CS-SPEC-006" }) {
		r.Issues = append([]SpecIssue{refusal(loadErr.Error())}, r.Issues...)
	}
	locate(data, r.Issues)
	slices.SortStableFunc(r.Issues, func(a, b SpecIssue) int {
		if a.Severity != b.Severity {
			return severityRank(a.Severity) - severityRank(b.Severity)
		}
		return strings.Compare(a.Check, b.Check)
	})
	return r
}

func refusal(what string) SpecIssue {
	return SpecIssue{Check: "CS-SPEC-006", Severity: SpecError, Where: "the document", What: redact.Credentials(what),
		Why: "The document breaks the OpenAPI rules, so it is not loaded and nothing can be checked against it.",
		Fix: "Correct what the message says, at the place it names."}
}

// validationFaults is what the OpenAPI library finds wrong, one issue each. doc is nil when the
// document cannot be read at all.
func validationFaults(data []byte) (issues []SpecIssue, doc *openapi3.T) {
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = false
	doc, err := loader.LoadFromData(data)
	if err != nil {
		return []SpecIssue{refusal(firstLine(explainExternalRef(err).Error()))}, nil
	}
	// the library is not written to go on after every fault
	defer func() {
		if p := recover(); p != nil {
			issues = []SpecIssue{refusal(fmt.Sprintf("the document could not be examined further: %v", p))}
		}
	}()
	restore := setAsideNonJSONExamples(doc)
	defer restore()
	all := messages(doc.Validate(context.Background(), openapi3.EnableMultiError()))
	// what is only reported while examples and defaults are checked is about one of them
	others := map[string]int{}
	for _, m := range messages(doc.Validate(context.Background(), openapi3.DisableExamplesValidation(), openapi3.DisableSchemaDefaultsValidation(), openapi3.EnableMultiError())) {
		others[m.text]++
	}
	for _, m := range all {
		var issue SpecIssue
		var twins *openapi3.ConflictingPathsError
		switch {
		case errors.As(m.err, &twins) && !shareAMethod(doc, twins.Path1, twins.Path2):
			issue = SpecIssue{Check: "CS-SPEC-005", Severity: SpecWarning, What: m.text,
				Why: "OpenAPI does not allow two paths that differ only in a parameter name. The spec still loads because no method is declared on both; other tools may refuse it.",
				Fix: "Give both paths the same parameter name and declare the methods under one path."}
			issue.Where = twins.Path1 + " and " + twins.Path2
		case others[m.text] == 0:
			issue = SpecIssue{Check: "CS-SPEC-003", Severity: SpecWarning, What: m.text,
				Why: "Examples and defaults are documentation and test data; one that breaks its schema misleads readers, and a request generated from it may be refused.",
				Fix: "Correct the example or default."}
		default:
			others[m.text]--
			issue = refusal(m.text)
		}
		issue.What = redact.Credentials(issue.What)
		if issue.Where == "" || issue.Where == "the document" {
			issue.Where, issue.Operation = placeOf(issue.What)
		}
		issues = append(issues, issue)
	}
	return issues, doc
}

type message struct {
	text string
	err  error
}

// messages flattens the library's nested lists of errors, keeping the words each level adds.
func messages(err error) []message {
	var out []message
	var walk func(e error, prefix string)
	walk = func(e error, prefix string) {
		if many, ok := e.(openapi3.MultiError); ok {
			for _, child := range many {
				walk(child, prefix)
			}
			return
		}
		var many openapi3.MultiError
		if inner := errors.Unwrap(e); inner != nil && errors.As(inner, &many) {
			walk(inner, prefix+strings.TrimSuffix(e.Error(), inner.Error()))
			return
		}
		out = append(out, message{firstLine(prefix + e.Error()), e})
	}
	if err != nil {
		walk(err, "")
	}
	return out
}

func lintAnyway(doc *openapi3.T) (out []SpecIssue) {
	defer func() {
		if recover() != nil {
			out = nil
		}
	}()
	return (&Spec{doc: doc}).Lint()
}

var (
	reComponent = regexp.MustCompile(`^invalid components: (\w+) "([^"]+)"`)
	rePathOp    = regexp.MustCompile(`^invalid paths: invalid path (\S+?): invalid operation (\w+)`)
	rePath      = regexp.MustCompile(`^invalid paths: invalid path (\S+?):`)
	reOperation = regexp.MustCompile(`operations? "?([A-Z]+) (/[^\s"]*)"?`)
)

// placeOf reads from a message of the library which part of the document it is about.
func placeOf(what string) (where, operation string) {
	if m := reComponent.FindStringSubmatch(what); m != nil {
		return "components." + m[1] + "s." + m[2], ""
	}
	if m := rePathOp.FindStringSubmatch(what); m != nil {
		op := OperationKey(m[2], m[1])
		return op, op
	}
	if m := rePath.FindStringSubmatch(what); m != nil {
		return m[1], ""
	}
	if m := reOperation.FindStringSubmatch(what); m != nil {
		op := OperationKey(m[1], m[2])
		return op, op
	}
	if rest, ok := strings.CutPrefix(what, "invalid "); ok {
		section, _, _ := strings.Cut(rest, ":")
		return section, ""
	}
	return "the document", ""
}

var reYAMLLine = regexp.MustCompile(`\bline (\d+)`)

// locate gives each issue the line of the operation, path or component it names. The library does
// not say where a fault is, so this is the start of that part, not of the faulty field.
func locate(data []byte, issues []SpecIssue) {
	if len(issues) == 0 {
		return
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		for i := range issues {
			if m := reYAMLLine.FindStringSubmatch(issues[i].What); m != nil {
				issues[i].Line, _ = strconv.Atoi(m[1])
			}
		}
		return
	}
	root := doc.Content[0]
	// indexed once: a large spec has hundreds of findings
	index := map[string]map[string]*yaml.Node{}
	lines := map[*yaml.Node]int{}
	child := func(parentID string, n *yaml.Node, key string) *yaml.Node {
		m, ok := index[parentID]
		if !ok {
			m = map[string]*yaml.Node{}
			if n != nil && n.Kind == yaml.MappingNode {
				for i := 0; i+1 < len(n.Content); i += 2 {
					m[n.Content[i].Value] = n.Content[i+1]
					lines[n.Content[i+1]] = n.Content[i].Line
				}
			}
			index[parentID] = m
		}
		return m[key]
	}
	line := func(keys ...string) int {
		n, id, at := root, "", 0
		for _, k := range keys {
			if n = child(id, n, k); n == nil {
				return 0
			}
			id, at = id+"\x00"+k, lines[n]
		}
		return at
	}
	for i := range issues {
		issue := &issues[i]
		if issue.Line > 0 {
			continue
		}
		// lint names a place such as "components.schemas.S.items" or "GET /x response 200"
		switch {
		case issue.Operation != "":
			method, path, _ := strings.Cut(issue.Operation, " ")
			issue.Line = line("paths", path, strings.ToLower(method))
		case strings.HasPrefix(issue.Where, "components."):
			parts := strings.SplitN(issue.Where, ".", 4)
			if len(parts) >= 3 {
				name, _, _ := strings.Cut(parts[2], "[")
				issue.Line = line("components", parts[1], name)
			}
		case strings.HasPrefix(issue.Where, "/"):
			path, _, _ := strings.Cut(issue.Where, " and ")
			issue.Line = line("paths", path)
		default:
			issue.Line = line(issue.Where)
		}
	}
}
