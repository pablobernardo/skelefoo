//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package audit_test

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pablobernardo/skelefoo/internal/audit"
	"golang.org/x/sys/unix"
)

func TestInventory(t *testing.T) {
	for _, tt := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{
			name: "empty directory",
			want: `{"facts":[{"id":"go.module","path":"go.mod","status":"absent"}]}`,
		},
		{
			name: "Go library without a CLI",
			files: map[string]string{
				"go.mod": `module "example.com/library" // module identity

go 1.24.2
`,
				"library.go":      "package library",
				"library_test.go": "package library",
			},
			want: `{"facts":[{"id":"go.module","path":"go.mod","status":"present","value":"example.com/library"},{"id":"go.version","path":"go.mod","status":"present","value":"1.24.2"},{"id":"tests.go_root","path":".","status":"present"}]}`,
		},
		{
			name: "generic project",
			files: map[string]string{
				"README.md":                   "not read",
				"docs/README.md":              "not read",
				"docs/engineering/guide.md":   "not read",
				"GOVERNANCE.md":               "not read",
				"AGENTS.md":                   "not read",
				"LICENSE":                     "not read",
				"LICENSE-TEMPLATES":           "not read",
				"THIRD_PARTY_NOTICES":         "not read",
				"NOTICE":                      "not read",
				"Makefile":                    "$(error must not execute)",
				"package.json":                "not read",
				"pyproject.toml":              "not read",
				"tests/example.py":            "not read",
				".github/workflows/build.yml": "not read",
				".gitlab-ci.yml":              "not read",
				"dist/archive":                "not read",
				".goreleaser.yaml":            "not read",
				".other/private/hidden.yml":   "outside the inventory",
			},
			want: `{"facts":[{"id":"agents.instructions","path":"AGENTS.md","status":"present"},{"id":"build.makefile","path":"Makefile","status":"present"},{"id":"build.node_manifest","path":"package.json","status":"present"},{"id":"build.python_project","path":"pyproject.toml","status":"present"},{"id":"ci.github_workflows","path":".github/workflows","status":"present"},{"id":"ci.gitlab","path":".gitlab-ci.yml","status":"present"},{"id":"distribution.dist","path":"dist","status":"present"},{"id":"distribution.goreleaser_yaml","path":".goreleaser.yaml","status":"present"},{"id":"docs.engineering","path":"docs/engineering","status":"present"},{"id":"docs.index","path":"docs/README.md","status":"present"},{"id":"docs.readme","path":"README.md","status":"present"},{"id":"go.module","path":"go.mod","status":"absent"},{"id":"governance.policy","path":"GOVERNANCE.md","status":"present"},{"id":"legal.license","path":"LICENSE","status":"present"},{"id":"legal.notice","path":"NOTICE","status":"present"},{"id":"legal.template_license","path":"LICENSE-TEMPLATES","status":"present"},{"id":"legal.third_party_notices","path":"THIRD_PARTY_NOTICES","status":"present"},{"id":"tests.directory","path":"tests","status":"present"}]}`,
		},
		{
			name: "Go command and internal package",
			files: map[string]string{
				"go.mod":                       "module localname\n",
				"cmd/tool/main_test.go":        "not read",
				"internal/pkg/policy_test.go":  "not read",
				"internal/pkg/deep/no_test.go": "outside the inventory",
			},
			want: `{"facts":[{"id":"go.module","path":"go.mod","status":"present","value":"localname"},{"id":"tests.go_cmd","path":"cmd","status":"present"},{"id":"tests.go_internal","path":"internal","status":"present"}]}`,
		},
		{
			name: "no evidence in unrecognized, hidden or deeper paths",
			files: map[string]string{
				".hidden_test.go":                "ignore hidden files",
				".github/workflows/nested/a.yml": "ignore nested workflow paths",
				".github/workflows/README.md":    "not a workflow",
				"internal/pkg/deep/no_test.go":   "outside the inventory",
				"random/random_test.go":          "outside the inventory",
			},
			want: `{"facts":[{"id":"go.module","path":"go.mod","status":"absent"}]}`,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := physicalTemp(t)
			for name, contents := range tt.files {
				fixture(t, root, name, contents)
			}
			before := snapshot(t, root)
			t.Chdir(root)
			for _, path := range []string{root, "."} {
				if got := inventory(t, path); got != tt.want {
					t.Errorf("got  %s\nwant %s", got, tt.want)
				}
			}
			if after := snapshot(t, root); !reflect.DeepEqual(after, before) {
				t.Fatal("inspection changed the fixture")
			}
		})
	}
}

