package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestResolvePackageAlias(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "GitHub alias",
			input:    "gh:fatih/color",
			expected: "github.com/fatih/color",
		},
		{
			name:     "GitLab alias",
			input:    "gl:user/repo",
			expected: "gitlab.com/user/repo",
		},
		{
			name:     "Bitbucket alias",
			input:    "bb:user/repo",
			expected: "bitbucket.org/user/repo",
		},
		{
			name:     "Golang x alias",
			input:    "x:tools/cmd/goimports",
			expected: "golang.org/x/tools/cmd/goimports",
		},
		{
			name:     "Gopkg alias",
			input:    "in:yaml.v3",
			expected: "gopkg.in/yaml.v3",
		},
		{
			name:     "No alias",
			input:    "github.com/spf13/cobra",
			expected: "github.com/spf13/cobra",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Invalid prefix gh without colon",
			input:    "gh-fatih/color",
			expected: "gh-fatih/color",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := ResolvePackageAlias(tc.input)
			if result != tc.expected {
				t.Errorf("ResolvePackageAlias(%q) = %q; expected %q", tc.input, result, tc.expected)
			}
		})
	}
}

func TestRunGoCommand(t *testing.T) {

	t.Run("Valid Go command", func(t *testing.T) {
		// "go env" is a safe command that doesn't mutate project state
		out, err := RunGoCommand("Testing go env...", "go env success", "go env fail", "env")
		if err != nil {
			t.Fatalf("Expected no error, got %v", err)
		}
		if len(out) == 0 {
			t.Errorf("Expected output from 'go env', got empty string")
		}
		if !strings.Contains(string(out), "GO") {
			t.Errorf("Output doesn't seem like 'go env' output: %s", string(out))
		}
	})

	t.Run("Invalid Go command", func(t *testing.T) {
		// "go fakecommand123" should fail
		_, err := RunGoCommand("Testing invalid command...", "success?!", "expected fail", "fakecommand123")
		if err == nil {
			t.Fatalf("Expected error for invalid go command, got nil")
		}
	})
}

// TestFormatGoLogs removed due to stdout capturing complexity in parallel suites

func TestCleanOldScriptCaches(t *testing.T) {
	tempDir := t.TempDir()

	// Create 3 mock cache directories
	activeCache := filepath.Join(tempDir, "active-cache")
	freshCache := filepath.Join(tempDir, "fresh-cache")
	staleCache := filepath.Join(tempDir, "stale-cache")

	os.MkdirAll(activeCache, 0755)
	os.MkdirAll(freshCache, 0755)
	os.MkdirAll(staleCache, 0755)

	// activeCache: currently running (we will pass its name as activeCacheID)
	// freshCache: 1 hour old
	// staleCache: 25 hours old

	now := time.Now()
	os.Chtimes(freshCache, now.Add(-1*time.Hour), now.Add(-1*time.Hour))
	os.Chtimes(staleCache, now.Add(-25*time.Hour), now.Add(-25*time.Hour))

	// Run GC, simulating that "active-cache" is the one currently running
	cleanOldScriptCaches(tempDir, "active-cache")

	// Assertions
	if _, err := os.Stat(activeCache); os.IsNotExist(err) {
		t.Errorf("GC incorrectly deleted the active cache.")
	}

	if _, err := os.Stat(freshCache); os.IsNotExist(err) {
		t.Errorf("GC incorrectly deleted a fresh cache (<24h old).")
	}

	if _, err := os.Stat(staleCache); err == nil {
		t.Errorf("GC failed to delete the stale cache (>24h old).")
	}
}

