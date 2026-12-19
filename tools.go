// tools.go: Auxiliary operations including cleanup, validation, and diagnostics.
// Copyright (c) 2026 Onurartan/Craft Contributors.

package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/version"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/pterm/pterm"
)

// --- Internal Helpers ---

// BuildGoCommand creates an exec.Cmd for the 'go' tool, automatically
// injecting the isolated toolchain binary and environment if configured.
func BuildGoCommand(cmdName GoCommand, args ...string) (*exec.Cmd, error) {
	return BuildGoCommandInDir("", cmdName, args...)
}

// BuildGoCommandInDir creates an exec.Cmd for 'go' resolved against workDir.
func BuildGoCommandInDir(workDir string, cmdName GoCommand, args ...string) (*exec.Cmd, error) {
	tc, err := ResolveToolchain(workDir)
	if err != nil {
		return nil, err
	}
	fullArgs := append([]string{string(cmdName)}, args...)
	cmd := exec.Command(tc.GoBinary, fullArgs...)
	if tc.Env != nil {
		cmd.Env = tc.Env
	}
	return cmd, nil
}

var isTestEnv bool

// ExecuteGoPassthrough runs any native 'go' subcommand with stdio attached directly,
// respecting the project's pinned toolchain.
func ExecuteGoPassthrough(args ...string) error {
	if len(args) == 0 {
		return nil
	}
	cmd, err := BuildGoCommand(GoCommand(args[0]), args[1:]...)
	if err != nil {
		return err
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func RunGoCommand(spinnerMsg, successMsg, failMsg string, cmdName GoCommand, args ...string) ([]byte, error) {
	var spinner *pterm.SpinnerPrinter
	if !isTestEnv {
		spinner, _ = pterm.DefaultSpinner.Start(spinnerMsg)
	}

	cmd, err := BuildGoCommand(cmdName, args...)
	if err != nil {
		if spinner != nil {
			spinner.Fail("Toolchain validation failed")
		}
		return nil, err
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		if spinner != nil {
			spinner.Fail(failMsg)
		}
		formatGoLogs(out, true)
		return out, err
	}

	if spinner != nil {
		spinner.Success(successMsg)
	}
	return out, nil
}

func ExecuteCleanProcess(forceGoCache bool, cleanAllTemps bool) error {
	prepareEngine()
	pterm.Printf("%s\n\n", pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprint("▶ Clean"))

	startSpin := func(msg string) *pterm.SpinnerPrinter {
		if isTestEnv {
			return nil
		}
		s, _ := pterm.DefaultSpinner.Start(msg)
		return s
	}

	spinner := startSpin(fmt.Sprintf("Removing output directory: %s", pterm.FgCyan.Sprint(AppConfig.OutputDir)))
	if err := os.RemoveAll(AppConfig.OutputDir); err != nil {
		if spinner != nil {
			spinner.Fail("Failed to remove output directory.")
		}
	} else if spinner != nil {
		spinner.Success("Output directory removed.")
	}

	if forceGoCache {
		spinner = startSpin("Clearing Go build cache...")
		cmd, err := BuildGoCommand(GoCmdClean, "-cache")
		if err != nil {
			if spinner != nil {
				spinner.Fail("Toolchain error")
			}
			return err
		}
		if err := cmd.Run(); err != nil {
			if spinner != nil {
				spinner.Warning("Failed to clear Go build cache.")
			}
		} else if spinner != nil {
			spinner.Success("Go build cache cleared.")
		}
	}

	spinner = startSpin("Clearing toolchain archive cache...")
	if err := os.RemoveAll(GetToolchainCacheDir()); err != nil {
		if spinner != nil {
			spinner.Warning("Could not clear toolchain archives.")
		}
	} else if spinner != nil {
		spinner.Success("Toolchain archive cache cleared.")
	}

	spinner = startSpin("Removing temporary dev binaries...")
	tmpDir := os.TempDir()
	files, err := os.ReadDir(tmpDir)
	zombieCount := 0

	prefix := "craft-dev-" + AppConfig.Name + "-"
	if cleanAllTemps {
		prefix = "craft-dev-"
	}

	if err == nil {
		for _, f := range files {
			if strings.HasPrefix(f.Name(), prefix) {
				_ = os.Remove(filepath.Join(tmpDir, f.Name()))
				zombieCount++
			}
		}
	}

	targetDesc := "for this project"
	if cleanAllTemps {
		targetDesc = "globally"
	}
	if spinner != nil {
		spinner.Success(fmt.Sprintf("Removed %s temporary files %s.", pterm.FgMagenta.Sprint(zombieCount), targetDesc))
	}

	if cleanAllTemps {
		spinner = startSpin("Clearing inline script cache...")
		scriptCacheDir := filepath.Join(GetCraftHome(), string(CraftScriptCache))
		if err := os.RemoveAll(scriptCacheDir); err != nil {
			if spinner != nil {
				spinner.Warning("Could not clear inline script cache.")
			}
		} else if spinner != nil {
			spinner.Success("Inline script cache cleared.")
		}
	}

	pterm.Println()
	pterm.Success.Println("Clean complete.")
	return nil
}

func ExecuteDoctorProcess() error {
	useColor := isWriterTTY(stderrWriter) && pterm.PrintColor
	label := func(k string) string {
		s := fmt.Sprintf("%-18s", k)
		if useColor {
			return pterm.FgDarkGray.Sprint(s)
		}
		return s
	}

	header := "Doctor"
	if useColor {
		header = pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprint("▶ Doctor")
	}
	fmt.Fprintf(stderrWriter, "%s\n\n", header)

	if ConfigExists() {
		ConfigLoad()
	}

	cwd, _ := os.Getwd()
	startDir := resolveStartDir(cwd, AppConfig.EntryPoint)

	sysPath, sysVer, sysRoot := detectSystemGo()
	sysText := "not found"
	if sysVer != "" {
		sysText = fmt.Sprintf("%s (%s)", sysVer, sysPath)
		if isOutdatedGoVersion(sysVer) {
			sysText += " [outdated]"
		}
	}

	var warnings []string
	var effectiveEnv []string
	effectiveGoRoot := sysRoot
	effectiveGoToolchain := os.Getenv("GOTOOLCHAIN")
	if effectiveGoToolchain == "" {
		effectiveGoToolchain = "auto (default)"
	}

	pinnedText := "none (system default)"
	var pinnedGoVer string
	if strings.TrimSpace(AppConfig.Toolchain) != "" {
		normVer, err := NormalizeToolchainVersion(AppConfig.Toolchain)
		if err != nil {
			pinnedText = fmt.Sprintf("%s (invalid)", AppConfig.Toolchain)
			warnings = append(warnings, err.Error())
		} else {
			pinnedGoVer = normVer
			targetDir := filepath.Join(GetToolchainDir(), pinnedGoVer)
			switch {
			case isToolchainInstalled(targetDir):
				pinnedText = fmt.Sprintf("%s (installed at %s)", pinnedGoVer, targetDir)
				effectiveGoRoot = targetDir
				effectiveGoToolchain = "local"
				effectiveEnv = BuildToolchainEnvForDir(targetDir, os.Environ()).Env
			case (sysVer == pinnedGoVer || stripGoExperiment(sysVer) == pinnedGoVer) && sysRoot != "":
				pinnedText = fmt.Sprintf("%s (using system Go)", pinnedGoVer)
				effectiveGoRoot = sysRoot
				effectiveGoToolchain = "local"
				effectiveEnv = BuildToolchainEnvForDir(sysRoot, os.Environ()).Env
			default:
				pinnedText = fmt.Sprintf("%s (not installed)", pinnedGoVer)
				effectiveGoToolchain = "local (pending install)"
				warnings = append(warnings, fmt.Sprintf("pinned toolchain %s is not installed (run 'craft toolchain install %s')", pinnedGoVer, pinnedGoVer))
			}

			if sysVer != "" && sysVer != pinnedGoVer && stripGoExperiment(sysVer) != pinnedGoVer {
				warnings = append(warnings, fmt.Sprintf("system Go (%s) differs from pinned toolchain (%s)", sysVer, pinnedGoVer))
			}
		}
	}

	modFile, modVer := findGoModInfo(startDir)
	modText := "none"
	if modFile != "" {
		if modVer != "" {
			modText = fmt.Sprintf("%s (%s)", modVer, displayCompatFile(modFile, cwd))
		} else {
			modText = fmt.Sprintf("unspecified (%s)", displayCompatFile(modFile, cwd))
		}
		if pinnedGoVer != "" && modVer != "" && version.Compare(modVer, pinnedGoVer) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s requires %s, but %s pins %s", displayCompatFile(modFile, cwd), modVer, ConfigFileName, pinnedGoVer))
		}
	}

	workText := "none"
	if goworkEnv := strings.TrimSpace(os.Getenv("GOWORK")); strings.EqualFold(goworkEnv, "off") {
		workText = "off (GOWORK=off)"
	} else if workFile, workVer := findGoWorkInfo(startDir); workFile != "" {
		if workVer != "" {
			workText = fmt.Sprintf("%s (%s)", workVer, displayCompatFile(workFile, cwd))
		} else {
			workText = fmt.Sprintf("unspecified (%s)", displayCompatFile(workFile, cwd))
		}
		if pinnedGoVer != "" && workVer != "" && version.Compare(workVer, pinnedGoVer) > 0 {
			warnings = append(warnings, fmt.Sprintf("%s requires %s, but %s pins %s", displayCompatFile(workFile, cwd), workVer, ConfigFileName, pinnedGoVer))
		}
	}

	envForPath := os.Environ()
	if effectiveEnv != nil {
		envForPath = effectiveEnv
	}
	gopath := resolvedGOPATH(envForPath)
	if gopath != "" && effectiveGoRoot != "" && sameProjectPath(gopath, effectiveGoRoot) {
		warnings = append(warnings, fmt.Sprintf("GOPATH (%s) equals GOROOT (%s)", gopath, effectiveGoRoot))
	}

	configState := "missing"
	if ConfigExists() {
		if AppConfig.Name == "" {
			configState = "incomplete"
		} else {
			configState = fmt.Sprintf("active (%s)", AppConfig.Name)
		}
	}

	fmt.Fprintf(stderrWriter, "%s %s/%s\n", label("Platform:"), runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(stderrWriter, "%s %s\n", label("Config:"), configState)
	fmt.Fprintf(stderrWriter, "%s %s\n", label("System Go:"), sysText)
	fmt.Fprintf(stderrWriter, "%s %s\n", label("Craft Toolchain:"), pinnedText)
	fmt.Fprintf(stderrWriter, "%s %s\n", label("go.mod:"), modText)
	fmt.Fprintf(stderrWriter, "%s %s\n", label("go.work:"), workText)
	fmt.Fprintf(stderrWriter, "%s %s\n", label("GOTOOLCHAIN:"), effectiveGoToolchain)
	fmt.Fprintf(stderrWriter, "%s %s\n", label("GOROOT:"), nonEmptyOr(effectiveGoRoot, "-"))
	fmt.Fprintf(stderrWriter, "%s %s\n", label("GOPATH:"), nonEmptyOr(gopath, "-"))

	if runtime.GOOS == "linux" {
		watchLimit := "standard"
		if data, err := os.ReadFile("/proc/sys/fs/inotify/max_user_watches"); err == nil {
			limit := strings.TrimSpace(string(data))
			if limit == "8192" {
				watchLimit = fmt.Sprintf("%s (increase recommended for hot-reload)", limit)
			} else {
				watchLimit = limit
			}
		}
		fmt.Fprintf(stderrWriter, "%s %s\n", label("Inotify Limit:"), watchLimit)
	}

	if len(warnings) > 0 {
		fmt.Fprintln(stderrWriter)
		for _, w := range warnings {
			if useColor {
				fmt.Fprintf(stderrWriter, "%s %s\n", pterm.FgLightYellow.Sprint("warning:"), w)
			} else {
				fmt.Fprintf(stderrWriter, "warning: %s\n", w)
			}
		}
		fmt.Fprintln(stderrWriter, "hint: set GODEBUG=toolchaintrace=1 to trace Go toolchain selection")
	}

	fmt.Fprintln(stderrWriter)
	return nil
}

func nonEmptyOr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

// GO TOOLCHAIN WRAPPERS

func formatGoLogs(raw []byte, isError bool) {
	if len(raw) == 0 {
		return
	}

	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	pterm.Println()

	prefixColor := pterm.FgCyan
	if isError {
		prefixColor = pterm.FgRed
	}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "exit status") || strings.HasPrefix(line, "#") {
			continue
		}

		if idx := strings.Index(line, ".go:"); idx != -1 {
			pathPart := line[:idx+3]
			restPart := line[idx+4:]

			subParts := strings.SplitN(restPart, ":", 3)
			if len(subParts) >= 2 {
				coloredPath := pterm.FgLightWhite.Sprint(pathPart)
				coloredLine := pterm.FgDarkGray.Sprint(subParts[0])
				msg := strings.Join(subParts[1:], ":")
				coloredMsg := pterm.FgLightRed.Sprint(strings.TrimSpace(msg))

				pterm.Printf("  %s %s:%s ➔ %s\n", prefixColor.Sprint("│"), coloredPath, coloredLine, coloredMsg)
				continue
			}
		}

		if strings.Contains(line, "--- FAIL:") || strings.Contains(line, "FAIL") {
			pterm.Printf("  %s %s\n", prefixColor.Sprint("│"), pterm.FgLightRed.Sprint(line))
			continue
		}

		pterm.Printf("  %s %s\n", prefixColor.Sprint("│"), pterm.FgGray.Sprint(line))
	}
	pterm.Println()
}

