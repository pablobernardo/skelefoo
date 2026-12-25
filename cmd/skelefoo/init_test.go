package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func testInitCLI(t *testing.T, binary string) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, args []string, want int, wantStderr string) string {
		t.Helper()
		before := snapshotSkillFixture(t, root)
		cmd := exec.Command(binary, args...)
		cmd.Dir = root
		for _, key := range strings.Fields("HOME USERPROFILE XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME APPDATA LOCALAPPDATA TMPDIR TEMP TMP") {
			cmd.Env = append(cmd.Env, key+"="+root)
		}
		exit, stdout, stderr := invokeCLI(t, cmd, false)
		if exit != want || stderr != wantStderr {
			t.Errorf("%q: exit=%d, stdout=%q, stderr=%q; want exit=%d, stderr=%q", args, exit, stdout, stderr, want, wantStderr)
		}
		if !reflect.DeepEqual(before, snapshotSkillFixture(t, root)) {
			t.Error("init changed the isolated filesystem")
		}
		return stdout
	}
	jsonArgs := func(args []string) []string { return append(append([]string{}, args...), "--format", "json") }
	args := []string{"init", "./demo", "--profile", "go-cli", "--name", "ExampleTool", "--id", "sample", "--module", "example.com/fixture", "--dry-run"}
	for _, tt := range []struct {
		name, id, message string
		args              []string
	}{
		{"missing destination", "usage.invalid-argument", "Specify a project destination.", []string{"init"}},
		{"missing dry run despite help", "usage.invalid-argument", "Specify --dry-run. Actual initialization is unavailable.", append(append([]string{}, args[:10]...), "--help")},
		{"missing identity despite help", "usage.invalid-argument", "Specify --name <name>.", []string{"init", "./demo", "--dry-run", "--profile", "go-cli", "--help"}},
		{"missing value", "usage.invalid-argument", "Missing value for --module.", []string{"init", "--module"}},
		{"duplicate value option", "usage.invalid-argument", "Specify --name only once.", append(args, "--name", "Other")},
		{"duplicate dry run", "usage.invalid-argument", "Specify --dry-run only once.", append(args, "--dry-run")},
		{"duplicate help", "usage.invalid-argument", "Specify --help only once.", []string{"--help", "--help", "init"}},
		{"extra operand", "usage.invalid-argument", `Invalid argument: "other".`, append(args, "other")},
		{"unsupported flag", "usage.invalid-argument", `Invalid argument: "--force".`, append(args, "--force")},
		{"format error first", "usage.invalid-format", `Invalid format: "xml". Expected human or json.`, []string{"--format", "xml", "init", "--force"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.id != "usage.invalid-format" && run(t, tt.args, 3, tt.message+"\n") != "" {
				t.Error("human usage failure wrote to stdout")
			}
			assertJSON(t, run(t, jsonArgs(tt.args), 3, ""), fmt.Sprintf(`{"api_version":"v1","command":"init","ok":false,"error":{"id":%q,"message":%q}}`, tt.id, tt.message))
		})
	}
	for flag, value := range map[int]string{3: "unknown", 5: "../invalid", 7: "?", 9: "bad module"} {
		t.Run("invalid "+args[flag-1], func(t *testing.T) {
			bad := append([]string{}, args...)
			bad[flag] = value
			out := run(t, jsonArgs(bad), 1, "")
			var failure struct{ Error struct{ Message string } }
			if err := json.Unmarshal([]byte(out), &failure); err != nil || !strings.HasPrefix(failure.Error.Message, `Project initialization preview failed: "`) {
				t.Fatalf("expected a quoted preview error: %v, %s", err, out)
			}
			assertJSON(t, out, fmt.Sprintf(`{"api_version":"v1","command":"init","ok":false,"error":{"id":"init.preview-failed","message":%q}}`, failure.Error.Message))
			if run(t, bad, 1, failure.Error.Message+"\n") != "" {
				t.Error("human preview failure wrote to stdout")
			}
		})
	}
	t.Run("help with complete preview arguments", func(t *testing.T) {
		help := append(args, "--help")
		if out := run(t, help, 0, ""); out != humanHelp {
			t.Fatalf("expected help, got %q", out)
		}
		assertJSON(t, run(t, jsonArgs(help), 0, ""), jsonHelp)
	})
	var plannedFiles json.RawMessage
	for _, exit := range []int{0, 2} {
		out := run(t, jsonArgs(args), exit, "")
		var response struct{ Result json.RawMessage }
		var result map[string]json.RawMessage
		if json.Unmarshal([]byte(out), &response) != nil || json.Unmarshal(response.Result, &result) != nil {
			t.Fatalf("expected a plan: %s", out)
		}
		assertJSON(t, out, fmt.Sprintf(`{"api_version":"v1","command":"init","ok":true,"result":%s}`, response.Result))
		var human strings.Builder
		for _, field := range []struct{ key, label, value string }{
			{"destination", "Destination", filepath.Join(root, "demo")}, {"profile", "Profile", "go-cli"},
			{"name", "Name", "ExampleTool"}, {"id", "ID", "sample"}, {"module", "Module", "example.com/fixture"},
			{"executable", "Executable", "exampletool"}, {"prefix", "Prefix", "SAMPLE"}, {"template", "Template", "skelefoo/go-cli@1"},
		} {
			value, _ := json.Marshal(field.value)
			assertJSON(t, string(result[field.key]), string(value))
			fmt.Fprintf(&human, "%s: %q\n", field.label, field.value)
		}
		var files []map[string]string
		if err := json.Unmarshal(result["files"], &files); err != nil || len(files) == 0 {
			t.Fatalf("expected planned files: %v, %s", err, out)
		}
		human.WriteString("Files:\n")
		for i, file := range files {
			path, hash := file["path"], file["sha256"]
			digest, err := hex.DecodeString(hash)
			if len(file) != 2 || !filepath.IsLocal(path) || strings.Contains(path, `\`) || (i > 0 && files[i-1]["path"] >= path) || err != nil || len(digest) != 32 || hash != strings.ToLower(hash) {
				t.Errorf("invalid planned file: %v", file)
			}
			fmt.Fprintf(&human, "  %q  %s\n", path, hash)
		}
		if exit == 2 {
			var conflicts []string
			if err := json.Unmarshal(result["conflicts"], &conflicts); err != nil || len(conflicts) == 0 || len(result) != 10 {
				t.Fatalf("expected conflicts: %v, %s", err, out)
			}
			assertJSON(t, string(result["files"]), string(plannedFiles))
			human.WriteString("Conflicts:\n")
			for _, conflict := range conflicts {
				fmt.Fprintf(&human, "  %q\n", conflict)
			}
		} else if len(result) != 9 || run(t, jsonArgs(args), exit, "") != out {
			t.Errorf("unexpected plan fields or nondeterministic preview: %s", out)
		}
		if got := run(t, args, exit, ""); got != human.String() {
			t.Errorf("human preview = %q; want %q", got, human.String())
		}
		if exit == 0 {
			plannedFiles = result["files"]
			if err := os.WriteFile(filepath.Join(root, "demo"), []byte("sentinel"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