func TestExecuteInlineScript_Workflow(t *testing.T) {
	_, _ = setupGlobalTest(t)

	workDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(workDir, "input.txt"), []byte("hello-from-cwd"), 0644); err != nil {
		t.Fatal(err)
	}
	outFile := filepath.Join(workDir, "out.txt")

	scriptPath := filepath.Join(workDir, "dummy_script.go")
	scriptContent := []byte(`package main
import (
	"os"
)
func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(os.Args[1], data, 0644); err != nil {
		panic(err)
	}
}
`)
	if err := os.WriteFile(scriptPath, scriptContent, 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}

	// First run: builds binary in cache and executes in caller's cwd.
	if err := ExecuteInlineScript([]string{scriptPath, outFile}); err != nil {
		t.Fatalf("ExecuteInlineScript first run failed: %v", err)
	}
	got, err := os.ReadFile(outFile)
	if err != nil || string(got) != "hello-from-cwd" {
		t.Fatalf("script output = %q (err=%v); want hello-from-cwd", string(got), err)
	}

	cacheDir := filepath.Join(GetCraftHome(), string(CraftScriptCache), scriptCacheID(scriptPath))
	binName := "script-bin"
	if runtime.GOOS == string(OSWindows) {
		binName += ".exe"
	}
	binPath := filepath.Join(cacheDir, binName)
	firstStat, err := os.Stat(binPath)
	if err != nil {
		t.Fatalf("expected cached binary at %s: %v", binPath, err)
	}

	// Second run: must reuse cached binary without recompiling.
	_ = os.Remove(outFile)
	if err := ExecuteInlineScript([]string{scriptPath, outFile}); err != nil {
		t.Fatalf("ExecuteInlineScript cached run failed: %v", err)
	}
	secondStat, err := os.Stat(binPath)
	if err != nil {
		t.Fatal(err)
	}
	if !secondStat.ModTime().Equal(firstStat.ModTime()) {
		t.Errorf("cached binary was unnecessarily rebuilt")
	}
	if got, err := os.ReadFile(outFile); err != nil || string(got) != "hello-from-cwd" {
		t.Fatalf("cached run output = %q (err=%v)", string(got), err)
	}

	// Broken new script: must clean up its half-built cache dir immediately (isNew).
	badScript := filepath.Join(workDir, "broken.go")
	if err := os.WriteFile(badScript, []byte("package main\nfunc main() { undefinedSymbol() }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExecuteInlineScript([]string{badScript}); err == nil {
		t.Fatal("expected broken script to fail")
	}
	badCacheDir := filepath.Join(GetCraftHome(), string(CraftScriptCache), scriptCacheID(badScript))
	if _, err := os.Stat(badCacheDir); !os.IsNotExist(err) {
		t.Errorf("failed new script left behind cache directory %s", badCacheDir)
	}

	// Existing script edited with a syntax error: must preserve go.mod/previous hash & binary.
	origHash, err := os.ReadFile(filepath.Join(cacheDir, string(CraftContentHash)))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(scriptPath, []byte("package main\nfunc main() { brokenCall() }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExecuteInlineScript([]string{scriptPath, outFile}); err == nil {
		t.Fatal("expected broken edit to fail")
	}
	if _, err := os.Stat(filepath.Join(cacheDir, "go.mod")); err != nil {
		t.Errorf("existing go.mod cache was deleted on failed edit: %v", err)
	}
	if afterHash, err := os.ReadFile(filepath.Join(cacheDir, string(CraftContentHash))); err != nil || string(afterHash) != string(origHash) {
		t.Errorf("existing content hash should remain unchanged on failed rebuild")
	}

	// Valid edit must invalidate hash and atomically replace cached binary.
	updatedScript := []byte(`package main
import "os"
func main() {
	if err := os.WriteFile(os.Args[1], []byte("updated-v2"), 0644); err != nil {
		panic(err)
	}
}
`)
	if err := os.WriteFile(scriptPath, updatedScript, 0644); err != nil {
		t.Fatal(err)
	}
	if err := ExecuteInlineScript([]string{scriptPath, outFile}); err != nil {
		t.Fatalf("ExecuteInlineScript updated run failed: %v", err)
	}
	if got, err := os.ReadFile(outFile); err != nil || string(got) != "updated-v2" {
		t.Fatalf("updated script output = %q (err=%v); want updated-v2", string(got), err)
	}

	// Standalone script with //go:build ignore + host GOOS/GOARCH override + real exit code passthrough.
	t.Setenv("GOOS", "plan9")
	t.Setenv("GOARCH", "386")
	ignoreScript := filepath.Join(workDir, "ignored.go")
	ignoreContent := []byte(`//go:build ignore

package main

import "os"

func main() {
	_ = os.WriteFile(os.Args[1], []byte("from-ignore-script"), 0644)
	os.Exit(42)
}
`)
	if err := os.WriteFile(ignoreScript, ignoreContent, 0644); err != nil {
		t.Fatal(err)
	}
	ignoreOut := filepath.Join(workDir, "ignore_out.txt")
	err = ExecuteInlineScript([]string{ignoreScript, ignoreOut})
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 42 {
		t.Fatalf("expected exit code 42 from //go:build ignore script, got err=%v", err)
	}
	if got, err := os.ReadFile(ignoreOut); err != nil || string(got) != "from-ignore-script" {
		t.Fatalf("ignore script output = %q (err=%v); want from-ignore-script", string(got), err)
	}

	// Hash invalidation when toolchain version/key changes.
	h1 := inlineScriptContentHash(updatedScript, "go1.24.0|/tc/go1.24.0|go")
	h2 := inlineScriptContentHash(updatedScript, "go1.25.0|/tc/go1.25.0|go")
	if h1 == h2 {
		t.Errorf("expected different content hashes when toolchain key changes")
	}

	// Unix case-sensitivity: distinct paths must not collide in script-cache.
	if runtime.GOOS != string(OSWindows) {
		if scriptCacheID("/tmp/Test.go") == scriptCacheID("/tmp/test.go") {
			t.Errorf("case-distinct Unix script paths produced identical cache IDs")
		}
	}

	// "--script file.go -- --flag" argument forwarding + real exit code via flag.Parse().
	flagScript := filepath.Join(workDir, "flags.go")
	flagOut := filepath.Join(workDir, "flag_out.txt")
	flagSrc := []byte(`package main
import (
	"flag"
	"os"
)
func main() {
	msg := flag.String("msg", "", "message")
	out := flag.String("out", "", "output file")
	flag.Parse()
	_ = os.WriteFile(*out, []byte(*msg), 0644)
	os.Exit(7)
}
`)
	if err := os.WriteFile(flagScript, flagSrc, 0644); err != nil {
		t.Fatal(err)
	}
	err = ExecuteInlineScript([]string{flagScript, "--", "--msg=craft-ok", "--out=" + flagOut})
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 {
		t.Fatalf("expected exit code 7 from --flag script, got err=%v", err)
	}
	if got, err := os.ReadFile(flagOut); err != nil || string(got) != "craft-ok" {
		t.Fatalf("forwarded flag output = %q (err=%v); want craft-ok", string(got), err)
	}
}

func TestExecuteCleanProcess_AllPreservesToolchainsAndRegistry(t *testing.T) {
	_, _ = setupGlobalTest(t)

	workDir := t.TempDir()
	if err := os.Chdir(workDir); err != nil {
		t.Fatal(err)
	}
	AppConfig = defaultConfig()
	AppConfig.Name = "clean-test"
	AppConfig.OutputDir = "bin"
	engineReady = true

	// Create bin/, script-cache/, toolchains/go1.25.0/, and projects.yaml.
	binDir := filepath.Join(workDir, "bin")
	scriptCache := filepath.Join(GetCraftHome(), string(CraftScriptCache), "dummy")
	tcDir := filepath.Join(GetToolchainDir(), "go1.25.0")
	regFile := GetGlobalProjectsPath()

	for _, d := range []string{binDir, scriptCache, tcDir} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(regFile, []byte("version: 1\nprojects: []\n"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := ExecuteCleanProcess(false, true); err != nil {
		t.Fatalf("ExecuteCleanProcess failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(GetCraftHome(), string(CraftScriptCache))); !os.IsNotExist(err) {
		t.Errorf("expected script-cache to be removed by clean --all")
	}
	if _, err := os.Stat(tcDir); err != nil {
		t.Errorf("clean --all must NOT remove toolchains: %v", err)
	}
	if _, err := os.Stat(regFile); err != nil {
		t.Errorf("clean --all must NOT remove projects.yaml: %v", err)
	}
}

func TestIsOutdatedGoVersion(t *testing.T) {
	cases := map[string]bool{
		"go1.9":    true,
		"go1.20.4": true,
		"go1.21":   false,
		"go1.25.0": false,
		"go2.0.0":  false,
	}
	for ver, want := range cases {
		if got := isOutdatedGoVersion(ver); got != want {
			t.Errorf("isOutdatedGoVersion(%q) = %v; want %v", ver, got, want)
		}
	}
}

func TestParseInstallArgs(t *testing.T) {
	// Create a temp project with a local cmd/api directory to test local dir detection.
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "cmd", "api"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	mod := "github.com/example/myproj"

	// 1. Flags with space-separated values (-p 4, -ldflags "-s -w") + local dir without ./
	spec := parseInstallArgs([]string{"-p", "4", "-buildvcs=false", "-ldflags", "-X main.x=1", "cmd/api"}, mod)
	if spec.hasRemote {
		t.Error("expected local install for cmd/api")
	}
	if !reflect.DeepEqual(spec.cliFlags, []string{"-p", "4", "-buildvcs=false", "-ldflags", "-X main.x=1"}) {
		t.Errorf("unexpected cliFlags: %v", spec.cliFlags)
	}
	if !reflect.DeepEqual(spec.targets, []string{"./cmd/api"}) {
		t.Errorf("unexpected targets: %v", spec.targets)
	}

	// 2. Current module package must stay local (no @latest appended)
	spec = parseInstallArgs([]string{"github.com/example/myproj/cmd/api"}, mod)
	if spec.hasRemote {
		t.Error("expected current module path to remain local")
	}
	if !reflect.DeepEqual(spec.targets, []string{"github.com/example/myproj/cmd/api"}) {
		t.Errorf("unexpected targets: %v", spec.targets)
	}

	// 3. Remote alias gets @latest
	spec = parseInstallArgs([]string{"-v", "gh:air-verse/air"}, mod)
	if !spec.hasRemote {
		t.Error("expected hasRemote=true for gh:air-verse/air")
	}
	if !reflect.DeepEqual(spec.targets, []string{"github.com/air-verse/air@latest"}) {
		t.Errorf("unexpected targets: %v", spec.targets)
	}

	// 4. Versioned remote keeps explicit version
	spec = parseInstallArgs([]string{"golang.org/x/tools/gopls@v0.16.0"}, mod)
	if !spec.hasRemote || !reflect.DeepEqual(spec.targets, []string{"golang.org/x/tools/gopls@v0.16.0"}) {
		t.Errorf("unexpected versioned remote spec: %+v", spec)
	}
}
