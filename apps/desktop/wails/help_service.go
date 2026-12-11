package main

import (
	_ "embed"
	"regexp"
	"strings"

	"github.com/fuvito/api-workbench/packages/core/checks"
)

//go:embed help/user-guide.md
var userGuideMarkdown string

//go:embed help/format-spec.md
var formatSpecMarkdown string

//go:embed help/example-scenario.md
var exampleScenarioMarkdown string

//go:embed help/ai-prompt.md
var aiPromptMarkdown string

// changelogMarkdown names the version in its first entry; the AI prompt links to that release's documents.
//
//go:embed help/changelog.md
var changelogMarkdown string

// whatWeCheckMarkdown is the catalog of what Clear Signal checks and does not check. The file is also
// the document the repository links to, and tests keep it in step with the code.
//
//go:embed help/what-we-check.md
var whatWeCheckMarkdown string

type HelpService struct{}

func NewHelpService() *HelpService { return &HelpService{} }

func (h *HelpService) GetUserGuide() string { return userGuideMarkdown }

func (h *HelpService) GetFormatSpec() string { return formatSpecMarkdown }

func (h *HelpService) GetExampleScenario() string { return exampleScenarioMarkdown }

// GetWhatWeCheck returns the catalog of checks, as shown in the Help panel's What We Check tab.
func (h *HelpService) GetWhatWeCheck() string { return whatWeCheckMarkdown }

// CheckRowIO is one row of the searchable table of checks.
type CheckRowIO struct {
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Section  string        `json:"section"`
	Severity string        `json:"severity,omitempty"`
	Cells    []CheckCellIO `json:"cells"`
}

// CheckCellIO is one more column of a row; its text is Markdown.
type CheckCellIO struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

// GetCheckTable returns the catalog's rows, for the Help panel's table.
func (h *HelpService) GetCheckTable() []CheckRowIO {
	rows := checks.ParseCatalog(whatWeCheckMarkdown)
	out := make([]CheckRowIO, len(rows))
	for i, r := range rows {
		out[i] = CheckRowIO{ID: r.ID, Title: r.Title, Section: r.Section, Severity: string(r.Severity), Cells: []CheckCellIO{}}
		for _, c := range r.Cells {
			out[i].Cells = append(out[i].Cells, CheckCellIO{Label: c.Label, Text: c.Text})
		}
	}
	return out
}

// GetAIPromptInstructions returns the page of the AI Prompt tab.
func (h *HelpService) GetAIPromptInstructions() string { return withDocumentsRef(aiPromptMarkdown) }

// GetAIPrompt returns the prompt to paste into an AI assistant: links to the two documents the
// instructions depend on, with what to do when they cannot be opened, then the instructions.
func (h *HelpService) GetAIPrompt() string {
	return buildAIPrompt(linkedDocuments(), aiPromptMarkdown)
}

// GetAIPromptComplete returns the same as one text that needs no web access: the instructions with
// both documents included. It is the file to attach when the assistant cannot open the links.
func (h *HelpService) GetAIPromptComplete() string {
	return buildAIPrompt(includedDocuments(), aiPromptMarkdown,
		"# Reference 1 — Format Specification\n\n"+strings.TrimSpace(formatSpecMarkdown),
		"# Reference 2 — Example Scenario\n\n"+strings.TrimSpace(exampleScenarioMarkdown))
}

var reRelease = regexp.MustCompile(`(?m)^## (\d+\.\d+\.\d+(?:-[0-9A-Za-z.]+)?) — `)

// documentsRef is the tag whose documents describe this build. The main branch may already describe
// features this build does not have.
func documentsRef() string {
	if m := reRelease.FindStringSubmatch(changelogMarkdown); m != nil {
		return "v" + m[1]
	}
	return "main"
}

func withDocumentsRef(text string) string {
	return strings.ReplaceAll(text, "CLRSIG_REF", documentsRef())
}

const documentLinks = `1. Format Specification: https://raw.githubusercontent.com/fuvito/api-workbench/CLRSIG_REF/apps/desktop/wails/help/format-spec.md
2. Example Scenario: https://raw.githubusercontent.com/fuvito/api-workbench/CLRSIG_REF/apps/desktop/wails/help/example-scenario.md`

func linkedDocuments() string {
	return withDocumentsRef("# Read these two documents first\n\nThe instructions below depend on two documents of Clear Signal CLRSIG_REF:\n\n" + documentLinks + `

Open both before you do anything else, then say in one line that you have read them.

If you cannot open both completely (no web access, an error, a cut-off page), stop there. Do not write anything from memory and do not guess the file format. Ask the user to download the documents and attach them to this chat: in Clear Signal, **Help → AI Prompt → Download** saves one file that holds these instructions and both documents; or they can open the two links in a browser and save the pages. Continue only when you have both.`)
}

func includedDocuments() string {
	return withDocumentsRef("# The documents\n\nThe two documents the instructions depend on are included at the end of this text, as Reference 1 and Reference 2. There is nothing to open. They are also published for Clear Signal CLRSIG_REF:\n\n" + documentLinks)
}

// buildAIPrompt joins the parts: what says where the documents are, the instructions, and any
// documents that are included. The human-facing introduction of the instructions (everything before
// the first horizontal rule) is left out, because it describes the UI rather than telling the
// assistant what to do.
func buildAIPrompt(documents, instructions string, included ...string) string {
	lf := func(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
	instructions = lf(instructions)
	if _, rest, found := strings.Cut(instructions, "\n---\n"); found {
		instructions = rest
	}
	parts := []string{documents, instructions}
	parts = append(parts, included...)
	for i, p := range parts {
		parts[i] = strings.TrimSpace(lf(p))
	}
	return strings.Join(parts, "\n\n---\n\n") + "\n"
}
