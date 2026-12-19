package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pterm/pterm"
)

func ResolvePackageAlias(pkg string) string {
	if strings.HasPrefix(pkg, "gh:") {
		return strings.Replace(pkg, "gh:", "github.com/", 1)
	} else if strings.HasPrefix(pkg, "gl:") {
		return strings.Replace(pkg, "gl:", "gitlab.com/", 1)
	} else if strings.HasPrefix(pkg, "bb:") {
		return strings.Replace(pkg, "bb:", "bitbucket.org/", 1)
	} else if strings.HasPrefix(pkg, "x:") {
		return strings.Replace(pkg, "x:", "golang.org/x/", 1)
	} else if strings.HasPrefix(pkg, "in:") {
		return strings.Replace(pkg, "in:", "gopkg.in/", 1)
	}
	return pkg
}

type installSpec struct {
	cliFlags  []string
	targets   []string
	hasRemote bool
	verbose   bool
}

// parseInstallArgs separates Go build flags from package arguments for 'craft install',
// resolving Craft aliases and appending @latest only to versionless remote modules.
func parseInstallArgs(args []string, modPath string) installSpec {
	var spec installSpec
	expectValue := false
	afterDash := false

	for _, arg := range args {
		if !afterDash && arg == "--" {
			afterDash = true
			continue
		}
		if expectValue {
			spec.cliFlags = append(spec.cliFlags, arg)
			expectValue = false
			continue
		}
		if !afterDash && strings.HasPrefix(arg, "-") {
			if arg == "--verbose" {
				spec.verbose = true
				continue
			}
			name, _, hasVal := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if !hasVal && isGoValueFlag(name) {
				expectValue = true
			}
			spec.cliFlags = append(spec.cliFlags, arg)
			continue
		}

		pkg := ResolvePackageAlias(arg)
		switch {
		case strings.Contains(pkg, "@"):
			spec.hasRemote = true
		case pkg == "all" || pkg == "std" || pkg == "cmd":
			// Standard Go meta-patterns.
		case strings.HasPrefix(pkg, ".") || strings.HasPrefix(pkg, "/") || filepath.IsAbs(pkg):
			// Explicit local path.
		case pathExists(pkg):
			pkg = normalizeLocalTarget(pkg)
		case modPath != "" && (pkg == modPath || strings.HasPrefix(pkg, modPath+"/")):
			// Package inside the current module; keep local module context.
		case looksLikeRemoteModule(pkg):
			pkg += "@latest"
			spec.hasRemote = true
		}
		spec.targets = append(spec.targets, pkg)
	}
	return spec
}

func pathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func looksLikeRemoteModule(pkg string) bool {
	host, _, _ := strings.Cut(pkg, "/")
	return strings.Contains(host, ".")
}

func currentModulePath() string {
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), "\"`")
		}
	}
	return ""
}

