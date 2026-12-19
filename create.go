package main

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/pterm/pterm"
)

//go:embed templates/*/*
var templateFiles embed.FS

type TemplateData struct {
	ProjectName string
}

func ExecuteCreateProcess() error {
	pterm.Println()
	pterm.Printf("▲ %s\n\n", pterm.NewStyle(pterm.FgCyan, pterm.Bold).Sprint("Create Project"))

	projectType, err := pterm.DefaultInteractiveSelect.
		WithOptions([]string{"REST API Server", "CLI Tool (Cobra)"}).
		WithDefaultText(pterm.FgLightGreen.Sprint("?") + pterm.FgDarkGray.Sprint(" What type of project do you want to create?")).
		Show()
	if err != nil {
		return err
	}

	pterm.Println()

	var templateDir string
	if projectType == "REST API Server" {
		framework, err := pterm.DefaultInteractiveSelect.
			WithOptions([]string{"Fiber (Fastest)", "Gin (Most Popular)"}).
			WithDefaultText(pterm.FgLightGreen.Sprint("?") + pterm.FgDarkGray.Sprint(" Which web framework do you prefer?")).
			Show()
		if err != nil {
			return err
		}

		pterm.Println()

		if framework == "Fiber (Fastest)" {
			templateDir = "templates/api_fiber"
		} else {
			templateDir = "templates/api_gin"
		}
	} else {
		templateDir = "templates/cli"
	}

	projectName, err := pterm.DefaultInteractiveTextInput.
		WithDefaultText(pterm.FgLightGreen.Sprint("?") + pterm.FgDarkGray.Sprint(" What is the project/module name? ") + pterm.FgWhite.Sprint("(e.g. my-awesome-api)")).
		Show()
	if err != nil {
		return err
	}

	if projectName == "" {
		return fmt.Errorf("project name cannot be empty")
	}

	pterm.Println()

	outDir, err := pterm.DefaultInteractiveTextInput.
		WithDefaultText(pterm.FgLightGreen.Sprint("?") + pterm.FgDarkGray.Sprint(" Where should we create it? ") + pterm.FgWhite.Sprintf("(default: ./%s)", projectName)).
		Show()
	if err != nil {
		return err
	}

	if outDir == "" {
		outDir = projectName
	}

	// Ensure outDir is an absolute path
	absOutDir, err := filepath.Abs(outDir)
	if err != nil {
		return err
	}

	// 4. Create Directory
	if err := os.MkdirAll(absOutDir, 0755); err != nil {
		return fmt.Errorf("failed to create project directory: %v", err)
	}

	pterm.Println()
	spinner, _ := pterm.DefaultSpinner.Start(fmt.Sprintf("Scaffolding %s in %s...", pterm.FgCyan.Sprint(projectName), outDir))

	entries, err := templateFiles.ReadDir(templateDir)
	if err != nil {
		spinner.Fail("Failed to read templates")
		return err
	}

	data := TemplateData{
		ProjectName: projectName,
	}

	for _, entry := range entries {
		content, err := templateFiles.ReadFile(templateDir + "/" + entry.Name())
		if err != nil {
			continue
		}

		// Parse as template
		t, err := template.New(entry.Name()).Parse(string(content))
		if err != nil {
			spinner.Fail("Failed to parse template " + entry.Name())
			return err
		}

		var parsed bytes.Buffer
		if err := t.Execute(&parsed, data); err != nil {
			spinner.Fail("Failed to render template " + entry.Name())
			return err
		}

		outName := strings.TrimSuffix(entry.Name(), ".tpl")
		outFile := filepath.Join(absOutDir, outName)

		if err := os.WriteFile(outFile, parsed.Bytes(), 0644); err != nil {
			spinner.Fail("Failed to write " + outName)
			return err
		}
	}

	spinner.UpdateText("Initializing go.mod...")

	modCmd, err := BuildGoCommand("mod", "init", projectName)
	if err != nil {
		spinner.Warning(err.Error())
	} else {
		modCmd.Dir = absOutDir
		if err := modCmd.Run(); err != nil {
			spinner.Warning("Failed to initialize go module automatically. Please run 'go mod init' manually.")
		} else {
			spinner.UpdateText("Fetching dependencies (go mod tidy)...")
			tidyCmd, tidyErr := BuildGoCommand("mod", "tidy")
			if tidyErr == nil {
				tidyCmd.Dir = absOutDir
				_ = tidyCmd.Run()
			}
		}
	}

	if err := GenerateDefaultConfig(filepath.Join(absOutDir, ConfigFileName), projectName); err != nil {
		spinner.Fail("Failed to write configuration")
		return err
	}

	spinner.Success("Project created.")

	pterm.Println()
	pterm.Info.Println("Next steps:")
	pterm.Println("  cd " + outDir)
	pterm.Println("  craft dev")
	pterm.Println()

	return nil
}
