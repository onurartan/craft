package main

import (
	"fmt"
	"strings"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

func registerCLICommands(rootCmd *cobra.Command) {
	// Define command groups
	rootCmd.AddGroup(&cobra.Group{ID: "core", Title: "Core Commands"})
	rootCmd.AddGroup(&cobra.Group{ID: "go", Title: "Go Toolchain Wrappers"})
	rootCmd.AddGroup(&cobra.Group{ID: "diag", Title: "Diagnostics & Tools"})

	initCmd := &cobra.Command{
		Use:     "init [name|fix]",
		Short:   "Initialize " + ConfigFileName + " for this project",
		GroupID: "core",
		RunE: func(cmd *cobra.Command, args []string) error {
			UI.PrintBanner()
			if len(args) > 0 && args[0] == "fix" {
				return ExecuteInitFixProcess()
			}
			return ExecuteInitProcess(args)
		},
	}

	addCmd := &cobra.Command{
		Use:                "add [flags...] [packages...]",
		Short:              "Add Go packages and update dependencies",
		GroupID:            "core",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			args = stripVerboseFlag(args)
			UI.PrintBanner()
			return ExecuteAddProcess(args)
		},
	}

	removeCmd := &cobra.Command{
		Use:                "remove [packages...]",
		Short:              "Remove Go packages and clean dependencies",
		GroupID:            "core",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			args = stripVerboseFlag(args)
			UI.PrintBanner()
			return ExecuteRemoveProcess(args)
		},
	}

	syncCmd := &cobra.Command{
		Use:     "sync",
		Short:   "Synchronize, download and verify project dependencies",
		GroupID: "core",
		RunE: func(cmd *cobra.Command, args []string) error {
			UI.PrintBanner()
			return ExecuteSyncProcess()
		},
	}

	buildCmd := &cobra.Command{
		Use:     "build [entry]",
		Short:   "Compile the project artifacts (accepts native 'go build' flags)",
		GroupID: "core",
		RunE: func(cmd *cobra.Command, args []string) error {
			if dash := cmd.ArgsLenAtDash(); dash >= 0 {
				flagGoBuild = append(flagGoBuild, args[dash:]...)
				args = args[:dash]
			}
			return executeBuildProcess(args...)
		},
	}

	runCmd := &cobra.Command{
		Use:                "run [go-build-flags...] [-- app-args...]",
		Short:              "Build and run the project binary (or an inline script with --script)",
		Long:               "Build and execute the project binary for the current host.\nAccepts native 'go build' flags (e.g. -race, -buildvcs=false) before '--'.\nUse 'craft run --script <file.go> [args...]' to run an isolated Go script.",
		GroupID:            "core",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeRunProcess(cmd, args)
		},
	}

	taskCmd := &cobra.Command{
		Use:                "task [-g|--project <name>] [--path <path>] [name] [args...]",
		Aliases:            []string{"t"},
		Short:              "Run a custom task from .craft.yaml (local or registered global project)",
		GroupID:            "core",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeTaskProcess(cmd, args)
		},
	}

	// --- Global Project Registry ---
	globalCmd := &cobra.Command{
		Use:     "global",
		Short:   "Manage globally registered Craft projects",
		GroupID: "core",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	var globalAddForce bool
	globalAddCmd := &cobra.Command{
		Use:   "add [name]",
		Short: "Register the current Craft project globally",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return ExecuteGlobalAdd(args, globalAddForce)
		},
	}
	globalAddCmd.Flags().BoolVar(&globalAddForce, "force", false, "Update the name if this directory is already registered")

	globalLsCmd := &cobra.Command{
		Use:     "ls [name]",
		Aliases: []string{"list"},
		Short:   "List registered projects or the tasks of a named project",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return ExecuteGlobalList(args)
		},
	}

	var globalRmPath string
	globalRmCmd := &cobra.Command{
		Use:     "rm [name]",
		Aliases: []string{"remove"},
		Short:   "Unregister a project without deleting its files",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return ExecuteGlobalRemove(args, globalRmPath)
		},
	}
	globalRmCmd.Flags().StringVar(&globalRmPath, "path", "", "Unregister the project matching this exact path")

	globalPruneCmd := &cobra.Command{
		Use:   "prune",
		Short: "Remove entries whose directory or .craft.yaml no longer exists",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return ExecuteGlobalPrune()
		},
	}

	globalCmd.AddCommand(globalAddCmd, globalLsCmd, globalRmCmd, globalPruneCmd)

	irunCmd := &cobra.Command{
		Use:                "irun [args...]",
		Short:              "Execute existing binary immediately",
		GroupID:            "core",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeIRunProcess(cmd, args)
		},
	}

	devCmd := &cobra.Command{
		Use:     "dev",
		Short:   "Run in development mode (Hot-Reload)",
		GroupID: "core",
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeDevProcess(args)
		},
	}

	cleanCmd := &cobra.Command{
		Use:     "clean",
		Short:   "Remove build artifacts and caches",
		GroupID: "diag",
		RunE: func(cmd *cobra.Command, args []string) error {
			UI.PrintBanner()
			return ExecuteCleanProcess(flagGoCache, flagCleanAll)
		},
	}

	cleanCmd.Flags().BoolVar(&flagGoCache, "go-cache", false, "Force purge global Go build cache")
	cleanCmd.Flags().BoolVar(&flagCleanAll, "all", false, "Purge all craft-dev temporary artifacts globally")

	checkCmd := &cobra.Command{
		Use:     "check",
		Short:   "Run CI/CD prep (fmt, vet, test)",
		GroupID: "diag",
		RunE: func(cmd *cobra.Command, args []string) error {
			UI.PrintBanner()
			return ExecuteCheckProcess()
		},
	}

	doctorCmd := &cobra.Command{
		Use:     "doctor",
		Short:   "Inspect Go toolchain, workspace versions, and environment health",
		GroupID: "diag",
		RunE: func(cmd *cobra.Command, args []string) error {
			return ExecuteDoctorProcess()
		},
	}

	tidyCmd := &cobra.Command{
		Use:                "tidy [flags...]",
		Short:              "Synchronize module dependencies",
		GroupID:            "go",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			return ExecuteTidyProcess(stripVerboseFlag(args)...)
		},
	}

	fmtCmd := &cobra.Command{
		Use:                "fmt [packages/flags...]",
		Short:              "Format Go source code",
		GroupID:            "go",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			return ExecuteFmtProcess(stripVerboseFlag(args)...)
		},
	}

	vetCmd := &cobra.Command{
		Use:                "vet [packages/flags...]",
		Short:              "Run static analysis",
		GroupID:            "go",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			return ExecuteVetProcess(stripVerboseFlag(args)...)
		},
	}

	testCmd := &cobra.Command{
		Use:                "test [packages/flags...]",
		Short:              "Execute test suites",
		GroupID:            "go",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			return ExecuteTestProcess(stripVerboseFlag(args)...)
		},
	}

	genCmd := &cobra.Command{
		Use:                "gen [packages/flags...]",
		Short:              "Run code generation",
		GroupID:            "go",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			return ExecuteGenerateProcess(stripVerboseFlag(args)...)
		},
	}

	goCmd := &cobra.Command{
		Use:                "go [args...]",
		Short:              "Run any native 'go' command with the project toolchain",
		GroupID:            "go",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			return ExecuteGoPassthrough(args...)
		},
	}

	installCmd := &cobra.Command{
		Use:                "install [flags...] [packages...]",
		Aliases:            []string{"i"},
		Short:              "Install binary to GOBIN",
		GroupID:            "core",
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if isHelpFlag(args) {
				return cmd.Help()
			}
			return ExecuteInstallProcess(args)
		},
	}

	// --- Toolchain Management ---
	toolchainCmd := &cobra.Command{
		Use:     "toolchain",
		Short:   "Manage isolated Go toolchains",
		GroupID: "core",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return ShowToolchainDashboard()
			}
			return cmd.Help()
		},
	}

	var installRemote bool
	var noCache bool
	toolchainInstallCmd := &cobra.Command{
		Use:   "install [version]",
		Short: "Download and install a specific Go version (e.g. 1.22.1)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if installRemote {
				return ListRemoteToolchains(true)
			}
			if len(args) == 0 {
				return fmt.Errorf("requires a version argument or --remote flag")
			}
			return InstallToolchain(args[0], noCache)
		},
	}
	toolchainInstallCmd.Flags().BoolVarP(&installRemote, "remote", "r", false, "Interactive menu to install from go.dev")
	toolchainInstallCmd.Flags().BoolVar(&noCache, "no-cache", false, "Disable cache and force download from go.dev")

	var remoteList bool
	var selectMode bool
	toolchainListCmd := &cobra.Command{
		Use:   "list",
		Short: "List all installed Go toolchains",
		RunE: func(cmd *cobra.Command, args []string) error {
			if selectMode {
				if remoteList {
					return ListRemoteToolchains(true)
				}
				return ListLocalToolchainsInteractive()
			}

			if remoteList {
				return ListRemoteToolchains(false)
			}
			return ListToolchains()
		},
	}
	toolchainListCmd.Flags().BoolVarP(&remoteList, "remote", "r", false, "List available remote versions from go.dev")
	toolchainListCmd.Flags().BoolVar(&selectMode, "select-mode", false, "Interactive menu to select a toolchain")

	toolchainUseCmd := &cobra.Command{
		Use:   "use <version>",
		Short: "Set the active Go toolchain for the current project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return UseToolchain(args[0])
		},
	}

	toolchainRemoveCmd := &cobra.Command{
		Use:   "remove <version>",
		Short: "Remove a specific Go toolchain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return RemoveToolchain(args[0])
		},
	}

	toolchainCleanCmd := &cobra.Command{
		Use:   "clean [version]",
		Short: "Clear the toolchain archive cache to free up space",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			version := ""
			if len(args) > 0 {
				version = args[0]
			}
			return CleanToolchainCache(version)
		},
	}

	toolchainCmd.AddCommand(toolchainInstallCmd, toolchainListCmd, toolchainUseCmd, toolchainRemoveCmd, toolchainCleanCmd)

	// Flag orchestration
	setupFlags(buildCmd)

	ConfigLoad()

	var sb strings.Builder
	sb.WriteString("Run a custom task defined under 'commands:' in .craft.yaml.\n")
	sb.WriteString("Run 'craft task' (or 'craft t') with no arguments to list available tasks.\n\n")
	sb.WriteString("Flags (must precede the task name):\n")
	sb.WriteString("  -g, --project <name>   Run a task from a globally registered project\n")
	sb.WriteString("      --path <path>      Select a specific project path when names collide\n")
	sb.WriteString("      --verbose          Enable verbose output\n")
	sb.WriteString("  -h, --help             Show help for task\n\n")
	sb.WriteString("Examples:\n")
	sb.WriteString("  craft task setup\n")
	sb.WriteString("  craft t -g craft mdview README.md\n")
	sb.WriteString("  craft t -g craft --path /path/to/craft mdview README.md")
	if paths := taskPaths("", AppConfig.Commands); len(paths) > 0 {
		sb.WriteString("\n\nAvailable Tasks (from .craft.yaml):\n")
		for _, p := range paths {
			sb.WriteString(fmt.Sprintf("  craft task %s\n", p))
		}
	}
	taskCmd.Long = sb.String()

	versionCmd := &cobra.Command{
		Use:     "version",
		Short:   "Print the version number of Craft",
		GroupID: "core",
		Run: func(cmd *cobra.Command, args []string) {
			pterm.Printf("craft %s\n", pterm.FgCyan.Sprint(CraftAppVersion))
		},
	}

	rootCmd.AddCommand(initCmd, createCmd, addCmd, removeCmd, syncCmd, buildCmd, runCmd, taskCmd, globalCmd, irunCmd, devCmd, cleanCmd, checkCmd, doctorCmd, tidyCmd, fmtCmd, vetCmd, testCmd, genCmd, goCmd, installCmd, toolchainCmd, versionCmd)
}

func isHelpFlag(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help")
}

// stripVerboseFlag extracts Craft's --verbose flag before "--" for DisableFlagParsing commands.
func stripVerboseFlag(args []string) []string {
	out := make([]string, 0, len(args))
	for i, arg := range args {
		if arg == "--" {
			return append(out, args[i:]...)
		}
		if arg == "--verbose" {
			flagVerbose = true
			continue
		}
		out = append(out, arg)
	}
	return out
}
