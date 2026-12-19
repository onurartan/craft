package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// setupGlobalTest isolates HOME/USERPROFILE, stderrWriter, and forces non-TTY mode.
func setupGlobalTest(t *testing.T) (homeDir string, stderrBuf *bytes.Buffer) {
	t.Helper()

	homeDir = t.TempDir()
	t.Setenv("HOME", homeDir)
	t.Setenv("USERPROFILE", homeDir)

	origStderr := stderrWriter
	buf := &bytes.Buffer{}
	stderrWriter = buf

	origTTY := isInteractiveTTY
	isInteractiveTTY = func() bool { return false }

	origPicker := projectPicker
	origConfig := AppConfig
	origReady := engineReady

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		stderrWriter = origStderr
		isInteractiveTTY = origTTY
		projectPicker = origPicker
		AppConfig = origConfig
		engineReady = origReady
		_ = os.Chdir(origDir)
	})

	return homeDir, buf
}

func makeCraftProject(t *testing.T, dir, yamlContent string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ConfigFileName), []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestGlobalRegistry_SaveLoadAndCorruptProtection(t *testing.T) {
	_, _ = setupGlobalTest(t)

	// Missing registry file returns empty v1 registry without error.
	reg, err := LoadGlobalRegistry()
	if err != nil {
		t.Fatalf("expected empty registry for missing file, got error: %v", err)
	}
	if reg.Version != 1 || len(reg.Projects) != 0 {
		t.Fatalf("unexpected empty registry: %+v", reg)
	}

	// Save list schema with duplicate project names and verify round-trip + atomic write (no .tmp leftover).
	reg.Projects = []GlobalProject{
		{Name: "craft", Path: "/tmp/a/craft", AddedAt: "2026-12-19T17:00:00Z"},
		{Name: "craft", Path: "/tmp/b/craft", AddedAt: "2026-12-19T17:05:00Z"},
	}
	if err := SaveGlobalRegistry(reg); err != nil {
		t.Fatalf("SaveGlobalRegistry failed: %v", err)
	}

	loaded, err := LoadGlobalRegistry()
	if err != nil {
		t.Fatalf("LoadGlobalRegistry failed: %v", err)
	}
	if !reflect.DeepEqual(loaded, reg) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", loaded, reg)
	}

	entries, _ := os.ReadDir(filepath.Dir(GetGlobalProjectsPath()))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Errorf("leftover temp file found: %s", e.Name())
		}
	}

	// Corrupted YAML must return error and NOT overwrite the file.
	corrupt := "version: [\ninvalid yaml"
	regPath := GetGlobalProjectsPath()
	if err := os.WriteFile(regPath, []byte(corrupt), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadGlobalRegistry(); err == nil {
		t.Fatal("expected error for corrupted registry YAML")
	}
	raw, _ := os.ReadFile(regPath)
	if string(raw) != corrupt {
		t.Fatal("corrupted registry file was unexpectedly modified")
	}

	// Unsupported version must return error without overwriting.
	unsupported := "version: 99\nprojects: []\n"
	if err := os.WriteFile(regPath, []byte(unsupported), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadGlobalRegistry(); err == nil || !strings.Contains(err.Error(), "unsupported registry version") {
		t.Fatalf("expected unsupported version error, got: %v", err)
	}
}

func TestValidateProjectName(t *testing.T) {
	valid := []string{"craft", "my-api", "app_v2", "proj.1"}
	for _, n := range valid {
		if err := validateProjectName(n); err != nil {
			t.Errorf("expected %q to be valid, got: %v", n, err)
		}
	}

	invalid := []string{"", "-bad", "has space", "a/b", `a\b`, "a:b"}
	for _, n := range invalid {
		if err := validateProjectName(n); err == nil {
			t.Errorf("expected %q to be invalid", n)
		}
	}
}

func TestGlobalAdd_DedupForceAndDuplicates(t *testing.T) {
	_, stderr := setupGlobalTest(t)

	// Directory without .craft.yaml must fail cleanly.
	emptyDir := t.TempDir()
	_ = os.Chdir(emptyDir)
	if err := ExecuteGlobalAdd(nil, false); !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted for dir without .craft.yaml, got %v", err)
	}
	if !strings.Contains(stderr.String(), "error: no .craft.yaml found in current directory") {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}

	// Project 1 with name in .craft.yaml.
	p1 := makeCraftProject(t, filepath.Join(t.TempDir(), "proj1"), "name: craft\n")
	_ = os.Chdir(p1)
	stderr.Reset()
	if err := ExecuteGlobalAdd(nil, false); err != nil {
		t.Fatalf("first add failed: %v", err)
	}

	// Adding same path + same name again is idempotent (exit 0, no duplicate).
	stderr.Reset()
	if err := ExecuteGlobalAdd(nil, false); err != nil {
		t.Fatalf("idempotent re-add failed: %v", err)
	}
	reg, _ := LoadGlobalRegistry()
	if len(reg.Projects) != 1 {
		t.Fatalf("expected 1 project after re-add, got %d", len(reg.Projects))
	}

	// Symlink to same path must also deduplicate (when OS supports symlinks).
	if runtime.GOOS != "windows" {
		linkPath := filepath.Join(t.TempDir(), "craft-link")
		if err := os.Symlink(p1, linkPath); err == nil {
			_ = os.Chdir(linkPath)
			if err := ExecuteGlobalAdd([]string{"craft"}, false); err != nil {
				t.Fatalf("symlink re-add failed: %v", err)
			}
			reg, _ = LoadGlobalRegistry()
			if len(reg.Projects) != 1 {
				t.Fatalf("expected symlink to deduplicate, got %d projects", len(reg.Projects))
			}
		}
	}

	// Same path + different name without --force must fail.
	_ = os.Chdir(p1)
	stderr.Reset()
	if err := ExecuteGlobalAdd([]string{"craft-main"}, false); !errors.Is(err, errPrinted) {
		t.Fatalf("expected error renaming without --force, got %v", err)
	}
	if !strings.Contains(stderr.String(), "--force") {
		t.Errorf("expected --force hint, got: %s", stderr.String())
	}

	// Same path + different name with --force updates in place.
	stderr.Reset()
	if err := ExecuteGlobalAdd([]string{"craft-main"}, true); err != nil {
		t.Fatalf("rename with --force failed: %v", err)
	}
	reg, _ = LoadGlobalRegistry()
	if len(reg.Projects) != 1 || reg.Projects[0].Name != "craft-main" {
		t.Fatalf("expected renamed entry 'craft-main', got %+v", reg.Projects)
	}

	// Project 2 with omitted name falls back to folder basename, and duplicate name is allowed with note.
	p2 := makeCraftProject(t, filepath.Join(t.TempDir(), "craft-main"), "commands:\n  hi: echo hi\n")
	_ = os.Chdir(p2)
	stderr.Reset()
	if err := ExecuteGlobalAdd(nil, false); err != nil {
		t.Fatalf("duplicate name on different path should succeed, got: %v", err)
	}
	if !strings.Contains(stderr.String(), "note: another project named 'craft-main' is already registered. You will be prompted to choose when using it.") {
		t.Errorf("expected duplicate note, got: %s", stderr.String())
	}
	reg, _ = LoadGlobalRegistry()
	if len(reg.Projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(reg.Projects))
	}
}

