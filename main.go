/*
CRAFT is a Go development and build tool.

It bridges the gap between a plain 'go build' and complex task runners, offering a
multi-platform build experience driven by a declarative '.craft.yaml' configuration.

Usage:

	craft <command> [arguments]

Core commands:

	build       compile the project for the configured platforms
	run         compile and run the project binary
	task        run a custom task defined under 'commands' in .craft.yaml (alias: t)
	dev         start the hot-reload development environment
	irun        run the previously built binary
	clean       remove build artifacts and caches
	doctor      show environment diagnostics

Toolchain wrappers:

	check       run fmt, vet and test sequentially
	fmt         run 'go fmt ./...'
	gen         run 'go generate ./...'
	install     compile and install packages and dependencies
	test        run 'go test ./...'
	tidy        run 'go mod tidy'
	vet         run 'go vet ./...'

Build commands also accept native 'go build' flags such as -race or -buildvcs=false.
Use 'craft [command] --help' for detailed flag information.
*/

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

// Craft version
var CraftAppVersion = "1.0.0" // Default version, can be overridden via LDFLAGS

var (
	flagName      string
	flagVersion   string
	flagEntry     string
	flagOut       string
	flagVerPkg    string
	flagAll       bool
	flagPlats     []string
	flagStrip     bool
	flagExactName bool
	flagProfile   string

	flagGoCache  bool
	flagCleanAll bool

	flagNoAutoInstall bool
	flagVerbose       bool

	// flagGoBuild holds native 'go build' flags passed on the command line.
	flagGoBuild []string

	// engineReady prevents prepareEngine from merging overrides more than once per config load.
	engineReady bool

	// errPrinted marks an error whose message was already written directly to stderr.
	errPrinted = errors.New("error already printed")

	activeCmd *cobra.Command

	createCmd = &cobra.Command{
		Use:     "create",
		Short:   "Interactively scaffold a new Craft project",
		GroupID: "core",
		Run: func(cmd *cobra.Command, args []string) {
			if err := ExecuteCreateProcess(); err != nil {
				pterm.Error.Printf("Failed to create project: %v\n", err)
				os.Exit(1)
			}
		},
	}
)

func main() {
	if os.Getenv("NO_COLOR") != "" {
		pterm.DisableColor()
	}

	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		pterm.Printf("craft %s\n", pterm.FgCyan.Sprint(CraftAppVersion))
		os.Exit(0)
	}

	pterm.Info.Prefix = pterm.Prefix{Text: "i", Style: pterm.NewStyle(pterm.FgLightCyan, pterm.Bold)}
	pterm.Info.MessageStyle = pterm.NewStyle(pterm.FgWhite)

	pterm.Success.Prefix = pterm.Prefix{Text: "✓", Style: pterm.NewStyle(pterm.FgLightGreen)}
	pterm.Success.MessageStyle = pterm.NewStyle(pterm.FgWhite)

	pterm.Error.Prefix = pterm.Prefix{Text: "✖", Style: pterm.NewStyle(pterm.FgLightRed)}
	pterm.Error.MessageStyle = pterm.NewStyle(pterm.FgWhite)
	pterm.Error.Writer = os.Stderr

	pterm.Warning.Prefix = pterm.Prefix{Text: "⚠", Style: pterm.NewStyle(pterm.FgLightYellow)}
	pterm.Warning.MessageStyle = pterm.NewStyle(pterm.FgWhite)
	pterm.Warning.Writer = os.Stderr

	// Override DefaultSpinner globally
	pterm.DefaultSpinner.Sequence = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	pterm.DefaultSpinner.RemoveWhenDone = true
	pterm.DefaultSpinner.MessageStyle = pterm.NewStyle(pterm.FgWhite)

	// Override Interactive Inputs globally
	pterm.DefaultInteractiveSelect.DefaultText = pterm.FgLightCyan.Sprint("?")
	pterm.DefaultInteractiveSelect.TextStyle = pterm.NewStyle(pterm.FgWhite)

	pterm.DefaultInteractiveTextInput.DefaultText = pterm.FgLightCyan.Sprint("?")
	pterm.DefaultInteractiveTextInput.TextStyle = pterm.NewStyle(pterm.FgWhite)

	// Root command: Default behavior is to initiate a full build.
	rootCmd := &cobra.Command{
		Use:           "craft",
		Short:         "Go build tool and task runner",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			activeCmd = cmd
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if !ConfigExists() && !cmd.Flags().Changed("name") {
				pterm.Error.Printf("No %s found and --name flag not provided.\n", ConfigFileName)
				os.Exit(1)
			}
			return executeBuildProcess()
		},
	}

	// Flag orchestration
	setupFlags(rootCmd)

	registerCLICommands(rootCmd)
	rootCmd.SetArgs(extractCLIGoFlags(rootCmd, os.Args[1:]))

	if err := rootCmd.Execute(); err != nil {
		// Child processes have already printed their own output; mirror their exit code.
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			if code := exitErr.ExitCode(); code >= 0 {
				os.Exit(code)
			}
			os.Exit(1)
		}
		if !errors.Is(err, errPrinted) {
			pterm.Error.Println(err.Error())
			if strings.HasPrefix(err.Error(), "unknown command") {
				rootCmd.Usage()
			}
		}
		os.Exit(1)
	}
}