func TestModuleEvidence(t *testing.T) {
	const prefix = `{"facts":[{"id":"go.module","path":"go.mod","status":"`
	for _, tt := range []struct {
		name, contents, want string
	}{
		{"malformed", "module \"private\x1b[31m\n", prefix + `unknown","value":"invalid go.mod"}]}`},
		{"missing module directive", "go 1.24\n", prefix + `unknown","value":"missing module directive"},{"id":"go.version","path":"go.mod","status":"present","value":"1.24"}]}`},
		{"unsafe module", `module "example.com/\x1b[31m"`, prefix + `unknown","value":"invalid module path"}]}`},
		{"unsafe absolute module", `module /private/project`, prefix + `unknown","value":"invalid module path"}]}`},
		{"size boundary", "module example.com/lib\n//" + strings.Repeat("x", 64*1024-len("module example.com/lib\n//")), prefix + `present","value":"example.com/lib"}]}`},
		{"oversized", "module example.com/lib\n//" + strings.Repeat("x", 64*1024-len("module example.com/lib\n//")+1), prefix + `unknown","value":"go.mod exceeds 64 KiB"}]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := physicalTemp(t)
			fixture(t, root, "go.mod", tt.contents)
			if got := inventory(t, root); got != tt.want {
				t.Fatalf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

func TestSearchOnlyParent(t *testing.T) {
	parent := physicalTemp(t)
	project := filepath.Join(parent, "project")
	makeDir(t, project)
	fixture(t, project, "README.md", "local")
	if err := os.Chmod(parent, 0o100); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(parent, 0o700)
	const want = `{"facts":[{"id":"docs.readme","path":"README.md","status":"present"},{"id":"go.module","path":"go.mod","status":"absent"}]}`
	if got := inventory(t, project); got != want {
		t.Fatalf("got %s; want %s", got, want)
	}
}

func TestUnusableRoot(t *testing.T) {
	root := physicalTemp(t)
	fixture(t, root, "file", "not a directory")
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(root, alias); err != nil {
		t.Fatal(err)
	}
	makeDir(t, filepath.Join(root, "child"))
	before := snapshot(t, root)
	for _, path := range []string{"", filepath.Join(root, "missing-private\x1b"), filepath.Join(root, "file"), alias, filepath.Join(alias, "child")} {
		report, err := audit.Inspect(path)
		if err == nil || err.Error() != "cannot inspect project directory" || len(report.Facts) != 0 {
			t.Errorf("Inspect(%q) = %#v, %v; want sanitized error and no facts", path, report, err)
		}
	}
	if after := snapshot(t, root); !reflect.DeepEqual(after, before) {
		t.Fatal("inspection changed the fixture")
	}
}

func TestPartialInventory(t *testing.T) {
	t.Run("symlinks are not evidence", func(t *testing.T) {
		root, outside := physicalTemp(t), physicalTemp(t)
		fixture(t, outside, "go.mod", "module example.com/outside\n")
		fixture(t, outside, "workflows/sneaky.yaml", "not read")
		fixture(t, root, "README.md", "present")
		fixture(t, root, "other.md", "not read")
		for name, target := range map[string]string{"go.mod": filepath.Join(outside, "go.mod"), ".github": outside, "GOVERNANCE.md": "other.md"} {
			if err := os.Symlink(target, filepath.Join(root, name)); err != nil {
				t.Fatal(err)
			}
		}
		before := snapshot(t, root)
		const want = `{"facts":[{"id":"ci.github_workflows","path":".github/workflows","status":"unknown","value":"symbolic link"},{"id":"docs.readme","path":"README.md","status":"present"},{"id":"go.module","path":"go.mod","status":"unknown","value":"symbolic link"},{"id":"governance.policy","path":"GOVERNANCE.md","status":"unknown","value":"symbolic link"}]}`
		if got := inventory(t, root); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
		if after := snapshot(t, root); !reflect.DeepEqual(after, before) {
			t.Fatal("inspection changed the fixture")
		}
	})
	t.Run("wrong entry types", func(t *testing.T) {
		root := physicalTemp(t)
		makeDir(t, filepath.Join(root, "go.mod"))
		fixture(t, root, "docs", "not a directory")
		const want = `{"facts":[{"id":"docs.engineering","path":"docs/engineering","status":"unknown","value":"expected directory"},{"id":"docs.index","path":"docs/README.md","status":"unknown","value":"expected directory"},{"id":"go.module","path":"go.mod","status":"unknown","value":"expected regular file"}]}`
		if got := inventory(t, root); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	})
	t.Run("entry limit omits nondeterministic subsets", func(t *testing.T) {
		root := physicalTemp(t)
		fixture(t, root, ".github/workflows/build.yml", "not read")
		for i := range 128 {
			fixture(t, root, fmt.Sprintf(".github/workflows/ignored-%d.txt", i), "not read")
		}
		const want = `{"facts":[{"id":"ci.github_workflows","path":".github/workflows","status":"unknown","value":"directory entry limit exceeded"},{"id":"go.module","path":"go.mod","status":"absent"}]}`
		if got := inventory(t, root); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	})
	t.Run("package limit omits nondeterministic subsets", func(t *testing.T) {
		root := physicalTemp(t)
		for i := range 17 {
			makeDir(t, filepath.Join(root, "internal", fmt.Sprintf("pkg%d", i)))
		}
		fixture(t, root, "internal/pkg0/example_test.go", "not read")
		const want = `{"facts":[{"id":"go.module","path":"go.mod","status":"absent"},{"id":"tests.go_internal","path":"internal","status":"unknown","value":"package directory limit exceeded"}]}`
		if got := inventory(t, root); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	})
	t.Run("special files", func(t *testing.T) {
		root := physicalTemp(t)
		for _, name := range []string{"go.mod", "README.md"} {
			if err := unix.Mkfifo(filepath.Join(root, name), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		const want = `{"facts":[{"id":"docs.readme","path":"README.md","status":"unknown","value":"expected regular file"},{"id":"go.module","path":"go.mod","status":"unknown","value":"expected regular file"}]}`
		if got := inventory(t, root); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
		report, err := audit.Inspect(filepath.Join(root, "go.mod"))
		if err == nil || err.Error() != "cannot inspect project directory" || len(report.Facts) != 0 {
			t.Fatalf("got %#v, %v; want sanitized root error and no facts", report, err)
		}
	})
	t.Run("unreadable paths", func(t *testing.T) {
		root := physicalTemp(t)
		fixture(t, root, "go.mod", "module example.com/unreadable\n")
		fixture(t, root, ".github/workflows/build.yml", "not read")
		unreadable(t, filepath.Join(root, "go.mod"), 0o600)
		unreadable(t, filepath.Join(root, ".github/workflows"), 0o700)
		const want = `{"facts":[{"id":"ci.github_workflows","path":".github/workflows","status":"unknown","value":"cannot inspect entry"},{"id":"go.module","path":"go.mod","status":"unknown","value":"cannot read go.mod"}]}`
		if got := inventory(t, root); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	})
	t.Run("unreadable root", func(t *testing.T) {
		root := physicalTemp(t)
		unreadable(t, root, 0o700)
		report, err := audit.Inspect(root)
		if err == nil || err.Error() != "cannot inspect project directory" || len(report.Facts) != 0 {
			t.Fatalf("got %#v, %v; want sanitized error and no facts", report, err)
		}
	})
}

func inventory(t *testing.T, root string) string {
	t.Helper()
	report, err := audit.Inspect(root)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func physicalTemp(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func makeDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T, root, name, contents string) {
	t.Helper()
	path := filepath.Join(root, name)
	makeDir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func unreadable(t *testing.T, path string, original fs.FileMode) {
	t.Helper()
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(path, original); err != nil {
			t.Error(err)
		}
	})
	if f, err := os.Open(path); err == nil {
		f.Close()
		t.Skip("current privileges bypass fixture permissions")
	} else if !os.IsPermission(err) {
		t.Fatal(err)
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	result := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		var content string
		switch {
		case d.Type().IsRegular():
			data, readErr := os.ReadFile(path)
			content, err = string(data), readErr
		case d.Type()&os.ModeSymlink != 0:
			content, err = os.Readlink(path)
		}
		result[path] = fmt.Sprintf("%v %v %s", info.Mode(), info.ModTime(), content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}
