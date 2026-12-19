package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/version"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/pterm/pterm"
)

const toolchainMarkerFile = ".craft-toolchain-ok"

var (
	goDevDLURL  = "https://go.dev/dl/"
	goDevAPIURL = "https://go.dev/dl/?mode=json&include=all"

	apiHTTPClient = &http.Client{Timeout: 15 * time.Second}
	dlHTTPClient  = func() *http.Client {
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.ResponseHeaderTimeout = 30 * time.Second
		return &http.Client{
			Transport: tr,
			Timeout:   10 * time.Minute,
		}
	}()

	toolchainMu       sync.Mutex
	versionLocks      = map[string]*sync.Mutex{}
	sysGoVerMu        sync.Mutex
	cachedSysGoVer    string
	cachedSysGoRoot   string
	cachedSysGoPath   string
	cachedSysGoLoaded bool
)

// ToolchainEnv encapsulates the resolved Go binary and isolated process environment.
type ToolchainEnv struct {
	GoBinary string
	GOROOT   string
	Env      []string
}

func goBinaryName() string {
	if runtime.GOOS == string(OSWindows) {
		return "go.exe"
	}
	return "go"
}

// NormalizeToolchainVersion normalizes inputs such as "1.25.0" or "go1.25.0" into "go1.25.0".
// Versions missing a patch component (e.g. "1.25" or "go1.25") are rejected explicitly.
func NormalizeToolchainVersion(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}

	ver := strings.TrimPrefix(trimmed, "go")
	if ver == "" {
		return "", fmt.Errorf("invalid toolchain version %q", raw)
	}

	// Reject minor-only versions like "1.25" (no patch and no prerelease suffix).
	if strings.Count(ver, ".") == 1 && !strings.Contains(ver, "rc") && !strings.Contains(ver, "beta") {
		return "", fmt.Errorf("toolchain version '%s' requires a patch version (example: go%s.0)", trimmed, ver)
	}

	goVer := "go" + ver
	if !version.IsValid(goVer) {
		return "", fmt.Errorf("invalid toolchain version '%s' (example: go1.25.0)", trimmed)
	}
	return goVer, nil
}

// acquireToolchainLock serializes both in-process goroutines and external Craft processes
// per toolchain version.
func acquireToolchainLock(goVer string) (func(), error) {
	toolchainMu.Lock()
	mu, ok := versionLocks[goVer]
	if !ok {
		mu = &sync.Mutex{}
		versionLocks[goVer] = mu
	}
	toolchainMu.Unlock()

	mu.Lock()
	fileUnlock, err := acquireToolchainFileLock(goVer)
	if err != nil {
		mu.Unlock()
		return nil, err
	}

	return func() {
		fileUnlock()
		mu.Unlock()
	}, nil
}

func isToolchainInstalled(dir string) bool {
	if _, err := os.Stat(filepath.Join(dir, toolchainMarkerFile)); err != nil {
		return false
	}
	if _, err := os.Stat(filepath.Join(dir, "bin", goBinaryName())); err != nil {
		return false
	}
	return true
}

// BuildToolchainEnvForDir builds an isolated subprocess environment pinned to toolchainDir.
// It always sets GOTOOLCHAIN=local, overrides GOROOT, prepends <toolchainDir>/bin to PATH,
// and warns on stderr if GOPATH collides with GOROOT.
func BuildToolchainEnvForDir(toolchainDir string, baseEnv []string) ToolchainEnv {
	cleanDir := filepath.Clean(toolchainDir)
	binDir := filepath.Join(cleanDir, "bin")

	existingPath := envValue(baseEnv, "PATH")
	newPath := binDir
	if existingPath != "" {
		newPath = binDir + string(os.PathListSeparator) + existingPath
	}

	if gopath := resolvedGOPATH(baseEnv); gopath != "" && sameProjectPath(gopath, cleanDir) {
		fmt.Fprintf(stderrWriter, "warning: GOPATH (%s) equals GOROOT (%s); set GOPATH to a different directory\n", gopath, cleanDir)
	}

	env := setEnv(baseEnv,
		"GOROOT="+cleanDir,
		"PATH="+newPath,
		"GOTOOLCHAIN=local",
	)
	return ToolchainEnv{
		GoBinary: filepath.Join(binDir, goBinaryName()),
		GOROOT:   cleanDir,
		Env:      env,
	}
}