// extractCLIGoFlags moves native 'go build' flags (e.g. -buildvcs=false) out of the
// arguments of build commands so that Cobra does not reject them as unknown.
func extractCLIGoFlags(root *cobra.Command, args []string) []string {
	cmd, _, err := root.Find(args)
	if err != nil || (cmd != root && cmd.Name() != "build" && cmd.Name() != "dev") {
		return args
	}
	rest, goFlags := extractGoFlags(args)
	flagGoBuild = goFlags
	return rest
}

func setupFlags(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&flagName, "name", "n", "", "Binary name")
	cmd.Flags().StringVarP(&flagVersion, "version", "v", "1.0.0", "App version")
	cmd.Flags().StringVarP(&flagEntry, "entry", "e", ".", "Main package path")
	cmd.Flags().StringVarP(&flagOut, "out", "o", DefaultDistDir, "Output directory")
	cmd.Flags().StringVar(&flagVerPkg, "ver-pkg", "", "Variable path for version injection")
	cmd.Flags().BoolVar(&flagAll, "all", false, "Build for all common platforms")

	cmd.Flags().StringSliceVarP(&flagPlats, "platform", "p", []string{}, "Custom target platforms")
	cmd.Flags().BoolVar(&flagStrip, "strip", true, "Strip debug symbols")
	cmd.Flags().BoolVar(&flagExactName, "exact-name", false, "Omit OS/Arch suffixes from binary")
	cmd.Flags().BoolVar(&flagNoAutoInstall, "no-auto-install", false, "Disable automatic installation of missing packages")

	cmd.Flags().StringVarP(&flagProfile, "profile", "P", "", "Use specific build profile from .craft.yaml")

	// Register --verbose persistently on the root command only (subcommands inherit it).
	if cmd.Use == "craft" {
		cmd.PersistentFlags().BoolVar(&flagVerbose, "verbose", false, "Enable verbose output and disable error parser")
	}
}

// prepareEngine merges craft.yaml with profile and CLI overrides.
func prepareEngine() {
	if engineReady {
		return
	}
	engineReady = true

	if flagNoAutoInstall {
		AppConfig.AutoInstall = false
	}

	if flagProfile != "" {
		if prof, exists := AppConfig.Profiles[flagProfile]; exists {
			if prof.OutputDir != "" {
				AppConfig.OutputDir = prof.OutputDir
			}
			if prof.Name != "" {
				AppConfig.Name = prof.Name
			}
			if prof.BuildAll != nil {
				AppConfig.BuildAll = *prof.BuildAll
				if *prof.BuildAll {
					AppConfig.Platforms = nil
				}
			}
			if len(prof.Platforms) > 0 {
				AppConfig.Platforms = slices.Clone(prof.Platforms)
				if prof.BuildAll == nil || !*prof.BuildAll {
					AppConfig.BuildAll = false
				}
			}
			if prof.ExactName != nil {
				AppConfig.ExactName = *prof.ExactName
			}
			if len(prof.Tags) > 0 {
				AppConfig.Tags = append(AppConfig.Tags, prof.Tags...)
			}
			if len(prof.BuildFlags) > 0 {
				AppConfig.BuildFlags = append(AppConfig.BuildFlags, prof.BuildFlags...)
			}

			pterm.Success.Printf("Using profile: %s\n", pterm.FgCyan.Sprint(flagProfile))
		} else {
			pterm.Error.Printf("Profile '%s' not found in %s\n", flagProfile, ConfigFileName)
			os.Exit(1)
		}
	}

	if activeCmd != nil {
		if activeCmd.Flags().Changed("name") {
			AppConfig.Name = flagName
		}
		if activeCmd.Flags().Changed("version") {
			AppConfig.Version = flagVersion
		}
		if activeCmd.Flags().Changed("entry") {
			AppConfig.EntryPoint = flagEntry
		}
		if activeCmd.Flags().Changed("out") {
			AppConfig.OutputDir = flagOut
		}
		if activeCmd.Flags().Changed("ver-pkg") {
			AppConfig.VersionPkg = flagVerPkg
		}

		if activeCmd.Flags().Changed("all") {
			AppConfig.BuildAll = flagAll
			if flagAll {
				AppConfig.Platforms = nil
			}
		}
		if activeCmd.Flags().Changed("platform") {
			AppConfig.Platforms = flagPlats
			AppConfig.BuildAll = false
		}

		if activeCmd.Flags().Changed("strip") {
			AppConfig.StripDebug = flagStrip
		}
		if activeCmd.Flags().Changed("exact-name") {
			AppConfig.ExactName = flagExactName
		}
	}

	AppConfig.BuildFlags = append(AppConfig.BuildFlags, flagGoBuild...)

	if AppConfig.Name == "" {
		pterm.Error.Printf("Project name is required. Set it in %s or use --name.\n", ConfigFileName)
		os.Exit(1)
	}

	ResolveVersion()
}

