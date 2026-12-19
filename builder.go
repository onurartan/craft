// builder.go implements the core build logic for the Craft engine.
// Copyright (c) 2026 Onurartan/Craft Contributors.

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pterm/pterm"
)

// BuildTarget represents a cross-compilation OS/Arch pair.
type BuildTarget struct {
	OS   string
	Arch string
}

// BuildResult encapsulates the outcome of a single compilation cycle.
type BuildResult struct {
	Platform string
	Status   string
	Duration time.Duration
	Artifact string
	Size     string
	Output   string
	ErrorMsg string
}

// BuilderConfig serves as a pseudo-namespace for compilation methods.
type BuilderConfig struct{}

var Builder BuilderConfig

// ResolveTargets calculates the build matrix based on AppConfig.
func (b *BuilderConfig) ResolveTargets() []BuildTarget {
	cfg := AppConfig

	if cfg.BuildAll {
		return []BuildTarget{
			{OS: string(OSLinux), Arch: string(ArchAmd64)}, {OS: string(OSLinux), Arch: string(ArchArm64)},
			{OS: string(OSWindows), Arch: string(ArchAmd64)},
			{OS: string(OSDarwin), Arch: string(ArchAmd64)}, {OS: string(OSDarwin), Arch: string(ArchArm64)},
		}
	}

	if len(cfg.Platforms) > 0 {
		customTargets := make([]BuildTarget, 0, len(cfg.Platforms))
		for _, p := range cfg.Platforms {
			t, ok := parsePlatform(p)
			if !ok {
				pterm.Warning.Printf("Skipping invalid platform '%s' (expected 'os/arch' or 'current')\n", p)
				continue
			}
			customTargets = append(customTargets, t)
		}
		return customTargets
	}

	// Default: Host architecture only
	return []BuildTarget{{runtime.GOOS, runtime.GOARCH}}
}

// parsePlatform converts an "os/arch" pair or the "current" keyword into a BuildTarget.
func parsePlatform(p string) (BuildTarget, bool) {
	if strings.EqualFold(p, "current") {
		return BuildTarget{runtime.GOOS, runtime.GOARCH}, true
	}
	goos, goarch, ok := strings.Cut(p, "/")
	if !ok || goos == "" || goarch == "" || strings.Contains(goarch, "/") {
		return BuildTarget{}, false
	}
	return BuildTarget{goos, goarch}, true
}

// GetBinaryPath constructs a sanitized destination path for the binary.
func (b *BuilderConfig) GetBinaryPath(t BuildTarget, totalTargets int) string {
	cfg := AppConfig
	fileName := cfg.Name

	// Append OS/Arch suffix unless it's a single-target exact build
	if !cfg.ExactName && totalTargets > 1 {
		fileName = fmt.Sprintf("%s-%s-%s", cfg.Name, t.OS, t.Arch)
	}

	if t.OS == string(OSWindows) && !strings.HasSuffix(fileName, ".exe") {
		fileName += ".exe"
	}

	return filepath.Clean(filepath.Join(cfg.OutputDir, fileName))
}

// Compile executes the 'go build' command in the current directory.
func (b *BuilderConfig) Compile(t BuildTarget, outPath string, minimal bool, suppressSpinner bool) BuildResult {
	return b.CompileInDir(t, outPath, "", minimal, suppressSpinner)
}

