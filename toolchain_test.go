package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// createMaliciousZip creates a zip file containing a file with a path traversal payload.
func createMaliciousZip(t *testing.T, targetPath string) string {
	zipPath := filepath.Join(t.TempDir(), "malicious.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	w := zip.NewWriter(f)

	// Malicious file name
	fWriter, err := w.Create("../../../../malicious_zip.txt")
	if err != nil {
		t.Fatal(err)
	}
	fWriter.Write([]byte("malicious content"))

	// Safe file name
	sWriter, err := w.Create("safe.txt")
	if err != nil {
		t.Fatal(err)
	}
	sWriter.Write([]byte("safe content"))

	w.Close()
	return zipPath
}

// createMaliciousTarGz creates a tar.gz file containing a file with a path traversal payload.
func createMaliciousTarGz(t *testing.T, targetPath string) string {
	tarPath := filepath.Join(t.TempDir(), "malicious.tar.gz")
	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	gzw := gzip.NewWriter(f)
	tw := tar.NewWriter(gzw)

	// Malicious file
	malContent := []byte("malicious content")
	err = tw.WriteHeader(&tar.Header{
		Name: "../../../../malicious_tar.txt",
		Mode: 0600,
		Size: int64(len(malContent)),
	})
	if err != nil {
		t.Fatal(err)
	}
	tw.Write(malContent)

	// Safe file
	safeContent := []byte("safe content")
	err = tw.WriteHeader(&tar.Header{
		Name: "safe.txt",
		Mode: 0600,
		Size: int64(len(safeContent)),
	})
	if err != nil {
		t.Fatal(err)
	}
	tw.Write(safeContent)

	tw.Close()
	gzw.Close()
	return tarPath
}

func TestUnzipZipSlip(t *testing.T) {
	tempDir := t.TempDir()
	extractDir := filepath.Join(tempDir, "extract")
	os.MkdirAll(extractDir, 0755)

	zipPath := createMaliciousZip(t, extractDir)

	err := unzip(zipPath, extractDir)
	if err == nil {
		t.Fatal("expected unzip to reject ZipSlip traversal entry, got nil")
	}

	maliciousPath := filepath.Join(extractDir, "../../../../malicious_zip.txt")
	if _, err := os.Stat(maliciousPath); err == nil {
		t.Errorf("ZipSlip vulnerability detected! File was extracted outside target directory.")
		os.Remove(maliciousPath)
	}
}

func TestUntarTarSlip(t *testing.T) {
	tempDir := t.TempDir()
	extractDir := filepath.Join(tempDir, "extract")
	os.MkdirAll(extractDir, 0755)

	tarPath := createMaliciousTarGz(t, extractDir)

	err := untar(tarPath, extractDir)
	if err == nil {
		t.Fatal("expected untar to reject TarSlip traversal entry, got nil")
	}

	maliciousPath := filepath.Join(extractDir, "../../../../malicious_tar.txt")
	if _, err := os.Stat(maliciousPath); err == nil {
		t.Errorf("TarSlip vulnerability detected! File was extracted outside target directory.")
		os.Remove(maliciousPath)
	}
}

func TestListRemoteToolchains_MockedAPI(t *testing.T) {
	// Mock JSON response matching go.dev/dl/ API structure
	mockJSON := `[
		{
			"version": "go1.22.1",
			"stable": true,
			"files": [{"filename": "go1.22.1.src.tar.gz"}]
		},
		{
			"version": "go1.22.0",
			"stable": true,
			"files": [{"filename": "go1.22.0.src.tar.gz"}]
		},
		{
			"version": "go1.23rc1",
			"stable": false,
			"files": [{"filename": "go1.23rc1.src.tar.gz"}]
		}
	]`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, mockJSON)
	}))
	defer ts.Close()

	// Backup original URLs and restore after test
	originalAPIURL := goDevAPIURL
	defer func() {
		goDevAPIURL = originalAPIURL
	}()

	// Override API URL with our mock server
	goDevAPIURL = ts.URL

	// Clear cache to bypass cache layer in test
	cachePath := filepath.Join(GetCraftHome(), string(CraftCacheDir), RemoteVersionsCacheFile)
	os.Remove(cachePath)
	defer os.Remove(cachePath)

	// We don't need to redirect stdout anymore because we are testing the headless fetcher.
	releases, err := FetchRemoteToolchains()
	if err != nil {
		t.Fatalf("FetchRemoteToolchains failed with mock data: %v", err)
	}

	if len(releases) == 0 {
		t.Fatal("Expected releases to be parsed, got none")
	}
	if releases[0].Version != "go1.22.1" {
		t.Errorf("Expected first version to be go1.22.1, got %v", releases[0].Version)
	}
}

