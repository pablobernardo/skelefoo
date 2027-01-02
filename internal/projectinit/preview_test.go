package projectinit_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/pablobernardo/skelefoo/internal/projectinit"
)

func fixture(t *testing.T) projectinit.Input {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return projectinit.Input{Destination: filepath.Join(root, "new", "work tree"), Profile: "go-cli", Name: "Example Tool", ID: "sample2", Module: "example.test/tools/starter/v2"}
}

func TestPreview(t *testing.T) {
	in := fixture(t)
	plan, err := projectinit.Preview(in)
	if err != nil {
		t.Fatal(err)
	}
	want := projectinit.Plan{
		Destination: in.Destination, Profile: in.Profile, Name: in.Name, ID: in.ID, Module: in.Module,
		Executable: "example-tool", Prefix: "SAMPLE2", Template: "skelefoo/go-cli@1", Files: plan.Files,
	}
	again, err := projectinit.Preview(in)
	if err != nil || !reflect.DeepEqual(plan, again) || !reflect.DeepEqual(plan, want) {
		t.Fatalf("unexpected or unstable plan: %+v (%v)", plan, err)
	}
	paths := strings.Fields(".gitattributes .gitignore AGENTS.md GOVERNANCE.md README.md cmd/example-tool/main.go cmd/example-tool/main_test.go docs/design.md docs/odd/README.md docs/odd/SAMPLE2-000.md go.mod")
	if len(plan.Files) != len(paths) {
		t.Fatalf("got %d files, want %d", len(plan.Files), len(paths))
	}
	for i, file := range plan.Files {
		if strings.Contains(string(file.Content), "\r") {
			t.Errorf("%s contains a carriage return", file.Path)
		}
		if file.Path != paths[i] || len(file.Content) == 0 || file.SHA256 != fmt.Sprintf("%x", sha256.Sum256(file.Content)) {
			t.Fatalf("unexpected file %s at %d", file.Path, i)
		}
	}
	const attributes = "*.go text eol=lf\ngo.mod text eol=lf\ngo.sum text eol=lf\n"
	if got := string(plan.Files[0].Content); got != attributes {
		t.Errorf("unexpected .gitattributes: %q", got)
	}
	encoded, err := json.Marshal(plan)
	var decoded projectinit.Plan
	if err != nil || json.Unmarshal(encoded, &decoded) != nil || len(decoded.Files) != len(plan.Files) || strings.Contains(string(encoded), `"conflicts"`) {
		t.Fatalf("invalid JSON plan: %s (%v)", encoded, err)
	}
	for i := range plan.Files {
		decoded.Files[i].Content = plan.Files[i].Content
	}
	if !reflect.DeepEqual(plan, decoded) || strings.Contains(strings.ToLower(string(encoded)), `"content"`) {
		t.Fatalf("unexpected JSON projection: %s", encoded)
	}
	for _, key := range strings.Fields("destination profile name id module executable prefix template files path sha256") {
		if !strings.Contains(string(encoded), `"`+key+`":`) {
			t.Errorf("missing lowercase JSON key %s", key)
		}
	}
	checkEmpty(t, filepath.Dir(filepath.Dir(in.Destination)))

	t.Run("rendered starter", func(t *testing.T) {
		if testing.Short() {
			t.Skip("invokes Go")
		}
		// Go drops a trailing major version when it infers the binary name.
		for _, name := range []string{"V2", strings.Repeat("A", 128)} {
			in.Name = name
			plan, err := projectinit.Preview(in)
			if err != nil {
				t.Fatal(err)
			}
			root, state := t.TempDir(), t.TempDir()
			for _, file := range plan.Files {
				path := filepath.Join(root, filepath.FromSlash(file.Path))
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, file.Content, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			binary := plan.Executable
			if runtime.GOOS == "windows" {
				binary += ".exe"
			}
			build := []string{"build", "-o", binary, "./cmd/" + plan.Executable}
			readme, err := os.ReadFile(filepath.Join(root, "README.md"))
			if err != nil || !strings.Contains(string(readme), "go "+strings.Join(build, " ")) {
				t.Fatalf("starter README missing explicit build command: %v", err)
			}
			for _, args := range [][]string{{"test", "./..."}, build} {
				cmd := exec.Command("go", args...)
				cmd.Dir = root
				cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOWORK=off", "GOENV=off", "GOFLAGS=", "CGO_ENABLED=0", "HOME="+state, "USERPROFILE="+state, "XDG_CONFIG_HOME="+state, "GOPATH="+state, "GOCACHE="+filepath.Join(state, "cache"), "GOMODCACHE="+filepath.Join(state, "mod"))
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("go %v: %v\n%s", args, err, out)
				}
			}
			run := exec.Command(filepath.Join(root, binary))
			run.Dir = root
			if out, err := run.CombinedOutput(); err != nil || string(out) != name+"\n" {
				t.Fatalf("starter run: %v: %q", err, out)
			}
		}
	})
}