// CompileInDir executes 'go build' in workDir (or the current directory if empty).
func (b *BuilderConfig) CompileInDir(t BuildTarget, outPath, workDir string, minimal bool, suppressSpinner bool) BuildResult {
	cfg := AppConfig
	startTime := time.Now()
	label := fmt.Sprintf("%s/%s", t.OS, t.Arch)

	var spin *pterm.SpinnerPrinter
	if !minimal && !suppressSpinner {
		spin, _ = pterm.DefaultSpinner.WithSequence("⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏").
			WithRemoveWhenDone(true).
			Start(pterm.FgDarkGray.Sprintf("Compiling ") + pterm.FgLightCyan.Sprint(label) + "...")
	}

	cmdArgs, needsCGO := buildCompileArgsInDir(cfg, outPath, workDir, minimal)

	statPath := outPath
	if workDir != "" && !filepath.IsAbs(outPath) {
		statPath = filepath.Join(workDir, outPath)
	}
	os.MkdirAll(filepath.Dir(statPath), 0755)

	cmd, tcErr := BuildGoCommandInDir(workDir, GoCmdBuild, cmdArgs...)
	if tcErr != nil {
		if spin != nil {
			spin.Fail("Toolchain validation failed")
		}
		return BuildResult{
			Platform: label,
			Status:   pterm.FgRed.Sprint("FAIL"),
			Duration: time.Since(startTime),
			Artifact: "-",
			Size:     "-",
			ErrorMsg: tcErr.Error(),
		}
	}
	if workDir != "" {
		cmd.Dir = workDir
	}

	cgoVal := "0"
	if cfg.CgoEnabled || needsCGO {
		cgoVal = "1"
	}

	env := cmd.Env
	if env == nil {
		env = os.Environ()
	}
	cmd.Env = setEnv(env, "GOOS="+t.OS, "GOARCH="+t.Arch, "CGO_ENABLED="+cgoVal)

	output, err := cmd.CombinedOutput()
	duration := time.Since(startTime)

	if err != nil {
		if spin != nil {
			spin.Fail(fmt.Sprintf("Compilation Failed: %s", label))
		}
		return BuildResult{
			Platform: label,
			Status:   pterm.FgRed.Sprint("FAIL"),
			Duration: duration,
			Artifact: "-",
			Size:     "-",
			ErrorMsg: string(output),
		}
	}

	fileSize := "-"
	if fi, err := os.Stat(statPath); err == nil {
		fileSize = UI.FormatSize(fi.Size())
	}

	if spin != nil {
		spin.Success(fmt.Sprintf("Compiled %s | Size: %s",
			pterm.FgCyan.Sprint(label),
			pterm.FgMagenta.Sprint(fileSize)),
		)
	}

	return BuildResult{
		Platform: label,
		Status:   pterm.FgGreen.Sprint("SUCCESS"),
		Duration: duration,
		Artifact: filepath.Base(outPath),
		Size:     fileSize,
		Output:   strings.TrimSpace(string(output)),
	}
}

// buildCompileArgs constructs the argument list for 'go build' by merging Craft's
// config defaults with user build_flags and CLI flags. It also reports whether any
// active sanitizer (-race, -msan, -asan) requires CGO.
func buildCompileArgs(cfg Config, outPath string, minimal bool) ([]string, bool) {
	return buildCompileArgsInDir(cfg, outPath, "", minimal)
}

func buildCompileArgsInDir(cfg Config, outPath, workDir string, minimal bool) ([]string, bool) {
	leading, cmdArgs, needsCGO := mergeGoBuildFlags(cfg, minimal)
	cmdArgs = append(cmdArgs, "-o", outPath, normalizeLocalTargetInDir(cfg.EntryPoint, workDir))
	if len(leading) > 0 {
		cmdArgs = append(leading, cmdArgs...)
	}
	return cmdArgs, needsCGO
}

// buildInstallArgs merges Craft's build config with CLI flags for local 'craft install'.
func buildInstallArgs(cfg Config, cliFlags, targets []string) ([]string, bool) {
	merged := cfg
	merged.BuildFlags = append(slices.Clone(cfg.BuildFlags), cliFlags...)
	leading, cmdArgs, needsCGO := mergeGoBuildFlags(merged, false)
	cmdArgs = append(cmdArgs, targets...)
	if len(leading) > 0 {
		cmdArgs = append(leading, cmdArgs...)
	}
	return cmdArgs, needsCGO
}

