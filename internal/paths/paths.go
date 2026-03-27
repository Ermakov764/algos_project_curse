// Package paths resolves repository-relative files and the Go module root (directory with go.mod).
package paths

import (
	"os"
	"path/filepath"
)

const walkMax = 8

// ModuleRoot returns the directory containing go.mod by walking up from cwd, or cwd if not found.
func ModuleRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	for i := 0; i < walkMax; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		par := filepath.Dir(dir)
		if par == dir {
			break
		}
		dir = par
	}
	wd, _ := os.Getwd()
	return wd
}

// ResolveExisting returns an absolute or existing relative path to relPath.
// If relPath is absolute, it is returned as-is.
// If the file exists relative to cwd, that path is returned.
// Otherwise walks parent directories (up to walkMax) and returns the first place where relPath exists as a file.
// If never found, returns relPath joined with original cwd (caller gets a clear open error).
func ResolveExisting(relPath string) string {
	if filepath.IsAbs(relPath) {
		return relPath
	}
	if st, err := os.Stat(relPath); err == nil && !st.IsDir() {
		return filepath.Clean(relPath)
	}
	dir, err := os.Getwd()
	if err != nil {
		return relPath
	}
	orig := dir
	for i := 0; i < walkMax; i++ {
		candidate := filepath.Clean(filepath.Join(dir, relPath))
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate
		}
		par := filepath.Dir(dir)
		if par == dir {
			break
		}
		dir = par
	}
	return filepath.Join(orig, relPath)
}