func TestRejectInvalidInputs(t *testing.T) {
	for field, values := range map[string][]string{
		"profile":     {"", "Go-CLI", "library"},
		"name":        {"", " Two", "Two  Words", "Two\nWords", "Two-Words", "Élan", "../tool", `A"B`, "NUL", "vendor", "testdata", "Cmd", "Docs", strings.Repeat("X", 129), strings.Repeat("X", 255), strings.Repeat("X", 256)},
		"id":          {"", "2tools", "Tools", "two-tools", "one/two", strings.Repeat("x", 249)},
		"module":      {"", "example.test", "example/starter", "https://example.test/a", "example.test//a", "example.test/..", "example.test/a/", "example.test/a;bad", "example.test/a~1", "example.test/NUL.txt", "example.test/a/v0", "example.test/a/v1", "example.test/a/v02", "example.test/a/v2.1", "gopkg.in/starter"},
		"destination": {"", "  ", "missing/../new", "https://example.test/a", "git@example.test:repo", "//host/share", "bad\xffpath", "bad\x00path"},
	} {
		for _, value := range values {
			t.Run(fmt.Sprintf("%s=%q", field, value), func(t *testing.T) {
				in := fixture(t)
				root := filepath.Dir(filepath.Dir(in.Destination))
				*map[string]*string{"profile": &in.Profile, "name": &in.Name, "id": &in.ID, "module": &in.Module, "destination": &in.Destination}[field] = value
				if plan, err := projectinit.Preview(in); err == nil || !strings.HasPrefix(err.Error(), field+":") || !reflect.DeepEqual(plan, projectinit.Plan{}) {
					t.Fatalf("want %s rejection without plan, got %d files (%v)", field, len(plan.Files), err)
				}
				checkEmpty(t, root)
			})
		}
	}
}

func TestExistingDestination(t *testing.T) {
	in := fixture(t)
	clear, err := projectinit.Preview(in)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(in.Destination, 0o700); err != nil {
		t.Fatal(err)
	}
	empty, err := projectinit.Preview(in)
	if err != nil || !reflect.DeepEqual(clear, empty) {
		t.Fatalf("empty destination changed plan: %v", err)
	}
	checkEmpty(t, in.Destination)
	file := filepath.Join(in.Destination, "existing")
	if err := os.WriteFile(file, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, destination := range []string{in.Destination, file} {
		in.Destination = destination
		want := clear
		want.Destination, want.Conflicts = destination, []string{"Destination already exists: " + destination}
		if plan, err := projectinit.Preview(in); err != nil || !reflect.DeepEqual(want, plan) {
			t.Fatalf("occupied destination: %+v (%v)", plan, err)
		}
	}
	link := filepath.Join(filepath.Dir(in.Destination), "link")
	if err := os.Symlink(filepath.Dir(file), link); err == nil {
		for _, path := range []string{link, filepath.Join(link, "missing")} {
			in.Destination = path
			if _, err := projectinit.Preview(in); err == nil || !strings.Contains(err.Error(), "symbolic link") {
				t.Errorf("want symbolic link rejection for %s: %v", path, err)
			}
		}
	} else if !os.IsPermission(err) {
		t.Fatal(err)
	}
	in.Destination = filepath.Join(file, "missing")
	if _, err := projectinit.Preview(in); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("want non-directory ancestor rejection: %v", err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "keep" {
		t.Fatalf("occupied file no longer intact: %q (%v)", data, err)
	}
}

func checkEmpty(t *testing.T, dir string) {
	t.Helper()
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatalf("want empty %s, got %v (%v)", dir, entries, err)
	}
}
