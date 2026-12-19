package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/pterm/pterm"
	"gopkg.in/yaml.v3"
)

const (
	globalProjectsFile    = "projects.yaml"
	globalRegistryVersion = 1
)

// GlobalProject represents a single registered Craft project in ~/.craft/projects.yaml.
type GlobalProject struct {
	Name    string `yaml:"name"`
	Path    string `yaml:"path"`
	AddedAt string `yaml:"added_at"`
}

// GlobalRegistry is the versioned list schema persisted in ~/.craft/projects.yaml.
type GlobalRegistry struct {
	Version  int             `yaml:"version"`
	Projects []GlobalProject `yaml:"projects"`
}

// isInteractiveTTY and projectPicker are overridable in tests to exercise TTY paths cleanly.
var (
	isInteractiveTTY = func() bool {
		return isWriterTTY(os.Stdin) && isWriterTTY(stderrWriter)
	}
	projectPicker = pickGlobalProject
)

// GetGlobalProjectsPath returns the cross-platform path to ~/.craft/projects.yaml.
func GetGlobalProjectsPath() string {
	return filepath.Join(GetCraftHome(), globalProjectsFile)
}

// LoadGlobalRegistry reads ~/.craft/projects.yaml. A missing file returns an empty
// version-1 registry; malformed YAML or unsupported versions return an error without
// modifying the file.
func LoadGlobalRegistry() (GlobalRegistry, error) {
	path := GetGlobalProjectsPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return GlobalRegistry{Version: globalRegistryVersion}, nil
		}
		return GlobalRegistry{}, fmt.Errorf("failed to read %s: %w", path, err)
	}

	var reg GlobalRegistry
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return GlobalRegistry{}, fmt.Errorf("corrupted registry %s: %w", path, err)
	}
	if reg.Version != globalRegistryVersion {
		return GlobalRegistry{}, fmt.Errorf("unsupported registry version %d in %s (expected %d)", reg.Version, path, globalRegistryVersion)
	}
	return reg, nil
}

// SaveGlobalRegistry atomically writes reg to ~/.craft/projects.yaml via a temporary file.
func SaveGlobalRegistry(reg GlobalRegistry) error {
	reg.Version = globalRegistryVersion
	path := GetGlobalProjectsPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create %s: %w", dir, err)
	}

	data, err := yaml.Marshal(&reg)
	if err != nil {
		return fmt.Errorf("failed to marshal registry: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".projects-*.yaml.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to write temp registry: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to close temp registry: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to replace %s: %w", path, err)
	}
	return nil
}

func normalizeProjectPath(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	return filepath.Clean(abs), nil
}

// canonicalPath resolves symlinks when possible so aliased paths compare equal.
func canonicalPath(p string) string {
	cleaned := filepath.Clean(p)
	if resolved, err := filepath.EvalSymlinks(cleaned); err == nil {
		return filepath.Clean(resolved)
	}
	return cleaned
}

func sameProjectPath(a, b string) bool {
	return canonicalPath(a) == canonicalPath(b)
}

func validateProjectName(name string) error {
	if name == "" {
		return fmt.Errorf("project name cannot be empty")
	}
	if strings.HasPrefix(name, "-") {
		return fmt.Errorf("invalid project name %q: cannot start with '-'", name)
	}
	for _, r := range name {
		if unicode.IsSpace(r) || r == '/' || r == '\\' || r == ':' {
			return fmt.Errorf("invalid project name %q: cannot contain spaces, '/', '\\', or ':'", name)
		}
	}
	return nil
}

func projectStatus(path string) string {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return "missing"
	}
	cfgInfo, err := os.Stat(filepath.Join(path, ConfigFileName))
	if err != nil || cfgInfo.IsDir() {
		return "missing"
	}
	return "ok"
}

func shortenHomePath(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	cleanHome := filepath.Clean(home)
	cleanPath := filepath.Clean(p)
	if cleanPath == cleanHome {
		return "~"
	}
	prefix := cleanHome + string(os.PathSeparator)
	if strings.HasPrefix(cleanPath, prefix) {
		return "~" + string(os.PathSeparator) + strings.TrimPrefix(cleanPath, prefix)
	}
	return cleanPath
}

