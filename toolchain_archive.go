package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// isWithinDir reports whether target is strictly inside baseDir (or equal to baseDir).
func isWithinDir(baseDir, target string) bool {
	cleanBase := filepath.Clean(baseDir)
	cleanTarget := filepath.Clean(target)
	if cleanTarget == cleanBase {
		return true
	}
	return strings.HasPrefix(cleanTarget, cleanBase+string(os.PathSeparator))
}

func hasWindowsDrivePrefix(p string) bool {
	return len(p) >= 2 && ((p[0] >= 'a' && p[0] <= 'z') || (p[0] >= 'A' && p[0] <= 'Z')) && p[1] == ':'
}

// safeExtractPath normalizes an archive entry path, optionally strips the leading "go/"
// root directory, and rejects traversal (".."), absolute paths, and Windows drive escapes.
func safeExtractPath(dest, entryName string, stripRoot bool) (target string, skip bool, err error) {
	slashPath := strings.ReplaceAll(entryName, "\\", "/")
	if strings.HasPrefix(slashPath, "/") || hasWindowsDrivePrefix(slashPath) {
		return "", false, fmt.Errorf("unsafe absolute archive path: %q", entryName)
	}
	for _, seg := range strings.Split(slashPath, "/") {
		if seg == ".." {
			return "", false, fmt.Errorf("unsafe path traversal in archive entry: %q", entryName)
		}
	}

	trimmed := strings.TrimPrefix(slashPath, "./")
	if stripRoot {
		if trimmed == "" || trimmed == "." || trimmed == "go" || trimmed == "go/" {
			return "", true, nil
		}
		trimmed = strings.TrimPrefix(trimmed, "go/")
	}
	if trimmed == "" || trimmed == "." {
		return "", true, nil
	}

	target = filepath.Clean(filepath.Join(dest, filepath.FromSlash(trimmed)))
	if !isWithinDir(dest, target) || target == filepath.Clean(dest) {
		return "", false, fmt.Errorf("archive entry escapes destination: %q", entryName)
	}
	return target, false, nil
}

// verifyNoParentSymlinkEscape ensures no existing parent component under dest is a symlink
// resolving outside dest.
func verifyNoParentSymlinkEscape(dest, target string) error {
	canonDest := canonicalPath(dest)
	rel, err := filepath.Rel(filepath.Clean(dest), filepath.Dir(target))
	if err != nil || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("target parent escapes destination: %q", target)
	}
	if rel == "." {
		return nil
	}
	curr := filepath.Clean(dest)
	for _, part := range strings.Split(rel, string(os.PathSeparator)) {
		curr = filepath.Join(curr, part)
		if info, err := os.Lstat(curr); err == nil && info.Mode()&os.ModeSymlink != 0 {
			resolved, err := filepath.EvalSymlinks(curr)
			if err != nil || !isWithinDir(canonDest, resolved) {
				return fmt.Errorf("symlink parent escapes destination: %q", curr)
			}
		}
	}
	return nil
}

// validateSymlinkTarget ensures a symlink at target pointing to linkname cannot escape dest,
// either directly or through chained symlinks.
func validateSymlinkTarget(dest, target, linkname string) error {
	slashLink := strings.ReplaceAll(linkname, "\\", "/")
	if strings.HasPrefix(slashLink, "/") || hasWindowsDrivePrefix(slashLink) {
		return fmt.Errorf("unsafe absolute symlink target: %q", linkname)
	}
	resolved := filepath.Clean(filepath.Join(filepath.Dir(target), filepath.FromSlash(slashLink)))
	if !isWithinDir(dest, resolved) {
		return fmt.Errorf("symlink %q escapes destination via %q", target, linkname)
	}
	// If the target or an ancestor already exists, verify symlink chain stays inside dest.
	canonDest := canonicalPath(dest)
	probe := resolved
	for {
		if _, err := os.Lstat(probe); err == nil {
			finalPath, err := filepath.EvalSymlinks(probe)
			if err != nil || !isWithinDir(canonDest, finalPath) {
				return fmt.Errorf("chained symlink %q escapes destination", linkname)
			}
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe || !isWithinDir(dest, parent) {
			break
		}
		probe = parent
	}
	return nil
}

// unzip extracts a zip archive into dest without stripping a root folder.
func unzip(src, dest string) error {
	return extractZip(src, dest, false)
}

func extractZip(src, dest string, stripRoot bool) error {
	r, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		fpath, skip, err := safeExtractPath(dest, f.Name, stripRoot)
		if err != nil {
			return err
		}
		if skip {
			continue
		}
		if err := verifyNoParentSymlinkEscape(dest, fpath); err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(fpath, 0755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(fpath), 0755); err != nil {
			return err
		}

		// Handle symlink entries in zip archives safely.
		if f.Mode()&os.ModeSymlink != 0 {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			linkBytes, readErr := io.ReadAll(io.LimitReader(rc, 4096))
			rc.Close()
			if readErr != nil {
				return readErr
			}
			linkname := string(linkBytes)
			if err := validateSymlinkTarget(dest, fpath, linkname); err != nil {
				return err
			}
			_ = os.Remove(fpath)
			if err := os.Symlink(linkname, fpath); err != nil {
				return err
			}
			continue
		}

		perm := f.Mode().Perm()
		if perm == 0 {
			perm = 0644
		}
		outFile, err := os.OpenFile(fpath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
		if err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			outFile.Close()
			return err
		}
		_, copyErr := io.Copy(outFile, rc)
		closeErr := outFile.Close()
		rc.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		if runtime.GOOS != string(OSWindows) {
			_ = os.Chmod(fpath, perm)
		}
	}
	return nil
}

// untar extracts a tar.gz archive into dest without stripping a root folder.
func untar(src, dest string) error {
	return extractTarGz(src, dest, false)
}

func extractTarGz(src, dest string, stripRoot bool) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gzr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gzr.Close()

	tr := tar.NewReader(gzr)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		target, skip, err := safeExtractPath(dest, header.Name, stripRoot)
		if err != nil {
			return err
		}
		if skip {
			continue
		}
		if err := verifyNoParentSymlinkEscape(dest, target); err != nil {
			return err
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			perm := header.FileInfo().Mode().Perm()
			if perm == 0 {
				perm = 0644
			}
			outFile, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(outFile, tr)
			closeErr := outFile.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			if runtime.GOOS != string(OSWindows) {
				_ = os.Chmod(target, perm)
			}
		case tar.TypeSymlink:
			if err := validateSymlinkTarget(dest, target, header.Linkname); err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Symlink(header.Linkname, target); err != nil {
				return err
			}
		case tar.TypeLink:
			linkTarget, linkSkip, err := safeExtractPath(dest, header.Linkname, stripRoot)
			if err != nil {
				return fmt.Errorf("unsafe hardlink target %q: %w", header.Linkname, err)
			}
			if linkSkip {
				return fmt.Errorf("unsafe hardlink target %q", header.Linkname)
			}
			if err := verifyNoParentSymlinkEscape(dest, linkTarget); err != nil {
				return err
			}
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Link(linkTarget, target); err != nil {
				return err
			}
		}
	}
	return nil
}