// mergeGoBuildFlags merges Config build defaults with BuildFlags into Go flag arguments.
func mergeGoBuildFlags(cfg Config, minimal bool) (leading []string, cmdArgs []string, needsCGO bool) {
	if cfg.Trimpath {
		cmdArgs = append(cmdArgs, "-trimpath")
	}

	race := cfg.Race
	tags := slices.Clone(cfg.Tags)

	var ldflags []string
	if cfg.StripDebug {
		ldflags = append(ldflags, "-s", "-w")
	}
	if cfg.VersionPkg != "" {
		date := time.Now().Format(time.RFC3339)
		if minimal {
			date = "dev-build"
		}
		ldflags = append(ldflags, fmt.Sprintf("-X %s=%s", cfg.VersionPkg, cfg.Version))
		ldflags = append(ldflags, fmt.Sprintf("-X %s_Date=%s", cfg.VersionPkg, date))
	}

	// User flags come after Craft's defaults so they win on conflicts. -ldflags and -tags
	// are merged because Go keeps only the last occurrence of each unscoped flag.
	for i := 0; i < len(cfg.BuildFlags); i++ {
		f := cfg.BuildFlags[i]
		name, value, hasValue := strings.Cut(strings.TrimLeft(f, "-"), "=")
		if strings.HasPrefix(f, "-") && !hasValue && isGoValueFlag(name) && i+1 < len(cfg.BuildFlags) {
			i++
			value = cfg.BuildFlags[i]
			f = "-" + name + "=" + value
		}

		switch name {
		case "C":
			// Go requires -C to be the very first flag.
			leading = append(leading, f)
		case "ldflags":
			if hasPkgPattern(value) {
				cmdArgs = append(cmdArgs, f)
			} else if value != "" {
				ldflags = append(ldflags, value)
			}
		case "tags":
			tags = append(tags, strings.Fields(strings.ReplaceAll(value, ",", " "))...)
		case "race":
			race = value != "false"
		case "msan", "asan":
			if value != "false" {
				needsCGO = true
			}
			cmdArgs = append(cmdArgs, f)
		default:
			cmdArgs = append(cmdArgs, f)
		}
	}

	if race {
		needsCGO = true
		cmdArgs = append(cmdArgs, "-race")
	}
	if len(tags) > 0 {
		cmdArgs = append(cmdArgs, "-tags", strings.Join(tags, ","))
	}
	if len(ldflags) > 0 {
		cmdArgs = append(cmdArgs, "-ldflags", strings.Join(ldflags, " "))
	}

	return leading, cmdArgs, needsCGO
}

// normalizeLocalTarget ensures relative directory targets like "cmd/api" carry a "./"
// prefix so 'go build' and 'go install' treat them as local paths rather than stdlib packages.
func normalizeLocalTarget(target string) string {
	return normalizeLocalTargetInDir(target, "")
}

func normalizeLocalTargetInDir(target, workDir string) string {
	if target == "" {
		return "."
	}
	if strings.HasPrefix(target, ".") || strings.HasPrefix(target, "/") || filepath.IsAbs(target) || strings.Contains(target, "@") {
		return target
	}
	checkPath := target
	if workDir != "" {
		checkPath = filepath.Join(workDir, target)
	}
	if _, err := os.Stat(checkPath); err == nil {
		return "./" + filepath.ToSlash(filepath.Clean(target))
	}
	return target
}

func isGoValueFlag(name string) bool {
	return goValueFlags[name] || name == "p" || name == "o"
}

// hasPkgPattern reports whether a tool flag value starts with a Go package pattern
// such as "all=-s -w" or "main=-N".
func hasPkgPattern(val string) bool {
	fields := strings.Fields(val)
	if len(fields) == 0 || strings.HasPrefix(fields[0], "-") {
		return false
	}
	return strings.Contains(fields[0], "=")
}