func ExecuteInstallProcess(args []string) error {
	spec := parseInstallArgs(args, currentModulePath())

	if spec.hasRemote {
		finalArgs := append(spec.cliFlags, spec.targets...)
		if flagVerbose || spec.verbose || hasAnyFlag(finalArgs, "-v", "-x", "-n", "-work", "-json") {
			return ExecuteGoPassthrough(append([]string{string(GoCmdInstall)}, finalArgs...)...)
		}
		_, err := RunGoCommand(
			pterm.FgGray.Sprintf("Installing %s...", pterm.FgWhite.Sprint(strings.Join(spec.targets, ", "))),
			"Installed "+strings.Join(spec.targets, ", "),
			"Installation failed",
			GoCmdInstall,
			finalArgs...,
		)
		return err
	}

	targets := spec.targets
	var finalArgs []string
	var extraEnv []string

	if ConfigExists() {
		prepareEngine()
		if len(targets) == 0 {
			targets = []string{normalizeLocalTarget(AppConfig.EntryPoint)}
		}
		var needsCGO bool
		finalArgs, needsCGO = buildInstallArgs(AppConfig, spec.cliFlags, targets)
		if _, userSetCGO := os.LookupEnv("CGO_ENABLED"); !userSetCGO || needsCGO {
			cgoVal := "0"
			if AppConfig.CgoEnabled || needsCGO {
				cgoVal = "1"
			}
			extraEnv = append(extraEnv, "CGO_ENABLED="+cgoVal)
		}
	} else {
		if len(targets) == 0 {
			targets = []string{"."}
		}
		finalArgs = append(spec.cliFlags, targets...)
	}

	if flagVerbose || spec.verbose || hasAnyFlag(finalArgs, "-v", "-x", "-n", "-work", "-json") {
		cmd, err := BuildGoCommand(GoCmdInstall, finalArgs...)
		if err != nil {
			return err
		}
		if len(extraEnv) > 0 {
			env := cmd.Env
			if env == nil {
				env = os.Environ()
			}
			cmd.Env = setEnv(env, extraEnv...)
		}
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		return cmd.Run()
	}

	label := strings.Join(targets, ", ")
	if ConfigExists() && len(spec.targets) == 0 {
		label = AppConfig.Name
	}

	runInstall := func() ([]byte, error) {
		var spinner *pterm.SpinnerPrinter
		if !isTestEnv {
			spinner, _ = pterm.DefaultSpinner.Start(pterm.FgGray.Sprintf("Installing %s...", pterm.FgWhite.Sprint(label)))
		}
		cmd, err := BuildGoCommand(GoCmdInstall, finalArgs...)
		if err != nil {
			if spinner != nil {
				spinner.Fail("Toolchain validation failed")
			}
			return nil, err
		}
		if len(extraEnv) > 0 {
			env := cmd.Env
			if env == nil {
				env = os.Environ()
			}
			cmd.Env = setEnv(env, extraEnv...)
		}
		out, err := cmd.CombinedOutput()
		if err != nil {
			if spinner != nil {
				spinner.Fail("Installation failed")
			}
			return out, err
		}
		if spinner != nil {
			spinner.Success(fmt.Sprintf("Installed %s", pterm.FgWhite.Sprint(label)))
		}
		return out, nil
	}

	out, err := runInstall()
	if err != nil && ConfigExists() && fixMissingModules(string(out)) {
		out, err = runInstall()
	}
	if err != nil {
		formatGoLogs(out, true)
		return err
	}
	return nil
}

func ExecuteAddProcess(packages []string) error {
	if len(packages) == 0 {
		return fmt.Errorf("no packages provided")
	}

	resolved := make([]string, 0, len(packages))
	expectValue := false
	for _, arg := range packages {
		if expectValue {
			resolved = append(resolved, arg)
			expectValue = false
			continue
		}
		if strings.HasPrefix(arg, "-") {
			name, _, hasVal := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if !hasVal && isGoValueFlag(name) {
				expectValue = true
			}
			resolved = append(resolved, arg)
			continue
		}
		resolved = append(resolved, ResolvePackageAlias(arg))
	}

	_, err := RunGoCommand(
		pterm.FgGray.Sprintf("Adding packages (%s)...", pterm.FgWhite.Sprint(strings.Join(resolved, " "))),
		"Packages downloaded successfully",
		"Failed to add packages",
		GoCmdGet,
		resolved...,
	)
	if err != nil {
		return err
	}

	return ExecuteTidyProcess()
}

func ExecuteRemoveProcess(packages []string) error {
	if len(packages) == 0 {
		return fmt.Errorf("no packages provided")
	}

	var resolvedPackages []string
	var displayNames []string
	expectValue := false
	for _, arg := range packages {
		if expectValue {
			resolvedPackages = append(resolvedPackages, arg)
			expectValue = false
			continue
		}
		if strings.HasPrefix(arg, "-") {
			name, _, hasVal := strings.Cut(strings.TrimLeft(arg, "-"), "=")
			if !hasVal && isGoValueFlag(name) {
				expectValue = true
			}
			resolvedPackages = append(resolvedPackages, arg)
			continue
		}
		pkg := ResolvePackageAlias(arg)
		base, _, _ := strings.Cut(pkg, "@")
		resolvedPackages = append(resolvedPackages, base+"@none")
		displayNames = append(displayNames, strings.Split(arg, "@")[0])
	}

	_, err := RunGoCommand(fmt.Sprintf("Removing packages (%s)...", strings.Join(displayNames, " ")), "Packages removed successfully", "Failed to remove packages", GoCmdGet, resolvedPackages...)
	if err != nil {
		return err
	}

	return ExecuteTidyProcess()
}