func isOutdatedGoVersion(ver string) bool {
	trimmed := strings.TrimPrefix(ver, "go")
	parts := strings.Split(trimmed, ".")
	if len(parts) < 2 {
		return false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return false
	}
	return major < 1 || (major == 1 && minor < 21)
}

func ExecuteTidyProcess(args ...string) error {
	tidyArgs := append([]string{"tidy"}, args...)
	_, err := RunGoCommand("Synchronizing modules...", "Modules synchronized", "Module synchronization failed", GoCmdMod, tidyArgs...)
	return err
}

func ExecuteFmtProcess(args ...string) error {
	if len(args) == 0 {
		args = []string{"./..."}
	}

	out, err := RunGoCommand(
		fmt.Sprintf("Formatting source code (%s)...", strings.Join(args, " ")),
		"Code formatting complete",
		"Formatting failed due to syntax errors",
		GoCmdFmt,
		args...,
	)

	if err != nil {
		return err
	}

	changedFiles := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	if len(changedFiles) > 0 && len(changedFiles[0]) > 0 {
		formatGoLogs(out, false)
	}

	return nil
}

func ExecuteVetProcess(args ...string) error {
	if len(args) == 0 {
		args = []string{"./..."}
	}

	_, err := RunGoCommand(
		fmt.Sprintf("Running static analysis (%s)...", strings.Join(args, " ")),
		"Static analysis passed",
		"Static analysis found potential issues",
		GoCmdVet,
		args...,
	)
	return err
}