func TestFetchRemoteToolchains_NoInternet(t *testing.T) {
	// Backup original URLs and restore after test
	originalAPIURL := goDevAPIURL
	defer func() { goDevAPIURL = originalAPIURL }()

	// Override API URL with a closed local port or invalid URL to simulate no internet
	goDevAPIURL = "http://127.0.0.1:0"

	// Clear cache to bypass cache layer in test
	cachePath := filepath.Join(GetCraftHome(), string(CraftCacheDir), RemoteVersionsCacheFile)
	os.Remove(cachePath)

	releases, err := FetchRemoteToolchains()
	if err == nil {
		t.Fatalf("FetchRemoteToolchains expected to fail with no internet, but succeeded. Releases: %v", releases)
	}
	if len(releases) != 0 {
		t.Errorf("Expected 0 releases on failure, got %v", len(releases))
	}
}

func TestCheckSystemGoVersion(t *testing.T) {
	// Let's assume the machine running the tests has Go installed,
	// but we'll check a fake version to ensure it returns false.
	fakeVersion := "go9.99.9"
	match, err := CheckSystemGoVersion(fakeVersion)
	if err != nil {
		t.Fatalf("CheckSystemGoVersion error: %v", err)
	}
	if match {
		t.Errorf("System should not match fake version %s", fakeVersion)
	}
}

func TestNormalizeToolchainVersion(t *testing.T) {
	valid := map[string]string{
		"":            "",
		"1.25.0":      "go1.25.0",
		"go1.25.0":    "go1.25.0",
		" 1.24.3 ":    "go1.24.3",
		"1.25rc1":     "go1.25rc1",
		"go1.25beta1": "go1.25beta1",
	}
	for in, want := range valid {
		got, err := NormalizeToolchainVersion(in)
		if err != nil {
			t.Errorf("NormalizeToolchainVersion(%q) unexpected error: %v", in, err)
		}
		if got != want {
			t.Errorf("NormalizeToolchainVersion(%q) = %q; want %q", in, got, want)
		}
	}

	// Missing patch versions must return explicit error with guidance.
	for _, missingPatch := range []string{"1.25", "go1.25"} {
		_, err := NormalizeToolchainVersion(missingPatch)
		if err == nil || !strings.Contains(err.Error(), "requires a patch version") {
			t.Errorf("NormalizeToolchainVersion(%q) expected patch-version error, got %v", missingPatch, err)
		}
	}

	for _, bad := range []string{"go", "not-a-version", "1.25.0.1"} {
		if _, err := NormalizeToolchainVersion(bad); err == nil {
			t.Errorf("NormalizeToolchainVersion(%q) expected error, got nil", bad)
		}
	}
}

func TestBuildToolchainEnvForDir(t *testing.T) {
	origStderr := stderrWriter
	var buf bytes.Buffer
	stderrWriter = &buf
	defer func() { stderrWriter = origStderr }()

	tcDir := filepath.Join(t.TempDir(), "go1.25.0")
	baseEnv := []string{
		"PATH=/usr/bin:/bin",
		"GOROOT=/old/goroot",
		"GOTOOLCHAIN=auto",
		"GOPATH=" + tcDir, // deliberate collision to trigger warning
	}

	tc := BuildToolchainEnvForDir(tcDir, baseEnv)

	if tc.GOROOT != filepath.Clean(tcDir) {
		t.Errorf("GOROOT = %q; want %q", tc.GOROOT, tcDir)
	}
	if got := envValue(tc.Env, "GOTOOLCHAIN"); got != "local" {
		t.Errorf("GOTOOLCHAIN = %q; want local", got)
	}
	if got := envValue(tc.Env, "GOROOT"); got != filepath.Clean(tcDir) {
		t.Errorf("env GOROOT = %q; want %q", got, tcDir)
	}
	wantBinDir := filepath.Join(tcDir, "bin")
	if gotPath := envValue(tc.Env, "PATH"); !strings.HasPrefix(gotPath, wantBinDir+string(os.PathListSeparator)) {
		t.Errorf("PATH = %q; expected prefix %q", gotPath, wantBinDir)
	}
	if tc.GoBinary != filepath.Join(wantBinDir, goBinaryName()) {
		t.Errorf("GoBinary = %q; want %q", tc.GoBinary, filepath.Join(wantBinDir, goBinaryName()))
	}
	if !strings.Contains(buf.String(), "warning: GOPATH") {
		t.Errorf("expected GOPATH == GOROOT warning on stderr, got: %q", buf.String())
	}
}