// setEnv returns a copy of env with the given KEY=VALUE pairs replacing any existing
// entries (matched case-insensitively for Windows compatibility).
func setEnv(env []string, pairs ...string) []string {
	overrides := make(map[string]string, len(pairs))
	for _, p := range pairs {
		if k, _, ok := strings.Cut(p, "="); ok {
			overrides[strings.ToUpper(k)] = p
		}
	}

	out := make([]string, 0, len(env)+len(pairs))
	for _, e := range env {
		if k, _, ok := strings.Cut(e, "="); ok {
			if _, replaced := overrides[strings.ToUpper(k)]; replaced {
				continue
			}
		}
		out = append(out, e)
	}
	return append(out, pairs...)
}

// CompileAll compiles every target concurrently and returns the results in target order.
func (b *BuilderConfig) CompileAll(targets []BuildTarget, minimal bool, suppressSpinner bool) []BuildResult {
	results := make([]BuildResult, len(targets))
	var wg sync.WaitGroup
	for i, t := range targets {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = b.Compile(t, b.GetBinaryPath(t, len(targets)), minimal, suppressSpinner)
		}()
	}
	wg.Wait()
	return results
}

// resolveRunBinaryPath compares the effective Go build flags of craft build (baseCfg)
// and craft run (runCfg). When identical it reuses the standard output path; when they
// differ (e.g. -race or debug gcflags) it isolates the artifact under .craft/bin.
func resolveRunBinaryPath(baseCfg, runCfg Config, target BuildTarget) string {
	fileName := runCfg.Name
	if target.OS == string(OSWindows) && !strings.HasSuffix(fileName, ".exe") {
		fileName += ".exe"
	}

	baseArgs, baseCGO := buildCompileArgs(baseCfg, "out", true)
	runArgs, runCGO := buildCompileArgs(runCfg, "out", true)
	if baseCGO == runCGO && slices.Equal(baseArgs, runArgs) {
		return filepath.Clean(filepath.Join(runCfg.OutputDir, fileName))
	}
	return filepath.Clean(filepath.Join(string(CraftHomeDir), "bin", fileName))
}

// fixMissingModules runs 'go mod tidy' when a build failed only because go.mod or go.sum
// is out of date and auto_install is enabled. It reports whether a rebuild is worthwhile.
func fixMissingModules(buildErr string) bool {
	if !AppConfig.AutoInstall {
		return false
	}
	if !strings.Contains(buildErr, "no required module provides package") && !strings.Contains(buildErr, "missing go.sum entry") {
		return false
	}
	pterm.Info.Println("Missing modules detected, running go mod tidy...")
	return ExecuteTidyProcess() == nil
}

// Native 'go build' flags accepted directly on build commands. Single-letter flags that
// clash with Craft's own shorthands (-n, -o, -p, -v) can be passed after '--' instead.
var (
	goBoolFlags = map[string]bool{
		"a": true, "x": true, "race": true, "msan": true, "asan": true, "cover": true,
		"work": true, "trimpath": true, "linkshared": true, "modcacherw": true, "buildvcs": true, "json": true,
	}
	goValueFlags = map[string]bool{
		"C": true, "asmflags": true, "buildmode": true, "compiler": true, "covermode": true,
		"coverpkg": true, "gccgoflags": true, "gcflags": true, "installsuffix": true,
		"ldflags": true, "mod": true, "modfile": true, "overlay": true, "pgo": true,
		"pkgdir": true, "tags": true, "toolexec": true,
	}
)

// extractGoFlags separates native Go build flags from args. Flags are returned in the
// single-token "-name" or "-name=value" form; everything after "--" is left untouched.
func extractGoFlags(args []string) (rest []string, goFlags []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return append(rest, args[i:]...), goFlags
		}

		name, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		switch {
		case !strings.HasPrefix(arg, "-"):
			rest = append(rest, arg)
		case goBoolFlags[name]:
			goFlags = append(goFlags, arg)
		case goValueFlags[name]:
			if !hasValue && i+1 < len(args) {
				i++
				value = args[i]
			}
			goFlags = append(goFlags, "-"+name+"="+value)
		default:
			rest = append(rest, arg)
		}
	}
	return rest, goFlags
}