func executeBuildProcess(entryOverride ...string) error {
	startTime := time.Now()
	prepareEngine()
	if len(entryOverride) > 0 && entryOverride[0] != "" {
		AppConfig.EntryPoint = entryOverride[0]
	}

	UI.PrintBanner()

	if err := RunScriptHook("pre_build", AppConfig.Scripts.PreBuild); err != nil {
		return fmt.Errorf("pre_build script failed: %w", err)
	}

	if err := RunMinifyProcess(); err != nil {
		pterm.Error.Printf("Minification failed: %v\n", err)
	}

	targets := Builder.ResolveTargets()
	if len(targets) == 0 {
		return fmt.Errorf("no valid build targets configured")
	}
	if err := os.MkdirAll(AppConfig.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	UI.PrintInfo(len(targets))
	pterm.Println()

	var multiSpin *pterm.SpinnerPrinter
	isConcurrent := len(targets) > 1
	if isConcurrent {
		multiSpin, _ = pterm.DefaultSpinner.Start(fmt.Sprintf("Compiling for %d platforms concurrently...", len(targets)))
	}

	results := Builder.CompileAll(targets, false, isConcurrent)

	// Retry once if a failure was caused by missing modules and auto_install is enabled.
	for _, r := range results {
		if r.ErrorMsg != "" && fixMissingModules(r.ErrorMsg) {
			results = Builder.CompileAll(targets, false, isConcurrent)
			break
		}
	}

	failed := 0
	for _, r := range results {
		if r.ErrorMsg != "" {
			failed++
		}
	}

	if multiSpin != nil {
		if failed > 0 {
			multiSpin.Fail(fmt.Sprintf("Compilation finished with %d error(s)", failed))
		} else {
			multiSpin.Success("Concurrent compilation finished")
		}
	}

	UI.PrintSummary(results, time.Since(startTime))

	if failed > 0 {
		return fmt.Errorf("build failed for %d target(s)", failed)
	}

	if err := RunScriptHook("post_build", AppConfig.Scripts.PostBuild); err != nil {
		return fmt.Errorf("post_build script failed: %w", err)
	}

	return nil
}

type parsedRunArgs struct {
	help          bool
	scriptMode    bool
	sawDash       bool
	profile       string
	noAutoInstall bool
	goFlags       []string
	appArgs       []string
}

// parseRunArgs splits leading Craft/Go flags from arguments destined for the compiled binary.
func parseRunArgs(args []string) parsedRunArgs {
	var res parsedRunArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			res.sawDash = true
			res.appArgs = append(res.appArgs, args[i+1:]...)
			return res
		}

		switch {
		case arg == "-h" || arg == "--help":
			res.help = true
			return res
		case arg == "--script":
			res.scriptMode = true
			res.appArgs = append(res.appArgs, args[i+1:]...)
			return res
		case arg == "--verbose":
			flagVerbose = true
		case arg == "--no-auto-install":
			res.noAutoInstall = true
		case arg == "-P" || arg == "--profile":
			if i+1 < len(args) {
				i++
				res.profile = args[i]
			}
		case strings.HasPrefix(arg, "--profile="):
			res.profile = strings.TrimPrefix(arg, "--profile=")
		case strings.HasPrefix(arg, "-P="):
			res.profile = strings.TrimPrefix(arg, "-P=")
		case strings.HasPrefix(arg, "-"):
			name, value, hasValue := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			switch {
			case goBoolFlags[name]:
				res.goFlags = append(res.goFlags, arg)
			case goValueFlags[name]:
				if !hasValue && i+1 < len(args) {
					i++
					value = args[i]
				}
				res.goFlags = append(res.goFlags, "-"+name+"="+value)
			default:
				res.appArgs = append(res.appArgs, args[i:]...)
				return res
			}
		default:
			res.appArgs = append(res.appArgs, args[i:]...)
			return res
		}
	}
	return res
}

