// Package startspec plans a new workspace from an OpenAPI spec: a copy of the spec, the project file, the
// environments, one request file per operation and, when asked, read-only smoke scenarios. It only builds text; Apply writes it through
// scaffold, which never replaces a file and never writes outside the folder.
package startspec

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/conformance"
	"github.com/fuvito/api-workbench/packages/core/importer"
	"github.com/fuvito/api-workbench/packages/core/openapi"
	"github.com/fuvito/api-workbench/packages/core/reporting"
	"github.com/fuvito/api-workbench/packages/core/scaffold"
	"github.com/fuvito/api-workbench/packages/core/serialization"
)

// Source is the spec as it was read: a file, or a document fetched from an address.
type Source struct {
	Data []byte
	// Format is "yaml" or "json".
	Format string
	// Path is the file it was read from, or empty.
	Path string
	// URL is the address it was fetched from, or empty.
	URL string
}

// Info is what is shown about a spec before anything is made.
type Info struct {
	Title, Version string
	Operations     int
	// Reads are the GET and HEAD operations, which a read-only check sends.
	Reads int
	// Servers are the full addresses the spec declares. Empty when it declares none that can be used.
	Servers []string
}

var errSwagger = errors.New("this is a Swagger 2.0 spec. Start from a spec needs OpenAPI 3.0 or 3.1, which is what Check Conformance reads. File > Import OpenAPI makes request files from a Swagger 2.0 spec")

func parse(src Source) (*openapi.Spec, error) {
	if openapi.IsWebPage(src.Data) {
		if raw := openapi.RawFileAddress(src.URL); raw != "" {
			return nil, fmt.Errorf("that address is GitHub's page about the file (HTML), not the file. Use the address of the file itself: %s", raw)
		}
		return nil, openapi.ErrWebPage
	}
	if openapi.IsSwagger2(src.Data) {
		return nil, errSwagger
	}
	spec, err := openapi.ParseBytes(src.Data, src.Format)
	if err != nil {
		return nil, fmt.Errorf("the spec cannot be read: %w", err)
	}
	return spec, nil
}

// Inspect reads a spec and says what it holds.
func Inspect(src Source) (Info, error) {
	spec, err := parse(src)
	if err != nil {
		return Info{}, err
	}
	info := Info{Servers: spec.ServerURLs(src.URL)}
	info.Title, info.Version = spec.Info()
	for _, op := range spec.AllOperations() {
		info.Operations++
		if conformance.IsReadOnlyMethod(op.Method) {
			info.Reads++
		}
	}
	return info, nil
}

// Plan is what would be made, so that a preview and the creation show the same thing.
type Plan struct {
	Entries []scaffold.Entry
	// Spec is the copy of the spec, relative to the folder.
	Spec string
	// Needed are the values the requests take that the environment does not have yet.
	Needed []scaffold.NeededValue
	// Requests is the number of request files.
	Requests int
	// Scenarios are the smoke scenario files, SmokeSteps their steps, and LeftOut the operations that
	// got none. All empty unless they were asked for.
	Scenarios  []string
	SmokeSteps int
	LeftOut    []LeftOut
}

// Options are what the user chose.
type Options struct {
	// Server is the address the requests go to.
	Server string
	// Smoke asks for read-only smoke scenarios.
	Smoke bool
	// Folder is where the workspace will be, for the values its environment may already have. Only
	// the smoke scenarios depend on it.
	Folder string
}