func TestValidateToolchainCompatibility(t *testing.T) {
	root := t.TempDir()
	subDir := filepath.Join(root, "services", "api")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Root go.mod is older (1.24.0), but nested entry_point go.mod requires 1.26.0.
	_ = os.WriteFile(filepath.Join(root, "go.mod"), []byte("module root\n\ngo 1.24.0\n"), 0644)
	_ = os.WriteFile(filepath.Join(subDir, "go.mod"), []byte("module api\n\ngo 1.26.0\n"), 0644)

	t.Setenv("GOWORK", "off")
	err := ValidateToolchainCompatibility("go1.25.0", root, "./services/api")
	if err == nil || !strings.Contains(err.Error(), "services/api/go.mod requires go1.26.0") {
		t.Fatalf("expected nested go.mod mismatch error, got: %v", err)
	}

	// Compatible pinned version passes.
	if err := ValidateToolchainCompatibility("go1.26.0", root, "./services/api"); err != nil {
		t.Fatalf("expected compatible go1.26.0 to pass, got: %v", err)
	}

	// go.work requiring 1.27.0 fails when GOWORK is enabled, passes when GOWORK=off.
	workPath := filepath.Join(root, "go.work")
	_ = os.WriteFile(workPath, []byte("go 1.27.0\n\nuse ./services/api\n"), 0644)

	t.Setenv("GOWORK", "")
	err = ValidateToolchainCompatibility("go1.26.0", root, "./services/api")
	if err == nil || !strings.Contains(err.Error(), "go.work requires go1.27.0") {
		t.Fatalf("expected go.work mismatch error, got: %v", err)
	}

	t.Setenv("GOWORK", "off")
	if err := ValidateToolchainCompatibility("go1.26.0", root, "./services/api"); err != nil {
		t.Fatalf("expected GOWORK=off to skip go.work, got: %v", err)
	}

	// Explicit absolute GOWORK path is honored.
	altWork := filepath.Join(t.TempDir(), "custom.work")
	_ = os.WriteFile(altWork, []byte("go 1.28.0\n"), 0644)
	t.Setenv("GOWORK", altWork)
	err = ValidateToolchainCompatibility("go1.26.0", root, "./services/api")
	if err == nil || !strings.Contains(err.Error(), "requires go1.28.0") {
		t.Fatalf("expected explicit GOWORK mismatch error, got: %v", err)
	}
}