func ExecuteTestProcess(args ...string) error {
	if len(args) == 0 {
		args = []string{"./..."}
	}

	// Stream directly when verbose/JSON flags are passed so live test output is preserved.
	if flagVerbose || hasAnyFlag(args, "-v", "-json", "-bench") {
		return ExecuteGoPassthrough(append([]string{string(GoCmdTest)}, args...)...)
	}

	out, err := RunGoCommand(
		fmt.Sprintf("Executing test suites (%s)...", strings.Join(args, " ")),
		"All tests passed",
		"Test suite execution failed",
		GoCmdTest,
		args...,
	)

	if err != nil {
		return err
	}

	if len(out) > 0 {
		formatGoLogs(out, false)
	}

	return nil
}

func hasAnyFlag(args []string, flags ...string) bool {
	for _, a := range args {
		for _, f := range flags {
			if a == f || strings.HasPrefix(a, f+"=") {
				return true
			}
		}
	}
	return false
}

func ExecuteGenerateProcess(args ...string) error {
	if len(args) == 0 {
		args = []string{"./..."}
	}
	_, err := RunGoCommand(
		fmt.Sprintf("Running code generation (%s)...", strings.Join(args, " ")),
		"Code generation completed",
		"Code generation failed",
		GoCmdGenerate,
		args...,
	)
	return err
}

