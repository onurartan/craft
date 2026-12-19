package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"atomicgo.dev/cursor"
	"atomicgo.dev/keyboard"
	"atomicgo.dev/keyboard/keys"
	"github.com/pterm/pterm"
)

type listPickerItem struct {
	Label    string
	Dimmed   bool
	ListLine string
}

type listPickerConfig struct {
	Header         string
	Footer         string
	Items          []listPickerItem
	PageSize       int
	SelectMode     bool
	AllowJK        bool
	PadWidth       int
	Writer         io.Writer
	RemoveWhenDone bool
	SelectedStyle  *pterm.Style
	CounterFormat  func(selected, windowStart, end, total int) string
}

// runListPicker renders a scrollable interactive list or selection menu backed by
// pterm.DefaultArea and atomicgo/keyboard. It returns the chosen item index, or -1
// if cancelled or run in scroll-only mode.
func runListPicker(cfg listPickerConfig) (int, error) {
	total := len(cfg.Items)
	if total == 0 {
		return -1, nil
	}

	pageSize := cfg.PageSize
	if pageSize <= 0 {
		pageSize = total
	}
	selStyle := cfg.SelectedStyle
	if selStyle == nil {
		selStyle = pterm.NewStyle(pterm.BgCyan, pterm.FgWhite, pterm.Bold)
	}

	useColor := pterm.PrintColor
	if cfg.Writer != nil {
		useColor = isWriterTTY(cfg.Writer) && pterm.PrintColor
	}

	cursor.Hide()
	defer cursor.Show()

	areaPrinter := pterm.DefaultArea
	if cfg.RemoveWhenDone {
		areaPrinter = *areaPrinter.WithRemoveWhenDone(true)
	}
	if cfg.Writer != nil {
		areaPrinter.SetWriter(cfg.Writer)
	}
	area, err := areaPrinter.Start()
	if err != nil {
		return -1, err
	}
	defer area.Stop()

	selected := 0
	windowStart := 0
	confirmed := false

	render := func() {
		var buf strings.Builder
		buf.WriteString(cfg.Header)

		end := windowStart + pageSize
		if end > total {
			end = total
		}

		for i := windowStart; i < end; i++ {
			item := cfg.Items[i]
			if !cfg.SelectMode {
				buf.WriteString(item.ListLine)
				buf.WriteString("\033[0m\033[K\n")
				continue
			}

			text := item.Label
			if cfg.PadWidth > len(text) {
				text += strings.Repeat(" ", cfg.PadWidth-len(text))
			}

			if i == selected {
				if useColor {
					fmt.Fprintf(&buf, "%s\033[0m\033[K\n", selStyle.Sprintf(" ❯ %s ", text))
				} else {
					fmt.Fprintf(&buf, " > %s\n", text)
				}
			} else if useColor {
				if item.Dimmed {
					fmt.Fprintf(&buf, "%s\033[0m\033[K\n", pterm.FgDarkGray.Sprintf("   %s ", text))
				} else {
					fmt.Fprintf(&buf, "%s\033[0m\033[K\n", pterm.FgWhite.Sprintf("   %s ", text))
				}
			} else {
				fmt.Fprintf(&buf, "   %s\n", text)
			}
		}

		// Keep viewport height constant across pages when paginated.
		if cfg.PageSize > 0 {
			for i := end - windowStart; i < pageSize; i++ {
				buf.WriteString("\033[0m\033[K\n")
			}
		}

		if cfg.CounterFormat != nil {
			buf.WriteString(cfg.CounterFormat(selected, windowStart, end, total))
		}
		buf.WriteString(cfg.Footer)
		area.Update(buf.String())
	}

	moveUp := func() {
		if cfg.SelectMode {
			if selected > 0 {
				selected--
				if selected < windowStart {
					windowStart--
				}
				render()
			}
		} else if windowStart > 0 {
			windowStart--
			render()
		}
	}

	moveDown := func() {
		if cfg.SelectMode {
			if selected < total-1 {
				selected++
				if selected >= windowStart+pageSize {
					windowStart++
				}
				render()
			}
		} else if windowStart < total-pageSize {
			windowStart++
			render()
		}
	}

	render()

	if err := keyboard.Listen(func(key keys.Key) (bool, error) {
		switch key.Code {
		case keys.Up:
			moveUp()
		case keys.Down:
			moveDown()
		case keys.Enter:
			if cfg.SelectMode {
				confirmed = true
				return true, nil
			}
		case keys.Esc, keys.CtrlC:
			return true, nil
		case keys.RuneKey:
			switch key.String() {
			case "q":
				return true, nil
			case "k":
				if cfg.AllowJK {
					moveUp()
				}
			case "j":
				if cfg.AllowJK {
					moveDown()
				}
			}
		}
		return false, nil
	}); err != nil {
		return -1, err
	}

	area.Stop()
	if !confirmed {
		return -1, nil
	}
	return selected, nil
}