func envValue(env []string, key string) string {
	for _, e := range env {
		if k, v, ok := strings.Cut(e, "="); ok && strings.EqualFold(k, key) {
			return v
		}
	}
	return ""
}

func resolvedGOPATH(env []string) string {
	if gp := envValue(env, "GOPATH"); gp != "" {
		return filepath.Clean(gp)
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, "go")
}

// ValidateToolchainCompatibility checks go.work (unless GOWORK=off) and the nearest go.mod
// starting from entryPoint under workDir, returning an error if either requires a newer Go
// version than pinnedVer.
func ValidateToolchainCompatibility(pinnedVer, workDir, entryPoint string) error {
	if pinnedVer == "" {
		return nil
	}
	startDir := resolveStartDir(workDir, entryPoint)

	if workFile, workVer := findGoWorkInfo(startDir); workFile != "" && workVer != "" {
		if version.Compare(workVer, pinnedVer) > 0 {
			return fmt.Errorf("%s requires %s, but %s pins %s", displayCompatFile(workFile, workDir), workVer, ConfigFileName, pinnedVer)
		}
	}

	if modFile, modVer := findGoModInfo(startDir); modFile != "" && modVer != "" {
		if version.Compare(modVer, pinnedVer) > 0 {
			return fmt.Errorf("%s requires %s, but %s pins %s", displayCompatFile(modFile, workDir), modVer, ConfigFileName, pinnedVer)
		}
	}
	return nil
}

func resolveStartDir(workDir, entryPoint string) string {
	base := workDir
	if base == "" {
		base, _ = os.Getwd()
	}
	if entryPoint == "" || entryPoint == "." {
		return base
	}
	candidate := entryPoint
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(base, candidate)
	}
	if info, err := os.Stat(candidate); err == nil {
		if info.IsDir() {
			return candidate
		}
		return filepath.Dir(candidate)
	}
	return base
}

func displayCompatFile(filePath, workDir string) string {
	base := workDir
	if base == "" {
		base, _ = os.Getwd()
	}
	if rel, err := filepath.Rel(base, filePath); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(filePath)
}

func findGoWorkInfo(startDir string) (path string, goVer string) {
	gowork := os.Getenv("GOWORK")
	if strings.EqualFold(strings.TrimSpace(gowork), "off") {
		return "", ""
	}
	if gowork != "" && filepath.IsAbs(gowork) {
		if _, err := os.Stat(gowork); err == nil {
			return gowork, readGoDirectiveVersion(gowork)
		}
		return "", ""
	}
	found := walkUpForFile(startDir, "go.work")
	if found == "" {
		return "", ""
	}
	return found, readGoDirectiveVersion(found)
}

func findGoModInfo(startDir string) (path string, goVer string) {
	found := walkUpForFile(startDir, "go.mod")
	if found == "" {
		return "", ""
	}
	return found, readGoDirectiveVersion(found)
}

func walkUpForFile(startDir, filename string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}
	for {
		candidate := filepath.Join(dir, filename)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// readGoDirectiveVersion extracts the top-level "go <version>" directive from go.mod or go.work
// and returns it in "goX.Y[.Z]" form.
func readGoDirectiveVersion(filePath string) string {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}
	for _, rawLine := range strings.Split(string(data), "\n") {
		line, _, _ := strings.Cut(rawLine, "//")
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "go" {
			v := "go" + strings.TrimPrefix(fields[1], "go")
			if version.IsValid(v) {
				return v
			}
		}
	}
	return ""
}

