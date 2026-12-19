package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/pterm/pterm"
)

const (
	// taskEnvsKey is the reserved key under `commands` that holds task environment variables.
	taskEnvsKey = "envs"
	// maxTaskDepth bounds task nesting and `$` references to stop reference cycles.
	maxTaskDepth = 4
)

// taskContext holds working and caller directories for task execution.
type taskContext struct {
	workDir   string
	callerDir string
}

// osTaskKeys are the keys that turn a task map into an OS-specific command.
var osTaskKeys = map[string]bool{"windows": true, "linux": true, "darwin": true, "macos": true, "default": true}

// isOSMap reports whether a task map selects a command per OS rather than grouping subtasks.
func isOSMap(m map[string]interface{}) bool {
	for k := range m {
		if osTaskKeys[k] {
			return true
		}
	}
	return false
}

// lookupTask walks args through the commands tree and returns the deepest matching task
// together with the number of args consumed by the task path.
func lookupTask(args []string) (interface{}, int) {
	if len(args) == 0 || args[0] == taskEnvsKey {
		return nil, 0
	}
	data, ok := AppConfig.Commands[args[0]]
	if !ok {
		return nil, 0
	}

	n := 1
	for ; n < len(args); n++ {
		group, ok := data.(map[string]interface{})
		if !ok || isOSMap(group) {
			break
		}
		next, ok := group[args[n]]
		if !ok {
			break
		}
		data = next
	}
	return data, n
}

