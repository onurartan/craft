package main

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

func init() {
	pterm.DisableOutput()
	pterm.DisableColor()
	isTestEnv = true
}

// setupMockEnvironment creates an isolated temporary directory with a simulated .craft.yaml.
// It returns a cleanup function to defer in tests.
func setupMockEnvironment(t *testing.T, yamlContent string) func() {
	t.Helper()

	tempDir, err := os.MkdirTemp("", "craft-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}

	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to change to temp dir: %v", err)
	}

	if yamlContent != "" {
		err = os.WriteFile(ConfigFileName, []byte(yamlContent), 0644)
		if err != nil {
			t.Fatalf("failed to write mock config: %v", err)
		}
	}

	return func() {
		os.Chdir(originalDir)
		os.RemoveAll(tempDir)
		resetGlobals()
	}
}

// resetGlobals ensures test isolation by resetting configuration states.
func resetGlobals() {
	AppConfig = Config{}
	activeCmd = nil
	flagName = ""
	flagVersion = ""
	flagEntry = ""
	flagOut = DefaultDistDir
	flagVerPkg = ""
	flagAll = false
	flagPlats = nil
	flagStrip = true
	flagExactName = false
	flagProfile = ""
	flagGoBuild = nil
	engineReady = false
}

// TestPrepareEngine_Priority ensures that CLI flags override profiles,
// and profiles override the base YAML configuration appropriately.
func TestPrepareEngine_Priority(t *testing.T) {
	baseYAML := `
name: "base-app"
output_dir: "bin"
build_all: false
platforms: ["current"]
profiles:
  npm:
    output_dir: "npm/bin"
    build_all: true
`

	tests := []struct {
		name          string
		cliArgs       []string
		expectedName  string
		expectedOut   string
		expectedAll   bool
		expectedPlats []string
		expectedExact bool
	}{
		{
			name:          "Base configuration loading without overrides",
			cliArgs:       []string{"build"},
			expectedName:  "base-app",
			expectedOut:   "bin",
			expectedAll:   false,
			expectedPlats: []string{"current"},
		},
		{
			name:          "Profile override (npm profile)",
			cliArgs:       []string{"build", "--profile", "npm"},
			expectedName:  "base-app",
			expectedOut:   "npm/bin",
			expectedAll:   true,
			expectedPlats: nil, // build_all drops specific platforms
		},
		{
			name:          "CLI override takes highest priority over profile",
			cliArgs:       []string{"build", "--profile", "npm", "--out", "custom/dir", "--name", "cli-app"},
			expectedName:  "cli-app",
			expectedOut:   "custom/dir",
			expectedAll:   true,
			expectedPlats: nil,
		},
		{
			name:          "CLI explicit platform override disables build_all",
			cliArgs:       []string{"build", "--all", "--platform", "linux/arm64"},
			expectedName:  "base-app",
			expectedOut:   "bin",
			expectedAll:   false, // --platform overrides --all logic in prepareEngine
			expectedPlats: []string{"linux/arm64"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cleanup := setupMockEnvironment(t, baseYAML)
			defer cleanup()

			// Sandbox a dummy Cobra command to parse our simulated flags
			cmd := &cobra.Command{Use: "build"}
			setupFlags(cmd)

			// Simulate flag parsing
			if err := cmd.ParseFlags(tc.cliArgs[1:]); err != nil {
				t.Fatalf("failed to parse test flags: %v", err)
			}

			// Assign globals to simulate runtime state
			activeCmd = cmd
			if cmd.Flags().Changed("profile") {
				flagProfile, _ = cmd.Flags().GetString("profile")
			}

			// Execute the core configuration merger
			ConfigLoad()
			prepareEngine()

			if AppConfig.Name != tc.expectedName {
				t.Errorf("expected Name %q, got %q", tc.expectedName, AppConfig.Name)
			}
			if AppConfig.OutputDir != tc.expectedOut {
				t.Errorf("expected OutputDir %q, got %q", tc.expectedOut, AppConfig.OutputDir)
			}
			if AppConfig.BuildAll != tc.expectedAll {
				t.Errorf("expected BuildAll %v, got %v", tc.expectedAll, AppConfig.BuildAll)
			}
			if !reflect.DeepEqual(AppConfig.Platforms, tc.expectedPlats) {
				t.Errorf("expected Platforms %v, got %v", tc.expectedPlats, AppConfig.Platforms)
			}
		})
	}
}