// GetCraftHome returns the ~/.craft directory
func GetCraftHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = os.TempDir()
	}
	return filepath.Join(home, string(CraftHomeDir))
}

// DownloadTracker wraps io.Writer to update a pterm.Progressbar
type DownloadTracker struct {
	io.Writer
	Total    int64
	Current  int64
	Progress *pterm.ProgressbarPrinter
}

func (dt *DownloadTracker) Write(p []byte) (int, error) {
	n, err := dt.Writer.Write(p)
	dt.Current += int64(n)
	if dt.Progress != nil {
		dt.Progress.Add(n)
	}
	return n, err
}

// GetToolchainDir returns ~/.craft/toolchains
func GetToolchainDir() string {
	return filepath.Join(GetCraftHome(), string(CraftToolchainsDir))
}

// GetToolchainCacheDir returns ~/.craft/cache/archives
func GetToolchainCacheDir() string {
	return filepath.Join(GetCraftHome(), string(CraftCacheDir), "archives")
}

// InstallToolchain downloads, verifies (SHA-256 + isolated 'go version'), and atomically
// installs a pinned Go toolchain into ~/.craft/toolchains/<goVer>.
func InstallToolchain(rawVersion string, noCache bool) error {
	goVer, err := NormalizeToolchainVersion(rawVersion)
	if err != nil {
		return err
	}
	if goVer == "" {
		return fmt.Errorf("toolchain version cannot be empty")
	}

	targetDir := filepath.Join(GetToolchainDir(), goVer)
	if isToolchainInstalled(targetDir) {
		fmt.Fprintf(stderrWriter, "Toolchain %s is already installed.\n", goVer)
		return nil
	}

	if err := os.MkdirAll(GetToolchainDir(), 0755); err != nil {
		return fmt.Errorf("failed to create toolchain directory: %w", err)
	}

	unlock, err := acquireToolchainLock(goVer)
	if err != nil {
		return err
	}
	defer unlock()

	// Double-check after acquiring lock in case another process/goroutine just installed it.
	if isToolchainInstalled(targetDir) {
		return nil
	}

	osName := runtime.GOOS
	archName := runtime.GOARCH
	ext := ".tar.gz"
	if osName == string(OSWindows) {
		ext = ".zip"
	}

	fileName := fmt.Sprintf("%s.%s-%s%s", goVer, osName, archName, ext)
	downloadURL := fmt.Sprintf("%s%s", goDevDLURL, fileName)

	expectedSHA256, err := fetchReleaseFileSHA256(goVer, fileName)
	if err != nil {
		return err
	}

	fmt.Fprintf(stderrWriter, "Installing toolchain %s...\n", goVer)

	// Stage extraction on the same filesystem so final os.Rename is atomic.
	stageDir, err := os.MkdirTemp(GetToolchainDir(), fmt.Sprintf(".tmp-%s-%d-", goVer, os.Getpid()))
	if err != nil {
		return fmt.Errorf("failed to create staging directory: %w", err)
	}
	defer os.RemoveAll(stageDir)

	var archivePath string
	var usingCache bool

	if !noCache {
		if err := os.MkdirAll(GetToolchainCacheDir(), 0755); err != nil {
			return fmt.Errorf("failed to create cache directory: %w", err)
		}
		archivePath = filepath.Join(GetToolchainCacheDir(), fileName)
		if _, err := os.Stat(archivePath); err == nil {
			if err := verifyFileSHA256(archivePath, expectedSHA256); err == nil {
				usingCache = true
			} else {
				fmt.Fprintf(stderrWriter, "warning: cached archive %s failed checksum verification; re-downloading\n", fileName)
				_ = os.Remove(archivePath)
			}
		}
	} else {
		archivePath = filepath.Join(stageDir, fileName)
	}

	if !usingCache {
		if err := downloadToolchainArchive(downloadURL, archivePath, fileName, expectedSHA256); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(stderrWriter, "Using verified cached archive %s\n", fileName)
	}

	extractDir := filepath.Join(stageDir, "extracted")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return fmt.Errorf("failed to prepare extract directory: %w", err)
	}

	var extractSpin *pterm.SpinnerPrinter
	if !isTestEnv && isWriterTTY(stderrWriter) {
		extractSpin, _ = pterm.DefaultSpinner.WithWriter(stderrWriter).Start("Extracting " + fileName + "...")
	}

	var extractErr error
	if ext == ".zip" {
		extractErr = extractZip(archivePath, extractDir, true)
	} else {
		extractErr = extractTarGz(archivePath, extractDir, true)
	}
	if extractErr != nil {
		if extractSpin != nil {
			extractSpin.Fail("Extraction failed")
		}
		if usingCache {
			_ = os.Remove(archivePath)
		}
		return fmt.Errorf("failed to extract %s: %w", fileName, extractErr)
	}
	if extractSpin != nil {
		extractSpin.Stop()
	}

	if err := verifyToolchainBinary(extractDir, goVer); err != nil {
		return fmt.Errorf("toolchain verification failed for %s: %w", goVer, err)
	}

	markerPath := filepath.Join(extractDir, toolchainMarkerFile)
	if err := os.WriteFile(markerPath, []byte(goVer+"\n"), 0644); err != nil {
		return fmt.Errorf("failed to write toolchain marker: %w", err)
	}

	// Remove any leftover unverified directory before the atomic move.
	if _, err := os.Stat(targetDir); err == nil && !isToolchainInstalled(targetDir) {
		if err := os.RemoveAll(targetDir); err != nil {
			return fmt.Errorf("failed to clean incomplete toolchain directory: %w", err)
		}
	}

	if err := os.Rename(extractDir, targetDir); err != nil {
		return fmt.Errorf("failed to finalize toolchain directory: %w", err)
	}

	fmt.Fprintf(stderrWriter, "Installed %s to %s\n", goVer, targetDir)
	return nil
}