func ExecuteCheckProcess() error {
	pterm.Printf("%s\n\n", pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprint("▶ Check"))
	hasError := false

	if err := ExecuteFmtProcess(); err != nil {
		hasError = true
	}
	if err := ExecuteVetProcess(); err != nil {
		hasError = true
	}
	if err := ExecuteTestProcess(); err != nil {
		hasError = true
	}

	pterm.Println()
	if hasError {
		return fmt.Errorf("check failed; resolve the issues above before proceeding")
	}

	pterm.Success.Println("All checks passed.")
	return nil
}

func scriptCacheID(absScript string) string {
	normalized := filepath.Clean(absScript)
	if runtime.GOOS == string(OSWindows) {
		normalized = strings.ToLower(normalized)
	}
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

func inlineScriptToolchainKey(tc ToolchainEnv) string {
	if tc.GOROOT != "" {
		return tc.GOROOT + "|" + tc.GoBinary
	}
	_, sysVer, sysRoot := detectSystemGo()
	return sysVer + "|" + sysRoot + "|" + tc.GoBinary
}

func inlineScriptContentHash(input []byte, tcKey string) string {
	h := sha256.New()
	h.Write(input)
	h.Write([]byte("\x00" + tcKey + "\x00" + runtime.GOOS + "/" + runtime.GOARCH))
	return hex.EncodeToString(h.Sum(nil))
}

func ExecuteInlineScript(args []string) error {
	scriptFile := args[0]
	absScript, err := filepath.Abs(scriptFile)
	if err != nil {
		return err
	}

	if _, err := os.Stat(absScript); os.IsNotExist(err) {
		return fmt.Errorf("script file not found: %s", scriptFile)
	}

	input, err := os.ReadFile(absScript)
	if err != nil {
		return fmt.Errorf("failed to read script: %w", err)
	}

	tc, err := ResolveToolchain("")
	if err != nil {
		return err
	}

	cacheID := scriptCacheID(absScript)
	contentHash := inlineScriptContentHash(input, inlineScriptToolchainKey(tc))

	craftCacheDir := filepath.Join(GetCraftHome(), string(CraftScriptCache))
	scriptDir := filepath.Join(craftCacheDir, cacheID)
	hashFile := filepath.Join(scriptDir, string(CraftContentHash))
	targetScript := filepath.Join(scriptDir, "main.go")
	binName := "script-bin"
	if runtime.GOOS == string(OSWindows) {
		binName += ".exe"
	}
	cachedBin := filepath.Join(scriptDir, binName)

	isNewDir := !pathExists(scriptDir)
	if err := os.MkdirAll(scriptDir, 0755); err != nil {
		return fmt.Errorf("failed to create script cache directory: %w", err)
	}

	builtOK := false
	defer func() {
		// Only delete newly created cache directories on failure; keep existing go.mod/go.sum intact.
		if !builtOK && isNewDir {
			_ = os.RemoveAll(scriptDir)
		}
	}()

	// Touch directory to update modification time for GC and sweep expired entries.
	_ = os.Chtimes(scriptDir, time.Now(), time.Now())
	cleanOldScriptCaches(craftCacheDir, cacheID)

	needsRebuild := true
	if existingHash, err := os.ReadFile(hashFile); err == nil && string(existingHash) == contentHash && pathExists(cachedBin) {
		needsRebuild = false
	}

	goCmd := func(subArgs ...string) *exec.Cmd {
		cmd := exec.Command(tc.GoBinary, subArgs...)
		cmd.Dir = scriptDir
		baseEnv := tc.Env
		if baseEnv == nil {
			baseEnv = os.Environ()
		}
		// Force host GOOS/GOARCH and GOTOOLCHAIN=local so cross-compile env vars cannot leak.
		cmd.Env = setEnv(baseEnv,
			"GOOS="+runtime.GOOS,
			"GOARCH="+runtime.GOARCH,
			"GOTOOLCHAIN=local",
		)
		return cmd
	}

	if needsRebuild {
		if err := os.WriteFile(targetScript, input, 0644); err != nil {
			return fmt.Errorf("failed to prepare script: %w", err)
		}

		if _, err := os.Stat(filepath.Join(scriptDir, "go.mod")); os.IsNotExist(err) {
			modCmd := goCmd(string(GoCmdMod), "init", "craft-inline")
			if out, err := modCmd.CombinedOutput(); err != nil {
				return fmt.Errorf("failed to initialize script module: %w (%s)", err, strings.TrimSpace(string(out)))
			}
		}

		var spinner *pterm.SpinnerPrinter
		if !isTestEnv {
			spinner, _ = pterm.DefaultSpinner.Start("Resolving script dependencies...")
		}

		tidyCmd := goCmd(string(GoCmdMod), "tidy", "-v")
		stderr, err := tidyCmd.StderrPipe()
		if err != nil {
			if spinner != nil {
				spinner.Fail("Failed to initialize dependency resolution")
			}
			return err
		}

		if err := tidyCmd.Start(); err != nil {
			if spinner != nil {
				spinner.Fail("Failed to start dependency resolution")
			}
			return err
		}

		scanner := bufio.NewScanner(stderr)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if spinner != nil {
				if strings.HasPrefix(line, "go: downloading ") {
					spinner.UpdateText("Downloading " + strings.TrimPrefix(line, "go: downloading "))
				} else if strings.HasPrefix(line, "go: finding module for package ") {
					spinner.UpdateText("Resolving " + strings.TrimPrefix(line, "go: finding module for package "))
				}
			}
			if strings.HasPrefix(line, "go: added ") && !isTestEnv {
				pterm.Success.Printf("  Added %s\n", strings.TrimPrefix(line, "go: added "))
			}
		}

		if err := scanner.Err(); err != nil {
			if tidyCmd.Process != nil {
				_ = tidyCmd.Process.Kill()
			}
			_ = tidyCmd.Wait()
			if spinner != nil {
				spinner.Fail("Error reading dependency output")
			}
			return err
		}

		if err := tidyCmd.Wait(); err != nil {
			if spinner != nil {
				spinner.Fail("Dependency resolution failed")
			}
			return fmt.Errorf("dependency resolution failed: %w", err)
		}

		if spinner != nil {
			spinner.UpdateText("Compiling script...")
		}

		// Compile to a temp binary in scriptDir and atomically rename to avoid ETXTBSY on Linux.
		tmpBin := filepath.Join(scriptDir, fmt.Sprintf(".script-bin-%d-%d", os.Getpid(), time.Now().UnixNano()))
		if runtime.GOOS == string(OSWindows) {
			tmpBin += ".exe"
		}
		defer os.Remove(tmpBin)

		// Pass the explicit file name so scripts with "//go:build ignore" compile cleanly.
		buildCmd := goCmd(string(GoCmdBuild), "-o", tmpBin, "main.go")
		if out, err := buildCmd.CombinedOutput(); err != nil {
			if spinner != nil {
				spinner.Fail("Script compilation failed")
			}
			PrintParsedError(runtime.GOOS+"/"+runtime.GOARCH, string(out))
			return errPrinted
		}

		if err := os.Rename(tmpBin, cachedBin); err != nil {
			if spinner != nil {
				spinner.Fail("Failed to install compiled script")
			}
			return fmt.Errorf("failed to replace cached script binary: %w", err)
		}

		if err := os.WriteFile(hashFile, []byte(contentHash), 0644); err != nil {
			if spinner != nil {
				spinner.Fail("Failed to save script cache metadata")
			}
			return err
		}
		if spinner != nil {
			spinner.Success("Script ready")
		}
	}

	builtOK = true

	UI.PrintRunStatus("Running", formatDisplayPath(scriptFile), runDoneStyle)

	// Strip a single leading "--" separator (e.g. "craft run --script app.go -- --flag")
	// so flags after "--" reach the script's flag parser cleanly.
	scriptArgs := args[1:]
	if len(scriptArgs) > 0 && scriptArgs[0] == "--" {
		scriptArgs = scriptArgs[1:]
	}

	// Run the compiled binary in the caller's actual working directory so relative
	// file reads/writes, os.Getwd(), stdio, and exit codes behave naturally.
	runCmd := exec.Command(cachedBin, scriptArgs...)
	runCmd.Stdout = os.Stdout
	runCmd.Stderr = os.Stderr
	runCmd.Stdin = os.Stdin

	return runForegroundCmd(runCmd)
}

func cleanOldScriptCaches(cacheDir string, activeCacheID string) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return
	}
	now := time.Now()
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == activeCacheID {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		// If older than 24 hours
		if now.Sub(info.ModTime()) > 24*time.Hour {
			os.RemoveAll(filepath.Join(cacheDir, entry.Name()))
		}
	}
}