func TestArchiveExtraction_AbsoluteAndSymlinkEscapes(t *testing.T) {
	t.Run("Absolute path rejected", func(t *testing.T) {
		tarPath := filepath.Join(t.TempDir(), "abs.tar.gz")
		writeTarEntries(t, tarPath, []tarEntry{
			{name: "/etc/evil.txt", body: "bad", mode: 0644, typeflag: tar.TypeReg},
		})
		if err := extractTarGz(tarPath, t.TempDir(), true); err == nil {
			t.Fatal("expected absolute path entry to be rejected")
		}
	})

	t.Run("Windows drive path rejected", func(t *testing.T) {
		tarPath := filepath.Join(t.TempDir(), "win.tar.gz")
		writeTarEntries(t, tarPath, []tarEntry{
			{name: `C:\evil.txt`, body: "bad", mode: 0644, typeflag: tar.TypeReg},
		})
		if err := extractTarGz(tarPath, t.TempDir(), true); err == nil {
			t.Fatal("expected Windows drive entry to be rejected")
		}
	})

	if runtime.GOOS != string(OSWindows) {
		t.Run("Direct symlink escape rejected", func(t *testing.T) {
			tarPath := filepath.Join(t.TempDir(), "sym.tar.gz")
			writeTarEntries(t, tarPath, []tarEntry{
				{name: "go/bin/escape", linkname: "../../../../etc/passwd", typeflag: tar.TypeSymlink},
			})
			if err := extractTarGz(tarPath, t.TempDir(), true); err == nil {
				t.Fatal("expected escaping symlink to be rejected")
			}
		})

		t.Run("Hardlink escape rejected", func(t *testing.T) {
			tarPath := filepath.Join(t.TempDir(), "hard.tar.gz")
			writeTarEntries(t, tarPath, []tarEntry{
				{name: "go/bin/link", linkname: "../../outside.txt", typeflag: tar.TypeLink},
			})
			if err := extractTarGz(tarPath, t.TempDir(), true); err == nil {
				t.Fatal("expected escaping hardlink to be rejected")
			}
		})

		t.Run("Strips go root and preserves +x permission", func(t *testing.T) {
			tarPath := filepath.Join(t.TempDir(), "valid.tar.gz")
			writeTarEntries(t, tarPath, []tarEntry{
				{name: "go/", typeflag: tar.TypeDir, mode: 0755},
				{name: "go/bin/go", body: "#!/bin/sh\necho hi\n", typeflag: tar.TypeReg, mode: 0755},
			})
			dest := t.TempDir()
			if err := extractTarGz(tarPath, dest, true); err != nil {
				t.Fatalf("extractTarGz failed: %v", err)
			}
			info, err := os.Stat(filepath.Join(dest, "bin", "go"))
			if err != nil {
				t.Fatalf("expected stripped bin/go to exist: %v", err)
			}
			if info.Mode().Perm()&0111 == 0 {
				t.Errorf("expected +x bit preserved, got mode %o", info.Mode().Perm())
			}
		})
	}
}

type tarEntry struct {
	name     string
	linkname string
	body     string
	mode     int64
	typeflag byte
}

func writeTarEntries(t *testing.T, tarPath string, entries []tarEntry) {
	t.Helper()
	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gzw := gzip.NewWriter(f)
	tw := tar.NewWriter(gzw)
	for _, e := range entries {
		hdr := &tar.Header{
			Name:     e.name,
			Linkname: e.linkname,
			Mode:     e.mode,
			Size:     int64(len(e.body)),
			Typeflag: e.typeflag,
		}
		if e.typeflag == tar.TypeDir || e.typeflag == tar.TypeSymlink || e.typeflag == tar.TypeLink {
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if e.typeflag == tar.TypeReg && len(e.body) > 0 {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestInstallToolchain_SHA256MismatchRejectsAndCleansTemp(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	ext := ".tar.gz"
	if runtime.GOOS == string(OSWindows) {
		ext = ".zip"
	}
	goVer := "go1.98.1"
	fileName := fmt.Sprintf("%s.%s-%s%s", goVer, runtime.GOOS, runtime.GOARCH, ext)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `[{"version":%q,"stable":true,"files":[{"filename":%q,"sha256":"0000000000000000000000000000000000000000000000000000000000000000"}]}]`, goVer, fileName)
			return
		}
		w.Write([]byte("tampered-archive-payload"))
	}))
	defer ts.Close()

	origAPI, origDL := goDevAPIURL, goDevDLURL
	goDevAPIURL = ts.URL + "/api"
	goDevDLURL = ts.URL + "/dl/"
	defer func() {
		goDevAPIURL, goDevDLURL = origAPI, origDL
	}()

	err := InstallToolchain("1.98.1", false)
	if err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected sha256 mismatch error, got: %v", err)
	}

	if _, err := os.Stat(filepath.Join(GetToolchainDir(), goVer)); !os.IsNotExist(err) {
		t.Fatal("target toolchain directory must not exist after sha256 mismatch")
	}

	// Ensure no temporary staging or download files remain.
	for _, dir := range []string{GetToolchainDir(), GetToolchainCacheDir()} {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".tmp-") || strings.HasPrefix(e.Name(), ".dl-") {
				t.Errorf("leftover temp file in %s: %s", dir, e.Name())
			}
		}
	}
}