// ShowToolchainDashboard displays a summary of the active Go environment and toolchain commands.
func ShowToolchainDashboard() error {
	pterm.Println()
	pterm.Printf("%s\n\n", pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprint("▶ Craft Toolchain Manager"))

	projectRule := pterm.FgYellow.Sprint("None (Using System Default)")
	if AppConfig.Toolchain != "" {
		projectRule = pterm.FgGreen.Sprint(AppConfig.Toolchain) + pterm.FgDarkGray.Sprint(" (Pinned in craft.yaml)")
	}

	resolvedEngine := pterm.FgRed.Sprint("Not Found")
	cmd, err := BuildGoCommand(GoCmdVersion)
	if err == nil {
		if out, err := cmd.Output(); err == nil {
			resolvedEngine = pterm.FgCyan.Sprint(strings.TrimSpace(string(out)))
		}
	}

	pterm.Printf("  %s\n", pterm.NewStyle(pterm.FgWhite, pterm.Bold).Sprint("Environment"))
	pterm.Printf("  %s %s\n", pterm.FgDarkGray.Sprint("├─ Project Rule :"), projectRule)
	pterm.Printf("  %s %s\n\n", pterm.FgDarkGray.Sprint("└─ Active Engine:"), resolvedEngine)

	pterm.Printf("  %s\n", pterm.NewStyle(pterm.FgWhite, pterm.Bold).Sprint("Quick Commands"))

	cmdFmt := func(isLast bool, cmd, desc string) {
		prefix := pterm.FgDarkGray.Sprint("├─")
		if isLast {
			prefix = pterm.FgDarkGray.Sprint("└─")
		}
		pterm.Printf("  %s %s %s\n", prefix, pterm.FgGreen.Sprint(fmt.Sprintf("%-33s", cmd)), pterm.FgDarkGray.Sprint(desc))
	}

	cmdFmt(false, "craft toolchain install <version>", "Download a specific Go version")
	cmdFmt(false, "craft toolchain install --remote", "Interactive menu to install a remote version")
	cmdFmt(false, "craft toolchain use <version>", "Pin this project to a Go version")
	cmdFmt(false, "craft toolchain list", "Show local Go versions")
	cmdFmt(false, "craft toolchain list --remote", "List available remote versions")
	cmdFmt(false, "craft toolchain list --select-mode", "Interactive menu to switch local versions")
	cmdFmt(false, "craft toolchain clean", "Free up disk space from ALL caches")
	cmdFmt(true, "craft toolchain clean <version>", "Clean up cache for a specific version")
	pterm.Println()

	return nil
}

func ListToolchains() error {
	dir := GetToolchainDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			pterm.Info.Println("No toolchains installed yet.")
			return nil
		}
		return err
	}

	active := "system"
	if AppConfig.Toolchain != "" {
		active = "go" + strings.TrimPrefix(AppConfig.Toolchain, "go")
	}

	pterm.Printf("%s\n\n", pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprint("▶ Installed Toolchains"))

	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "go") {
			entryPath := filepath.Join(dir, entry.Name())
			sizeStr := pterm.FgDarkGray.Sprintf("(%s)", UI.FormatSize(dirSizeBytes(entryPath)))
			if !isToolchainInstalled(entryPath) {
				sizeStr += " " + pterm.FgLightYellow.Sprint("[incomplete]")
			}
			if entry.Name() == active {
				pterm.Printf("  %s %s %s %s\n", pterm.FgGreen.Sprint("★"), pterm.FgLightWhite.Sprint(entry.Name()), sizeStr, pterm.FgDarkGray.Sprint("(active)"))
			} else {
				pterm.Printf("  %s %s %s\n", pterm.FgDarkGray.Sprint("-"), pterm.FgWhite.Sprint(entry.Name()), sizeStr)
			}
		}
	}
	return nil
}

func dirSizeBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func ListLocalToolchainsInteractive() error {
	dir := GetToolchainDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			pterm.Info.Println("No toolchains installed yet.")
			return nil
		}
		return err
	}

	var items []listPickerItem
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), "go") {
			items = append(items, listPickerItem{Label: entry.Name()})
		}
	}
	if len(items) == 0 {
		pterm.Info.Println("No toolchains installed yet.")
		return nil
	}

	idx, err := runListPicker(listPickerConfig{
		Header:     pterm.FgLightCyan.Sprint("? ") + pterm.FgDarkGray.Sprint("Which local toolchain would you like to use?\n\n"),
		Footer:     pterm.FgDarkGray.Sprint("↑↓ Navigate    Enter Use Selected    Q Quit\033[0m\033[K\n"),
		Items:      items,
		PageSize:   15,
		SelectMode: true,
		AllowJK:    true,
		PadWidth:   40,
		CounterFormat: func(selected, _, _, total int) string {
			return pterm.FgDarkGray.Sprintf("\n-- Version %d / %d --\033[0m\033[K\n\n", selected+1, total)
		},
	})
	if err != nil {
		return err
	}

	pterm.Println()
	if idx >= 0 {
		return UseToolchain(items[idx].Label)
	}
	return nil
}

func ListRemoteToolchains(selectMode bool) error {
	spinner, _ := pterm.DefaultSpinner.Start("Fetching remote toolchains from go.dev...")

	releases, err := FetchRemoteToolchains()
	if err != nil {
		spinner.Fail("Failed to fetch toolchains: " + err.Error())
		return err
	}

	spinner.Success("Remote toolchains synchronized")
	pterm.Println()

	if len(releases) == 0 {
		return fmt.Errorf("no remote toolchains available from go.dev")
	}

	items := make([]listPickerItem, len(releases))
	for i, rel := range releases {
		label := rel.Version
		var line string
		if rel.Stable {
			line = pterm.FgLightGreen.Sprint("  ✓ ") + pterm.FgWhite.Sprint(rel.Version)
		} else {
			label += " (unstable)"
			line = pterm.FgDarkGray.Sprint("  - ") + pterm.FgGray.Sprint(rel.Version) + pterm.FgDarkGray.Sprint(" (unstable)")
		}
		items[i] = listPickerItem{Label: label, Dimmed: !rel.Stable, ListLine: line}
	}

	if !selectMode {
		_, err := runListPicker(listPickerConfig{
			Header: pterm.FgCyan.Sprint("Remote Toolchains (go.dev)\n\n"),
			Footer: pterm.FgDarkGray.Sprint("↑↓ Scroll   Q Quit\033[0m\033[K\n\n") +
				pterm.FgCyan.Sprint(" i ") +
				pterm.FgWhite.Sprint(" Use 'craft toolchain install <version>' to download.\033[0m\033[K\n"),
			Items:      items,
			PageSize:   15,
			SelectMode: false,
			AllowJK:    true,
			CounterFormat: func(_, windowStart, end, total int) string {
				return pterm.FgDarkGray.Sprintf("\n--- %d-%d / %d ---\033[0m\033[K\n\n", windowStart+1, end, total)
			},
		})
		return err
	}

	idx, err := runListPicker(listPickerConfig{
		Header:        pterm.FgLightCyan.Sprint("? ") + pterm.FgDarkGray.Sprint("Which toolchain would you like to install?\n\n"),
		Footer:        pterm.FgDarkGray.Sprint("↑↓ Navigate    Enter Install Selected    Q Quit\033[0m\033[K\n"),
		Items:         items,
		PageSize:      15,
		SelectMode:    true,
		AllowJK:       true,
		PadWidth:      40,
		SelectedStyle: pterm.NewStyle(pterm.BgCyan, pterm.FgDarkGray, pterm.Bold),
		CounterFormat: func(selected, _, _, total int) string {
			return pterm.FgDarkGray.Sprintf("\n-- Version %d / %d --\033[0m\033[K\n\n", selected+1, total)
		},
	})
	if err != nil {
		return err
	}

	if idx >= 0 {
		chosen := releases[idx].Version
		pterm.Println()
		pterm.Success.Printf("Selected toolchain: %s\n", chosen)
		return InstallToolchain(chosen, false)
	}
	return nil
}