func getGoModDeps() map[string]string {
	cmd, err := BuildGoCommand(GoCmdList, "-m", "all")
	if err != nil {
		return nil
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil
	}

	deps := make(map[string]string)
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			deps[parts[0]] = parts[1]
		}
	}
	return deps
}

func ExecuteSyncProcess() error {
	spinner, _ := pterm.DefaultSpinner.Start("Synchronizing and downloading dependencies...")

	depsBefore := getGoModDeps()

	// Step 1: Tidy
	spinner.UpdateText("Resolving go.mod dependencies (Tidy)...")
	cmd, err := BuildGoCommand(GoCmdMod, "tidy")
	if err != nil {
		spinner.Fail("Toolchain error")
		return err
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		spinner.Fail("Failed to synchronize go.mod")
		formatGoLogs(out, true)
		return err
	}

	// Step 2: Download
	spinner.UpdateText("Downloading missing modules...")
	cmdDl, err := BuildGoCommand(GoCmdMod, "download")
	if err != nil {
		spinner.Fail("Toolchain error")
		return err
	}
	out, err = cmdDl.CombinedOutput()
	if err != nil {
		spinner.Fail("Failed to download dependencies")
		formatGoLogs(out, true)
		return err
	}

	// Step 3: Verify
	spinner.UpdateText("Verifying package checksums...")
	cmdVf, err := BuildGoCommand(GoCmdMod, "verify")
	if err != nil {
		spinner.Fail("Toolchain error")
		return err
	}
	out, err = cmdVf.CombinedOutput()
	if err != nil {
		spinner.Fail("Dependency verification failed")
		formatGoLogs(out, true)
		return err
	}

	depsAfter := getGoModDeps()
	spinner.Success("Dependencies synchronized")

	if depsBefore != nil && depsAfter != nil {
		var added, removed, updated []string

		for mod, vAfter := range depsAfter {
			if mod == AppConfig.Name || vAfter == "" {
				continue
			}
			vBefore, exists := depsBefore[mod]
			if !exists {
				added = append(added, fmt.Sprintf("%s %s", mod, vAfter))
			} else if vBefore != vAfter {
				updated = append(updated, fmt.Sprintf("%s (%s -> %s)", mod, vBefore, vAfter))
			}
		}

		for mod, vBefore := range depsBefore {
			if mod == AppConfig.Name || vBefore == "" {
				continue
			}
			if _, exists := depsAfter[mod]; !exists {
				removed = append(removed, fmt.Sprintf("%s %s", mod, vBefore))
			}
		}

		sort.Strings(added)
		sort.Strings(removed)
		sort.Strings(updated)

		if len(added) > 0 {
			pterm.Println()
			pterm.FgGreen.Printf("+ Added %d packages:\n", len(added))
			for _, pkg := range added {
				pterm.FgDarkGray.Printf("  %s\n", pkg)
			}
		}
		if len(removed) > 0 {
			if len(added) == 0 {
				pterm.Println()
			}
			pterm.FgRed.Printf("- Removed %d packages:\n", len(removed))
			for _, pkg := range removed {
				pterm.FgDarkGray.Printf("  %s\n", pkg)
			}
		}
		if len(updated) > 0 {
			if len(added) == 0 && len(removed) == 0 {
				pterm.Println()
			}
			pterm.FgCyan.Printf("~ Updated %d packages:\n", len(updated))
			for _, pkg := range updated {
				pterm.FgDarkGray.Printf("  %s\n", pkg)
			}
		}
		if len(added) == 0 && len(removed) == 0 && len(updated) == 0 {
			pterm.FgDarkGray.Println("  No dependency changes detected.")
		}
	}

	return nil
}
