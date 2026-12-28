//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package audit

import (
	"errors"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
	"golang.org/x/sys/unix"
)

const (
	maxModuleBytes  = 64 * 1024
	maxEntries      = 128
	maxPackageDirs  = 16
	readFlags       = unix.O_RDONLY | unix.O_NOFOLLOW | unix.O_NONBLOCK | unix.O_CLOEXEC
	missing         = "entry missing"
	cannotInspect   = "cannot inspect entry"
	moduleFileName  = "go.mod"
	workflowDirName = ".github/workflows"
)

// Inspect inventories the directory at path. An unusable root produces an
// error; an incomplete observation within a usable root is an unknown fact.
func Inspect(path string) (Report, error) {
	base, err := openProject(path)
	if err != nil {
		return Report{}, err
	}
	defer base.Close()

	var report Report
	for _, check := range []struct{ id, path string }{
		{"agents.instructions", "AGENTS.md"},
		{"build.makefile", "Makefile"},
		{"build.node_manifest", "package.json"},
		{"build.python_project", "pyproject.toml"},
		{"ci.gitlab", ".gitlab-ci.yml"},
		{"distribution.goreleaser_yaml", ".goreleaser.yaml"},
		{"distribution.goreleaser_yml", ".goreleaser.yml"},
		{"docs.index", "docs/README.md"},
		{"docs.readme", "README.md"},
		{"governance.policy", "GOVERNANCE.md"},
		{"legal.license", "LICENSE"},
		{"legal.notice", "NOTICE"},
		{"legal.template_license", "LICENSE-TEMPLATES"},
		{"legal.third_party_notices", "THIRD_PARTY_NOTICES"},
	} {
		report.record(check.id, check.path, fixedType(base, check.path, unix.S_IFREG))
	}
	for _, check := range []struct{ id, path string }{
		{"distribution.dist", "dist"},
		{"docs.engineering", "docs/engineering"},
		{"tests.directory", "tests"},
	} {
		report.record(check.id, check.path, fixedType(base, check.path, unix.S_IFDIR))
	}
	report.inspectModule(base)
	report.record("ci.github_workflows", workflowDirName, inspectWorkflows(base))
	report.record("tests.go_root", ".", inspectGoTests(base, false))
	for _, name := range []string{"cmd", "internal"} {
		dir, reason := openDirAt(base, name)
		if dir != nil {
			reason = inspectGoTests(dir, true)
			dir.Close()
		}
		report.record("tests.go_"+name, name, reason)
	}
	slices.SortFunc(report.Facts, func(a, b Fact) int { return strings.Compare(a.ID, b.ID) })
	return report, nil
}

func (r *Report) record(id, path, reason string) {
	fact := Fact{ID: id, Path: path, Status: "present"}
	switch reason {
	case missing:
		if id != "go.module" {
			return
		}
		fact.Status = "absent"
	case "":
	default:
		fact.Status, fact.Value = "unknown", reason
	}
	r.Facts = append(r.Facts, fact)
}

var errProjectDirectory = errors.New("cannot inspect project directory")

// Anchor relative paths directly at the working directory, not at a
// reconstructed PWD that might include symbolic links. Open every supplied
// component without following links, including the final directory.
func openProject(input string) (*os.File, error) {
	if strings.TrimSpace(input) == "" || strings.HasPrefix(input, "//") || slices.Contains(strings.Split(input, "/"), "..") {
		return nil, errProjectDirectory
	}
	start := "."
	if strings.HasPrefix(input, "/") {
		start = "/"
	}
	// Only the target needs listing permission. Use search descriptors
	// where supported. The pinned x/sys lacks Darwin's O_SEARCH.
	flags := readFlags | unix.O_DIRECTORY
	switch runtime.GOOS {
	case "darwin":
		flags |= 0x40000000 // O_EXEC | O_DIRECTORY = O_SEARCH (sys/fcntl.h)
	case "linux":
		flags |= 0x200000 // O_PATH
	}
	fd, err := unix.Open(start, flags, 0)
	if err != nil {
		return nil, errProjectDirectory
	}
	for component := range strings.SplitSeq(input, "/") {
		if component == "" || component == "." {
			continue
		}
		next, err := unix.Openat(fd, component, flags, 0)
		unix.Close(fd)
		if err != nil {
			return nil, errProjectDirectory
		}
		fd = next
	}
	readable, err := unix.Openat(fd, ".", readFlags|unix.O_DIRECTORY, 0)
	unix.Close(fd)
	if err != nil {
		return nil, errProjectDirectory
	}
	dir := os.NewFile(uintptr(readable), ".")
	return dir, nil
}

func statAt(parent *os.File, name string) (unix.Stat_t, string) {
	var st unix.Stat_t
	err := unix.Fstatat(int(parent.Fd()), name, &st, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return st, missing
	}
	if err != nil {
		return st, cannotInspect
	}
	if st.Mode&unix.S_IFMT == unix.S_IFLNK {
		return st, "symbolic link"
	}
	return st, ""
}

func expectType(st unix.Stat_t, reason string, want uint32) string {
	if reason != "" || uint32(st.Mode)&unix.S_IFMT == want {
		return reason
	}
	if want == unix.S_IFDIR {
		return "expected directory"
	}
	return "expected regular file"
}

