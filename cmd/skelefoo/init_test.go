package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/pablobernardo/skelefoo/internal/projectinit"
)

func testInitCLI(t *testing.T, binary string) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	command := func(args []string) *exec.Cmd {
		cmd := exec.Command(binary, args...)
		cmd.Dir = root
		for _, key := range strings.Fields("HOME USERPROFILE XDG_CONFIG_HOME XDG_DATA_HOME XDG_STATE_HOME XDG_CACHE_HOME APPDATA LOCALAPPDATA TMPDIR TEMP TMP") {
			cmd.Env = append(cmd.Env, key+"="+root)
		}
		return cmd
	}
	run := func(t *testing.T, args []string, want int, wantStderr string) string {
		t.Helper()
		before := snapshotSkillFixture(t, root)
		exit, stdout, stderr := invokeCLI(t, command(args), false)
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
	generate := append([]string{}, args[:len(args)-1]...)
	generate[1] = filepath.Join(root, "generated")
	for _, tt := range []struct {
		name, id, message string
		args              []string
	}{
		{"missing destination", "usage.invalid-argument", "Specify a project destination.", []string{"init"}},
		{"invalid generation flag despite help", "usage.invalid-argument", `Invalid argument: "--force".`, append(append([]string{}, generate...), "--force", "--help")},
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
	t.Run("help with complete generation arguments", func(t *testing.T) {
		help := append(append([]string{}, generate...), "--help")
		if out := run(t, help, 0, ""); out != humanHelp {
			t.Fatalf("expected help, got %q", out)
		}
		assertJSON(t, run(t, jsonArgs(help), 0, ""), jsonHelp)
	})
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		// Isolate process-wide limits and umask from the test runner.
		child := func(dir, script string) *exec.Cmd {
			args := jsonArgs(generate)
			args[1] = "project"
			cmd := command(args)
			cmd.Dir = dir
			cmd.Path = "/bin/sh"
			cmd.Args = append([]string{"sh", "-c", script + ` && exec "$@"`, "sh"}, cmd.Args...)
			return cmd
		}
		t.Run("restrictive umask", func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			exit, stdout, stderr := invokeCLI(t, child(dir, "umask 077"), false)
			if exit != 0 || stderr != "" {
				t.Fatalf("exit %d: %s %s", exit, stdout, stderr)
			}
			info, err := os.Stat(filepath.Join(dir, "project", "go.mod"))
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("umask not preserved: %v %v", info, err)
			}
		})
		t.Run("private staging on write failure", func(t *testing.T) {
			dir, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			keep := filepath.Join(dir, "keep")
			if err := os.WriteFile(keep, []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
			// Limit only the child. Even the first nonempty write must fail.
			cmd := child(dir, "ulimit -f 0")
			exit, stdout, stderr := invokeCLI(t, cmd, false)
			if exit != 1 || stderr != "" {
				t.Fatalf("exit %d: %s %s", exit, stdout, stderr)
			}
			stages, err := filepath.Glob(filepath.Join(dir, ".skelefoo-*"))
			if err != nil || len(stages) != 1 {
				t.Fatalf("expected one staging directory: %v %v", stages, err)
			}
			stage := stages[0]
			info, err := os.Lstat(stage)
			if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
				t.Fatalf("expected private staging: %v %v", info, err)
			}
			message := fmt.Sprintf(`Project initialization partially completed at %q; created ["." ".gitignore"]: %q`, stage, `write file ".gitignore": write .gitignore: file too large`)
			assertJSON(t, stdout, fmt.Sprintf(`{"api_version":"v1","command":"init","ok":false,"error":{"id":"init.partial","message":%q}}`, message))
			if _, err := os.Lstat(filepath.Join(dir, "project")); !os.IsNotExist(err) {
				t.Fatalf("unexpected publication: %v", err)
			}
			if data, err := os.ReadFile(keep); err != nil || string(data) != "original" {
				t.Fatalf("unrelated file changed: %q %v", data, err)
			}
			if data, err := os.ReadFile(filepath.Join(stage, ".gitignore")); err != nil || len(data) != 0 {
				t.Fatalf("expected retained empty file: %q %v", data, err)
			}
		})
		t.Run("generation failure", func(t *testing.T) {
			bad := append([]string{}, generate...)
			bad[1] = filepath.Join(root, "unused") + "/../invalid"
			const message = `Project initialization failed: "destination: parent traversal is not supported"`
			assertJSON(t, run(t, jsonArgs(bad), 1, ""), fmt.Sprintf(`{"api_version":"v1","command":"init","ok":false,"error":{"id":"init.generation-failed","message":%q}}`, message))
			if run(t, bad, 1, message+"\n") != "" {
				t.Error("human generation failure wrote to stdout")
			}
		})
		t.Run("generate projects", func(t *testing.T) {
			for _, name := range []string{"absent", "human", "stdout failure"} {
				t.Run(name, func(t *testing.T) {
					gen := append([]string{}, generate...)
					gen[1] = filepath.Join(root, name)
					preview := append(append([]string{}, gen...), "--dry-run")
					var response struct{ Result map[string]json.RawMessage }
					if err := json.Unmarshal([]byte(run(t, jsonArgs(preview), 0, "")), &response); err != nil {
						t.Fatal(err)
					}
					jsonPreview := response.Result
					var files []struct{ Path, SHA256 string }
					if err := json.Unmarshal(jsonPreview["files"], &files); err != nil {
						t.Fatal(err)
					}
					before := snapshotSkillFixture(t, root)
					broken := name == "stdout failure"
					humanPreview := run(t, preview, 0, "")
					invocation := gen
					if name == "absent" || broken {
						invocation = jsonArgs(gen)
					}
					cmd := command(invocation)
					if broken {
						reader, writer, err := os.Pipe()
						if err != nil {
							t.Fatal(err)
						}
						if err := reader.Close(); err != nil {
							writer.Close()
							t.Fatal(err)
						}
						defer writer.Close()
						cmd.Stdout = writer
					}
					exit, out, stderr := invokeCLI(t, cmd, false)
					after := snapshotSkillFixture(t, root)
					wantCreated := map[string]bool{}
					wantCreated["."] = true
					for _, file := range files {
						entry := after[filepath.Join(gen[1], filepath.FromSlash(file.Path))]
						if !entry.mode.IsRegular() || fmt.Sprintf("%x", sha256.Sum256([]byte(entry.content))) != file.SHA256 {
							t.Errorf("generated %q does not match preview", file.Path)
						}
						wantCreated[file.Path] = true
						for dir := filepath.Dir(file.Path); dir != "."; dir = filepath.Dir(dir) {
							wantCreated[filepath.ToSlash(dir)] = true
							if !after[filepath.Join(gen[1], dir)].mode.IsDir() {
								t.Errorf("expected directory %q", dir)
							}
						}
					}
					if !after[gen[1]].mode.IsDir() {
						t.Error("destination is not a directory")
					}
					for path := range wantCreated {
						delete(after, filepath.Join(gen[1], filepath.FromSlash(path)))
					}
					for _, dir := range []string{root, gen[1]} {
						if old, exists := before[dir]; exists {
							old.modified = after[dir].modified // Adding children changes directory mtime.
							before[dir] = old
						}
					}
					if !maps.Equal(before, after) {
						t.Errorf("generation changed entries beyond the plan: before=%v after=%v", before, after)
					}
					switch {
					case broken:
						if exit != 1 || out != "" || !strings.HasPrefix(stderr, fmt.Sprintf("Project initialization wrote entries at %q: [\".\" ", gen[1])) || !strings.HasSuffix(stderr, ". Inspect the destination before continuing.\n") {
							t.Errorf("output failure after generation: exit=%d, stdout=%q, stderr=%q", exit, out, stderr)
						}
					case exit != 0 || stderr != "":
						t.Errorf("generation: exit=%d, stdout=%q, stderr=%q", exit, out, stderr)
					case name == "human":
						body, block, ok := strings.Cut(out, "Created:\n")
						wantBody := "Mode: generate\nStatus: generated\n" + humanPreview
						if !ok || body != wantBody || strings.Count(block, "\n") != len(wantCreated) {
							t.Errorf("unexpected human generation result: %q", out)
						}
						for path := range wantCreated {
							if !strings.Contains("\n"+block, fmt.Sprintf("\n  %q\n", path)) {
								t.Errorf("created path %q not reported", path)
							}
						}
					default:
						response.Result = nil
						if err := json.Unmarshal([]byte(out), &response); err != nil {
							t.Fatal(err)
						}
						var paths []string
						reported := map[string]bool{}
						if err := json.Unmarshal(response.Result["created"], &paths); err != nil {
							t.Fatal(err)
						}
						for _, path := range paths {
							reported[path] = true
						}
						if len(paths) != len(wantCreated) || !reflect.DeepEqual(reported, wantCreated) {
							t.Errorf("reported created %v; want %v", paths, wantCreated)
						}
						jsonPreview["mode"], jsonPreview["status"], jsonPreview["created"] = json.RawMessage(`"generate"`), json.RawMessage(`"generated"`), response.Result["created"]
						result, err := json.Marshal(jsonPreview)
						if err != nil {
							t.Fatal(err)
						}
						assertJSON(t, out, fmt.Sprintf(`{"api_version":"v1","command":"init","ok":true,"result":%s}`, result))
					}
				})
			}
		})
	}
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
		if exit == 2 && (runtime.GOOS == "darwin" && runtime.GOARCH == "arm64") {
			occupied := append([]string{}, generate...)
			occupied[1] = filepath.Join(root, "demo")
			result["mode"], result["status"] = json.RawMessage(`"generate"`), json.RawMessage(`"conflict"`)
			want, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			assertJSON(t, run(t, jsonArgs(occupied), 2, ""), fmt.Sprintf(`{"api_version":"v1","command":"init","ok":true,"result":%s}`, want))
			if got := run(t, occupied, 2, ""); got != "Mode: generate\nStatus: conflict\n"+human.String() {
				t.Errorf("unexpected human conflict result: %q", got)
			}
		}
		if exit == 0 {
			plannedFiles = result["files"]
			if err := os.WriteFile(filepath.Join(root, "demo"), []byte("sentinel"), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestInitPartialDiagnostic(t *testing.T) {
	plan := projectinit.Plan{Destination: "/fixture", Created: []string{".", "docs", "docs/report\n.txt"}}
	got := initGenerationFailure(plan, errors.New("write failed\nI/O error"))
	want := diagnostic{"init.partial", `Project initialization partially completed at "/fixture"; created ["." "docs" "docs/report\n.txt"]: "write failed\nI/O error"`}
	if *got != want {
		t.Fatalf("diagnostic = %#v; want %#v", *got, want)
	}
}