func TestGlobalListRemoveAndPrune(t *testing.T) {
	_, stderr := setupGlobalTest(t)

	// Empty registry ls exits 0 with friendly message.
	if err := ExecuteGlobalList(nil); err != nil {
		t.Fatalf("ls on empty registry failed: %v", err)
	}
	if !strings.Contains(stderr.String(), "No global projects registered.") {
		t.Errorf("unexpected empty ls output: %s", stderr.String())
	}

	// Register 2 live projects and 1 missing project.
	root := t.TempDir()
	p1 := makeCraftProject(t, filepath.Join(root, "alpha"), "name: alpha\ncommands:\n  hello: echo hi\n  db:\n    up: echo up\n")
	p2 := makeCraftProject(t, filepath.Join(root, "beta"), "name: beta\n")
	missingPath := filepath.Join(root, "gone")

	if err := SaveGlobalRegistry(GlobalRegistry{
		Version: 1,
		Projects: []GlobalProject{
			{Name: "alpha", Path: p1},
			{Name: "beta", Path: p2},
			{Name: "alpha", Path: missingPath},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// ls (all) shows ok, missing, and prune hint.
	stderr.Reset()
	if err := ExecuteGlobalList(nil); err != nil {
		t.Fatalf("ls failed: %v", err)
	}
	out := stderr.String()
	if !strings.Contains(out, "ok") || !strings.Contains(out, "missing") || !strings.Contains(out, "craft global prune") {
		t.Errorf("unexpected ls output:\n%s", out)
	}

	// ls <name> groups matching paths and shows tasks without crashing on missing.
	stderr.Reset()
	if err := ExecuteGlobalList([]string{"alpha"}); err != nil {
		t.Fatalf("ls alpha failed: %v", err)
	}
	out = stderr.String()
	if !strings.Contains(out, "db up") || !strings.Contains(out, "hello") || !strings.Contains(out, "(missing)") {
		t.Errorf("unexpected ls alpha output:\n%s", out)
	}

	// rm by --path deletes only the registry entry, never disk files.
	stderr.Reset()
	if err := ExecuteGlobalRemove(nil, p2); err != nil {
		t.Fatalf("rm --path failed: %v", err)
	}
	if _, err := os.Stat(p2); err != nil {
		t.Fatalf("rm --path must not touch project directory on disk: %v", err)
	}

	// rm duplicate name in non-TTY fails with exact multi-match hint.
	stderr.Reset()
	if err := ExecuteGlobalRemove([]string{"alpha"}, ""); !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted for duplicate rm in non-TTY, got %v", err)
	}
	if !strings.Contains(stderr.String(), "error: multiple projects named 'alpha' found:") {
		t.Errorf("unexpected duplicate rm stderr:\n%s", stderr.String())
	}

	// prune removes missing entry, leaving only live 'alpha'.
	stderr.Reset()
	if err := ExecuteGlobalPrune(); err != nil {
		t.Fatalf("prune failed: %v", err)
	}
	reg, _ := LoadGlobalRegistry()
	if len(reg.Projects) != 1 || reg.Projects[0].Path != p1 {
		t.Fatalf("expected only p1 remaining after prune, got %+v", reg.Projects)
	}

	// Second prune reports nothing to prune.
	stderr.Reset()
	if err := ExecuteGlobalPrune(); err != nil {
		t.Fatalf("second prune failed: %v", err)
	}
	if !strings.Contains(stderr.String(), "Nothing to prune.") {
		t.Errorf("unexpected second prune output: %s", stderr.String())
	}

	// rm single remaining project by name succeeds.
	stderr.Reset()
	if err := ExecuteGlobalRemove([]string{"alpha"}, ""); err != nil {
		t.Fatalf("rm single match failed: %v", err)
	}
	reg, _ = LoadGlobalRegistry()
	if len(reg.Projects) != 0 {
		t.Fatalf("expected empty registry after rm, got %+v", reg.Projects)
	}
}

func TestExecuteGlobalTask_MissingAndDuplicateErrors(t *testing.T) {
	_, stderr := setupGlobalTest(t)

	root := t.TempDir()
	missingDir := filepath.Join(root, "deleted-proj")
	noCfgDir := filepath.Join(root, "no-cfg-proj")
	if err := os.MkdirAll(noCfgDir, 0755); err != nil {
		t.Fatal(err)
	}
	liveA := makeCraftProject(t, filepath.Join(root, "a"), "name: dup\ncommands:\n  ping: echo a\n")
	liveB := makeCraftProject(t, filepath.Join(root, "b"), "name: dup\ncommands:\n  ping: echo b\n")

	if err := SaveGlobalRegistry(GlobalRegistry{
		Version: 1,
		Projects: []GlobalProject{
			{Name: "gone", Path: missingDir},
			{Name: "nocfg", Path: noCfgDir},
			{Name: "dup", Path: liveA},
			{Name: "dup", Path: liveB},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 1. Missing directory error + hint
	stderr.Reset()
	if err := ExecuteGlobalTask("gone", "", []string{"ping"}); !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted for missing dir, got %v", err)
	}
	wantGone := "error: project 'gone' not found at " + missingDir + " (moved or deleted)"
	if !strings.Contains(stderr.String(), wantGone) {
		t.Errorf("missing dir stderr mismatch:\ngot:  %s\nwant: %s", stderr.String(), wantGone)
	}

	// 2. Existing directory missing .craft.yaml error + hint
	stderr.Reset()
	if err := ExecuteGlobalTask("nocfg", "", []string{"ping"}); !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted for missing .craft.yaml, got %v", err)
	}
	wantNoCfg := "error: project 'nocfg' is missing .craft.yaml at " + noCfgDir
	if !strings.Contains(stderr.String(), wantNoCfg) {
		t.Errorf("missing config stderr mismatch:\ngot:  %s\nwant: %s", stderr.String(), wantNoCfg)
	}

	// 3. Duplicate in non-TTY prints exact candidate list and hint
	stderr.Reset()
	if err := ExecuteGlobalTask("dup", "", []string{"ping"}); !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted for duplicate non-TTY, got %v", err)
	}
	dupErr := stderr.String()
	for _, want := range []string{
		"error: multiple projects named 'dup' found:",
		"  - " + liveA + " (ok)",
		"  - " + liveB + " (ok)",
		"hint: pass --path <path> to select one, or rename one with 'craft global add <alias> --force'",
	} {
		if !strings.Contains(dupErr, want) {
			t.Errorf("expected %q in stderr:\n%s", want, dupErr)
		}
	}

	// 4. --path disambiguates cleanly even in non-TTY
	stderr.Reset()
	if err := ExecuteGlobalTask("dup", liveB, []string{"ping"}); err != nil {
		t.Fatalf("expected --path disambiguation to succeed, got: %v", err)
	}
}

func TestExecuteGlobalTask_ContextAndArgForwarding(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell test uses POSIX pwd/env commands")
	}

	_, stderr := setupGlobalTest(t)

	root := t.TempDir()
	targetDir := filepath.Join(root, "target-proj")
	callerDir := filepath.Join(root, "outside-caller")
	if err := os.MkdirAll(callerDir, 0755); err != nil {
		t.Fatal(err)
	}

	outFile := filepath.Join(root, "captured.txt")
	targetYAML := `
name: remote-app
commands:
  envs:
    TASK_ENV: "from-target"
  record:
    - "printf 'PWD=%s\nCALLER=%s\nMACRO_CALLER=%s\nENV=%s\nARGS=%s\n' \"$(pwd)\" \"$CRAFT_CALLER_DIR\" '{CALLER_DIR}' \"$TASK_ENV\" '{ARGS}' > ` + outFile + `"
`
	makeCraftProject(t, targetDir, targetYAML)

	if err := SaveGlobalRegistry(GlobalRegistry{
		Version:  1,
		Projects: []GlobalProject{{Name: "remote-app", Path: targetDir}},
	}); err != nil {
		t.Fatal(err)
	}

	// Change into callerDir which has NO .craft.yaml at all.
	if err := os.Chdir(callerDir); err != nil {
		t.Fatal(err)
	}

	// Pass task args containing flags and relative paths — must NOT be rewritten.
	args := []string{"record", "--md-view", "README.md", "--port", "8080"}
	if err := ExecuteGlobalTask("remote-app", "", args); err != nil {
		t.Fatalf("ExecuteGlobalTask failed: %v", err)
	}

	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed to read captured task output: %v", err)
	}
	captured := string(raw)

	canonTarget := canonicalPath(targetDir)
	canonCaller := canonicalPath(callerDir)

	for _, want := range []string{
		"PWD=" + canonTarget,
		"CALLER=" + canonCaller,
		"MACRO_CALLER=" + filepath.ToSlash(canonCaller),
		"ENV=from-target",
		"ARGS=--md-view README.md --port 8080",
	} {
		if !strings.Contains(captured, want) {
			t.Errorf("expected %q in captured output:\n%s", want, captured)
		}
	}

	// Listing tasks with no task name lists target project's tasks to stderr.
	stderr.Reset()
	if err := ExecuteGlobalTask("remote-app", "", nil); err != nil {
		t.Fatalf("ExecuteGlobalTask list failed: %v", err)
	}
	if !strings.Contains(stderr.String(), "craft task -g remote-app record") {
		t.Errorf("expected target task list in stderr, got:\n%s", stderr.String())
	}
}

