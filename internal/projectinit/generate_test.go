package projectinit_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/pablobernardo/skelefoo/internal/projectinit"
)

func TestGenerateMatchesPreview(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("generation requires macOS ARM64")
	}
	in := fixture(t)
	root := filepath.Dir(filepath.Dir(in.Destination))
	var first []projectinit.File
	for _, existing := range []bool{false, true} {
		in.Destination = filepath.Join(root, fmt.Sprint(existing))
		if existing {
			if err := os.Mkdir(in.Destination, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		preview, err := projectinit.Preview(in)
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(preview)
		if err != nil || bytes.Contains(encoded, []byte(`"created"`)) {
			t.Fatalf("preview reports creations: %s (%v)", encoded, err)
		}
		if existing {
			checkEmpty(t, in.Destination)
			if result, err := projectinit.Generate(in); err == nil || len(result.Created) != 0 {
				t.Fatal("existing empty directory must not be used")
			}
			checkEmpty(t, in.Destination)
			in.Destination += "-new"
			preview.Destination = in.Destination
		} else if _, err := os.Lstat(in.Destination); !os.IsNotExist(err) {
			t.Fatalf("preview created destination: %v", err)
		}
		plan, err := projectinit.Generate(in)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]bool{".": true, "cmd": true, "cmd/example-tool": true, "docs": true, "docs/odd": true}
		files := make(map[string]projectinit.File)
		for _, file := range preview.Files {
			files[file.Path], want[file.Path] = file, true
		}
		for _, name := range plan.Created {
			if !want[name] {
				t.Fatalf("unexpected or repeated creation: %q", name)
			}
			want[name] = false
		}
		for name, missing := range want {
			if missing {
				t.Errorf("unreported creation: %q", name)
			}
		}
		if err := fs.WalkDir(os.DirFS(in.Destination), ".", func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if _, ok := want[path]; !ok {
				return fmt.Errorf("unexpected entry %s", path)
			}
			delete(want, path)
			if file, ok := files[path]; ok {
				data, err := fs.ReadFile(os.DirFS(in.Destination), path)
				if !entry.Type().IsRegular() || err != nil || !bytes.Equal(data, file.Content) || fmt.Sprintf("%x", sha256.Sum256(data)) != file.SHA256 {
					return fmt.Errorf("file %s differs from preview (%v)", path, err)
				}
			} else if !entry.IsDir() {
				return fmt.Errorf("expected directory %s", path)
			} else if info, err := entry.Info(); err != nil || info.Mode().Perm() != 0o700 {
				return fmt.Errorf("expected private directory %s: %v (%v)", path, info, err)
			}
			return nil
		}); err != nil || len(want) != 0 {
			t.Fatalf("inventory differs: %v (%v)", want, err)
		}
		plan.Created = nil
		if !reflect.DeepEqual(plan, preview) || existing && !reflect.DeepEqual(plan.Files, first) {
			t.Fatal("generation returned different contents or metadata than preview")
		}
		first = plan.Files
	}
}

func TestGenerateRejectsWithoutWriting(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("generation requires macOS ARM64")
	}
	for _, scenario := range []string{"occupied", "git", "file", "missing parent", "invalid path", "symlink", "ancestor symlink", "permission", "search only"} {
		t.Run(scenario, func(t *testing.T) {
			in := fixture(t)
			root := filepath.Dir(filepath.Dir(in.Destination))
			dest := filepath.Join(root, "project")
			in.Destination = dest
			keep := filepath.Join(root, "unrelated")
			var wantError string
			wantConflicts := false
			switch scenario {
			case "search only":
				if os.Geteuid() == 0 {
					t.Skip("permissions not enforced for root")
				}
				parent := filepath.Join(dest, "parent")
				if err := os.MkdirAll(parent, 0o700); err != nil {
					t.Fatal(err)
				}
				in.Destination = filepath.Join(parent, "project")
				if err := os.Chmod(dest, 0o100); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(dest, 0o700)
				if _, err := projectinit.Preview(in); err != nil {
					t.Fatal(err)
				}
				wantError = "permission denied"
			case "occupied", "git", "permission":
				if err := os.Mkdir(dest, 0o700); err != nil {
					t.Fatal(err)
				}
				if scenario == "permission" {
					if os.Geteuid() == 0 {
						t.Skip("permissions not enforced for root")
					}
					in.Destination = filepath.Join(dest, "child")
					if err := os.Chmod(dest, 0o500); err != nil {
						t.Fatal(err)
					}
					defer os.Chmod(dest, 0o700)
					wantError = "permission denied"
				} else {
					wantConflicts = true
					keep = filepath.Join(dest, map[string]string{"occupied": "README.md", "git": ".git"}[scenario])
				}
			case "file":
				keep, wantConflicts = dest, true
			case "missing parent":
				in.Destination, wantError = filepath.Join(dest, "child"), "parent"
			case "invalid path":
				in.Destination, wantError = dest+"/../child", "parent traversal is not supported"
			case "symlink", "ancestor symlink":
				if err := os.Symlink(root, dest); err != nil {
					t.Fatal(err)
				}
				wantError = "symbolic link"
				if scenario == "ancestor symlink" {
					in.Destination = filepath.Join(dest, "child")
				}
			}
			if err := os.WriteFile(keep, []byte("keep"), 0o600); err != nil {
				t.Fatal(err)
			}
			inventory := func() []string {
				var paths []string
				if err := fs.WalkDir(os.DirFS(root), ".", func(path string, _ fs.DirEntry, err error) error {
					paths = append(paths, path)
					if scenario == "search only" && path == "project" {
						return fs.SkipDir
					}
					return err
				}); err != nil {
					t.Fatal(err)
				}
				return paths
			}
			before := inventory()
			plan, err := projectinit.Generate(in)
			if scenario == "search only" {
				checkEmpty(t, filepath.Dir(in.Destination))
			}
			if wantConflicts {
				preview, previewErr := projectinit.Preview(in)
				if err != nil || previewErr != nil || !reflect.DeepEqual(plan, preview) || !reflect.DeepEqual(plan.Conflicts, []string{"Destination already exists: " + dest}) {
					t.Fatalf("want preview conflict, got %v (%v)", plan.Conflicts, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), wantError) || len(plan.Conflicts) != 0 {
				t.Fatalf("want %q error, got %v (%v)", wantError, plan.Conflicts, err)
			}
			if data, err := os.ReadFile(keep); err != nil || string(data) != "keep" || len(plan.Created) != 0 || !reflect.DeepEqual(before, inventory()) {
				t.Fatalf("rejection modified fixture: %q (%v), created %v", data, err, plan.Created)
			}
		})
	}
}

func TestGenerationUnsupportedPlatform(t *testing.T) {
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		t.Skip("generation is supported")
	}
	in := fixture(t)
	root := filepath.Dir(filepath.Dir(in.Destination))
	if plan, err := projectinit.Generate(in); err == nil || !strings.Contains(err.Error(), "not supported") || len(plan.Created) != 0 {
		t.Fatalf("want unsupported platform without creations: %v (%v)", plan.Created, err)
	}
	if runtime.GOOS == "windows" {
		in.Destination = filepath.Join(root, "missing", "invalid?")
		if plan, err := projectinit.Preview(in); err != nil || plan.Destination != in.Destination || len(plan.Conflicts) != 0 {
			t.Fatalf("preview must stop at missing parent: %v (%v)", plan.Destination, err)
		}
	}
	checkEmpty(t, root)
}
