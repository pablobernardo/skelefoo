package skills_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/pablobernardo/skelefoo/internal/skills"
)

const valid = "name: example\ndescription: An inert example.\n"

func physicalTemp(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func fixture(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func skill(t *testing.T, path, frontmatter string) string {
	t.Helper()
	fixture(t, filepath.Join(path, "SKILL.md"), "---\n"+frontmatter+"---\nInert Markdown; not YAML.\n")
	return path
}

func TestInspect(t *testing.T) {
	source := skill(t, filepath.Join(physicalTemp(t), "Workspace 日本語", "example"), valid+
		"compatibility: |\n  Needs an example runtime.\nlicense: MIT\nallowed-tools: Read\nmetadata: {version: '1', owner: example}\n")
	fixture(t, filepath.Join(source, "scripts", "nested", "hello.txt"), "inert script fixture")
	fixture(t, filepath.Join(source, "assets", "日本語 space.txt"), "inert resource")
	fixture(t, filepath.Join(source, "notes.txt"), "inert resource")
	got, err := skills.Inspect(source)
	if err != nil {
		t.Fatal(err)
	}
	want := skills.Report{
		Name: "example", Description: "An inert example.", Source: source, License: "MIT",
		Compatibility: "Needs an example runtime.\n", AllowedTools: "Read",
		Metadata: map[string]string{"version": "1", "owner": "example"},
		Files:    []string{"SKILL.md", "assets/日本語 space.txt", "notes.txt", "scripts/nested/hello.txt"},
		Scripts:  []string{"scripts/nested/hello.txt"}, Resources: []string{"assets/日本語 space.txt", "notes.txt"},
		Warnings: []string{"Structural inspection only; safety and compatibility are not verified."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Inspect = %+v, want %+v", got, want)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["allowed_tools"]) != `"Read"` || fields["destination"] != nil || fields["operations"] != nil {
		t.Fatalf("unexpected report JSON: %s", data)
	}
}

func TestInspectMetadata(t *testing.T) {
	longName := strings.Repeat("a", 64)
	for _, tc := range []struct{ label, folder, data, wantError string }{
		{"max lengths", longName, "name: " + longName + "\ndescription: " + strings.Repeat("日", 1024) + "\ncompatibility: " + strings.Repeat("日", 500) + "\n", ""},
		{"min lengths and CRLF", "a", "name: a\r\ndescription: x\r\ncompatibility: y\r\n", ""},
		{"absent name", "example", "description: Example\n", "name"},
		{"name length", longName + "a", "name: " + longName + "a\ndescription: Example\n", "name"},
		{"uppercase", "Example", "name: Example\ndescription: Example\n", "name"},
		{"bad hyphens", "a--b", "name: a--b\ndescription: Example\n", "name"},
		{"leading hyphen", "-ab", "name: -ab\ndescription: Example\n", "name"},
		{"trailing hyphen", "ab-", "name: ab-\ndescription: Example\n", "name"},
		{"parent mismatch", "other", valid, "directory name"},
		{"missing description", "example", "name: example\n", "description"},
		{"blank description", "example", "name: example\ndescription: ' '\n", "description"},
		{"description too long", "example", "name: example\ndescription: " + strings.Repeat("日", 1025) + "\n", "description"},
		{"description numeric", "example", "name: example\ndescription: 123\n", "description"},
		{"compatibility empty", "example", valid + "compatibility: ''\n", "compatibility"},
		{"compatibility too long", "example", valid + "compatibility: " + strings.Repeat("日", 501) + "\n", "compatibility"},
		{"license null", "example", valid + "license: null\n", "license"},
		{"allowed tools list", "example", valid + "allowed-tools: [Read]\n", "allowed-tools"},
		{"metadata list", "example", valid + "metadata: [a]\n", "metadata"},
		{"metadata numeric key", "example", valid + "metadata: {1: example}\n", "metadata"},
		{"metadata boolean", "example", valid + "metadata: {example: true}\n", "metadata"},
		{"duplicate field", "example", valid + "'name': other\n", "duplicate"},
		{"duplicate metadata", "example", valid + "metadata: {a: b, 'a': c}\n", "duplicate"},
		{"unsupported field", "example", valid + "unknown: example\n", "unsupported field"},
		{"alias", "example", "name: &string example\ndescription: *string\n", "description"},
		{"merge key", "example", valid + "metadata: {<<: {owner: example}}\n", "metadata"},
		{"malformed YAML", "example", valid + "metadata: [SYNTHETIC_RAW_VALUE\n", "invalid YAML"},
		{"content after document", "example", valid + "...\nthis must not be ignored\n", "invalid YAML"},
		{"oversized frontmatter", "example", valid + "#" + strings.Repeat("a", 1<<20) + "\n", "too large"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			path := skill(t, filepath.Join(physicalTemp(t), tc.folder), tc.data)
			got, err := skills.Inspect(path)
			if tc.wantError == "" {
				if err != nil || got.Name != tc.folder {
					t.Fatalf("Inspect = %+v, %v", got, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantError) || strings.Contains(err.Error(), "SYNTHETIC_RAW_VALUE") || !reflect.DeepEqual(got, skills.Report{}) {
				t.Fatalf("Inspect = %+v, %v; want empty report and safe %q error", got, err, tc.wantError)
			}
		})
	}
}

func TestInspectUnsafeSource(t *testing.T) {
	root := physicalTemp(t)
	source := skill(t, filepath.Join(root, "workspace", "example"), valid)
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(filepath.Dir(source), alias); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "missing-manifest")
	fixture(t, filepath.Join(missing, "skill.md"), "incorrectly spelled manifest")
	nested := skill(t, filepath.Join(root, "nested", "example"), valid)
	fixture(t, filepath.Join(nested, "extras", "SKILL.md"), "inert nested marker")
	linked := skill(t, filepath.Join(root, "linked", "example"), valid)
	if err := os.Symlink(filepath.Join(source, "SKILL.md"), filepath.Join(linked, "resource")); err != nil {
		t.Fatal(err)
	}
	manifestLink := filepath.Join(root, "manifest-link")
	fixture(t, filepath.Join(manifestLink, "notes.txt"), "inert notes")
	if err := os.Symlink(filepath.Join(source, "SKILL.md"), filepath.Join(manifestLink, "SKILL.md")); err != nil {
		t.Fatal(err)
	}
	bad := skill(t, filepath.Join(root, "bad", "example"), "description: []\n")
	if err := os.Symlink(source, filepath.Join(bad, "resource")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ label, path, wantError string }{
		{"blank path", "", "path"},
		{"URL", "https://example.invalid/skill", "local path"},
		{"SCP remote", "git@example.invalid:repo", "local path"},
		{"UNC", `\\server\share`, "local path"},
		{"parent traversal", filepath.Dir(source) + string(filepath.Separator) + ".." + string(filepath.Separator) + "workspace" + string(filepath.Separator) + "example", "parent traversal"},
		{"linked ancestor", filepath.Join(alias, "example"), "symbolic link"},
		{"missing exact manifest", missing, "SKILL.md"},
		{"nested manifest", nested, "nested SKILL.md"},
		{"linked resource", linked, "symbolic link"},
		{"linked manifest", manifestLink, "symbolic link"},
		{"manifest checked before resources", bad, "description"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			got, err := skills.Inspect(tc.path)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) || !reflect.DeepEqual(got, skills.Report{}) {
				t.Fatalf("Inspect = %+v, %v; want empty report and %q error", got, err, tc.wantError)
			}
		})
	}
}

func TestPreview(t *testing.T) {
	root := physicalTemp(t)
	source := skill(t, filepath.Join(root, "source", "example"), valid)
	fixture(t, filepath.Join(source, "scripts", "never-run.txt"), "inert script fixture")
	missing := filepath.Join(root, "Missing root 日本語", filepath.Base(root))
	got, err := skills.Preview(source, missing)
	destination := filepath.Join(missing, "example")
	wantOps := []string{"Create installation root: " + missing, "Create skill directory: " + destination, "Copy file: SKILL.md", "Copy file: scripts/never-run.txt"}
	if err != nil || got.Destination != destination || len(got.Conflicts) != 0 || !reflect.DeepEqual(got.Operations, wantOps) {
		t.Fatalf("Preview = %+v, %v; want destination %s and operations %v", got, err, destination, wantOps)
	}
	if _, err := os.Lstat(filepath.Dir(missing)); !os.IsNotExist(err) {
		t.Fatalf("Preview changed target ancestors: %v", err)
	}

	t.Run("existing installation root", func(t *testing.T) {
		target := filepath.Join(root, "install")
		if err := os.Mkdir(target, 0o755); err != nil {
			t.Fatal(err)
		}
		destination := filepath.Join(target, "example")
		got, err := skills.Preview(source, target)
		wantOps := []string{"Create skill directory: " + destination, "Copy file: SKILL.md", "Copy file: scripts/never-run.txt"}
		if err != nil || got.Destination != destination || len(got.Conflicts) != 0 || !reflect.DeepEqual(got.Operations, wantOps) {
			t.Fatalf("Preview = %+v, %v; want destination %s and operations %v", got, err, destination, wantOps)
		}
		if _, err := os.Lstat(destination); !os.IsNotExist(err) {
			t.Fatalf("Preview created the destination: %v", err)
		}
	})

	for _, kind := range []string{"file", "directory"} {
		t.Run(kind, func(t *testing.T) {
			target := filepath.Join(root, kind)
			destination := filepath.Join(target, "example")
			marker := destination
			if kind == "directory" {
				marker = filepath.Join(destination, "existing.txt")
			}
			fixture(t, marker, "protected content")
			got, err := skills.Preview(source, target)
			if err != nil || got.Destination != destination || !reflect.DeepEqual(got.Conflicts, []string{"Destination already exists: " + destination}) || len(got.Operations) != 0 {
				t.Fatalf("Preview conflict = %+v, %v", got, err)
			}
			data, err := os.ReadFile(marker)
			if err != nil || string(data) != "protected content" {
				t.Fatalf("Preview changed existing content: %q, %v", data, err)
			}
		})
	}
}

func TestPreviewUnsafeTarget(t *testing.T) {
	root := physicalTemp(t)
	source := skill(t, filepath.Join(root, "input", "example"), valid)
	link := filepath.Join(root, "link")
	if err := os.Symlink(filepath.Dir(source), link); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "install")
	fixture(t, filepath.Join(target, "not-dir"), "inert fixture")
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(target, "example")); err != nil {
		t.Fatal(err)
	}
	// The second source is beneath its unresolved installation destination.
	containingTarget := filepath.Join(root, "containing")
	insideDestination := skill(t, filepath.Join(containingTarget, "example", "sub", "example"), valid)
	for _, tc := range []struct{ label, source, target, wantError string }{
		{"same destination", source, filepath.Dir(source), "overlap"},
		{"missing target under source", source, filepath.Join(source, "missing"), "overlap"},
		{"destination contains source", insideDestination, containingTarget, "overlap"},
		{"linked target ancestor", source, filepath.Join(link, "missing"), "symbolic link"},
		{"linked destination", source, target, "symbolic link"},
		{"non-directory root", source, filepath.Join(target, "not-dir"), "not a directory"},
		{"remote target", source, "//server/share", "local path"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			got, err := skills.Preview(tc.source, tc.target)
			if err == nil || !strings.Contains(err.Error(), tc.wantError) || !reflect.DeepEqual(got, skills.Report{}) {
				t.Fatalf("Preview = %+v, %v; want empty report and %q error", got, err, tc.wantError)
			}
		})
	}
}
