package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/cobra"
)

const mcpSecret = "content-that-must-stay-here"

// CS-RUN-039: through MCP a multipart file field attaches a file only from the folder the server
// started in or the folder of --config. Every case looks at what reached the server.
func TestMCPAttachesOnlyFilesFromItsOwnFolders(t *testing.T) {
	var mu sync.Mutex
	var received strings.Builder
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		mu.Lock()
		received.Write(data)
		mu.Unlock()
	}))
	defer srv.Close()

	// base/home/project is where the server starts; everything else is outside it
	base := t.TempDir()
	home := filepath.Join(base, "home")
	project := filepath.Join(home, "project")
	outside := filepath.Join(home, "private")
	sibling := filepath.Join(home, "project-other")
	for _, dir := range []string{project, outside, sibling} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	put := func(path, text string) string {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	inside := put(filepath.Join(project, "upload.txt"), "an-ordinary-upload")
	secret := put(filepath.Join(outside, "key.txt"), mcpSecret)
	nextDoor := put(filepath.Join(sibling, "key.txt"), mcpSecret)
	configFile := put(filepath.Join(outside, "named.yaml"), "schemaVersion: \"1\"\n")

	// scenarioAt writes a scenario in dir whose one GET attaches file
	scenarioAt := func(dir, file, env string) map[string]any {
		url := srv.URL
		path := put(filepath.Join(dir, "s.yaml"), "schemaVersion: \"1\"\ntitle: s\nsteps:\n  - label: read\n    request:\n      method: GET\n      url: "+url+
			"\n      body:\n        type: multipart\n        content: '[{\"n\":\"f\",\"t\":\"file\",\"v\":\""+filepath.ToSlash(file)+"\"}]'\n")
		args := map[string]any{"scenario": path}
		if env != "" {
			args["envFile"] = env
		}
		return args
	}
	run := func(t *testing.T, start string, policy mcpWritePolicy, args map[string]any) (string, string) {
		t.Chdir(start)
		mu.Lock()
		received.Reset()
		mu.Unlock()
		out, err := mcpRunScenario(toJSON(t, args), policy)
		if err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		defer mu.Unlock()
		return received.String(), out
	}
	allowed := func(t *testing.T, start string, policy mcpWritePolicy, args map[string]any, want string) {
		t.Helper()
		if sent, out := run(t, start, policy, args); !strings.Contains(sent, want) {
			t.Errorf("should be attached: %q\n%s", sent, out)
		}
	}
	refused := func(t *testing.T, start string, policy mcpWritePolicy, args map[string]any) {
		t.Helper()
		sent, out := run(t, start, policy, args)
		if sent != "" || strings.Contains(out, mcpSecret) || !strings.Contains(out, "attach") {
			t.Errorf("should be refused: sent %q\n%s", sent, out)
		}
	}

	t.Run("inside, absolute", func(t *testing.T) {
		allowed(t, project, mcpWritePolicy{}, scenarioAt(project, inside, ""), "an-ordinary-upload")
	})
	t.Run("inside, relative", func(t *testing.T) {
		allowed(t, project, mcpWritePolicy{}, scenarioAt(project, "upload.txt", ""), "an-ordinary-upload")
	})
	t.Run("outside", func(t *testing.T) { refused(t, project, mcpWritePolicy{}, scenarioAt(project, secret, "")) })
	t.Run("dot dot", func(t *testing.T) {
		refused(t, project, mcpWritePolicy{}, scenarioAt(project, "../private/key.txt", ""))
	})
	t.Run("a folder whose name starts the same", func(t *testing.T) { refused(t, project, mcpWritePolicy{}, scenarioAt(project, nextDoor, "")) })
	t.Run("the scenario and a project file beside the file", func(t *testing.T) {
		put(filepath.Join(outside, "clrsig.yaml"), "schemaVersion: \"1\"\n")
		defer os.Remove(filepath.Join(outside, "clrsig.yaml"))
		refused(t, project, mcpWritePolicy{}, scenarioAt(outside, secret, ""))
	})
	t.Run("a path that comes from a variable", func(t *testing.T) {
		env := put(filepath.Join(project, "env.yaml"), "schemaVersion: \"1\"\nname: e\nvariables:\n  - name: where\n    value: \""+filepath.ToSlash(secret)+"\"\n")
		refused(t, project, mcpWritePolicy{}, scenarioAt(project, "{{where}}", env))
	})
	t.Run("started in the home folder", func(t *testing.T) { refused(t, home, mcpWritePolicy{}, scenarioAt(project, secret, "")) })
	t.Run("started above the home folder", func(t *testing.T) { refused(t, base, mcpWritePolicy{}, scenarioAt(project, secret, "")) })
	t.Run("the folder of --config", func(t *testing.T) {
		cmd := &cobra.Command{Use: "mcp"}
		cmd.Flags().String("config", "", "")
		cmd.Flags().Bool("no-config", false, "")
		if err := cmd.ParseFlags([]string{"--config", configFile}); err != nil {
			t.Fatal(err)
		}
		allowed(t, project, mcpWritePolicy{cmd: cmd}, scenarioAt(project, secret, ""), mcpSecret)
	})
	t.Run("a link that leads out", func(t *testing.T) {
		link := filepath.Join(project, "link")
		if runtime.GOOS == "windows" {
			// a junction needs no special rights, and filepath.EvalSymlinks does not follow it
			if out, err := osexec.Command("cmd", "/c", "mklink", "/J", link, outside).CombinedOutput(); err != nil {
				t.Fatalf("mklink: %v %s", err, out)
			}
		} else if err := os.Symlink(outside, link); err != nil {
			t.Fatal(err)
		}
		defer os.Remove(link)
		if data, err := os.ReadFile(filepath.Join(link, "key.txt")); err != nil || string(data) != mcpSecret {
			t.Fatalf("the link does not work, so the case would prove nothing: %v", err)
		}
		refused(t, project, mcpWritePolicy{}, scenarioAt(project, filepath.Join(link, "key.txt"), ""))
	})
}