func executeRunProcess(cmd *cobra.Command, args []string) error {
	parsed := parseRunArgs(args)
	if parsed.help {
		return cmd.Help()
	}

	if parsed.scriptMode {
		if len(parsed.appArgs) == 0 {
			return fmt.Errorf("missing script file path (usage: craft run --script <file.go> [args...])")
		}
		return ExecuteInlineScript(parsed.appArgs)
	}

	// Narrow redirect for the removed 'craft run <task>' syntax when not escaped via '--'.
	if !parsed.sawDash && len(parsed.goFlags) == 0 && len(parsed.appArgs) > 0 && !strings.HasPrefix(parsed.appArgs[0], "-") {
		if data, n := lookupTask(parsed.appArgs); data != nil {
			taskName := strings.Join(parsed.appArgs[:n], " ")
			fmt.Fprintf(stderrWriter, "error: 'craft run %s' has been removed. Use 'craft task %s' (or 'craft t %s') instead.\n", taskName, taskName, taskName)
			return errPrinted
		}
	}

	if parsed.noAutoInstall {
		flagNoAutoInstall = true
	}
	if parsed.profile != "" {
		flagProfile = parsed.profile
	}
	prepareEngine()

	// Snapshot the standard build config before adding run-specific Go flags so we can
	// keep artifacts separate whenever craft run uses different compiler flags.
	baseCfg := AppConfig
	baseCfg.BuildFlags = slices.Clone(AppConfig.BuildFlags)
	if len(parsed.goFlags) > 0 {
		AppConfig.BuildFlags = append(AppConfig.BuildFlags, parsed.goFlags...)
	}

	target := BuildTarget{OS: runtime.GOOS, Arch: runtime.GOARCH}
	binPath := resolveRunBinaryPath(baseCfg, AppConfig, target)

	if err := RunScriptHook("pre_build", AppConfig.Scripts.PreBuild); err != nil {
		return fmt.Errorf("pre_build script failed: %w", err)
	}
	if err := RunMinifyProcess(); err != nil {
		pterm.Error.Printf("Minification failed: %v\n", err)
	}

	UI.PrintRunStatus("Building", AppConfig.Name+"...", runBuildStyle)

	res := Builder.Compile(target, binPath, false, true)
	if res.ErrorMsg != "" && fixMissingModules(res.ErrorMsg) {
		res = Builder.Compile(target, binPath, false, true)
	}
	if res.ErrorMsg != "" {
		PrintParsedError(res.Platform, res.ErrorMsg)
		return errPrinted
	}
	if res.Output != "" {
		fmt.Fprintln(stderrWriter, res.Output)
	}

	UI.PrintRunStatus("Finished", "in "+formatRunDuration(res.Duration), runDoneStyle)

	if err := RunScriptHook("post_build", AppConfig.Scripts.PostBuild); err != nil {
		return fmt.Errorf("post_build script failed: %w", err)
	}
	if err := RunScriptHook("pre_run", AppConfig.Scripts.PreRun); err != nil {
		return fmt.Errorf("pre_run script failed: %w", err)
	}

	runDetail := formatDisplayPath(binPath)
	if len(parsed.appArgs) > 0 {
		argText := strings.Join(parsed.appArgs, " ")
		if isWriterTTY(stderrWriter) {
			argText = pterm.FgDarkGray.Sprint(argText)
		}
		runDetail += " " + argText
	}
	UI.PrintRunStatus("Running", runDetail, runDoneStyle)

	absPath, err := filepath.Abs(binPath)
	if err != nil {
		return fmt.Errorf("failed to resolve binary path: %w", err)
	}
	if err := RunSysCommand(absPath, parsed.appArgs); err != nil {
		return err
	}

	if err := RunScriptHook("post_run", AppConfig.Scripts.PostRun); err != nil {
		return fmt.Errorf("post_run script failed: %w", err)
	}
	return nil
}

type parsedTaskArgs struct {
	help        bool
	projectName string
	projectPath string
	taskArgs    []string
}