func downloadToolchainArchive(downloadURL, archivePath, fileName, expectedSHA256 string) error {
	resp, err := dlHTTPClient.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("failed to download %s: %w", fileName, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download %s: HTTP %d", fileName, resp.StatusCode)
	}

	// Keep temp archive in the same directory as archivePath so rename is same-FS atomic.
	tmpFile, err := os.CreateTemp(filepath.Dir(archivePath), ".dl-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to create temporary archive file: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
	}

	hasher := sha256.New()
	writer := io.MultiWriter(tmpFile, hasher)

	var copyErr error
	if resp.ContentLength > 0 && !isTestEnv && isWriterTTY(stderrWriter) {
		pb, _ := pterm.DefaultProgressbar.
			WithWriter(stderrWriter).
			WithTotal(int(resp.ContentLength)).
			WithTitle(fmt.Sprintf("Downloading %s", fileName)).
			Start()
		tracker := &DownloadTracker{Writer: writer, Total: resp.ContentLength, Progress: pb}
		_, copyErr = io.Copy(tracker, resp.Body)
		if pb != nil {
			_, _ = pb.Stop()
		}
	} else {
		_, copyErr = io.Copy(writer, resp.Body)
	}

	if copyErr != nil {
		cleanupTmp()
		return fmt.Errorf("failed to download %s: %w", fileName, copyErr)
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to close temporary archive: %w", err)
	}

	actualSHA256 := hex.EncodeToString(hasher.Sum(nil))
	wantSHA256 := strings.ToLower(strings.TrimSpace(expectedSHA256))
	if actualSHA256 != wantSHA256 {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("sha256 mismatch for %s: expected %s, got %s", fileName, wantSHA256, actualSHA256)
	}

	if err := os.Rename(tmpPath, archivePath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to finalize archive %s: %w", fileName, err)
	}
	return nil
}