func TestParseTaskArgs(t *testing.T) {
	p, err := parseTaskArgs([]string{"-g", "craft", "--path", "/work/craft", "mdview", "--md-view", "README.md", "--port", "8080"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.projectName != "craft" || p.projectPath != "/work/craft" {
		t.Errorf("unexpected project selection: %+v", p)
	}
	wantArgs := []string{"mdview", "--md-view", "README.md", "--port", "8080"}
	if !reflect.DeepEqual(p.taskArgs, wantArgs) {
		t.Errorf("taskArgs = %v; want %v", p.taskArgs, wantArgs)
	}

	// Flags after task name (even --project) must be forwarded verbatim to the task.
	p2, err := parseTaskArgs([]string{"deploy", "--project", "prod", "-g", "eu"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p2.projectName != "" {
		t.Errorf("expected empty projectName when --project comes after task name, got %q", p2.projectName)
	}
	if !reflect.DeepEqual(p2.taskArgs, []string{"deploy", "--project", "prod", "-g", "eu"}) {
		t.Errorf("unexpected taskArgs: %v", p2.taskArgs)
	}

	// Missing value for -g must fail cleanly.
	if _, err := parseTaskArgs([]string{"-g"}); err == nil {
		t.Error("expected error for missing -g value")
	}

	// Equals syntax (--project=craft, --path=/a) and unknown leading flags.
	p3, err := parseTaskArgs([]string{"--project=craft", "--path=/a", "build-ui", "--watch"})
	if err != nil || p3.projectName != "craft" || p3.projectPath != "/a" || !reflect.DeepEqual(p3.taskArgs, []string{"build-ui", "--watch"}) {
		t.Errorf("unexpected equals-syntax parse: %+v, err=%v", p3, err)
	}
	if _, err := parseTaskArgs([]string{"--unknown", "task1"}); err == nil {
		t.Error("expected error for unknown leading flag")
	}
	pHelp, err := parseTaskArgs([]string{"--help"})
	if err != nil || !pHelp.help {
		t.Errorf("expected help=true, got %+v, err=%v", pHelp, err)
	}
}

func TestShortenHomePath(t *testing.T) {
	home, _ := setupGlobalTest(t)

	if got := shortenHomePath(home); got != "~" {
		t.Errorf("home itself: got %q, want ~", got)
	}
	inside := filepath.Join(home, "projects", "craft")
	wantInside := filepath.Join("~", "projects", "craft")
	if got := shortenHomePath(inside); got != wantInside {
		t.Errorf("inside home: got %q, want %q", got, wantInside)
	}
	// Sibling directory sharing the home prefix must NOT be rewritten.
	sibling := home + "2" + string(os.PathSeparator) + "craft"
	if got := shortenHomePath(sibling); got != filepath.Clean(sibling) {
		t.Errorf("sibling prefix: got %q, want %q", got, filepath.Clean(sibling))
	}
}

func TestResolveDuplicateProject_InteractivePicker(t *testing.T) {
	_, stderr := setupGlobalTest(t)
	isInteractiveTTY = func() bool { return true }

	root := t.TempDir()
	okDir := makeCraftProject(t, filepath.Join(root, "ok"), "name: dup\ncommands:\n  hi: echo hi\n")
	missingDir := filepath.Join(root, "missing")
	if err := SaveGlobalRegistry(GlobalRegistry{
		Version: 1,
		Projects: []GlobalProject{
			{Name: "dup", Path: okDir},
			{Name: "dup", Path: missingDir},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// 1. User cancels picker -> prints Cancelled and exits non-zero.
	stderr.Reset()
	projectPicker = func(name string, matches []GlobalProject) (GlobalProject, bool, error) {
		return GlobalProject{}, false, nil
	}
	if err := ExecuteGlobalTask("dup", "", []string{"hi"}); !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted on cancel, got %v", err)
	}
	if !strings.Contains(stderr.String(), "Cancelled.") {
		t.Errorf("expected Cancelled message, got: %s", stderr.String())
	}

	// 2. Selecting missing project for 'task' fails without running.
	stderr.Reset()
	projectPicker = func(name string, matches []GlobalProject) (GlobalProject, bool, error) {
		return matches[1], true, nil // missingDir
	}
	if err := ExecuteGlobalTask("dup", "", []string{"hi"}); !errors.Is(err, errPrinted) {
		t.Fatalf("expected errPrinted when selecting missing project for task, got %v", err)
	}
	if !strings.Contains(stderr.String(), "moved or deleted") {
		t.Errorf("expected missing-project error, got: %s", stderr.String())
	}

	// 3. Selecting ok project for 'task' succeeds.
	stderr.Reset()
	projectPicker = func(name string, matches []GlobalProject) (GlobalProject, bool, error) {
		return matches[0], true, nil // okDir
	}
	if err := ExecuteGlobalTask("dup", "", []string{"hi"}); err != nil {
		t.Fatalf("expected task to succeed when selecting ok project, got %v", err)
	}

	// 4. Selecting missing project for 'global rm' IS allowed and deletes that entry.
	stderr.Reset()
	projectPicker = func(name string, matches []GlobalProject) (GlobalProject, bool, error) {
		return matches[1], true, nil // missingDir
	}
	if err := ExecuteGlobalRemove([]string{"dup"}, ""); err != nil {
		t.Fatalf("expected rm of missing project to succeed, got %v", err)
	}
	reg, _ := LoadGlobalRegistry()
	if len(reg.Projects) != 1 || reg.Projects[0].Path != okDir {
		t.Fatalf("expected only okDir remaining, got %+v", reg.Projects)
	}
}

func TestGlobalRemove_NameWithPathMismatch(t *testing.T) {
	_, stderr := setupGlobalTest(t)
	p1 := makeCraftProject(t, filepath.Join(t.TempDir(), "p1"), "name: alpha\n")
	if err := SaveGlobalRegistry(GlobalRegistry{
		Version:  1,
		Projects: []GlobalProject{{Name: "alpha", Path: p1}},
	}); err != nil {
		t.Fatal(err)
	}

	// Passing a mismatched name alongside --path must NOT delete 'alpha'.
	if err := ExecuteGlobalRemove([]string{"beta"}, p1); !errors.Is(err, errPrinted) {
		t.Fatalf("expected error on name/path mismatch, got %v", err)
	}
	if !strings.Contains(stderr.String(), "no global project named 'beta'") {
		t.Errorf("unexpected stderr: %s", stderr.String())
	}
	reg, _ := LoadGlobalRegistry()
	if len(reg.Projects) != 1 {
		t.Fatalf("entry should not have been deleted on mismatch: %+v", reg.Projects)
	}
}

func TestExecuteGlobalTask_SubtaskAndOSMap(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell test uses POSIX printf")
	}

	_, _ = setupGlobalTest(t)
	root := t.TempDir()
	targetDir := filepath.Join(root, "comp")
	callerDir := filepath.Join(root, "caller")
	_ = os.MkdirAll(callerDir, 0755)
	outFile := filepath.Join(root, "comp.txt")

	makeCraftProject(t, targetDir, `
name: comp-app
output_dir: dist
commands:
  os-step:
    linux: "printf 'OS=linux ROOT={WORKSPACE_ROOT} BIN={APP_BIN_PATH:NOBUILD} ARGS={ARGS}\n' > `+outFile+`"
    darwin: "printf 'OS=darwin ROOT={WORKSPACE_ROOT} BIN={APP_BIN_PATH:NOBUILD} ARGS={ARGS}\n' > `+outFile+`"
    default: "printf 'OS=default ROOT={WORKSPACE_ROOT} BIN={APP_BIN_PATH:NOBUILD} ARGS={ARGS}\n' > `+outFile+`"
  all:
    - "$os-step"
`)
	if err := SaveGlobalRegistry(GlobalRegistry{
		Version:  1,
		Projects: []GlobalProject{{Name: "comp-app", Path: targetDir}},
	}); err != nil {
		t.Fatal(err)
	}
	_ = os.Chdir(callerDir)

	if err := ExecuteGlobalTask("comp-app", "", []string{"all"}); err != nil {
		t.Fatalf("composite global task failed: %v", err)
	}
	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed reading output: %v", err)
	}
	got := string(raw)
	if !strings.Contains(got, "ROOT="+filepath.ToSlash(targetDir)) || !strings.Contains(got, "BIN=dist/comp-app") {
		t.Errorf("unexpected composite task output: %s", got)
	}
}