// readRawConfigName returns the explicit `name:` field from <dir>/.craft.yaml without defaults.
func readRawConfigName(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, ConfigFileName))
	if err != nil {
		return ""
	}
	var raw struct {
		Name string `yaml:"name"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return ""
	}
	return strings.TrimSpace(raw.Name)
}

// ExecuteGlobalAdd registers the current directory in ~/.craft/projects.yaml.
func ExecuteGlobalAdd(args []string, force bool) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	projPath, err := normalizeProjectPath(cwd)
	if err != nil {
		return err
	}

	cfgInfo, err := os.Stat(filepath.Join(projPath, ConfigFileName))
	if err != nil || cfgInfo.IsDir() {
		fmt.Fprintln(stderrWriter, "error: no .craft.yaml found in current directory")
		return errPrinted
	}

	name := ""
	if len(args) > 0 {
		name = args[0]
	} else {
		name = readRawConfigName(projPath)
		if name == "" {
			name = filepath.Base(projPath)
		}
	}
	if err := validateProjectName(name); err != nil {
		fmt.Fprintf(stderrWriter, "error: %v\n", err)
		if len(args) == 0 {
			fmt.Fprintln(stderrWriter, "hint: pass an explicit name with 'craft global add <name>'")
		}
		return errPrinted
	}

	reg, err := LoadGlobalRegistry()
	if err != nil {
		return err
	}

	for i, existing := range reg.Projects {
		if sameProjectPath(existing.Path, projPath) {
			if existing.Name == name {
				fmt.Fprintf(stderrWriter, "Already registered: %s (%s)\n", existing.Name, existing.Path)
				return nil
			}
			if !force {
				fmt.Fprintf(stderrWriter, "error: path %s is already registered as '%s'\n", existing.Path, existing.Name)
				fmt.Fprintf(stderrWriter, "hint: pass --force to rename it to '%s'\n", name)
				return errPrinted
			}
			reg.Projects[i].Name = name
			reg.Projects[i].Path = projPath
			if err := SaveGlobalRegistry(reg); err != nil {
				return err
			}
			fmt.Fprintf(stderrWriter, "Updated: %s (%s)\n", name, projPath)
			return nil
		}
	}

	hasDuplicate := false
	for _, existing := range reg.Projects {
		if existing.Name == name {
			hasDuplicate = true
			break
		}
	}

	reg.Projects = append(reg.Projects, GlobalProject{
		Name:    name,
		Path:    projPath,
		AddedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err := SaveGlobalRegistry(reg); err != nil {
		return err
	}

	fmt.Fprintf(stderrWriter, "Registered: %s (%s)\n", name, projPath)
	if hasDuplicate {
		fmt.Fprintf(stderrWriter, "note: another project named '%s' is already registered. You will be prompted to choose when using it.\n", name)
		fmt.Fprintln(stderrWriter, "hint: use 'craft global add <alias> --force' to assign a unique name")
	}
	return nil
}

// ExecuteGlobalList lists all registered projects or the tasks of projects matching args[0].
func ExecuteGlobalList(args []string) error {
	reg, err := LoadGlobalRegistry()
	if err != nil {
		return err
	}
	if len(reg.Projects) == 0 {
		fmt.Fprintln(stderrWriter, "No global projects registered.")
		return nil
	}

	useColor := isWriterTTY(stderrWriter) && pterm.PrintColor
	formatStatus := func(st string) string {
		if !useColor {
			return st
		}
		if st == "ok" {
			return pterm.FgLightGreen.Sprint(st)
		}
		return pterm.FgLightYellow.Sprint(st)
	}

	if len(args) == 0 {
		nameWidth := 0
		for _, p := range reg.Projects {
			if len(p.Name) > nameWidth {
				nameWidth = len(p.Name)
			}
		}

		hasMissing := false
		for _, p := range reg.Projects {
			st := projectStatus(p.Path)
			if st != "ok" {
				hasMissing = true
			}
			paddedName := fmt.Sprintf("%-*s", nameWidth, p.Name)
			if useColor {
				paddedName = pterm.FgLightCyan.Sprint(paddedName)
			}
			fmt.Fprintf(stderrWriter, "  %s  %-7s  %s\n", paddedName, formatStatus(st), p.Path)
		}
		if hasMissing {
			fmt.Fprintln(stderrWriter)
			fmt.Fprintln(stderrWriter, "hint: run 'craft global prune' to remove missing projects")
		}
		return nil
	}

	targetName := args[0]
	var matches []GlobalProject
	for _, p := range reg.Projects {
		if p.Name == targetName {
			matches = append(matches, p)
		}
	}
	if len(matches) == 0 {
		fmt.Fprintf(stderrWriter, "error: no global project named '%s' found\n", targetName)
		return errPrinted
	}

	for i, p := range matches {
		if i > 0 {
			fmt.Fprintln(stderrWriter)
		}
		st := projectStatus(p.Path)
		headerPath := p.Path
		if useColor {
			headerPath = pterm.FgWhite.Sprint(headerPath)
		}
		fmt.Fprintf(stderrWriter, "%s  (%s)\n", headerPath, formatStatus(st))
		if st != "ok" {
			fmt.Fprintln(stderrWriter, "  (missing)")
			continue
		}
		cfg, err := LoadConfigFromDir(p.Path)
		if err != nil {
			fmt.Fprintf(stderrWriter, "  (failed to load %s: %v)\n", ConfigFileName, err)
			continue
		}
		paths := taskPaths("", cfg.Commands)
		if len(paths) == 0 {
			fmt.Fprintln(stderrWriter, "  (no tasks defined)")
			continue
		}
		for _, tp := range paths {
			if useColor {
				fmt.Fprintf(stderrWriter, "  %s\n", pterm.FgLightCyan.Sprint(tp))
			} else {
				fmt.Fprintf(stderrWriter, "  %s\n", tp)
			}
		}
	}
	return nil
}

// ExecuteGlobalRemove deletes a registered project entry by --path or name.
func ExecuteGlobalRemove(args []string, targetPath string) error {
	reg, err := LoadGlobalRegistry()
	if err != nil {
		return err
	}

	if targetPath != "" {
		normPath, err := normalizeProjectPath(targetPath)
		if err != nil {
			return err
		}
		filterName := ""
		if len(args) > 0 {
			filterName = args[0]
		}
		idx := -1
		for i, p := range reg.Projects {
			if sameProjectPath(p.Path, normPath) && (filterName == "" || p.Name == filterName) {
				idx = i
				break
			}
		}
		if idx == -1 {
			if filterName != "" {
				fmt.Fprintf(stderrWriter, "error: no global project named '%s' registered at %s\n", filterName, normPath)
			} else {
				fmt.Fprintf(stderrWriter, "error: no global project registered at %s\n", normPath)
			}
			return errPrinted
		}
		removed := reg.Projects[idx]
		reg.Projects = append(reg.Projects[:idx], reg.Projects[idx+1:]...)
		if err := SaveGlobalRegistry(reg); err != nil {
			return err
		}
		fmt.Fprintf(stderrWriter, "Removed: %s (%s)\n", removed.Name, removed.Path)
		return nil
	}

	if len(args) == 0 {
		fmt.Fprintln(stderrWriter, "error: specify a project name or --path <path>")
		return errPrinted
	}

	name := args[0]
	var matches []GlobalProject
	for _, p := range reg.Projects {
		if p.Name == name {
			matches = append(matches, p)
		}
	}
	if len(matches) == 0 {
		fmt.Fprintf(stderrWriter, "error: no global project named '%s' found\n", name)
		return errPrinted
	}

	chosen := matches[0]
	if len(matches) > 1 {
		chosen, err = resolveDuplicateProject(name, matches, true)
		if err != nil {
			return err
		}
	}

	for i, p := range reg.Projects {
		if p.Name == chosen.Name && sameProjectPath(p.Path, chosen.Path) {
			reg.Projects = append(reg.Projects[:i], reg.Projects[i+1:]...)
			break
		}
	}
	if err := SaveGlobalRegistry(reg); err != nil {
		return err
	}
	fmt.Fprintf(stderrWriter, "Removed: %s (%s)\n", chosen.Name, chosen.Path)
	return nil
}

// ExecuteGlobalPrune removes entries whose directory or .craft.yaml no longer exists.
func ExecuteGlobalPrune() error {
	reg, err := LoadGlobalRegistry()
	if err != nil {
		return err
	}

	kept := make([]GlobalProject, 0, len(reg.Projects))
	removed := 0
	for _, p := range reg.Projects {
		if projectStatus(p.Path) == "ok" {
			kept = append(kept, p)
		} else {
			removed++
		}
	}

	if removed == 0 {
		fmt.Fprintln(stderrWriter, "Nothing to prune.")
		return nil
	}

	reg.Projects = kept
	if err := SaveGlobalRegistry(reg); err != nil {
		return err
	}
	fmt.Fprintf(stderrWriter, "Pruned %d missing project(s).\n", removed)
	return nil
}

// validateTargetProject checks that the directory and .craft.yaml exist at p.Path.
func validateTargetProject(p GlobalProject) error {
	info, err := os.Stat(p.Path)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(stderrWriter, "error: project '%s' not found at %s (moved or deleted)\n", p.Name, p.Path)
		fmt.Fprintf(stderrWriter, "hint: run 'craft global add %s' from its new path, or 'craft global rm --path %s' to remove it\n", p.Name, p.Path)
		return errPrinted
	}
	cfgInfo, err := os.Stat(filepath.Join(p.Path, ConfigFileName))
	if err != nil || cfgInfo.IsDir() {
		fmt.Fprintf(stderrWriter, "error: project '%s' is missing .craft.yaml at %s\n", p.Name, p.Path)
		fmt.Fprintf(stderrWriter, "hint: restore .craft.yaml or remove the entry with 'craft global rm --path %s'\n", p.Path)
		return errPrinted
	}
	return nil
}

// resolveDuplicateProject selects one entry among multiple same-named projects using an
// interactive picker in TTYs or fails immediately with a list of candidates otherwise.
func resolveDuplicateProject(name string, matches []GlobalProject, allowMissing bool) (GlobalProject, error) {
	if !isInteractiveTTY() {
		fmt.Fprintf(stderrWriter, "error: multiple projects named '%s' found:\n", name)
		for _, m := range matches {
			fmt.Fprintf(stderrWriter, "  - %s (%s)\n", m.Path, projectStatus(m.Path))
		}
		fmt.Fprintln(stderrWriter, "hint: pass --path <path> to select one, or rename one with 'craft global add <alias> --force'")
		return GlobalProject{}, errPrinted
	}

	chosen, ok, err := projectPicker(name, matches)
	if err != nil {
		return GlobalProject{}, err
	}
	if !ok {
		fmt.Fprintln(stderrWriter, "Cancelled.")
		return GlobalProject{}, errPrinted
	}
	if !allowMissing {
		if err := validateTargetProject(chosen); err != nil {
			return GlobalProject{}, err
		}
	}
	return chosen, nil
}

// pickGlobalProject renders an interactive selection menu to stderr via the shared list picker.
func pickGlobalProject(name string, matches []GlobalProject) (GlobalProject, bool, error) {
	useColor := isWriterTTY(stderrWriter) && pterm.PrintColor

	header := fmt.Sprintf("? Multiple projects named %s found. Select one:\n\n", name)
	footer := "\n↑↓/jk Navigate   Enter Select   Esc/Ctrl+C Cancel\n"
	if useColor {
		header = fmt.Sprintf("%s Multiple projects named %s found. Select one:\n\n",
			pterm.FgLightCyan.Sprint("?"), pterm.FgWhite.Sprint(name))
		footer = pterm.FgDarkGray.Sprint(footer)
	}

	items := make([]listPickerItem, len(matches))
	for i, m := range matches {
		st := projectStatus(m.Path)
		items[i] = listPickerItem{
			Label:  fmt.Sprintf("%s  %s  (%s)", m.Name, shortenHomePath(m.Path), st),
			Dimmed: st != "ok",
		}
	}

	idx, err := runListPicker(listPickerConfig{
		Header:         header,
		Footer:         footer,
		Items:          items,
		SelectMode:     true,
		AllowJK:        true,
		Writer:         stderrWriter,
		RemoveWhenDone: true,
		SelectedStyle:  pterm.NewStyle(pterm.BgCyan, pterm.FgBlack, pterm.Bold),
	})
	if err != nil || idx < 0 {
		return GlobalProject{}, false, err
	}
	return matches[idx], true, nil
}

// ExecuteGlobalTask resolves a registered project by name (and optional --path), loads its
// .craft.yaml directly from disk, and runs or lists its tasks from the project root.
func ExecuteGlobalTask(projectName, projectPath string, taskArgs []string) error {
	callerDir, err := os.Getwd()
	if err != nil {
		return err
	}

	reg, err := LoadGlobalRegistry()
	if err != nil {
		return err
	}

	var normFilterPath string
	if projectPath != "" {
		normFilterPath, err = normalizeProjectPath(projectPath)
		if err != nil {
			return err
		}
	}

	var matches []GlobalProject
	for _, p := range reg.Projects {
		if projectName != "" && p.Name != projectName {
			continue
		}
		if normFilterPath != "" && !sameProjectPath(p.Path, normFilterPath) {
			continue
		}
		matches = append(matches, p)
	}

	if len(matches) == 0 {
		if projectName != "" && normFilterPath != "" {
			fmt.Fprintf(stderrWriter, "error: no global project named '%s' registered at %s\n", projectName, normFilterPath)
		} else if projectName != "" {
			fmt.Fprintf(stderrWriter, "error: no global project named '%s' found\n", projectName)
		} else {
			fmt.Fprintf(stderrWriter, "error: no global project registered at %s\n", normFilterPath)
		}
		fmt.Fprintln(stderrWriter, "hint: run 'craft global ls' to see registered projects")
		return errPrinted
	}

	target := matches[0]
	if len(matches) > 1 {
		target, err = resolveDuplicateProject(projectName, matches, false)
		if err != nil {
			return err
		}
	} else {
		if err := validateTargetProject(target); err != nil {
			return err
		}
	}

	targetCfg, err := LoadConfigFromDir(target.Path)
	if err != nil {
		return fmt.Errorf("failed to load %s: %w", filepath.Join(target.Path, ConfigFileName), err)
	}

	origConfig := AppConfig
	origReady := engineReady
	AppConfig = targetCfg
	engineReady = false
	defer func() {
		AppConfig = origConfig
		engineReady = origReady
	}()

	if len(taskArgs) == 0 {
		PrintTaskListFor(fmt.Sprintf("craft task -g %s", target.Name))
		return nil
	}

	return ExecuteTaskWithContext(taskArgs, taskContext{
		workDir:   target.Path,
		callerDir: callerDir,
	})
}
