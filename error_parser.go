package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/pterm/pterm"
)

// goErrorLineRe matches compiler diagnostics such as "file.go:12:4: msg" or "C:\dir\file.go:12: msg".
var goErrorLineRe = regexp.MustCompile(`^(.+?\.go):(\d+)(?::\d+)?:?\s*(.*)$`)

// PrintParsedError intercepts raw Go compiler output and writes structured diagnostics to stderr.
func PrintParsedError(platform, rawError string) {
	if flagVerbose {
		pterm.Error.Printf("Raw Build Error [%s]:\n%s\n", platform, rawError)
		return
	}

	useColor := isWriterTTY(stderrWriter) && pterm.PrintColor
	fmt.Fprintln(stderrWriter)
	if useColor {
		fmt.Fprintf(stderrWriter, "%s %s %s\n",
			pterm.FgRed.Sprint("✖"),
			pterm.NewStyle(pterm.FgLightRed, pterm.Bold).Sprint("Build Failed"),
			pterm.FgDarkGray.Sprintf("[%s]", platform),
		)
	} else {
		fmt.Fprintf(stderrWriter, "✖ Build Failed [%s]\n", platform)
	}

	for _, rawLine := range strings.Split(strings.TrimSpace(rawError), "\n") {
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "# ") {
			continue
		}

		if match := goErrorLineRe.FindStringSubmatch(trimmed); match != nil {
			file, line, msg := match[1], match[2], match[3]
			if useColor {
				fmt.Fprintf(stderrWriter, "  %s %s\n", pterm.FgRed.Sprint("↳"), pterm.FgLightWhite.Sprintf("%s:%s", file, line))
				fmt.Fprintf(stderrWriter, "    %s\n", pterm.FgLightRed.Sprint(msg))
			} else {
				fmt.Fprintf(stderrWriter, "  ↳ %s:%s\n", file, line)
				fmt.Fprintf(stderrWriter, "    %s\n", msg)
			}

			hint := ""
			switch {
			case strings.Contains(msg, "missing go.sum entry") || strings.Contains(msg, "no required module"):
				hint = "Run 'craft tidy' or 'craft sync' to resolve missing modules."
			case strings.Contains(msg, "undefined:"):
				hint = "Check for typos or a missing import."
			case strings.Contains(msg, "syntax error:"):
				hint = fmt.Sprintf("Check for missing commas, brackets, or typos around line %s.", line)
			}
			if hint != "" {
				if useColor {
					fmt.Fprintf(stderrWriter, "    %s %s\n", pterm.FgLightYellow.Sprint("Hint:"), hint)
				} else {
					fmt.Fprintf(stderrWriter, "    Hint: %s\n", hint)
				}
			}
			continue
		}

		// Preserve indented continuation lines (e.g. have/want interface details) and non-.go diagnostics.
		if strings.HasPrefix(rawLine, "\t") || strings.HasPrefix(rawLine, "  ") {
			if useColor {
				fmt.Fprintf(stderrWriter, "    %s\n", pterm.FgDarkGray.Sprint(trimmed))
			} else {
				fmt.Fprintf(stderrWriter, "    %s\n", trimmed)
			}
		} else {
			if useColor {
				fmt.Fprintf(stderrWriter, "  %s %s\n", pterm.FgRed.Sprint("│"), pterm.FgLightRed.Sprint(trimmed))
			} else {
				fmt.Fprintf(stderrWriter, "  │ %s\n", trimmed)
			}
		}
	}
	fmt.Fprintln(stderrWriter)
}
