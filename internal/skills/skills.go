// Package skills inspects and plans installation of local Agent Skills.
package skills

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

// Report describes a local skill and, for Preview, its proposed installation.
type Report struct {
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	Source        string            `json:"source"`
	License       string            `json:"license,omitempty"`
	Compatibility string            `json:"compatibility,omitempty"`
	AllowedTools  string            `json:"allowed_tools,omitempty"`
	Destination   string            `json:"destination,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	Files         []string          `json:"files"`
	Scripts       []string          `json:"scripts,omitempty"`
	Resources     []string          `json:"resources,omitempty"`
	Warnings      []string          `json:"warnings,omitempty"`
	Conflicts     []string          `json:"conflicts,omitempty"`
	Operations    []string          `json:"operations,omitempty"`
}

const manifestName = "SKILL.md"

// Inspect returns a read-only description of source. It does not certify
// safety or compatibility or guarantee stability under concurrent changes.
func Inspect(source string) (Report, error) {
	report, _, err := inspect(source)
	return report, err
}

func inspect(source string) (Report, []fs.FileInfo, error) {
	source, err := localPath(source)
	if err != nil {
		return Report{}, nil, fmt.Errorf("source: %w", err)
	}
	chain, _, err := directoryChain(source, false)
	if err != nil {
		return Report{}, nil, fmt.Errorf("source: %w", err)
	}

	rootEntries, err := os.ReadDir(source)
	if err != nil {
		return Report{}, nil, err
	}
	// Verify the exact name even on filesystems with case-insensitive lookups.
	if !slices.ContainsFunc(rootEntries, func(entry fs.DirEntry) bool { return entry.Name() == manifestName }) {
		return Report{}, nil, errors.New("source directory is missing SKILL.md")
	}
	manifest := filepath.Join(source, manifestName)
	info, err := os.Lstat(manifest)
	if err != nil {
		return Report{}, nil, err
	}
	if err := checkEntry(info, manifestName, false); err != nil {
		return Report{}, nil, err
	}
	report, err := readManifest(manifest, filepath.Base(source))
	if err != nil {
		return Report{}, nil, err
	}
	report.Source = source
	report.Warnings = []string{"Structural inspection only; safety and compatibility are not verified."}
	err = filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || path == source {
			return walkErr
		}
		if !utf8.ValidString(entry.Name()) {
			return errors.New("expected a UTF-8 file name")
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel != manifestName && strings.EqualFold(entry.Name(), manifestName) {
			return fmt.Errorf("nested SKILL.md or ambiguous manifest name: %q", rel)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if err := checkEntry(info, rel, rel != manifestName); err != nil {
			return err
		}
		if !info.IsDir() {
			report.Files = append(report.Files, rel)
		}
		return nil
	})
	if err != nil {
		return Report{}, nil, err
	}
	slices.Sort(report.Files)
	for _, file := range report.Files {
		switch {
		case file == manifestName:
		case strings.HasPrefix(file, "scripts/"):
			report.Scripts = append(report.Scripts, file)
		default:
			report.Resources = append(report.Resources, file)
		}
	}
	return report, chain, nil
}

// Preview describes a proposed installation under target without writing files.
// A regular file or directory at the destination is a conflict, not an error.
func Preview(source, target string) (Report, error) {
	report, sourceChain, err := inspect(source)
	if err != nil {
		return Report{}, err
	}
	target, err = localPath(target)
	if err != nil {
		return Report{}, fmt.Errorf("target: %w", err)
	}
	targetChain, targetExists, err := directoryChain(target, true)
	if err != nil {
		return Report{}, fmt.Errorf("target: %w", err)
	}
	if hasDirectory(targetChain, sourceChain[len(sourceChain)-1]) {
		return Report{}, errors.New("source and target overlap")
	}
	report.Destination = filepath.Join(target, report.Name)
	info, err := os.Lstat(report.Destination)
	switch {
	case err == nil:
		if err := checkEntry(info, report.Destination, true); err != nil {
			return Report{}, err
		}
		if info.IsDir() && hasDirectory(sourceChain, info) {
			return Report{}, errors.New("source and destination overlap")
		}
		report.Conflicts = []string{"Destination already exists: " + report.Destination}
		return report, nil
	case !errors.Is(err, fs.ErrNotExist):
		return Report{}, err
	}
	if !targetExists {
		report.Operations = append(report.Operations, "Create installation root: "+target)
	}
	report.Operations = append(report.Operations, "Create skill directory: "+report.Destination)
	for _, file := range report.Files {
		report.Operations = append(report.Operations, "Copy file: "+file)
	}
	return report, nil
}

func localPath(path string) (string, error) {
	if strings.TrimSpace(path) == "" || strings.ContainsRune(path, 0) {
		return "", errors.New("expected a nonempty local path")
	}
	slashed := filepath.ToSlash(path)
	volume := filepath.VolumeName(slashed)
	parts := strings.Split(slashed[len(volume):], "/")
	if strings.HasPrefix(slashed, "//") || strings.ContainsRune(slashed, '\\') || strings.ContainsRune(parts[0], ':') ||
		(volume != "" && !filepath.IsAbs(path)) || (strings.HasPrefix(slashed, "/") && !filepath.IsAbs(path)) {
		return "", errors.New("expected a local path without remote or ambiguous syntax")
	}
	for _, part := range parts {
		if part == ".." {
			return "", errors.New("parent traversal is not supported in a local path")
		}
		if filepath.Separator == '\\' && part != "" && part != "." &&
			(!filepath.IsLocal(part) || strings.TrimRight(part, " .") != part) {
			return "", errors.New("ambiguous local path component")
		}
	}
	return resolvedLocalPath(filepath.Abs(path))
}

// A relative path can inherit a UNC working directory on Windows.
func resolvedLocalPath(path string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	if !utf8.ValidString(path) {
		return "", errors.New("expected a UTF-8 path")
	}
	if strings.HasPrefix(filepath.ToSlash(path), "//") {
		return "", errors.New("expected a local path without remote or ambiguous syntax")
	}
	return path, nil
}

// Check ancestors before looking up children, rather than following them via
// Stat. If allowMissing is true, the returned chain stops at the last existing
// directory and complete is false. Directory identity also handles aliases
// on case-insensitive volumes.
func directoryChain(path string, allowMissing bool) (chain []fs.FileInfo, complete bool, err error) {
	paths := []string{path}
	for dir := filepath.Dir(path); dir != path; dir = filepath.Dir(path) {
		paths = append(paths, dir)
		path = dir
	}
	for i := len(paths) - 1; i >= 0; i-- {
		info, err := os.Lstat(paths[i])
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && allowMissing && len(chain) > 0 {
				return chain, false, nil
			}
			return nil, false, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return nil, false, fmt.Errorf("symbolic link is not supported: %q", paths[i])
		}
		if !info.IsDir() {
			return nil, false, fmt.Errorf("not a directory: %q", paths[i])
		}
		chain = append(chain, info)
	}
	return chain, true, nil
}

func hasDirectory(chain []fs.FileInfo, info fs.FileInfo) bool {
	return slices.ContainsFunc(chain, func(dir fs.FileInfo) bool { return os.SameFile(dir, info) })
}

func checkEntry(info fs.FileInfo, path string, allowDir bool) error {
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("symbolic link is not supported: %q", path)
	}
	if !info.Mode().IsRegular() && !(allowDir && info.IsDir()) {
		return fmt.Errorf("not a regular file: %q", path)
	}
	return nil
}
