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
	"strconv"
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
	occupied := filepath.Join(root, "occupied")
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
	put(filepath.Join(source, "SKILL.md"), "---\nname: demo-skill\ndescription: "+description+"\nlicense: MIT\ncompatibility: Declared example requirements\nallowed-tools: Example\nmetadata:\n  zeta: last\n  owner: fixture\n---\nInert fixture documentation.\n")
	put(filepath.Join(source, "scripts", "check.sh"), "Inert fixture text, not executable code.\n")
	put(filepath.Join(source, "references", "Read me.txt"), "Example resource.\n")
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
		{"format error wins", "skills.install", "usage.invalid-format", `Invalid format: "xml". Expected human or json.`, []string{"--format", "xml", "skills", "install", source}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			exit, stdout, stderr := run(t, false, tt.args...)
			if exit != 3 || stdout != "" || stderr != tt.message+"\n" {
				t.Errorf("human exit=%d, stdout=%q, stderr=%q; want usage error %q", exit, stdout, stderr, tt.message)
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

	for _, tt := range []struct{ name, command, path, id, prefix string }{
		{"missing SKILL.md", "inspect", missing, "skills.inspect-failed", "Inspection failed: \""},
		{"invalid metadata", "inspect", invalid, "skills.inspect-failed", "Inspection failed: \""},
		{"unsupported entry", "inspect", unsupported, "skills.inspect-failed", "Inspection failed: \""},
		{"ambiguous source", "inspect", ambiguous, "skills.inspect-failed", "Inspection failed: \""},
		{"invalid preview source", "install", missing, "skills.preview-failed", "Installation preview failed: \""},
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
			exit, stdout, stderr := run(t, false, args...)
			if exit != 1 || stdout != "" || !strings.HasPrefix(stderr, tt.prefix) || !strings.HasSuffix(stderr, "\"\n") || strings.Count(stderr, "\n") != 1 {
				t.Errorf("human exit=%d, stdout=%q, stderr=%q; want failure with quoted reason", exit, stdout, stderr)
			}
			message, _ := json.Marshal(strings.TrimSuffix(stderr, "\n"))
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
			exit, human, stderr := run(t, false, args...)
			if exit != tt.exit || stderr != "" || strings.Contains(human, "\u202e") {
				t.Errorf("human exit=%d, stdout=%q, stderr=%q; want exit %d, escaped output and empty stderr", exit, human, stderr, tt.exit)
			}
			jsonArgs := append([]string{"skills", "--format", "json"}, args[1:]...)
			exit, stdout, stderr := run(t, false, jsonArgs...)
			var envelope struct {
				APIVersion string          `json:"api_version"`
				Command    string          `json:"command"`
				OK         bool            `json:"ok"`
				Result     map[string]any  `json:"result"`
				Error      json.RawMessage `json:"error"`
			}
			if err := json.Unmarshal([]byte(stdout), &envelope); err != nil || exit != tt.exit || stderr != "" || !envelope.OK || envelope.APIVersion != "v1" || envelope.Command != "skills."+tt.command || envelope.Error != nil {
				t.Fatalf("JSON exit=%d, stdout=%q, stderr=%q; want successful %s report with exit %d (decode: %v)", exit, stdout, stderr, tt.command, tt.exit, err)
			}
			result := envelope.Result
			for key, expected := range map[string]any{
				"name": "demo-skill", "description": description, "source": source, "license": "MIT", "compatibility": "Declared example requirements",
				"allowed_tools": "Example", "warnings": []any{"Structural inspection only; safety and compatibility are not verified."},
				"metadata": map[string]any{"owner": "fixture", "zeta": "last"},
				"files":    []any{"SKILL.md", "references/Read me.txt", "scripts/check.sh"},
				"scripts":  []any{"scripts/check.sh"}, "resources": []any{"references/Read me.txt"},
			} {
				if !reflect.DeepEqual(result[key], expected) {
					t.Errorf("%s=%v; want %v", key, result[key], expected)
				}
			}
			if tt.target == "" {
				for _, key := range []string{"destination", "conflicts", "operations"} {
					if _, present := result[key]; present {
						t.Errorf("inspect unexpectedly reports %s", key)
					}
				}
			} else {
				conflicts, _ := result["conflicts"].([]any)
				operations, _ := result["operations"].([]any)
				if result["destination"] != filepath.Join(tt.target, "demo-skill") || (len(conflicts) > 0) != (tt.exit == 2) || (len(operations) > 0) != (tt.exit == 0) {
					t.Errorf("unexpected destination/conflicts/operations: %v / %v / %v", result["destination"], conflicts, operations)
				}
				if tt.exit == 0 {
					for _, file := range []string{"SKILL.md", "scripts/check.sh", "references/Read me.txt"} {
						if !strings.Contains(fmt.Sprint(operations), file) {
							t.Errorf("planned operations omit %q: %v", file, operations)
						}
					}
				}
			}
			assertReportParity(t, human, result)
			for _, outputArgs := range [][]string{args, jsonArgs} {
				if exit, stdout, stderr := run(t, true, outputArgs...); exit != 1 || stdout != "" || stderr != "" {
					t.Errorf("output write failure: exit=%d stdout=%q stderr=%q; want exit 1 and empty streams", exit, stdout, stderr)
				}
			}
		})
	}
}

func assertReportParity(t *testing.T, human string, result map[string]any) {
	t.Helper()
	requireLine := func(line string) {
		if !strings.Contains("\n"+human, "\n"+line+"\n") {
			t.Errorf("human output missing %q in %q", line, human)
		}
	}
	for field, label := range map[string]string{
		"name": "Name", "description": "Description", "source": "Source", "license": "License", "compatibility": "Declared compatibility",
		"allowed_tools": "Declared allowed tools", "destination": "Destination",
	} {
		if value, ok := result[field].(string); ok {
			requireLine(label + ": " + strconv.Quote(value))
		}
	}
	for field, label := range map[string]string{
		"files": "Files", "scripts": "Scripts", "resources": "Resources", "warnings": "Warnings", "conflicts": "Conflicts", "operations": "Planned operations",
	} {
		values, _ := result[field].([]any)
		if len(values) == 0 {
			continue
		}
		block := label + ":"
		for _, value := range values {
			block += fmt.Sprintf("\n  %q", value)
		}
		requireLine(block)
	}
	requireLine("Metadata:\n  \"owner\": \"fixture\"\n  \"zeta\": \"last\"")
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
