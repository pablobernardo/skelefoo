package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func testSkillCLI(t *testing.T, binary string) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	work := filepath.Join(root, "work")
	home := filepath.Join(root, "home")
	source := filepath.Join(root, "source café", "demo-skill")
	invalid := filepath.Join(root, "invalid")
	missing := filepath.Join(root, "missing")
	unsupported := filepath.Join(root, "unsupported")
	target := filepath.Join(root, "install café")
	occupied := filepath.Join(root, "occupied \u202e root")
	for _, dir := range []string{work, home, source, invalid, missing, unsupported, filepath.Join(occupied, "demo-skill"),
		filepath.Join(root, "config"), filepath.Join(root, "data"), filepath.Join(root, "state"), filepath.Join(root, "cache"), filepath.Join(root, "tmp")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	put := func(path, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const description = "Synthetic skill \u202e terminal text."
	const owner = "fixture \u202e owner"
	const resource = "references/Read me \u202e file.txt"
	put(filepath.Join(source, "SKILL.md"), "---\nname: demo-skill\ndescription: "+description+"\nlicense: MIT\ncompatibility: Declared example requirements\nallowed-tools: Example\nmetadata:\n  zeta: last\n  owner: "+owner+"\n---\nInert fixture documentation.\n")
	put(filepath.Join(source, "scripts", "check.sh"), "Inert fixture text, not executable code.\n")
	put(filepath.Join(source, filepath.FromSlash(resource)), "Example resource.\n")
	put(filepath.Join(invalid, "SKILL.md"), "---\nname: invalid\ndescription: Invalid metadata fixture.\nmetadata: not-a-map\n---\n")
	put(filepath.Join(unsupported, "SKILL.md"), "---\nname: unsupported\ndescription: Unsupported entry fixture.\n---\n")
	put(filepath.Join(occupied, "demo-skill", "sentinel"), "Do not replace or merge.\n")
	symlinkErr := os.Symlink(filepath.Join(source, "SKILL.md"), filepath.Join(unsupported, "linked.md"))
	ambiguous := missing + string(filepath.Separator) + ".." + string(filepath.Separator) + filepath.Join("source café", "demo-skill")

	run := func(t *testing.T, readOnlyStdout bool, args ...string) (int, string, string) {
		t.Helper()
		before := snapshotSkillFixture(t, root)
		cmd := exec.Command(binary, args...)
		cmd.Dir = work
		cmd.Env = []string{
			"HOME=" + home, "USERPROFILE=" + home,
			"XDG_CONFIG_HOME=" + filepath.Join(root, "config"), "APPDATA=" + filepath.Join(root, "config"),
			"XDG_DATA_HOME=" + filepath.Join(root, "data"), "XDG_STATE_HOME=" + filepath.Join(root, "state"),
			"XDG_CACHE_HOME=" + filepath.Join(root, "cache"), "LOCALAPPDATA=" + filepath.Join(root, "cache"),
			"TMPDIR=" + filepath.Join(root, "tmp"), "TEMP=" + filepath.Join(root, "tmp"), "TMP=" + filepath.Join(root, "tmp"),
			"GOTOOLCHAIN=local", "GOPROXY=off",
		}
		exit, stdout, stderr := invokeCLI(t, cmd, readOnlyStdout)
		if after := snapshotSkillFixture(t, root); !reflect.DeepEqual(before, after) {
			t.Errorf("CLI changed the isolated filesystem:\nbefore: %v\nafter: %v", before, after)
		}
		return exit, stdout, stderr
	}

	for _, tt := range []struct {
		name, command, id, message string
		args                       []string
	}{
		{"missing subcommand", "skills", "usage.invalid-argument", "Specify skills inspect or skills install.", []string{"skills"}},
		{"unknown subcommand", "skills", "usage.unknown-command", `Unknown command: "skills remove".`, []string{"skills", "remove"}},
		{"missing source", "skills.inspect", "usage.invalid-argument", "Specify a skill source.", []string{"skills", "inspect"}},
		{"no dry run", "skills.install", "usage.invalid-argument", "Specify --dry-run. Actual installation is unavailable.", []string{"skills", "install", missing, "--target", target}},
		{"help without dry run", "skills.install", "usage.invalid-argument", "Specify --dry-run. Actual installation is unavailable.", []string{"skills", "install", source, "--target", target, "--help"}},
		{"help without target", "skills.install", "usage.invalid-argument", "Specify --target <directory>.", []string{"skills", "install", source, "--dry-run", "--help"}},
		{"help without source", "skills.install", "usage.invalid-argument", "Specify a skill source.", []string{"skills", "install", "--target", target, "--dry-run", "--help"}},
		{"no target", "skills.install", "usage.invalid-argument", "Specify --target <directory>.", []string{"skills", "install", missing, "--dry-run"}},
		{"target without value", "skills.install", "usage.invalid-argument", "Missing value for --target. Expected an installation root directory.", []string{"skills", "install", missing, "--dry-run", "--target"}},
		{"repeated target", "skills.install", "usage.invalid-argument", "Specify --target only once.", []string{"skills", "install", source, "--target", target, "--target", occupied, "--dry-run"}},
		{"repeated dry run", "skills.install", "usage.invalid-argument", "Specify --dry-run only once.", []string{"skills", "install", source, "--dry-run", "--target", target, "--dry-run"}},
		{"repeated skill help", "skills.inspect", "usage.invalid-argument", "Specify --help only once.", []string{"--help", "skills", "inspect", "--help"}},
		{"extra operand despite help", "skills.inspect", "usage.invalid-argument", `Invalid argument: "other".`, []string{"skills", "inspect", source, "other", "--help"}},
		{"inspect rejects target", "skills.inspect", "usage.invalid-argument", `Invalid argument: "--target".`, []string{"skills", "inspect", source, "--target", target}},
		{"inspect rejects dry run", "skills.inspect", "usage.invalid-argument", `Invalid argument: "--dry-run".`, []string{"skills", "inspect", source, "--dry-run"}},
		{"format error wins", "skills.install", "usage.invalid-format", `Invalid format: "xml". Expected human or json.`, []string{"--format", "xml", "skills", "install", source, "--verbose"}},
		{"verbose before operation", "skills", "usage.invalid-argument", `Invalid argument: "--verbose".`, []string{"skills", "--verbose"}},
		{"target requires its own value", "skills.install", "usage.invalid-argument", "Missing value for --target. Expected an installation root directory.", []string{"skills", "install", source, "--dry-run", "--target", "--verbose"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			want := fmt.Sprintf("Error: %s\nNext: skelefoo help %s\n", tt.message, strings.ReplaceAll(tt.command, ".", " "))
			exit, stdout, stderr := run(t, false, tt.args...)
			if exit != 3 || stdout != "" || stderr != want {
				t.Errorf("human exit=%d, stdout=%q, stderr=%q; want exit 3, empty stdout and stderr %q", exit, stdout, stderr, want)
			}
			args := append(append([]string{}, tt.args...), "--format", "json")
			exit, stdout, stderr = run(t, false, args...)
			if exit != 3 || stderr != "" {
				t.Errorf("JSON exit=%d, stderr=%q; want exit 3 and empty stderr", exit, stderr)
			}
			id, _ := json.Marshal(tt.id)
			message, _ := json.Marshal(tt.message)
			assertJSON(t, stdout, fmt.Sprintf(`{"api_version":"v1","command":%q,"ok":false,"error":{"id":%s,"message":%s}}`, tt.command, id, message))
		})
	}

	t.Run("repeated human verbose", func(t *testing.T) {
		const want = "Error: Specify --verbose only once.\nNext: skelefoo help skills inspect\n"
		exit, stdout, stderr := run(t, false, "skills", "inspect", "--verbose", source, "--verbose")
		if exit != 3 || stdout != "" || stderr != want {
			t.Errorf("exit=%d, stdout=%q, stderr=%q; want exit 3, empty stdout and stderr %q", exit, stdout, stderr, want)
		}
	})

	for _, tt := range []struct {
		name, command string
		args          []string
	}{
		{"JSON selected before operation", "inspect", []string{"skills", "--format", "json", "inspect", source, "--verbose"}},
		{"JSON selected after verbose and a later error", "install", []string{"skills", "install", source, "--verbose", "--dry-run", "--target", "--format", "json"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			exit, stdout, stderr := run(t, false, tt.args...)
			if exit != 3 || stderr != "" {
				t.Errorf("exit=%d, stderr=%q; want exit 3 and empty stderr", exit, stderr)
			}
			assertJSON(t, stdout, fmt.Sprintf(`{"api_version":"v1","command":"skills.%s","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"--verbose\"."}}`, tt.command))
		})
	}

	for _, tt := range []struct{ name, command, path, id, message string }{
		{"missing SKILL.md", "inspect", missing, "skills.inspect-failed", `Inspection failed: "source directory is missing SKILL.md"`},
		{"invalid metadata", "inspect", invalid, "skills.inspect-failed", `Inspection failed: "SKILL.md metadata must be a YAML mapping"`},
		{"unsupported entry", "inspect", unsupported, "skills.inspect-failed", `Inspection failed: "symbolic link is not supported: \"linked.md\""`},
		{"ambiguous source", "inspect", ambiguous, "skills.inspect-failed", `Inspection failed: "source: parent traversal is not supported in a local path"`},
		{"invalid preview source", "install", missing, "skills.preview-failed", `Installation preview failed: "source directory is missing SKILL.md"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.path == unsupported && symlinkErr != nil {
				if runtime.GOOS != "windows" {
					t.Fatal(symlinkErr)
				}
				t.Skipf("symlink creation unavailable: %v", symlinkErr)
			}
			args := []string{"skills", tt.command, tt.path}
			if tt.command == "install" {
				args = append(args, "--dry-run", "--target", target)
			}
			want := fmt.Sprintf("Error: %s\nNext: Check the path and permissions. See skelefoo help skills %s.\n", tt.message, tt.command)
			exit, stdout, stderr := run(t, false, args...)
			if exit != 1 || stdout != "" || stderr != want {
				t.Errorf("human exit=%d, stdout=%q, stderr=%q; want exit 1, empty stdout and stderr %q", exit, stdout, stderr, want)
			}
			message, _ := json.Marshal(tt.message)
			exit, stdout, stderr = run(t, false, append(args, "--format", "json")...)
			if exit != 1 || stderr != "" {
				t.Errorf("JSON exit=%d, stderr=%q; want exit 1 and empty stderr", exit, stderr)
			}
			assertJSON(t, stdout, fmt.Sprintf(`{"api_version":"v1","command":"skills.%s","ok":false,"error":{"id":%q,"message":%s}}`, tt.command, tt.id, message))
		})
	}

	if runtime.GOOS != "windows" {
		t.Run("invalid UTF-8 target", func(t *testing.T) {
			args := []string{"skills", "install", source, "--dry-run", "--target", target + "\xff", "--format", "json"}
			exit, stdout, stderr := run(t, false, args...)
			if exit != 1 || stderr != "" {
				t.Fatalf("exit=%d, stdout=%q, stderr=%q", exit, stdout, stderr)
			}
			assertJSON(t, stdout, `{"api_version":"v1","command":"skills.install","ok":false,"error":{"id":"skills.preview-failed","message":"Installation preview failed: \"target: expected a UTF-8 path\""}}`)
		})
	}
	if runtime.GOOS == "linux" {
		t.Run("unrepresentable resource name", func(t *testing.T) {
			dir := filepath.Join(root, "legacy")
			put(filepath.Join(dir, "SKILL.md"), "---\nname: legacy\ndescription: Inert fixture.\n---\n")
			put(filepath.Join(dir, "a\xff"), "one")
			put(filepath.Join(dir, "a\ufffd"), "two")
			exit, stdout, stderr := run(t, false, "skills", "inspect", dir, "--format", "json")
			if exit != 1 || stderr != "" {
				t.Fatalf("exit=%d, stdout=%q, stderr=%q", exit, stdout, stderr)
			}
			assertJSON(t, stdout, `{"api_version":"v1","command":"skills.inspect","ok":false,"error":{"id":"skills.inspect-failed","message":"Inspection failed: \"expected a UTF-8 file name\""}}`)
		})
	}

	for _, tt := range []struct {
		name, command, target string
		exit                  int
	}{
		{"inspect Unicode source", "inspect", "", 0},
		{"preview missing target", "install", target, 0},
		{"preview existing conflict", "install", occupied, 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var args []string
			if tt.target != "" {
				args = []string{"skills", "install", "--target", tt.target, source, "--dry-run"}
			} else {
				args = []string{"skills", "inspect", source}
			}
			result := map[string]any{
				"name": "demo-skill", "description": description, "source": source, "license": "MIT", "compatibility": "Declared example requirements",
				"allowed_tools": "Example", "warnings": []string{"Structural inspection only; safety and compatibility are not verified."},
				"metadata": map[string]string{"owner": owner, "zeta": "last"},
				"files":    []string{"SKILL.md", resource, "scripts/check.sh"},
				"scripts":  []string{"scripts/check.sh"}, "resources": []string{resource},
			}
			status, next := `Inspected: "demo-skill"`, "Review the listed files before use."
			locations := fmt.Sprintf("Source: %q\n", source)
			plan := ""
			if tt.target != "" {
				destination := filepath.Join(tt.target, "demo-skill")
				result["destination"] = destination
				locations += fmt.Sprintf("Destination: %q\n", destination)
				if tt.exit == 2 {
					status, next = `Conflict: installation preview for "demo-skill"`, "Choose a different --target and preview again."
					conflict := "Destination already exists: " + destination
					result["conflicts"] = []string{conflict}
					plan = fmt.Sprintf("Conflicts:\n  %q\n", conflict)
				} else {
					status, next = `Preview: install "demo-skill"`, "Review the planned operations. Actual installation is unavailable."
					operations := []string{"Create installation root: " + tt.target, "Create skill directory: " + destination, "Copy file: SKILL.md", "Copy file: " + resource, "Copy file: scripts/check.sh"}
					result["operations"] = operations
					plan = fmt.Sprintf("Planned operations:\n  %q\n  %q\n  %q\n  %q\n  %q\n", operations[0], operations[1], operations[2], operations[3], operations[4])
				}
			}
			summary := fmt.Sprintf("%s\nEffects: No files written.\n%sDescription: %q\nFiles:\n  \"SKILL.md\"\n  %q\n  \"scripts/check.sh\"\n%s", status, locations, description, resource, plan)
			const note = "Note: Structural inspection only; safety and compatibility are not verified.\n"
			details := fmt.Sprintf("License: \"MIT\"\nDeclared compatibility: \"Declared example requirements\"\nDeclared allowed tools: \"Example\"\nMetadata:\n  \"owner\": %q\n  \"zeta\": \"last\"\nScripts:\n  \"scripts/check.sh\"\nResources:\n  %q\n", owner, resource)
			jsonArgs := append([]string{"skills", "--format", "json"}, args[1:]...)
			wantJSON, err := json.Marshal(map[string]any{"api_version": "v1", "command": "skills." + tt.command, "ok": true, "result": result})
			if err != nil {
				t.Fatal(err)
			}
			for _, mode := range []struct {
				name, stdout, outputError string
				args                      []string
			}{
				{"default", summary + note + "Next: " + next + " Add --verbose for technical details.\n", "Error: Could not write output.\nNext: Check the output destination.\n", args},
				{"verbose", summary + details + note + "Next: " + next + "\n", "Error: Could not write output.\nNext: Check the output destination.\n", append(append([]string{}, args...), "--verbose", "--format", "human")},
				{"JSON", string(wantJSON), "", jsonArgs},
			} {
				t.Run(mode.name, func(t *testing.T) {
					exit, stdout, stderr := run(t, false, mode.args...)
					if exit != tt.exit || stderr != "" {
						t.Errorf("exit=%d, stderr=%q; want exit %d and empty stderr", exit, stderr, tt.exit)
					}
					if mode.name == "JSON" {
						assertJSON(t, stdout, mode.stdout)
					} else if stdout != mode.stdout {
						t.Errorf("stdout=%q; want %q", stdout, mode.stdout)
					}
					if exit, stdout, stderr := run(t, true, mode.args...); exit != 1 || stdout != "" || stderr != mode.outputError {
						t.Errorf("output write failure: exit=%d, stdout=%q, stderr=%q; want exit 1, empty stdout and stderr %q", exit, stdout, stderr, mode.outputError)
					}
				})
			}
		})
	}
}

type fixtureEntry struct {
	mode     fs.FileMode
	modified time.Time
	content  string
}

func snapshotSkillFixture(t *testing.T, root string) map[string]fixtureEntry {
	t.Helper()
	entries := make(map[string]fixtureEntry)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		entry := fixtureEntry{mode: info.Mode(), modified: info.ModTime()}
		if info.Mode().IsRegular() {
			content, readErr := os.ReadFile(path)
			entry.content, err = string(content), readErr
		} else if info.Mode()&os.ModeSymlink != 0 {
			entry.content, err = os.Readlink(path)
		}
		entries[path] = entry
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return entries
}