func TestInstallToolchain_ConcurrentLockAndAtomicInstall(t *testing.T) {
	if runtime.GOOS == string(OSWindows) {
		t.Skip("shell mock binary test requires POSIX /bin/sh")
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	goVer := "go1.99.1"
	fileName := fmt.Sprintf("%s.%s-%s.tar.gz", goVer, runtime.GOOS, runtime.GOARCH)

	// Build a valid tar.gz containing a fake go/bin/go script returning expected version.
	archivePath := filepath.Join(t.TempDir(), fileName)
	script := fmt.Sprintf("#!/bin/sh\necho 'go version %s %s/%s'\n", goVer, runtime.GOOS, runtime.GOARCH)
	writeTarEntries(t, archivePath, []tarEntry{
		{name: "go/", typeflag: tar.TypeDir, mode: 0755},
		{name: "go/bin/", typeflag: tar.TypeDir, mode: 0755},
		{name: "go/bin/go", body: script, typeflag: tar.TypeReg, mode: 0755},
	})
	archiveBytes, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(archiveBytes)
	sumHex := hex.EncodeToString(sum[:])

	var dlCount atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `[{"version":%q,"stable":true,"files":[{"filename":%q,"sha256":%q}]}]`, goVer, fileName, sumHex)
			return
		}
		dlCount.Add(1)
		w.Write(archiveBytes)
	}))
	defer ts.Close()

	origAPI, origDL := goDevAPIURL, goDevDLURL
	goDevAPIURL = ts.URL + "/api"
	goDevDLURL = ts.URL + "/dl/"
	defer func() {
		goDevAPIURL, goDevDLURL = origAPI, origDL
	}()

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			errs[idx] = InstallToolchain("1.99.1", false)
		}(i)
	}
	wg.Wait()

	for i, e := range errs {
		if e != nil {
			t.Fatalf("concurrent install #%d failed: %v", i, e)
		}
	}
	if dlCount.Load() != 1 {
		t.Errorf("expected archive to be downloaded once due to lock + double-check, got %d", dlCount.Load())
	}

	targetDir := filepath.Join(GetToolchainDir(), goVer)
	if !isToolchainInstalled(targetDir) {
		t.Fatalf("expected verified toolchain at %s", targetDir)
	}
}

func TestVerifyToolchainBinary_IsolatedFromWorkspaceGoMod(t *testing.T) {
	if runtime.GOOS == string(OSWindows) {
		t.Skip("shell mock binary test requires POSIX /bin/sh")
	}

	// Create a workspace directory with a go.mod that would mislead 'go version' if cwd were used.
	wsDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(wsDir, "go.mod"), []byte("module bad\n\ngo 1.99.9\n"), 0644)

	origDir, _ := os.Getwd()
	_ = os.Chdir(wsDir)
	defer os.Chdir(origDir)

	tcDir := t.TempDir()
	binDir := filepath.Join(tcDir, "bin")
	_ = os.MkdirAll(binDir, 0755)
	// Script fails if go.mod exists in its working dir or if GOTOOLCHAIN != local.
	script := `#!/bin/sh
if [ -f go.mod ]; then
  echo "ERROR: ran inside workspace with go.mod" >&2
  exit 1
fi
if [ "$GOTOOLCHAIN" != "local" ]; then
  echo "ERROR: GOTOOLCHAIN=$GOTOOLCHAIN" >&2
  exit 1
fi
echo "go version go1.25.0 linux/amd64"
`
	_ = os.WriteFile(filepath.Join(binDir, "go"), []byte(script), 0755)

	if err := verifyToolchainBinary(tcDir, "go1.25.0"); err != nil {
		t.Fatalf("verifyToolchainBinary should run in empty temp dir with GOTOOLCHAIN=local, got: %v", err)
	}
	if err := verifyToolchainBinary(tcDir, "go1.24.0"); err == nil {
		t.Fatal("expected version mismatch error")
	}
}