func openDirAt(parent *os.File, name string) (*os.File, string) {
	st, reason := statAt(parent, name)
	if reason := expectType(st, reason, unix.S_IFDIR); reason != "" {
		return nil, reason
	}
	fd, err := unix.Openat(int(parent.Fd()), name, readFlags|unix.O_DIRECTORY, 0)
	if err != nil {
		return nil, cannotInspect
	}
	return os.NewFile(uintptr(fd), name), ""
}

func fixedType(base *os.File, path string, want uint32) string {
	parent := base
	name := path
	if dir, child, nested := strings.Cut(path, "/"); nested {
		var reason string
		parent, reason = openDirAt(base, dir)
		if parent == nil {
			return reason
		}
		defer parent.Close()
		name = child
	}
	st, reason := statAt(parent, name)
	return expectType(st, reason, want)
}

func boundedNames(dir *os.File) ([]string, string) {
	names, err := dir.Readdirnames(maxEntries + 1)
	if len(names) > maxEntries {
		return nil, "directory entry limit exceeded"
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, cannotInspect
	}
	// A partial observation has a stable reason even with multiple failures.
	slices.Sort(names)
	return names, ""
}

func inspectWorkflows(base *os.File) string {
	github, reason := openDirAt(base, ".github")
	if github == nil {
		return reason
	}
	defer github.Close()
	workflows, reason := openDirAt(github, "workflows")
	if workflows == nil {
		return reason
	}
	defer workflows.Close()
	names, reason := boundedNames(workflows)
	if reason != "" {
		return reason
	}
	return scanFiles(workflows, names, func(name string) bool {
		return !strings.HasPrefix(name, ".") && (strings.HasSuffix(name, ".yml") || strings.HasSuffix(name, ".yaml"))
	})
}

func scanFiles(dir *os.File, names []string, matches func(string) bool) string {
	result := missing
	for _, name := range names {
		if !matches(name) {
			continue
		}
		st, reason := statAt(dir, name)
		switch reason = expectType(st, reason, unix.S_IFREG); reason {
		case "":
			return ""
		case missing:
		default:
			result = reason
		}
	}
	return result
}

func inspectGoTests(dir *os.File, packages bool) string {
	names, reason := boundedNames(dir)
	if reason != "" {
		return reason
	}
	result := scanFiles(dir, names, func(name string) bool {
		return strings.HasSuffix(name, "_test.go") && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
	})
	if !packages || result == "" {
		return result
	}

	var children []string
	for _, name := range names {
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "vendor" {
			continue
		}
		st, reason := statAt(dir, name)
		if reason == "" && st.Mode&unix.S_IFMT == unix.S_IFDIR {
			children = append(children, name)
			if len(children) > maxPackageDirs {
				return "package directory limit exceeded"
			}
		} else if reason == cannotInspect {
			result = reason
		}
	}
	for _, name := range children {
		child, reason := openDirAt(dir, name)
		if child != nil {
			reason = inspectGoTests(child, false)
			child.Close()
		}
		if reason == "" {
			return ""
		}
		if reason != missing {
			result = reason
		}
	}
	return result
}

func (r *Report) inspectModule(base *os.File) {
	const id = "go.module"
	data, reason := moduleBytes(base)
	if reason != "" {
		r.record(id, moduleFileName, reason)
		return
	}
	parsed, err := modfile.Parse(moduleFileName, data, nil)
	if err != nil {
		r.record(id, moduleFileName, "invalid go.mod")
		return
	}
	switch {
	case parsed.Module == nil:
		r.record(id, moduleFileName, "missing module directive")
	case len(parsed.Module.Mod.Path) > 256 || module.CheckImportPath(parsed.Module.Mod.Path) != nil:
		// CheckImportPath restricts the rendered value to safe ASCII without
		// excluding the single-component names of local-only modules.
		r.record(id, moduleFileName, "invalid module path")
	default:
		r.Facts = append(r.Facts, Fact{ID: id, Path: moduleFileName, Status: "present", Value: parsed.Module.Mod.Path})
	}
	if parsed.Go != nil {
		if len(parsed.Go.Version) > 64 {
			r.record("go.version", moduleFileName, "Go version exceeds 64 bytes")
		} else {
			r.Facts = append(r.Facts, Fact{ID: "go.version", Path: moduleFileName, Status: "present", Value: parsed.Go.Version})
		}
	}
}

func moduleBytes(base *os.File) ([]byte, string) {
	const (
		unreadable = "cannot read go.mod"
		oversized  = "go.mod exceeds 64 KiB"
	)
	st, reason := statAt(base, moduleFileName)
	if reason := expectType(st, reason, unix.S_IFREG); reason != "" {
		return nil, reason
	}
	if st.Size > maxModuleBytes {
		return nil, oversized
	}
	fd, err := unix.Openat(int(base.Fd()), moduleFileName, readFlags, 0)
	if err != nil {
		return nil, unreadable
	}
	f := os.NewFile(uintptr(fd), moduleFileName)
	defer f.Close()
	var opened unix.Stat_t
	if err := unix.Fstat(fd, &opened); err != nil || opened.Mode&unix.S_IFMT != unix.S_IFREG || opened.Dev != st.Dev || opened.Ino != st.Ino {
		return nil, unreadable
	}
	if opened.Nlink != 1 {
		return nil, "expected one hard link"
	}
	data, err := io.ReadAll(io.LimitReader(f, maxModuleBytes+1))
	if err != nil {
		return nil, unreadable
	}
	if len(data) > maxModuleBytes {
		return nil, oversized
	}
	return data, ""
}