// parseTaskArgs parses leading Craft flags (-g/--project, --path, --verbose, -h/--help)
// before the task name, leaving the task name and all subsequent arguments untouched.
func parseTaskArgs(args []string) (parsedTaskArgs, error) {
	var res parsedTaskArgs
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			res.taskArgs = append(res.taskArgs, args[i+1:]...)
			return res, nil
		}

		switch {
		case arg == "-h" || arg == "--help":
			res.help = true
			return res, nil
		case arg == "--verbose":
			flagVerbose = true
		case arg == "-g" || arg == "--project":
			if i+1 >= len(args) {
				return res, fmt.Errorf("flag '%s' requires a project name", arg)
			}
			i++
			res.projectName = args[i]
		case strings.HasPrefix(arg, "--project="):
			res.projectName = strings.TrimPrefix(arg, "--project=")
		case strings.HasPrefix(arg, "-g="):
			res.projectName = strings.TrimPrefix(arg, "-g=")
		case arg == "--path":
			if i+1 >= len(args) {
				return res, fmt.Errorf("flag '--path' requires a directory path")
			}
			i++
			res.projectPath = args[i]
		case strings.HasPrefix(arg, "--path="):
			res.projectPath = strings.TrimPrefix(arg, "--path=")
		case strings.HasPrefix(arg, "-"):
			return res, fmt.Errorf("unknown flag: %s", arg)
		default:
			res.taskArgs = append(res.taskArgs, args[i:]...)
			return res, nil
		}
	}
	return res, nil
}

func executeTaskProcess(cmd *cobra.Command, args []string) error {
	parsed, err := parseTaskArgs(args)
	if err != nil {
		return err
	}
	if parsed.help {
		return cmd.Help()
	}

	if parsed.projectName != "" || parsed.projectPath != "" {
		return ExecuteGlobalTask(parsed.projectName, parsed.projectPath, parsed.taskArgs)
	}

	if len(parsed.taskArgs) == 0 {
		PrintTaskList()
		return nil
	}
	return ExecuteTask(parsed.taskArgs)
}

func executeIRunProcess(cmd *cobra.Command, args []string) error {
	for len(args) > 0 {
		switch args[0] {
		case "-h", "--help":
			return cmd.Help()
		case "--verbose":
			flagVerbose = true
			args = args[1:]
		case "--":
			args = args[1:]
			goto run
		default:
			goto run
		}
	}

run:
	prepareEngine()

	target := BuildTarget{OS: runtime.GOOS, Arch: runtime.GOARCH}
	binPath := Builder.GetBinaryPath(target, 1)

	absPath, err := filepath.Abs(binPath)
	if err != nil {
		return fmt.Errorf("failed to resolve binary path: %w", err)
	}

	info, err := os.Stat(absPath)
	if os.IsNotExist(err) {
		pterm.Info.Println("Run 'craft build' first to build the binary.")
		return fmt.Errorf("binary not found: %s", binPath)
	}
	if err != nil {
		return err
	}
	if info.IsDir() || info.Size() == 0 {
		return fmt.Errorf("invalid executable artifact: %s", binPath)
	}

	if err := RunScriptHook("pre_run", AppConfig.Scripts.PreRun); err != nil {
		return fmt.Errorf("pre_run script failed: %w", err)
	}

	if err := RunSysCommand(absPath, args); err != nil {
		if strings.Contains(err.Error(), "not compatible") || strings.Contains(err.Error(), "exec format error") {
			pterm.Println()
			pterm.Printf("%s %s\n", pterm.FgRed.Sprint("✖"), pterm.FgLightRed.Sprint("Cannot execute binary (architecture mismatch or invalid executable)."))
			pterm.Printf("  %s %s\n", pterm.FgLightYellow.Sprint("Hint:"), pterm.FgWhite.Sprint("Run 'craft build' to recompile for the host system."))
		}
		return err
	}

	if err := RunScriptHook("post_run", AppConfig.Scripts.PostRun); err != nil {
		return fmt.Errorf("post_run script failed: %w", err)
	}

	return nil
}

func executeDevProcess(args []string) error {
	prepareEngine()
	UI.PrintBanner()

	AppConfig.Platforms = []string{"current"}
	AppConfig.BuildAll = false

	return StartDevMode(args)
}

// RunSysCommand handles foreground process execution, ignoring SIGINT in the parent
// while waiting so the child can handle graceful shutdown cleanly.
func RunSysCommand(binPath string, args []string) error {
	cmd := exec.Command(binPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return runForegroundCmd(cmd)
}

func runForegroundCmd(cmd *exec.Cmd) error {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	defer signal.Stop(sigCh)
	return cmd.Run()
}
