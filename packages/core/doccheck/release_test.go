package doccheck

import (
	"bytes"
	"os"
	osexec "os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func repoFile(t *testing.T, parts ...string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(append([]string{"..", "..", ".."}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

var reBrewTap = regexp.MustCompile(`brew tap fuvito/api-workbench[^\n` + "`" + `)']*`)

// `brew tap user/name` alone clones github.com/user/homebrew-name. There is no such repository: the
// formula lives in this one, so the tap needs the address. Up to 0.13.1 the documents left it out,
// and the Homebrew install could not work.
func TestBrewTapGivesTheRepositoryAddress(t *testing.T) {
	const want = "brew tap fuvito/api-workbench https://github.com/fuvito/api-workbench"
	found := 0
	check := func(rel, text string) {
		for i, line := range strings.Split(text, "\n") {
			for _, m := range reBrewTap.FindAllString(line, -1) {
				found++
				if !strings.HasPrefix(strings.TrimSpace(m), want) {
					t.Errorf("%s:%d says %q; write %q", rel, i+1, strings.TrimSpace(m), want)
				}
			}
		}
	}
	currentDocs(t, check)
	check(".github/workflows/smoke.yml", repoFile(t, ".github", "workflows", "smoke.yml"))
	checkBrewInstallNames(t)
	if found < 3 {
		t.Fatalf("only %d brew tap lines were found, so little was checked", found)
	}
}

type workflowFile struct {
	On   map[string]any `yaml:"on"`
	Jobs map[string]struct {
		If    string            `yaml:"if"`
		Needs any               `yaml:"needs"`
		Uses  string            `yaml:"uses"`
		With  map[string]string `yaml:"with"`
		Steps []struct {
			Name string `yaml:"name"`
			Uses string `yaml:"uses"`
			Run  string `yaml:"run"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func workflow(t *testing.T, name string) workflowFile {
	t.Helper()
	var w workflowFile
	if err := yaml.Unmarshal([]byte(repoFile(t, ".github", "workflows", name)), &w); err != nil {
		t.Fatalf("%s is not valid YAML: %v", name, err)
	}
	return w
}

// No job of the release may run unless the tag is the version the documents name: each one waits for
// check-notes, directly or through the jobs it waits for.
func TestNothingIsReleasedBeforeTheNotesAreChecked(t *testing.T) {
	release := workflow(t, "release.yml")
	check, ok := release.Jobs["check-notes"]
	if !ok || !slices.ContainsFunc(check.Steps, func(s struct {
		Name string `yaml:"name"`
		Uses string `yaml:"uses"`
		Run  string `yaml:"run"`
	}) bool {
		return s.Run == `python3 scripts/check_release_notes.py "$TAG"`
	}) {
		t.Fatalf("release.yml has no check-notes job that runs the script: %+v", check)
	}
	var waits func(name string) bool
	waits = func(name string) bool {
		list, _ := release.Jobs[name].Needs.([]any)
		for _, n := range list {
			if n == "check-notes" || waits(n.(string)) {
				return true
			}
		}
		return false
	}
	for name := range release.Jobs {
		if name != "check-notes" && !waits(name) {
			t.Errorf("release.yml job %s does not wait for check-notes", name)
		}
	}
}

// The smoke checks run only at a release, so a mistake in them would show when it is too late to
// notice calmly: here their shape and the syntax of their scripts are checked on every change.
func TestTheReleaseRunsTheSmokeChecksAfterPublishing(t *testing.T) {
	release := workflow(t, "release.yml")
	job, ok := release.Jobs["smoke"]
	if !ok || job.Uses != "./.github/workflows/smoke.yml" || job.With["tag"] != "${{ github.ref_name }}" {
		t.Fatalf("release.yml must call smoke.yml with the tag: %+v", job)
	}
	var needs []string
	if list, ok := job.Needs.([]any); ok {
		for _, n := range list {
			needs = append(needs, n.(string))
		}
	}
	// the release must exist (publish) and the formula must name it (update-tap)
	for _, n := range []string{"publish", "update-tap"} {
		if !slices.Contains(needs, n) {
			t.Errorf("smoke must wait for %s, needs %v", n, needs)
		}
	}

	smoke := workflow(t, "smoke.yml")
	for _, trigger := range []string{"workflow_call", "workflow_dispatch"} {
		if _, ok := smoke.On[trigger]; !ok {
			t.Errorf("smoke.yml has no %s trigger", trigger)
		}
	}
	for _, name := range []string{"docker", "action", "homebrew"} {
		if _, ok := smoke.Jobs[name]; !ok {
			t.Errorf("smoke.yml has no %s job", name)
		}
	}
	bash, err := osexec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not available to check the scripts")
	}
	for id, j := range smoke.Jobs {
		for _, step := range j.Steps {
			// A value from outside must reach a script through env:, never be pasted into it.
			if strings.Contains(step.Run, "${{") {
				t.Errorf("smoke.yml %s, step %q pastes an expression into its script", id, step.Name)
			}
			if step.Run == "" {
				continue
			}
			cmd := osexec.Command(bash, "-n")
			cmd.Stdin = bytes.NewReader([]byte(step.Run))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("smoke.yml %s, step %q is not valid bash: %v\n%s", id, step.Name, err, out)
			}
		}
	}
}

// A pre-release tag (with a hyphen, such as v1.2.3-rc.1) publishes files for trying, nothing more:
// it must not become the Docker image "latest", move Homebrew and Scoop, or be checked as if it had.
func TestAPreReleaseDoesNotReachLatestOrTheTaps(t *testing.T) {
	release := workflow(t, "release.yml")
	tap := release.Jobs["update-tap"]
	if !strings.Contains(tap.If, "contains(github.ref_name, '-')") || !strings.Contains(tap.If, "!") {
		t.Errorf("update-tap must be skipped for a tag with a hyphen, its condition is %q", tap.If)
	}
	var tagsStep string
	for _, step := range release.Jobs["docker"].Steps {
		if step.Name == "Choose the image tags" {
			tagsStep = step.Run
		}
	}
	if !strings.Contains(tagsStep, "*-*") || !strings.Contains(tagsStep, ":latest") {
		t.Errorf("the docker job must add :latest only for a tag without a hyphen, its step is %q", tagsStep)
	}
	if !strings.Contains(repoFile(t, ".github", "workflows", "release.yml"), "tags: ${{ steps.tags.outputs.tags }}") {
		t.Error("the image is not pushed with the tags that step chose")
	}
	smoke := release.Jobs["smoke"]
	if !strings.Contains(smoke.If, "!failure()") || !strings.Contains(smoke.If, "needs.publish.result == 'success'") {
		t.Errorf("smoke must still run when update-tap is skipped, its condition is %q", smoke.If)
	}
	if brew := workflow(t, "smoke.yml").Jobs["homebrew"]; !strings.Contains(brew.If, "contains(inputs.tag, '-')") {
		t.Errorf("the Homebrew smoke check must be skipped for a pre-release, its condition is %q", brew.If)
	}
}

// The packaging script and the post-release smoke job must name the .deb the same way. GitHub renames
// a release file that has a ~ in its name, so the name keeps the tag's hyphen. The first pre-release
// found out: the smoke job asked for 0.24.0~rc.1 and the file was published as 0.24.0.rc.1.
func TestTheSmokeJobAsksForTheDebTheScriptNames(t *testing.T) {
	const name = "clear-signal_${version}_amd64.deb"
	if !strings.Contains(repoFile(t, "scripts", "package-linux.sh"), name) {
		t.Errorf("scripts/package-linux.sh does not name the .deb %s", name)
	}
	smoke := repoFile(t, ".github", "workflows", "smoke.yml")
	if !strings.Contains(smoke, "clear-signal_${version}_amd64.deb") || strings.Contains(smoke, "~") {
		t.Error("smoke.yml must ask for clear-signal_${version}_amd64.deb and must not use a ~ in a file name")
	}
}

// macOS runners are scarce: the Action self-test waited 15 minutes for one and was cancelled, and a
// green change turned red. The macOS leg runs only when the Action's files change, and when that
// cannot be decided it runs: a gate that guesses "skip" would hide a break.
func TestTheMacOSActionSelfTestRunsOnlyWhenTheActionChangesAndOtherwiseWhenUnsure(t *testing.T) {
	ci := repoFile(t, ".github", "workflows", "ci.yml")
	for _, want := range []string{
		"os: ${{ fromJSON(needs.changes.outputs.action-systems) }}",
		`systems='["ubuntu-latest","macos-latest"]'`, // the default is everything
		`action\.yml`, `clrsig-action/action\.yml`, `\.github/workflows/ci\.yml`, `^examples/`,
		"No usable base commit",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml must contain %q", want)
		}
	}
	if strings.Count(ci, "macos-latest") != 1 {
		t.Errorf("macos-latest must appear only once, in the default of the changes job, found %d times", strings.Count(ci, "macos-latest"))
	}
	if !strings.Contains(ci, "needs: [core, changes]") {
		t.Error("the Action self-test must wait for the changes job")
	}
}

// The macOS downloads are published signed or not at all. A second, unsigned darwin build in
// release.yml would upload under the same artifact name and could be the one published.
func TestMacOSDownloadsComeOnlyFromTheSigningWorkflow(t *testing.T) {
	release := workflow(t, "release.yml")
	if got := release.Jobs["release-macos"].Uses; got != "./.github/workflows/macos-sign.yml" {
		t.Errorf("release-macos must use macos-sign.yml, it uses %q", got)
	}
	if strings.Contains(repoFile(t, ".github", "workflows", "release.yml"), "darwin/") ||
		strings.Contains(repoFile(t, ".github", "workflows", "release.yml"), "goos: darwin") {
		t.Error("release.yml must not build for darwin itself")
	}
	sign := repoFile(t, ".github", "workflows", "macos-sign.yml")
	for _, want := range []string{"--options runtime --timestamp", "notarytool submit", "stapler staple", "if: always()"} {
		if !strings.Contains(sign, want) {
			t.Errorf("macos-sign.yml must contain %q", want)
		}
	}
}

// The Windows downloads are published signed or not at all, like the macOS ones: release.yml must not
// build them itself, and the job that calls the signing workflow is the only one with id-token.
func TestWindowsDownloadsComeOnlyFromTheSigningWorkflow(t *testing.T) {
	text := repoFile(t, ".github", "workflows", "release.yml")
	release := workflow(t, "release.yml")
	if got := release.Jobs["release-windows"].Uses; got != "./.github/workflows/windows-sign.yml" {
		t.Errorf("release-windows must use windows-sign.yml, it uses %q", got)
	}
	for _, bad := range []string{"windows/amd64", "goos: windows", "iscc", "innosetup"} {
		if strings.Contains(text, bad) {
			t.Errorf("release.yml must not build for Windows itself, it contains %q", bad)
		}
	}
	if n := strings.Count(text, "id-token: write"); n != 1 {
		t.Errorf("only the release-windows job may have id-token: write, found %d", n)
	}
	if !strings.Contains(text, "secrets: inherit") {
		t.Error("release-windows needs secrets: inherit, the environment secrets are read by the called workflow")
	}
	if !strings.Contains(text, "needs: [release-windows, release-macos,") {
		t.Error("publish must wait for release-windows")
	}
}

// Only the signing job may request a signature, the installer holds the signed app, every signature is
// timestamped (the certificates live a few days), and the actions with signing rights are pinned.
func TestTheWindowsSigningWorkflowIsInTheRightOrder(t *testing.T) {
	sign := repoFile(t, ".github", "workflows", "windows-sign.yml")
	job := strings.Index(sign, "\n  sign:\n")
	if job < 0 || strings.Contains(sign[:job], "id-token") || !strings.Contains(sign[job:], "id-token: write") {
		t.Fatal("id-token: write must be given to the sign job only")
	}
	app := strings.Index(sign, "- name: Sign the app and the CLI")
	build := strings.Index(sign, "- name: Build the installer")
	installer := strings.Index(sign, "- name: Sign the installer")
	if app < 0 || app > build || build > installer {
		t.Error("the app is signed, then the installer is built, then it is signed")
	}
	if n := strings.Count(sign, "timestamp-rfc3161:"); n != strings.Count(sign, "uses: azure/artifact-signing-action@") {
		t.Errorf("every signing step needs a timestamp, found %d", n)
	}
	for _, use := range regexp.MustCompile(`uses: azure/[a-z-]+@(\S+)`).FindAllStringSubmatch(sign, -1) {
		if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(use[1]) {
			t.Errorf("an Azure action is used at %q, not at a commit", use[1])
		}
	}
}

// Wails is installed in CI and in the release at the version the app is built against, never at
// latest: the bindings check compares generated files, so another version would report drift.
func TestWorkflowsInstallTheWailsVersionOfTheApp(t *testing.T) {
	m := regexp.MustCompile(`github\.com/wailsapp/wails/v2 (v\d+\.\d+\.\d+)`).FindStringSubmatch(repoFile(t, "apps", "desktop", "wails", "go.mod"))
	if m == nil {
		t.Fatal("the Wails version was not found in go.mod")
	}
	found := 0
	for _, name := range []string{"ci.yml", "release.yml", "macos-sign.yml", "windows-sign.yml"} {
		for _, use := range regexp.MustCompile(`wails/v2/cmd/wails@(\S+)`).FindAllStringSubmatch(repoFile(t, ".github", "workflows", name), -1) {
			found++
			if use[1] != m[1] {
				t.Errorf("%s installs wails@%s, go.mod uses %s", name, use[1], m[1])
			}
		}
	}
	if found < 4 {
		t.Errorf("found %d wails installs; the workflows were expected to have 4", found)
	}
}

// CI regenerates the desktop bindings and runs both comparisons.
func TestCIChecksTheBindings(t *testing.T) {
	ci := repoFile(t, ".github", "workflows", "ci.yml")
	for _, want := range []string{
		"wails generate module",
		"git -c core.fileMode=false diff --exit-code -- apps/desktop/frontend/wailsjs",
		"git ls-files --others --exclude-standard apps/desktop/frontend/wailsjs",
		"python3 -m unittest discover -s scripts",
		"python3 scripts/check_bindings.py",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml does not run %q", want)
		}
	}
}

var reBrewShortName = regexp.MustCompile(`brew (?:install|upgrade|reinstall) clrsig\b`)

// Homebrew 6 refuses to load a formula from a tap that has not been trusted. Installing by the full
// name, fuvito/api-workbench/clrsig, trusts that one formula; the short name fails (seen on the
// macOS runner when the smoke checks first ran).
func checkBrewInstallNames(t *testing.T) {
	t.Helper()
	full := 0
	check := func(rel, text string) {
		for i, line := range strings.Split(text, "\n") {
			if m := reBrewShortName.FindString(line); m != "" {
				t.Errorf("%s:%d says %q; use the full name fuvito/api-workbench/clrsig", rel, i+1, m)
			}
			if strings.Contains(line, "brew install fuvito/api-workbench/clrsig") {
				full++
			}
		}
	}
	currentDocs(t, check)
	check(".github/workflows/smoke.yml", repoFile(t, ".github", "workflows", "smoke.yml"))
	if full < 3 {
		t.Errorf("only %d lines install by the full name, so little was checked", full)
	}
}