// TestSetupFlags validates that the correct default values and flags are mounted to the command.
func TestSetupFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "dummy"}
	setupFlags(cmd)

	if !cmd.HasFlags() {
		t.Fatal("expected command to have mounted flags, found none")
	}

	defaultOut, err := cmd.Flags().GetString("out")
	if err != nil || defaultOut != DefaultDistDir {
		t.Errorf("expected default out flag to be %q, got %q", DefaultDistDir, defaultOut)
	}

	defaultStrip, err := cmd.Flags().GetBool("strip")
	if err != nil || !defaultStrip {
		t.Errorf("expected default strip flag to be true, got %v", defaultStrip)
	}
}

func TestExtractCLIGoFlags(t *testing.T) {
	defer resetGlobals()

	root := &cobra.Command{Use: "craft"}
	setupFlags(root)
	registerCLICommands(root)

	// Build command extracts native Go flags.
	resetGlobals()
	rest := extractCLIGoFlags(root, []string{"build", "-buildvcs=false", "--out", "dist"})
	if !reflect.DeepEqual(rest, []string{"build", "--out", "dist"}) {
		t.Errorf("unexpected rest for build: %v", rest)
	}
	if !reflect.DeepEqual(flagGoBuild, []string{"-buildvcs=false"}) {
		t.Errorf("unexpected flagGoBuild for build: %v", flagGoBuild)
	}

	// Task command must NOT strip flags meant for user tasks.
	resetGlobals()
	taskArgs := []string{"task", "mytask", "-buildvcs=false", "-race"}
	rest = extractCLIGoFlags(root, taskArgs)
	if !reflect.DeepEqual(rest, taskArgs) {
		t.Errorf("expected task args untouched, got %v", rest)
	}
	if len(flagGoBuild) != 0 {
		t.Errorf("expected no flagGoBuild for task, got %v", flagGoBuild)
	}
}

func TestParseRunArgs(t *testing.T) {
	defer resetGlobals()

	got := parseRunArgs([]string{"-race", "-buildvcs=false", "--", "migrate", "--force"})
	if !got.sawDash {
		t.Error("expected sawDash=true")
	}
	if !reflect.DeepEqual(got.goFlags, []string{"-race", "-buildvcs=false"}) {
		t.Errorf("goFlags = %v", got.goFlags)
	}
	if !reflect.DeepEqual(got.appArgs, []string{"migrate", "--force"}) {
		t.Errorf("appArgs = %v", got.appArgs)
	}

	script := parseRunArgs([]string{"--script", "example/script.go", "--count=5"})
	if !script.scriptMode || !reflect.DeepEqual(script.appArgs, []string{"example/script.go", "--count=5"}) {
		t.Errorf("unexpected script parse: %+v", script)
	}

	appFlag := parseRunArgs([]string{"--port", "8080"})
	if appFlag.sawDash || len(appFlag.goFlags) != 0 || !reflect.DeepEqual(appFlag.appArgs, []string{"--port", "8080"}) {
		t.Errorf("unexpected appFlag parse: %+v", appFlag)
	}
}