func verifyFileSHA256(filePath, expectedHex string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	want := strings.ToLower(strings.TrimSpace(expectedHex))
	if want == "" || got != want {
		return fmt.Errorf("sha256 mismatch for %s: expected %s, got %s", filepath.Base(filePath), want, got)
	}
	return nil
}

// runGoVersionIsolated invokes '<goBin> version' inside a fresh empty temporary directory
// with GOTOOLCHAIN=local so no workspace go.mod/go.work can alter the reported version.
func runGoVersionIsolated(goBin string, env []string) (string, error) {
	emptyDir, err := os.MkdirTemp("", "craft-goversion-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(emptyDir)

	cmd := exec.Command(goBin, "version")
	cmd.Dir = emptyDir
	if env == nil {
		env = os.Environ()
	}
	cmd.Env = setEnv(env, "GOTOOLCHAIN=local")

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s version failed: %w (%s)", goBin, err, strings.TrimSpace(string(out)))
	}
	fields := strings.Fields(string(out))
	if len(fields) < 3 || fields[0] != "go" || fields[1] != "version" {
		return "", fmt.Errorf("unexpected 'go version' output: %q", strings.TrimSpace(string(out)))
	}
	return fields[2], nil
}

// verifyToolchainBinary executes the extracted Go binary in an empty temp dir with
// GOTOOLCHAIN=local and confirms it reports expectedGoVer.
func verifyToolchainBinary(toolchainDir, expectedGoVer string) error {
	tc := BuildToolchainEnvForDir(toolchainDir, os.Environ())
	gotVer, err := runGoVersionIsolated(tc.GoBinary, tc.Env)
	if err != nil {
		return err
	}
	if gotVer != expectedGoVer {
		return fmt.Errorf("version mismatch: expected %s, got %s", expectedGoVer, gotVer)
	}
	return nil
}

func RemoveToolchain(rawVersion string) error {
	goVer, err := NormalizeToolchainVersion(rawVersion)
	if err != nil {
		return err
	}
	if goVer == "" {
		return fmt.Errorf("toolchain version cannot be empty")
	}

	unlock, err := acquireToolchainLock(goVer)
	if err != nil {
		return err
	}
	defer unlock()

	targetDir := filepath.Join(GetToolchainDir(), goVer)
	if _, err := os.Stat(targetDir); os.IsNotExist(err) {
		return fmt.Errorf("toolchain %s is not installed", goVer)
	}

	if err := os.RemoveAll(targetDir); err != nil {
		return fmt.Errorf("failed to remove toolchain %s: %w", goVer, err)
	}

	if normCfg, _ := NormalizeToolchainVersion(AppConfig.Toolchain); normCfg == goVer {
		_ = UpdateToolchainInConfig("")
		fmt.Fprintln(stderrWriter, "Active toolchain reset to system default.")
	}

	fmt.Fprintf(stderrWriter, "Removed toolchain %s.\n", goVer)
	return nil
}

func CleanToolchainCache(version string) error {
	cacheDir := GetToolchainCacheDir()
	version = strings.TrimSpace(version)

	if version == "" {
		if err := os.RemoveAll(cacheDir); err != nil {
			return fmt.Errorf("failed to clean toolchain cache: %w", err)
		}
		fmt.Fprintln(stderrWriter, "Cleared all cached toolchain archives.")
		return nil
	}

	goVer, err := NormalizeToolchainVersion(version)
	if err != nil {
		return err
	}
	ext := ".tar.gz"
	if runtime.GOOS == string(OSWindows) {
		ext = ".zip"
	}
	fileName := fmt.Sprintf("%s.%s-%s%s", goVer, runtime.GOOS, runtime.GOARCH, ext)
	archivePath := filepath.Join(cacheDir, fileName)

	if _, err := os.Stat(archivePath); os.IsNotExist(err) {
		fmt.Fprintf(stderrWriter, "No archive cache found for %s.\n", goVer)
		return nil
	}

	if err := os.Remove(archivePath); err != nil {
		return fmt.Errorf("failed to delete cache for %s: %w", goVer, err)
	}

	fmt.Fprintf(stderrWriter, "Cleared archive cache for %s.\n", goVer)
	return nil
}

