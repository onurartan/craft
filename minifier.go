package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pterm/pterm"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	"github.com/tdewolff/minify/v2/json"
	"github.com/tdewolff/minify/v2/svg"
)

var jsonMIMEPatt = regexp.MustCompile("application/json")

// RunMinifyProcess scans the configured directories and writes minified copies to <dir>_min.
func RunMinifyProcess() error {
	if !AppConfig.Minify.Enabled || len(AppConfig.Minify.Dirs) == 0 {
		return nil
	}

	m := minify.New()
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("application/javascript", js.Minify)
	m.AddFunc("image/svg+xml", svg.Minify)
	m.AddFuncRegexp(jsonMIMEPatt, json.Minify)

	validExts := make(map[string]bool, len(AppConfig.Minify.Extensions))
	for _, ext := range AppConfig.Minify.Extensions {
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		validExts[strings.ToLower(ext)] = true
	}

	totalMinified := 0
	var totalSavedBytes int64

	for _, rawDir := range AppConfig.Minify.Dirs {
		dir := filepath.Clean(rawDir)
		minDir := dir + "_min"

		if _, err := os.Stat(dir); os.IsNotExist(err) {
			pterm.Warning.Printf("Minify directory '%s' not found, skipping.\n", dir)
			continue
		}

		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			relPath, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			targetPath := filepath.Join(minDir, relPath)

			if d.IsDir() {
				return os.MkdirAll(targetPath, 0755)
			}

			ext := strings.ToLower(filepath.Ext(path))
			if validExts[ext] {
				origInfo, err := d.Info()
				if err != nil {
					return err
				}
				if err := minifyFile(m, path, targetPath, ext); err != nil {
					pterm.Error.Printf("Failed to minify %s: %v\n", path, err)
					return copyFile(path, targetPath)
				}
				if fi, err := os.Stat(targetPath); err == nil {
					totalSavedBytes += origInfo.Size() - fi.Size()
				}
				totalMinified++
			} else {
				if err := copyFile(path, targetPath); err != nil {
					return err
				}
			}
			return nil
		})

		if err != nil {
			pterm.Error.Printf("Minify error in %s: %v\n", dir, err)
		}
	}

	if totalMinified > 0 {
		pterm.Success.Printf("Minified %d files (saved %s)\n", totalMinified, UI.FormatSize(totalSavedBytes))
	}

	return nil
}

func minifyFile(m *minify.M, src, dst, ext string) error {
	var mimeType string
	switch ext {
	case ".css":
		mimeType = "text/css"
	case ".html", ".htm", ".tpl":
		mimeType = "text/html"
	case ".js":
		mimeType = "application/javascript"
	case ".svg":
		mimeType = "image/svg+xml"
	case ".json":
		mimeType = "application/json"
	default:
		return fmt.Errorf("unsupported mime type: %s", ext)
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	if err := m.Minify(mimeType, out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
