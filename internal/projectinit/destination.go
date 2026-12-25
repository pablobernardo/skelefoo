package projectinit

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func inspectDestination(input string) (string, bool, error) {
	if strings.TrimSpace(input) == "" || !utf8.ValidString(input) || strings.ContainsRune(input, 0) {
		return "", false, errors.New("expected a nonempty UTF-8 local path")
	}
	slashed := filepath.ToSlash(input)
	volume := filepath.VolumeName(slashed)
	path := slashed[len(volume):]
	if strings.HasPrefix(slashed, "//") || strings.ContainsAny(path, ":\\") ||
		((volume != "" || strings.HasPrefix(path, "/")) && !filepath.IsAbs(input)) {
		return "", false, errors.New("expected a local path without remote or ambiguous syntax")
	}
	for _, part := range strings.Split(path, "/") {
		if part == ".." {
			return "", false, errors.New("parent traversal is not supported")
		}
		if filepath.Separator == '\\' && part != "" && part != "." &&
			(!filepath.IsLocal(part) || strings.TrimRight(part, " .") != part) {
			return "", false, errors.New("ambiguous local path component")
		}
	}
	abs, err := filepath.Abs(input)
	if err != nil {
		return "", false, err
	}
	if !utf8.ValidString(abs) || strings.HasPrefix(filepath.ToSlash(abs), "//") {
		return "", false, errors.New("expected an absolute UTF-8 local path")
	}
	occupied, err := occupiedDestination(abs)
	return abs, occupied, err
}

// Check ancestors before looking up children, without traversing links.
func occupiedDestination(path string) (bool, error) {
	chain := []string{path}
	for parent := filepath.Dir(path); parent != chain[len(chain)-1]; parent = filepath.Dir(parent) {
		chain = append(chain, parent)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		entry := chain[i]
		info, err := os.Lstat(entry)
		switch {
		case errors.Is(err, os.ErrNotExist) && i < len(chain)-1:
			return false, nil
		case err != nil:
			return false, err
		case info.Mode()&os.ModeSymlink != 0:
			return false, fmt.Errorf("symbolic link is not supported: %q", entry)
		case i > 0 && !info.IsDir():
			return false, fmt.Errorf("not a directory: %q", entry)
		case i == 0 && info.Mode().IsRegular():
			return true, nil
		case !info.IsDir():
			return false, fmt.Errorf("not a regular file or directory: %q", entry)
		}
	}
	dir, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer dir.Close()
	_, err = dir.Readdirnames(1)
	if errors.Is(err, io.EOF) {
		return false, nil
	}
	return err == nil, err
}
