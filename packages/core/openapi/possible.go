package openapi

import (
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"gopkg.in/yaml.v3"
)

// SpecPossible marks something that may or may not be an error: worth a look, and often intended.
// It changes neither whether a spec is in order nor an exit code.
const SpecPossible = "possible"

func possible(check, operation, where, what, why, fix string) SpecIssue {
	return SpecIssue{Check: check, Severity: SpecPossible, Operation: operation, Where: where, What: what, Why: why, Fix: fix}
}

// possibleProblems are the checks of Inspect whose findings may be intended.
func possibleProblems(data []byte, doc *openapi3.T) (out []SpecIssue) {
	defer func() {
		if recover() != nil {
			out = nil
		}
	}()
	out = unusedComponents(data)
	if doc.Paths == nil {
		return out
	}
	paths := doc.Paths.Map()
	for _, path := range sortedKeys(paths) {
		ops := paths[path].Operations()
		for _, method := range sortedKeys(ops) {
			op, key := ops[method], OperationKey(method, path)
			if op == nil || op.Responses == nil {
				continue
			}
			responses := op.Responses.Map()
			for _, code := range sortedKeys(responses) {
				if method == "HEAD" || !strings.HasPrefix(code, "2") || code == "204" || code == "205" {
					continue
				}
				if r := responses[code]; r != nil && r.Value != nil && !describesBody(r.Value) {
					out = append(out, possible("CS-SPEC-008", key, key+" response "+code,
						key+" response "+code+" declares no schema.",
						"This may be intended, for a response without a body. If there is one, nothing in it is checked.",
						"If the response has a body, declare its schema."))
				}
			}
			if secured(doc, op) && !slices.ContainsFunc([]string{"401", "403", "4XX", "default"}, func(c string) bool { return responses[c] != nil }) {
				out = append(out, possible("CS-SPEC-009", key, key,
					key+" requires credentials but declares no 401 or 403 response.",
					"This may be intended. Otherwise what the server answers to a caller without access is not described, and a check reports it as an undeclared status.",
					"Declare the response the server gives without access."))
			}
		}
	}
	return out
}

func describesBody(r *openapi3.Response) bool {
	if len(r.Content) == 0 {
		return false
	}
	for _, media := range r.Content {
		if media == nil || media.Schema == nil {
			return false
		}
	}
	return true
}

// secured reports whether every way of calling op needs credentials.
func secured(doc *openapi3.T, op *openapi3.Operation) bool {
	requirements := doc.Security
	if op.Security != nil {
		requirements = *op.Security
	}
	return len(requirements) > 0 && !slices.ContainsFunc(requirements, func(r openapi3.SecurityRequirement) bool { return len(r) == 0 })
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// unusedComponents are the components that no path refers to, directly or through another used one.
// It reads the document as written, because the loaded one has its references already followed.
func unusedComponents(data []byte) []SpecIssue {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return nil
	}
	components := mappingValue(doc.Content[0], "components")
	if components == nil {
		return nil
	}
	type component struct {
		section, name string
		line          int
		node          *yaml.Node
	}
	var all []component
	for _, section := range []string{"schemas", "parameters", "responses", "requestBodies", "headers"} {
		if m := mappingValue(components, section); m != nil && m.Kind == yaml.MappingNode {
			for i := 0; i+1 < len(m.Content); i += 2 {
				all = append(all, component{section, m.Content[i].Value, m.Content[i].Line, m.Content[i+1]})
			}
		}
	}
	if len(all) == 0 {
		return nil
	}

	used := map[string]bool{}
	var queue []*yaml.Node
	byID := map[string]*yaml.Node{}
	for _, c := range all {
		byID[c.section+"/"+c.name] = c.node
	}
	use := func(ref string) {
		rest, ok := strings.CutPrefix(ref, "#/components/")
		if !ok {
			return
		}
		parts := strings.SplitN(rest, "/", 3)
		if len(parts) < 2 {
			return
		}
		id := parts[0] + "/" + strings.NewReplacer("~1", "/", "~0", "~").Replace(parts[1])
		if n := byID[id]; n != nil && !used[id] {
			used[id] = true
			queue = append(queue, n)
		}
	}
	seen := map[*yaml.Node]bool{}
	var walk func(n *yaml.Node, skip *yaml.Node)
	walk = func(n, skip *yaml.Node) {
		if n == nil || n == skip || seen[n] {
			return
		}
		seen[n] = true
		if n.Kind == yaml.AliasNode {
			walk(n.Alias, skip)
			return
		}
		if ref := mappingValue(n, "$ref"); ref != nil {
			use(ref.Value)
		}
		if mapping := mappingValue(mappingValue(n, "discriminator"), "mapping"); mapping != nil && mapping.Kind == yaml.MappingNode {
			for i := 1; i < len(mapping.Content); i += 2 {
				v := mapping.Content[i].Value
				if !strings.Contains(v, "/") {
					v = "#/components/schemas/" + v
				}
				use(v)
			}
		}
		for _, child := range n.Content {
			walk(child, skip)
		}
	}
	walk(doc.Content[0], components)
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		walk(n, nil)
	}

	var out []SpecIssue
	for _, c := range all {
		if used[c.section+"/"+c.name] {
			continue
		}
		where := "components." + c.section + "." + c.name
		issue := possible("CS-SPEC-007", "", where, where+" is referred to by no path.",
			"This may be intended: a part kept for later, for other documents, or reached only through a discriminator without a mapping. Otherwise it is left over and misleads readers.",
			"Remove it if nothing needs it.")
		issue.Line = c.line
		out = append(out, issue)
	}
	slices.SortStableFunc(out, func(a, b SpecIssue) int { return strings.Compare(a.Where, b.Where) })
	return out
}