// taskPaths returns every runnable task path in sorted order, e.g. "migrate db".
func taskPaths(prefix string, tasks map[string]interface{}) []string {
	var paths []string
	for name, data := range tasks {
		if prefix == "" && name == taskEnvsKey {
			continue
		}
		path := strings.TrimSpace(prefix + " " + name)
		if group, ok := data.(map[string]interface{}); ok && !isOSMap(group) {
			paths = append(paths, taskPaths(path, group)...)
			continue
		}
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// PrintTaskList shows the tasks defined in the current project.
func PrintTaskList() {
	PrintTaskListFor("craft task")
}

// PrintTaskListFor writes the tasks from AppConfig to stderr using cmdPrefix.
func PrintTaskListFor(cmdPrefix string) {
	paths := taskPaths("", AppConfig.Commands)
	if len(paths) == 0 {
		fmt.Fprintf(stderrWriter, "No tasks defined. Add them under 'commands:' in %s.\n", ConfigFileName)
		return
	}

	useColor := isWriterTTY(stderrWriter) && pterm.PrintColor
	header := "Tasks"
	if useColor {
		header = pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprint("▶ Tasks")
	}
	fmt.Fprintf(stderrWriter, "%s\n\n", header)
	for _, path := range paths {
		if useColor {
			fmt.Fprintf(stderrWriter, "  %s %s\n", pterm.FgDarkGray.Sprint(cmdPrefix), pterm.FgLightCyan.Sprint(path))
		} else {
			fmt.Fprintf(stderrWriter, "  %s %s\n", cmdPrefix, path)
		}
	}
	fmt.Fprintln(stderrWriter)
}

// ExecuteTask runs the user-defined task selected by args in the current working directory.
func ExecuteTask(args []string) error {
	cwd, _ := os.Getwd()
	return ExecuteTaskWithContext(args, taskContext{callerDir: cwd})
}

// ExecuteTaskWithContext runs the user-defined task selected by args using ctx.
func ExecuteTaskWithContext(args []string, ctx taskContext) error {
	if len(args) == 0 {
		return fmt.Errorf("no task specified (run 'craft task' to list available tasks)")
	}
	data, n := lookupTask(args)
	if data == nil {
		return fmt.Errorf("task '%s' is not defined in %s (run 'craft task' to list available tasks)", args[0], ConfigFileName)
	}
	return executeCustomCommand(strings.Join(args[:n], " "), data, args[n:], 0, ctx)
}

// RunScriptHook executes a lifecycle hook defined in the scripts section.
func RunScriptHook(name string, data interface{}) error {
	if data == nil {
		return nil
	}
	cwd, _ := os.Getwd()
	fmt.Fprintf(stderrWriter, "Running hook: %s\n", name)
	return executeCustomCommand(name, data, nil, 0, taskContext{callerDir: cwd})
}

// executeCustomCommand runs a task definition: a command string, a list of steps or an OS map.
func executeCustomCommand(name string, data interface{}, args []string, depth int, ctx taskContext) error {
	if depth > maxTaskDepth {
		return fmt.Errorf("maximum task depth exceeded in '%s' (circular or too deeply nested reference)", name)
	}

	switch v := data.(type) {
	case nil:
		return nil
	case string:
		return runSingleTask(v, args, depth, ctx)
	case []interface{}:
		for _, step := range v {
			stepStr, ok := step.(string)
			if !ok {
				return fmt.Errorf("invalid step in task '%s': steps must be strings", name)
			}
			// Steps of a composite task only receive CLI arguments through an explicit {ARGS}.
			var stepArgs []string
			if strings.Contains(stepStr, "{ARGS}") {
				stepArgs = args
			}
			if err := runSingleTask(stepStr, stepArgs, depth, ctx); err != nil {
				return err
			}
		}
		return nil
	case map[string]interface{}:
		if !isOSMap(v) {
			return fmt.Errorf("'%s' is a task group, choose one of: %s", name, strings.Join(taskPaths(name, v), ", "))
		}
		osCmd, ok := v[runtime.GOOS]
		if !ok && runtime.GOOS == "darwin" {
			osCmd, ok = v["macos"]
		}
		if !ok {
			osCmd, ok = v["default"]
		}
		if !ok {
			fmt.Fprintf(stderrWriter, "warning: no command defined for OS '%s' in task '%s'\n", runtime.GOOS, name)
			return nil
		}
		return executeCustomCommand(name, osCmd, args, depth, ctx)
	default:
		return fmt.Errorf("invalid command format for '%s'", name)
	}
}

func runSingleTask(cmdStr string, args []string, depth int, ctx taskContext) error {
	cmdStr = strings.TrimSpace(cmdStr)
	if cmdStr == "" {
		return nil
	}

	// Command composition: "$name" or "$group sub" runs another task.
	if ref, ok := strings.CutPrefix(cmdStr, "$"); ok {
		parts := strings.Fields(ref)
		data, n := lookupTask(parts)
		if data == nil || n != len(parts) {
			return fmt.Errorf("referenced command '$%s' not found", ref)
		}
		return executeCustomCommand(ref, data, args, depth+1, ctx)
	}

	resolvedCmd, err := resolveMacrosWithContext(cmdStr, args, ctx)
	if err != nil {
		return err
	}

	if isWriterTTY(stderrWriter) && pterm.PrintColor {
		fmt.Fprintf(stderrWriter, "%s\n", pterm.FgCyan.Sprintf("➜ %s", resolvedCmd))
	} else {
		fmt.Fprintf(stderrWriter, "➜ %s\n", resolvedCmd)
	}

	var c *exec.Cmd
	if runtime.GOOS == "windows" {
		c = exec.Command("cmd", "/C", resolvedCmd)
	} else {
		c = exec.Command("sh", "-c", resolvedCmd)
	}

	if ctx.workDir != "" {
		c.Dir = ctx.workDir
	}

	// Tasks invoking "go" must use the target project's pinned toolchain.
	env, err := GetToolchainEnvInDir(ctx.workDir)
	if err != nil {
		return err
	}
	if env == nil {
		env = os.Environ()
	}

	callerDir := ctx.callerDir
	if callerDir == "" {
		callerDir, _ = os.Getwd()
	}
	envPairs := []string{"CRAFT_CALLER_DIR=" + callerDir}
	for k, v := range taskEnvs() {
		envPairs = append(envPairs, k+"="+v)
	}
	c.Env = setEnv(env, envPairs...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	c.Stdin = os.Stdin

	if err := runForegroundCmd(c); err != nil {
		return fmt.Errorf("task failed: %w", err)
	}
	return nil
}

// taskEnvs returns the variables declared under commands.envs.
func taskEnvs() map[string]string {
	raw, _ := AppConfig.Commands[taskEnvsKey].(map[string]interface{})
	envs := make(map[string]string, len(raw))
	for k, v := range raw {
		envs[k] = fmt.Sprint(v)
	}
	return envs
}

func resolveMacros(cmdStr string, args []string) (string, error) {
	cwd, _ := os.Getwd()
	return resolveMacrosWithContext(cmdStr, args, taskContext{callerDir: cwd})
}

func resolveMacrosWithContext(cmdStr string, args []string, ctx taskContext) (string, error) {
	argsStr := strings.Join(args, " ")
	hasArgsMacro := strings.Contains(cmdStr, "{ARGS}")

	workspaceRoot := ctx.workDir
	if workspaceRoot == "" {
		workspaceRoot, _ = os.Getwd()
	}
	callerDir := ctx.callerDir
	if callerDir == "" {
		callerDir, _ = os.Getwd()
	}

	// User envs are listed first so they take precedence over built-in macros.
	var pairs []string
	for k, v := range taskEnvs() {
		pairs = append(pairs, "{"+k+"}", v)
	}
	pairs = append(pairs,
		"{OS}", runtime.GOOS,
		"{ARCH}", runtime.GOARCH,
		"{SRC_DIR}", AppConfig.EntryPoint,
		"{OUT_DIR}", AppConfig.OutputDir,
		"{APP_NAME}", AppConfig.Name,
		"{WORKSPACE_ROOT}", filepath.ToSlash(workspaceRoot),
		"{CALLER_DIR}", filepath.ToSlash(callerDir),
		"{TIMESTAMP}", time.Now().Format("20060102_1504"),
		"{ARGS}", argsStr,
	)
	if strings.Contains(cmdStr, "{GIT_COMMIT}") {
		pairs = append(pairs, "{GIT_COMMIT}", getGitCommit(ctx.workDir))
	}
	cmdStr = strings.NewReplacer(pairs...).Replace(cmdStr)

	for {
		start := strings.Index(cmdStr, "{APP_BIN_PATH")
		if start == -1 {
			break
		}
		end := strings.Index(cmdStr[start:], "}")
		if end == -1 {
			break
		}
		macro := cmdStr[start : start+end+1]
		binPath, err := resolveBinPathMacro(macro, ctx.workDir)
		if err != nil {
			return "", err
		}
		cmdStr = strings.Replace(cmdStr, macro, binPath, 1)
	}

	if !hasArgsMacro && len(args) > 0 {
		cmdStr += " " + argsStr
	}

	return cmdStr, nil
}

// resolveBinPathMacro expands {APP_BIN_PATH[:NOBUILD][:os/arch]} to the artifact path,
// compiling that target first unless NOBUILD is given.
func resolveBinPathMacro(macro, workDir string) (string, error) {
	noBuild := false
	target := BuildTarget{OS: runtime.GOOS, Arch: runtime.GOARCH}

	for _, opt := range strings.Split(strings.Trim(macro, "{}"), ":")[1:] {
		if opt == "NOBUILD" {
			noBuild = true
			continue
		}
		t, ok := parsePlatform(opt)
		if !ok {
			return "", fmt.Errorf("invalid platform '%s' in %s", opt, macro)
		}
		target = t
	}

	binPath := Builder.GetBinaryPath(target, 1)
	if !noBuild {
		ResolveVersionIn(workDir)
		fmt.Fprintln(stderrWriter, "Building dependency...")
		if res := Builder.CompileInDir(target, binPath, workDir, true, true); res.ErrorMsg != "" {
			PrintParsedError(res.Platform, res.ErrorMsg)
			return "", fmt.Errorf("auto-build for %s failed", res.Platform)
		}
	}
	return filepath.ToSlash(binPath), nil
}

func getGitCommit(workDir string) string {
	cmd := exec.Command("git", "rev-parse", "--short", "HEAD")
	if workDir != "" {
		cmd.Dir = workDir
	}
	out, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(out))
}
