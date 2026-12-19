package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/pterm/pterm"
)

// StartDevMode initiates the hot-reload engine and process orchestrator.
func StartDevMode(args []string) error {
	cfg := AppConfig

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()

	excludeDirs := make(map[string]bool, len(cfg.Dev.Watch.ExcludeDirs))
	for _, d := range cfg.Dev.Watch.ExcludeDirs {
		excludeDirs[filepath.ToSlash(filepath.Clean(d))] = true
	}

	watchedExts := make(map[string]bool, len(cfg.Dev.Watch.IncludeExts))
	for _, ext := range cfg.Dev.Watch.IncludeExts {
		if !strings.HasPrefix(ext, ".") {
			ext = "." + ext
		}
		watchedExts[strings.ToLower(ext)] = true
	}

	watchCount, excludeCount := addWatchTree(watcher, ".", excludeDirs)

	pterm.FgCyan.Printf("Watching %d directories", watchCount)
	if excludeCount > 0 || len(cfg.Dev.Watch.ExcludeFiles) > 0 {
		pterm.FgDarkGray.Printf(" (excluded %d dirs, %d files)", excludeCount, len(cfg.Dev.Watch.ExcludeFiles))
	}
	pterm.Println()
	pterm.FgDarkGray.Printf("Extensions: %s\n\n", strings.Join(cfg.Dev.Watch.IncludeExts, ", "))

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	buildChan := make(chan struct{}, 1)
	buildChan <- struct{}{}

	delay := time.Duration(cfg.Dev.Watch.DelayMs) * time.Millisecond
	if delay <= 0 {
		delay = 500 * time.Millisecond
	}

	go func() {
		var timer *time.Timer
		defer func() {
			if timer != nil {
				timer.Stop()
			}
		}()

		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if event.Op&^fsnotify.Chmod == 0 {
					continue
				}

				// Dynamically watch newly created subdirectories.
				if event.Has(fsnotify.Create) {
					if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
						if !isExcludedDir(event.Name, info.Name(), excludeDirs) {
							addWatchTree(watcher, event.Name, excludeDirs)
						}
						continue
					}
				}

				baseName := filepath.Base(event.Name)
				if isExcludedFile(baseName, cfg.Dev.Watch.ExcludeFiles) {
					continue
				}

				if watchedExts[strings.ToLower(filepath.Ext(event.Name))] {
					changed := filepath.ToSlash(event.Name)
					if timer != nil {
						timer.Stop()
					}
					timer = time.AfterFunc(delay, func() {
						UI.PrintRunStatus("Changed", changed, runBuildStyle)
						select {
						case buildChan <- struct{}{}:
						default:
						}
					})
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				pterm.Warning.Printf("Watcher error: %v\n", err)
			}
		}
	}()

	var currentProcess *exec.Cmd
	var processDone chan struct{}
	var lastTempFile string

	stopProcess := func() {
		if currentProcess != nil && currentProcess.Process != nil {
			select {
			case <-processDone:
				// Child already exited and was reaped.
			default:
				_ = currentProcess.Process.Kill()
				<-processDone
			}
			currentProcess = nil
			processDone = nil
		}
		if lastTempFile != "" {
			_ = os.Remove(lastTempFile)
			lastTempFile = ""
		}
	}
	defer stopProcess()

	for {
		select {
		case <-buildChan:
			stopProcess()

			if err := RunScriptHook("pre_build", cfg.Scripts.PreBuild); err != nil {
				pterm.Error.Printf("pre_build hook failed: %v\n", err)
				continue
			}

			UI.PrintRunStatus("Building", cfg.Name+"...", runBuildStyle)

			tmpFilePath := getTempFilePath()

			target := BuildTarget{OS: runtime.GOOS, Arch: runtime.GOARCH}
			res := Builder.Compile(target, tmpFilePath, true, true)
			if res.ErrorMsg != "" && fixMissingModules(res.ErrorMsg) {
				res = Builder.Compile(target, tmpFilePath, true, true)
			}

			if res.ErrorMsg != "" {
				_ = os.Remove(tmpFilePath)
				PrintParsedError(target.OS+"/"+target.Arch, res.ErrorMsg)
				continue
			}

			if err := RunScriptHook("post_build", cfg.Scripts.PostBuild); err != nil {
				_ = os.Remove(tmpFilePath)
				pterm.Error.Printf("post_build hook failed: %v\n", err)
				continue
			}

			UI.PrintRunStatus("Finished", "in "+formatRunDuration(res.Duration), runDoneStyle)
			UI.PrintRunStatus("Running", cfg.Name, runDoneStyle)

			cmd := exec.Command(tmpFilePath, args...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Stdin = os.Stdin

			if err := cmd.Start(); err != nil {
				_ = os.Remove(tmpFilePath)
				pterm.Error.Printf("Failed to start process: %v\n", err)
				continue
			}

			// Reap child process immediately upon exit so it never stays a zombie while idle.
			done := make(chan struct{})
			go func(c *exec.Cmd, ch chan struct{}) {
				_ = c.Wait()
				close(ch)
			}(cmd, done)

			currentProcess = cmd
			processDone = done
			lastTempFile = tmpFilePath

		case <-sigChan:
			pterm.Println()
			return nil
		}
	}
}

func addWatchTree(watcher *fsnotify.Watcher, root string, excludeDirs map[string]bool) (watched, excluded int) {
	if err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			pterm.Warning.Printf("Skipping '%s' (%v)\n", path, err)
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if path != "." && isExcludedDir(path, d.Name(), excludeDirs) {
			excluded++
			return filepath.SkipDir
		}
		if err := watcher.Add(path); err != nil {
			pterm.Warning.Printf("Could not watch '%s' (%v)\n", path, err)
			return nil
		}
		watched++
		return nil
	}); err != nil {
		pterm.Error.Printf("Error scanning directories: %v\n", err)
	}
	return watched, excluded
}

func isExcludedDir(path, name string, excludeDirs map[string]bool) bool {
	return excludeDirs[name] || excludeDirs[filepath.ToSlash(filepath.Clean(path))]
}

func isExcludedFile(baseName string, excludeFiles []string) bool {
	for _, exc := range excludeFiles {
		if baseName == exc || strings.HasSuffix(baseName, exc) {
			return true
		}
	}
	return false
}

func getTempFilePath() string {
	tmpDir := os.TempDir()
	binName := fmt.Sprintf("craft-dev-%s-%d", AppConfig.Name, time.Now().UnixMilli())
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	return filepath.Join(tmpDir, binName)
}