func TestExecuteRunProcess_RemovedTaskRedirect(t *testing.T) {
	cleanup := setupMockEnvironment(t, `
name: demo-app
commands:
  migrate:
    db: "echo should-not-run"
  setup: "echo should-not-run"
`)
	defer cleanup()
	ConfigLoad()

	var buf bytes.Buffer
	origStderr := stderrWriter
	stderrWriter = &buf
	defer func() { stderrWriter = origStderr }()

	cmd := &cobra.Command{Use: "run"}
	err := executeRunProcess(cmd, []string{"setup"})
	if !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted, got %v", err)
	}
	want := "error: 'craft run setup' has been removed. Use 'craft task setup' (or 'craft t setup') instead."
	if strings.TrimSpace(buf.String()) != want {
		t.Errorf("stderr = %q; want %q", strings.TrimSpace(buf.String()), want)
	}

	// Nested task redirect
	buf.Reset()
	err = executeRunProcess(cmd, []string{"migrate", "db"})
	if !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted for nested task, got %v", err)
	}
	wantNested := "error: 'craft run migrate db' has been removed. Use 'craft task migrate db' (or 'craft t migrate db') instead."
	if strings.TrimSpace(buf.String()) != wantNested {
		t.Errorf("stderr = %q; want %q", strings.TrimSpace(buf.String()), wantNested)
	}
}

func TestFormatDisplayPathAndDuration(t *testing.T) {
	if got := formatDisplayPath("bin/movixar-api"); got != "./bin/movixar-api" {
		t.Errorf("got %q, want ./bin/movixar-api", got)
	}
	if got := formatDisplayPath(".craft/bin/movixar-api"); got != "./.craft/bin/movixar-api" {
		t.Errorf("got %q, want ./.craft/bin/movixar-api", got)
	}
	if got := formatRunDuration(800 * time.Millisecond); got != "0.8s" {
		t.Errorf("got %q, want 0.8s", got)
	}
	if got := formatRunDuration(45 * time.Millisecond); got != "0.04s" && got != "0.05s" {
		t.Errorf("got %q, want ~0.05s", got)
	}
}

func TestPrepareEngine_ProfileOverridesBoolToFalse(t *testing.T) {
	cleanup := setupMockEnvironment(t, `
name: craft
exact_name: true
build_all: true
profiles:
  release:
    output_dir: dist
    exact_name: false
    build_all: false
    platforms: ["linux/amd64", "windows/amd64"]
`)
	defer cleanup()
	ConfigLoad()

	flagProfile = "release"
	prepareEngine()

	if AppConfig.ExactName {
		t.Errorf("expected profile exact_name: false to override top-level true")
	}
	if AppConfig.BuildAll {
		t.Errorf("expected profile build_all: false to override top-level true")
	}
	if AppConfig.OutputDir != "dist" {
		t.Errorf("OutputDir = %q, want dist", AppConfig.OutputDir)
	}
	if !reflect.DeepEqual(AppConfig.Platforms, []string{"linux/amd64", "windows/amd64"}) {
		t.Errorf("Platforms = %v", AppConfig.Platforms)
	}
}

func TestStripVerboseFlag(t *testing.T) {
	origVerbose := flagVerbose
	defer func() { flagVerbose = origVerbose }()

	flagVerbose = false
	got := stripVerboseFlag([]string{"--verbose", "./...", "--", "--verbose"})
	if !flagVerbose {
		t.Errorf("expected flagVerbose to be set")
	}
	want := []string{"./...", "--", "--verbose"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("stripVerboseFlag = %v, want %v", got, want)
	}
}

func TestPrintParsedError_StderrAndContinuationLines(t *testing.T) {
	origStderr := stderrWriter
	origVerbose := flagVerbose
	defer func() {
		stderrWriter = origStderr
		flagVerbose = origVerbose
	}()

	var buf bytes.Buffer
	stderrWriter = &buf
	flagVerbose = false

	raw := "# example/pkg\n./main.go:12:5: cannot use x (variable of type T) as io.Reader value:\n\tT does not implement io.Reader (missing method Read)\n"
	PrintParsedError("linux/amd64", raw)

	out := buf.String()
	for _, want := range []string{
		"Build Failed [linux/amd64]",
		"./main.go:12",
		"cannot use x",
		"T does not implement io.Reader (missing method Read)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in stderr output:\n%s", want, out)
		}
	}
}