type GoDevFile struct {
	Filename string `json:"filename"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Version  string `json:"version"`
	SHA256   string `json:"sha256"`
	Kind     string `json:"kind"`
}

type GoDevRelease struct {
	Version string      `json:"version"`
	Stable  bool        `json:"stable"`
	Files   []GoDevFile `json:"files"`
}

func FetchRemoteToolchains() ([]GoDevRelease, error) {
	cachePath := filepath.Join(GetCraftHome(), string(CraftCacheDir), RemoteVersionsCacheFile)

	// Check if cache exists and is less than TTL
	if stat, err := os.Stat(cachePath); err == nil {
		if time.Since(stat.ModTime()) < RemoteVersionsCacheTTL {
			data, err := os.ReadFile(cachePath)
			if err == nil {
				var releases []GoDevRelease
				if err := json.Unmarshal(data, &releases); err == nil && len(releases) > 0 {
					return releases, nil
				}
			}
		}
	}

	return fetchRemoteToolchainsFresh()
}

func fetchRemoteToolchainsFresh() ([]GoDevRelease, error) {
	resp, err := apiHTTPClient.Get(goDevAPIURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("http status: %d", resp.StatusCode)
	}

	var releases []GoDevRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, err
	}

	cachePath := filepath.Join(GetCraftHome(), string(CraftCacheDir), RemoteVersionsCacheFile)
	_ = os.MkdirAll(filepath.Dir(cachePath), 0755)
	if data, err := json.Marshal(&releases); err == nil {
		_ = os.WriteFile(cachePath, data, 0644)
	}

	return releases, nil
}

func findReleaseFileSHA256(releases []GoDevRelease, goVer, fileName string) string {
	for _, rel := range releases {
		if rel.Version != goVer {
			continue
		}
		for _, f := range rel.Files {
			if f.Filename == fileName && f.SHA256 != "" {
				return f.SHA256
			}
		}
	}
	return ""
}

func fetchReleaseFileSHA256(goVer, fileName string) (string, error) {
	releases, err := FetchRemoteToolchains()
	if err == nil {
		if sum := findReleaseFileSHA256(releases, goVer, fileName); sum != "" {
			return sum, nil
		}
	}

	// Refresh metadata from go.dev in case the cached JSON predates this release or lacked file checksums.
	fresh, err := fetchRemoteToolchainsFresh()
	if err != nil {
		return "", fmt.Errorf("failed to fetch official checksums from go.dev: %w", err)
	}
	if sum := findReleaseFileSHA256(fresh, goVer, fileName); sum != "" {
		return sum, nil
	}
	return "", fmt.Errorf("official sha256 checksum not found for %s (%s)", fileName, goVer)
}

// detectSystemGo inspects the first 'go' binary on PATH inside an empty temp dir with
// GOTOOLCHAIN=local so no workspace go.mod affects the detected version or GOROOT.
func detectSystemGo() (goPath, goVer, goRoot string) {
	sysGoVerMu.Lock()
	defer sysGoVerMu.Unlock()

	if cachedSysGoLoaded {
		return cachedSysGoPath, cachedSysGoVer, cachedSysGoRoot
	}
	cachedSysGoLoaded = true

	bin, err := exec.LookPath("go")
	if err != nil {
		return "", "", ""
	}
	cachedSysGoPath = bin

	if ver, err := runGoVersionIsolated(bin, os.Environ()); err == nil {
		cachedSysGoVer = ver
	}
	emptyDir, err := os.MkdirTemp("", "craft-goroot-*")
	if err == nil {
		defer os.RemoveAll(emptyDir)
		cmd := exec.Command(bin, "env", "GOROOT")
		cmd.Dir = emptyDir
		cmd.Env = setEnv(os.Environ(), "GOTOOLCHAIN=local")
		if out, err := cmd.Output(); err == nil {
			cachedSysGoRoot = strings.TrimSpace(string(out))
		}
	}
	return cachedSysGoPath, cachedSysGoVer, cachedSysGoRoot
}

// stripGoExperiment removes trailing GOEXPERIMENT suffixes such as "-X:nodwarf5".
func stripGoExperiment(v string) string {
	base, _, _ := strings.Cut(v, "-")
	return base
}

func CheckSystemGoVersion(goVer string) (bool, error) {
	_, sysVer, _ := detectSystemGo()
	if sysVer == "" {
		return false, nil
	}
	return sysVer == goVer || stripGoExperiment(sysVer) == goVer, nil
}

func UseToolchain(rawVersion string) error {
	goVer, err := NormalizeToolchainVersion(rawVersion)
	if err != nil {
		return err
	}
	if goVer == "" {
		return fmt.Errorf("toolchain version cannot be empty")
	}

	targetDir := filepath.Join(GetToolchainDir(), goVer)
	if !isToolchainInstalled(targetDir) {
		isSys, _ := CheckSystemGoVersion(goVer)
		if isSys {
			fmt.Fprintf(stderrWriter, "System Go matches %s; using system toolchain.\n", goVer)
		} else {
			fmt.Fprintf(stderrWriter, "Toolchain %s not found locally; downloading...\n", goVer)
			if err := InstallToolchain(goVer, false); err != nil {
				return err
			}
		}
	}

	if err := UpdateToolchainInConfig(goVer); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Fprintf(stderrWriter, "Configured project toolchain: %s\n", goVer)
	return nil
}

// ResolveToolchain validates compatibility with go.work/go.mod in workDir, ensures the
// pinned toolchain is available, and returns the isolated Go binary path and environment.
func ResolveToolchain(workDir string) (ToolchainEnv, error) {
	if strings.TrimSpace(AppConfig.Toolchain) == "" {
		return ToolchainEnv{GoBinary: "go"}, nil
	}

	goVer, err := NormalizeToolchainVersion(AppConfig.Toolchain)
	if err != nil {
		return ToolchainEnv{}, err
	}

	if err := ValidateToolchainCompatibility(goVer, workDir, AppConfig.EntryPoint); err != nil {
		return ToolchainEnv{}, err
	}

	targetDir := filepath.Join(GetToolchainDir(), goVer)
	if isToolchainInstalled(targetDir) {
		return BuildToolchainEnvForDir(targetDir, os.Environ()), nil
	}

	if _, sysVer, sysRoot := detectSystemGo(); (sysVer == goVer || stripGoExperiment(sysVer) == goVer) && sysRoot != "" {
		return BuildToolchainEnvForDir(sysRoot, os.Environ()), nil
	}

	fmt.Fprintf(stderrWriter, "Toolchain %s is required but not installed; downloading...\n", goVer)
	if err := InstallToolchain(goVer, false); err != nil {
		return ToolchainEnv{}, fmt.Errorf("toolchain install failed: %w", err)
	}
	if !isToolchainInstalled(targetDir) {
		return ToolchainEnv{}, fmt.Errorf("toolchain %s is incomplete after install", goVer)
	}
	return BuildToolchainEnvForDir(targetDir, os.Environ()), nil
}

// GetToolchainEnvInDir returns the isolated environment variables resolved against workDir.
func GetToolchainEnvInDir(workDir string) ([]string, error) {
	tc, err := ResolveToolchain(workDir)
	if err != nil {
		return nil, err
	}
	return tc.Env, nil
}