// Build plans the workspace.
func Build(src Source, o Options) (Plan, error) {
	spec, err := parse(src)
	if err != nil {
		return Plan{}, err
	}
	server := strings.TrimRight(strings.TrimSpace(o.Server), "/")
	if err := checkServer(server); err != nil {
		return Plan{}, err
	}
	// the requests take the server from the environment, so another server needs one change
	requests, err := openapi.GenerateRequests(spec, "{{baseUrl}}")
	if err != nil {
		return Plan{}, fmt.Errorf("no requests could be made from the spec: %w", err)
	}
	needed, err := Needed(spec, server)
	if err != nil {
		return Plan{}, err
	}
	title, _ := spec.Info()
	plan := Plan{Spec: "specs/" + specName(src, title), Needed: scaffold.Listable(needed)}
	plan.Needed = slices.DeleteFunc(plan.Needed, func(v scaffold.NeededValue) bool { return v.Name == "baseUrl" })

	project := scaffold.ProjectEntries(scaffold.ProjectOptions{Spec: plan.Spec, BaseURL: server, Needed: needed, Source: shownAddress(src.URL)})
	for _, e := range project {
		// the folders for requests and specs come with their files
		if e.Dir && (e.Path == "requests" || e.Path == "specs") {
			continue
		}
		plan.Entries = append(plan.Entries, e)
	}
	plan.Entries = append(plan.Entries, scaffold.Entry{Path: plan.Spec, Content: string(src.Data)})

	taken := map[string]bool{}
	for _, gr := range requests {
		data, err := serialization.WriteRequest(gr.Request, "yaml")
		if err != nil {
			return Plan{}, fmt.Errorf("the request for %s %s cannot be written: %w", gr.Request.Method, gr.Path, err)
		}
		stem := importer.RequestStem(title, gr.Tags, string(gr.Request.Method), gr.Path, gr.OperationID, gr.Request.Title)
		name := stem + ".yaml"
		// two operations may give the same name; letter case does not tell files apart everywhere
		for n := 2; taken[strings.ToLower(name)]; n++ {
			name = fmt.Sprintf("%s-%d.yaml", stem, n)
		}
		taken[strings.ToLower(name)] = true
		plan.Entries = append(plan.Entries, scaffold.Entry{Path: name, Content: string(data)})
		plan.Requests++
	}
	if o.Smoke {
		if err := smoke(&plan, spec, server, o.Folder); err != nil {
			return Plan{}, err
		}
	}
	return plan, nil
}

// Apply writes the plan into folder, or with dryRun only says what it would do. A file that is there
// already is kept.
func Apply(folder string, plan Plan, dryRun bool) (scaffold.Outcome, error) {
	if strings.TrimSpace(folder) == "" {
		return scaffold.Outcome{}, errors.New("choose a folder")
	}
	if !filepath.IsAbs(folder) {
		return scaffold.Outcome{}, fmt.Errorf("%s is not a full folder path", folder)
	}
	return scaffold.Apply(folder, plan.Entries, dryRun)
}

// Needed lists the values the requests of every operation take. Writes are included, although a new
// project is read-only, so turning them on needs nothing new.
func Needed(spec *openapi.Spec, server string) ([]scaffold.NeededValue, error) {
	list, err := conformance.ListNeeds(spec, server, nil, conformance.Options{})
	if err != nil {
		return nil, err
	}
	names, _ := list.Names()
	var out []scaffold.NeededValue
	for _, name := range names {
		v := scaffold.NeededValue{Name: name, Secret: reporting.IsCredential(list, name)}
		for _, op := range list.Operations {
			if slices.Contains(op.Needs, name) {
				v.UsedBy = append(v.UsedBy, op.Method+" "+op.SpecPath)
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func checkServer(server string) error {
	u, err := url.Parse(server)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || strings.ContainsAny(server, "{} \t\r\n") {
		return fmt.Errorf("the server must be a full http or https address, for example http://localhost:8080 (got %q)", server)
	}
	if u.User != nil {
		return errors.New("the server address holds a user name or password. Leave them out: credentials belong in the environment, as ${NAME}")
	}
	return nil
}

// specName is the file name of the copy: the name of the file or of the address, otherwise the title.
func specName(src Source, title string) string {
	ext := ".yaml"
	if src.Format == "json" {
		ext = ".json"
	}
	candidates := []string{}
	if src.Path != "" {
		candidates = append(candidates, strings.TrimSuffix(filepath.Base(src.Path), filepath.Ext(src.Path)))
	}
	if u, err := url.Parse(src.URL); src.URL != "" && err == nil {
		base := path.Base(u.Path)
		candidates = append(candidates, strings.TrimSuffix(base, path.Ext(base)))
	}
	for _, c := range append(candidates, title) {
		if name := strings.Trim(importer.SanitizeDirName(c), "-"); name != "" {
			return name + ext
		}
	}
	return "openapi" + ext
}

// shownAddress is the address as it may be written into a file: no password and no query, where
// tokens are often put.
func shownAddress(address string) string {
	u, err := url.Parse(address)
	if address == "" || err != nil {
		return ""
	}
	u.User, u.RawQuery, u.Fragment = nil, "", ""
	return u.String()
}
