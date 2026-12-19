package main

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// resetBuilderGlobals ensures a clean state for AppConfig before each test.
func resetBuilderGlobals() {
	AppConfig = Config{}
}

func TestResolveTargets(t *testing.T) {
	tests := []struct {
		name            string
		setupConfig     func()
		expectedTargets []BuildTarget
	}{
		{
			name: "BuildAll true returns major matrix",
			setupConfig: func() {
				AppConfig.BuildAll = true
			},
			expectedTargets: []BuildTarget{
				{"linux", "amd64"}, {"linux", "arm64"},
				{"windows", "amd64"},
				{"darwin", "amd64"}, {"darwin", "arm64"},
			},
		},
		{
			name: "Specific platforms",
			setupConfig: func() {
				AppConfig.Platforms = []string{"linux/amd64", "windows/arm64"}
			},
			expectedTargets: []BuildTarget{
				{"linux", "amd64"},
				{"windows", "arm64"},
			},
		},
		{
			name: "Current platform keyword",
			setupConfig: func() {
				AppConfig.Platforms = []string{"current"}
			},
			expectedTargets: []BuildTarget{
				{runtime.GOOS, runtime.GOARCH},
			},
		},
		{
			name: "Fallback to host when nothing specified",
			setupConfig: func() {
				AppConfig.BuildAll = false
				AppConfig.Platforms = []string{}
			},
			expectedTargets: []BuildTarget{
				{runtime.GOOS, runtime.GOARCH},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resetBuilderGlobals()
			tc.setupConfig()

			got := Builder.ResolveTargets()
			if !reflect.DeepEqual(got, tc.expectedTargets) {
				t.Errorf("expected %v, got %v", tc.expectedTargets, got)
			}
		})
	}
}

func TestGetBinaryPath(t *testing.T) {
	tests := []struct {
		name         string
		target       BuildTarget
		totalTargets int
		setupConfig  func()
		expectedPath string
	}{
		{
			name:         "Single target standard build",
			target:       BuildTarget{"linux", "amd64"},
			totalTargets: 1,
			setupConfig: func() {
				AppConfig.Name = "app"
				AppConfig.OutputDir = "bin"
				AppConfig.ExactName = false
			},
			expectedPath: filepath.Clean("bin/app"),
		},
		{
			name:         "Multi target appends OS/Arch suffix",
			target:       BuildTarget{"linux", "amd64"},
			totalTargets: 2,
			setupConfig: func() {
				AppConfig.Name = "api"
				AppConfig.OutputDir = "dist"
				AppConfig.ExactName = false
			},
			expectedPath: filepath.Clean("dist/api-linux-amd64"),
		},
		{
			name:         "Windows target automatically appends .exe",
			target:       BuildTarget{"windows", "amd64"},
			totalTargets: 1,
			setupConfig: func() {
				AppConfig.Name = "craft"
				AppConfig.OutputDir = "bin"
				AppConfig.ExactName = false
			},
			expectedPath: filepath.Clean("bin/craft.exe"),
		},
		{
			name:         "Multi target Windows appends suffix and .exe",
			target:       BuildTarget{"windows", "amd64"},
			totalTargets: 3,
			setupConfig: func() {
				AppConfig.Name = "craft"
				AppConfig.OutputDir = "bin"
				AppConfig.ExactName = false
			},
			expectedPath: filepath.Clean("bin/craft-windows-amd64.exe"),
		},
		{
			name:         "ExactName true bypasses suffix even on multi-target",
			target:       BuildTarget{"darwin", "arm64"},
			totalTargets: 5,
			setupConfig: func() {
				AppConfig.Name = "server"
				AppConfig.OutputDir = "build"
				AppConfig.ExactName = true
			},
			expectedPath: filepath.Clean("build/server"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resetBuilderGlobals()
			tc.setupConfig()

			got := Builder.GetBinaryPath(tc.target, tc.totalTargets)
			if got != tc.expectedPath {
				t.Errorf("expected %q, got %q", tc.expectedPath, got)
			}
		})
	}
}

// TestCompile performs a real end-to-end compilation test using a temporary workspace.
func TestCompile(t *testing.T) {
	// Create a secure, isolated temporary directory for the test.
	tempDir, err := os.MkdirTemp("", "craft-builder-test-*")
	if err != nil {
		t.Fatalf("failed to create temp workspace: %v", err)
	}
	defer os.RemoveAll(tempDir) // Ensure cleanup after test

	modContent := []byte("module testapp\n\ngo 1.21\n")
	modFile := filepath.Join(tempDir, "go.mod")
	if err := os.WriteFile(modFile, modContent, 0644); err != nil {
		t.Fatalf("failed to write dummy go.mod: %v", err)
	}

	mainGoContent := []byte(`
package main
import "fmt"
func main() {
	fmt.Println("Craft Test Builder")
}
`)
	mainFile := filepath.Join(tempDir, "main.go")
	if err := os.WriteFile(mainFile, mainGoContent, 0644); err != nil {
		t.Fatalf("failed to write dummy main.go: %v", err)
	}

	resetBuilderGlobals()
	AppConfig.Name = "testapp"

	AppConfig.EntryPoint = mainFile
	AppConfig.OutputDir = filepath.Join(tempDir, "bin")
	AppConfig.StripDebug = true

	target := BuildTarget{OS: runtime.GOOS, Arch: runtime.GOARCH}
	outPath := Builder.GetBinaryPath(target, 1)

	// 5. Execute the actual compiler
	result := Builder.Compile(target, outPath, true, true) // minimal = true, suppressSpinner = true

	if !strings.Contains(result.Status, "SUCCESS") {
		t.Fatalf("expected compilation to succeed, got status: %s, error: %s", result.Status, result.ErrorMsg)
	}

	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Fatalf("expected binary to be created at %q, but it was not found", outPath)
	}
}