func TestExecuteGlobalTask_UsesTargetProjectToolchain(t *testing.T) {
	if runtime.GOOS == string(OSWindows) {
		t.Skip("shell mock binary test requires POSIX /bin/sh")
	}

	home, _ := setupGlobalTest(t)

	// Install a verified mock toolchain go1.99.2 under ~/.craft/toolchains/go1.99.2.
	tcDir := filepath.Join(home, ".craft", "toolchains", "go1.99.2")
	_ = os.MkdirAll(filepath.Join(tcDir, "bin"), 0755)
	_ = os.WriteFile(filepath.Join(tcDir, "bin", "go"), []byte("#!/bin/sh\necho mock-go-1.99.2\n"), 0755)
	_ = os.WriteFile(filepath.Join(tcDir, toolchainMarkerFile), []byte("go1.99.2\n"), 0644)

	root := t.TempDir()
	targetDir := filepath.Join(root, "target")
	callerDir := filepath.Join(root, "caller")
	_ = os.MkdirAll(callerDir, 0755)

	// Caller has a DIFFERENT toolchain configured in its own .craft.yaml.
	makeCraftProject(t, callerDir, "name: caller\ntoolchain: go1.24.0\n")

	outFile := filepath.Join(root, "tc_out.txt")
	makeCraftProject(t, targetDir, `
name: target
toolchain: go1.99.2
commands:
  check-tc: "printf 'GOROOT=%s\nGOTOOLCHAIN=%s\nGOBIN=%s\n' \"$GOROOT\" \"$GOTOOLCHAIN\" \"$(go version)\" > `+outFile+`"
`)

	if err := SaveGlobalRegistry(GlobalRegistry{
		Version:  1,
		Projects: []GlobalProject{{Name: "target", Path: targetDir}},
	}); err != nil {
		t.Fatal(err)
	}

	_ = os.Chdir(callerDir)
	ConfigLoad() // caller's config is go1.24.0

	if err := ExecuteGlobalTask("target", "", []string{"check-tc"}); err != nil {
		t.Fatalf("ExecuteGlobalTask failed: %v", err)
	}

	raw, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("failed reading output: %v", err)
	}
	got := string(raw)
	for _, want := range []string{
		"GOROOT=" + tcDir,
		"GOTOOLCHAIN=local",
		"GOBIN=mock-go-1.99.2",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in output:\n%s", want, got)
		}
	}
}

func TestExecuteDoctorProcess_VersionMatrixAndWarnings(t *testing.T) {
	_, stderr := setupGlobalTest(t)

	projDir := makeCraftProject(t, filepath.Join(t.TempDir(), "docproj"), "name: docproj\ntoolchain: go1.24.0\n")
	_ = os.WriteFile(filepath.Join(projDir, "go.mod"), []byte("module docproj\n\ngo 1.26.0\n"), 0644)
	_ = os.Chdir(projDir)
	t.Setenv("GOWORK", "off")

	if err := ExecuteDoctorProcess(); err != nil {
		t.Fatalf("ExecuteDoctorProcess failed: %v", err)
	}

	out := stderr.String()
	for _, want := range []string{
		"System Go:",
		"Craft Toolchain:",
		"go.mod:",
		"go.work:",
		"off (GOWORK=off)",
		"GOTOOLCHAIN:",
		"GOROOT:",
		"GOPATH:",
		"go.mod requires go1.26.0, but .craft.yaml pins go1.24.0",
		"GODEBUG=toolchaintrace=1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected %q in doctor output:\n%s", want, out)
		}
	}
}

func TestRemoveToolchain_RejectsEmptyVersion(t *testing.T) {
	_, _ = setupGlobalTest(t)

	// Create a dummy installed toolchain that must NEVER be deleted by empty input.
	tcDir := filepath.Join(GetToolchainDir(), "go1.25.0")
	if err := os.MkdirAll(filepath.Join(tcDir, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tcDir, toolchainMarkerFile), []byte("go1.25.0\n"), 0644); err != nil {
		t.Fatal(err)
	}

	for _, bad := range []string{"", "   "} {
		if err := RemoveToolchain(bad); err == nil {
			t.Fatalf("RemoveToolchain(%q) succeeded, expected error", bad)
		}
	}

	if _, err := os.Stat(tcDir); err != nil {
		t.Fatalf("existing toolchain directory was removed on empty input: %v", err)
	}
}