func TestExtractGoFlags(t *testing.T) {
	args := []string{
		"build", "--out", "dist",
		"-buildvcs=false", "-race", "-gcflags", "-N -l",
		"-tags=prod,linux", "-C", "./sub",
		"--", "-v", "-p", "4",
	}

	rest, goFlags := extractGoFlags(args)

	expectedRest := []string{"build", "--out", "dist", "--", "-v", "-p", "4"}
	if !reflect.DeepEqual(rest, expectedRest) {
		t.Errorf("rest = %v; expected %v", rest, expectedRest)
	}

	expectedGo := []string{"-buildvcs=false", "-race", "-gcflags=-N -l", "-tags=prod,linux", "-C=./sub"}
	if !reflect.DeepEqual(goFlags, expectedGo) {
		t.Errorf("goFlags = %v; expected %v", goFlags, expectedGo)
	}
}

func TestBuildCompileArgs(t *testing.T) {
	cfg := Config{
		EntryPoint: "./cmd/app",
		Trimpath:   true,
		StripDebug: true,
		Tags:       []string{"base"},
		BuildFlags: []string{
			"-buildvcs=false",
			"-C=./work",
			"-tags=extra,prod",
			"-ldflags=-X main.commit=abc",
			"-ldflags=all=-N",
			"-race",
		},
	}

	got, needsCGO := buildCompileArgs(cfg, "bin/app", false)
	if !needsCGO {
		t.Fatal("expected needsCGO=true when -race is active")
	}
	if len(got) == 0 || got[0] != "-C=./work" {
		t.Fatalf("expected -C to be the first flag, got %v", got)
	}

	joined := strings.Join(got, " ")
	for _, want := range []string{
		"-trimpath",
		"-buildvcs=false",
		"-ldflags=all=-N",
		"-race",
		"-tags base,extra,prod",
		"-ldflags -s -w -X main.commit=abc",
		"-o bin/app ./cmd/app",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected %q in %q", want, joined)
		}
	}
}

func TestSetEnv_CaseInsensitiveReplace(t *testing.T) {
	in := []string{"Path=/usr/bin", "GOOS=darwin", "HOME=/home/test"}
	out := setEnv(in, "PATH=/custom/bin:/usr/bin", "GOOS=linux")

	pathCount := 0
	goosVal := ""
	for _, e := range out {
		k, v, _ := strings.Cut(e, "=")
		if strings.EqualFold(k, "PATH") {
			pathCount++
		}
		if k == "GOOS" {
			goosVal = v
		}
	}
	if pathCount != 1 {
		t.Errorf("expected exactly 1 PATH entry, got %d (%v)", pathCount, out)
	}
	if goosVal != "linux" {
		t.Errorf("expected GOOS=linux, got %q", goosVal)
	}
}

func TestResolveRunBinaryPath(t *testing.T) {
	base := Config{
		Name:       "movixar-api",
		OutputDir:  "bin",
		EntryPoint: ".",
		StripDebug: true,
		Trimpath:   true,
	}

	// Identical flags reuse ./bin/<app>
	same := base
	got := resolveRunBinaryPath(base, same, BuildTarget{OS: "linux", Arch: "amd64"})
	if want := filepath.Clean("bin/movixar-api"); got != want {
		t.Errorf("same flags: got %q, want %q", got, want)
	}

	// Differing flags (e.g. -race) isolate into ./.craft/bin/<app>
	withRace := base
	withRace.BuildFlags = []string{"-race"}
	got = resolveRunBinaryPath(base, withRace, BuildTarget{OS: "linux", Arch: "amd64"})
	if want := filepath.Clean(".craft/bin/movixar-api"); got != want {
		t.Errorf("race flag: got %q, want %q", got, want)
	}

	// Windows appends .exe in both cases
	got = resolveRunBinaryPath(base, withRace, BuildTarget{OS: "windows", Arch: "amd64"})
	if want := filepath.Clean(".craft/bin/movixar-api.exe"); got != want {
		t.Errorf("windows race flag: got %q, want %q", got, want)
	}
}

func TestBuildInstallArgs_MergesConfigAndCLIFlags(t *testing.T) {
	cfg := Config{
		Trimpath:   true,
		StripDebug: true,
		Tags:       []string{"prod"},
		BuildFlags: []string{"-buildvcs=false"},
	}

	args, needsCGO := buildInstallArgs(cfg, []string{"-ldflags", "-X main.ver=1.0.0", "-p", "4", "-race"}, []string{"."})
	if !needsCGO {
		t.Fatal("expected needsCGO=true when -race is passed")
	}

	joined := strings.Join(args, " ")
	for _, want := range []string{
		"-trimpath",
		"-buildvcs=false",
		"-p=4",
		"-race",
		"-tags prod",
		"-ldflags -s -w -X main.ver=1.0.0",
		".",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("expected %q in %q", want, joined)
		}
	}
}
