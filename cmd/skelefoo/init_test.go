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
	"slices"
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
	jsonArgs := func(args []string) []string { return slices.Concat(args, []string{"--format", "json"}) }
	const operationalNext = "\nNext: Check the path and permissions. See skelefoo help init.\n"
	const demo = "demo\u0085project" // A control character must not appear literally in human output.
	destination := filepath.Join(root, demo)
	args := []string{"init", "./" + demo, "--profile", "go-cli", "--name", "ExampleTool", "--id", "sample", "--module", "example.com/fixture", "--dry-run"}
	assertHuman := func(t *testing.T, got, dest, headline, entries, next string, files []map[string]string, verbose bool) {
		t.Helper()
		var want strings.Builder
		fmt.Fprintf(&want, "%s\nDestination: %q\n%s", headline, dest, entries)
		if verbose {
			want.WriteString("Profile: \"go-cli\"\nName: \"ExampleTool\"\nID: \"sample\"\nModule: \"example.com/fixture\"\nExecutable: \"exampletool\"\nPrefix: \"SAMPLE\"\n")
		}
		want.WriteString("Template: \"skelefoo/go-cli@1\"\n")
		if verbose {
			want.WriteString("Files (SHA-256 of planned bytes):\n")
		} else if files != nil {
			want.WriteString("Files:\n")
		}
		for _, file := range files {
			fmt.Fprintf(&want, "  %q", file["path"])
			if verbose {
				fmt.Fprintf(&want, "  %s", file["sha256"])
			}
			want.WriteByte('\n')
		}
		if verbose {
			want.WriteString("Note: These digests are not a post-write verification.\n")
		} else {
			want.WriteString("Note: Add --verbose for metadata and planned SHA-256 digests.\n")
		}
		fmt.Fprintf(&want, "Next: %s\n", next)
		if got != want.String() {
			t.Errorf("human init result = %q; want %q", got, want.String())
		}
	}
	generate := append([]string{}, args[:len(args)-1]...)
	generate[1] = filepath.Join(root, "generated")
	for _, tt := range []struct {
		name, id, message string
		args              []string
	}{
		{"missing destination", "usage.invalid-argument", "Specify a project destination.", []string{"init"}},
		{"invalid generation flag despite help", "usage.invalid-argument", `Invalid argument: "--force".`, append(append([]string{}, generate...), "--force", "--help")},
		{"missing identity despite help", "usage.invalid-argument", "Specify --name <name>.", []string{"init", "./demo", "--dry-run", "--profile", "go-cli", "--help"}},
		{"verbose before init", "usage.invalid-argument", `Invalid argument: "--verbose".`, slices.Concat([]string{"--verbose"}, generate)},
		{"missing value", "usage.invalid-argument", "Missing value for --module.", []string{"init", "--module"}},
		{"duplicate value option", "usage.invalid-argument", "Specify --name only once.", append(args, "--name", "Other")},
		{"duplicate dry run", "usage.invalid-argument", "Specify --dry-run only once.", append(args, "--dry-run")},
		{"duplicate help", "usage.invalid-argument", "Specify --help only once.", []string{"--help", "--help", "init"}},
		{"extra operand", "usage.invalid-argument", `Invalid argument: "other".`, append(args, "other")},
		{"unsupported flag", "usage.invalid-argument", `Invalid argument: "--force".`, append(args, "--force")},
		{"format error first", "usage.invalid-format", `Invalid format: "xml". Expected human or json.`, []string{"--format", "xml", "init", "--force"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if run(t, tt.args, 3, "Error: "+tt.message+"\nNext: skelefoo help init\n") != "" {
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
			if run(t, bad, 1, "Error: "+failure.Error.Message+operationalNext) != "" {
				t.Error("human preview failure wrote to stdout")
			}
		})
	}
	t.Run("help with complete preview arguments", func(t *testing.T) {
		help := append(args, "--help")
		if out := run(t, help, 0, ""); out != initHelp {
			t.Fatalf("expected help, got %q", out)
		}
		assertJSON(t, run(t, jsonArgs(help), 0, ""), jsonHelp)
	})
	t.Run("help with complete generation arguments", func(t *testing.T) {
		help := append(append([]string{}, generate...), "--help")
		if out := run(t, help, 0, ""); out != initHelp {
			t.Fatalf("expected help, got %q", out)
		}
		assertJSON(t, run(t, jsonArgs(help), 0, ""), jsonHelp)
	})
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		// Isolate process-wide limits and umask from the test runner.
		child := func(dir, script string, jsonMode bool) *exec.Cmd {
			args := slices.Clone(generate)
			if jsonMode {
				args = jsonArgs(args)
			}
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
			exit, stdout, stderr := invokeCLI(t, child(dir, "umask 077", true), false)
			if exit != 0 || stderr != "" {
				t.Fatalf("exit %d: %s %s", exit, stdout, stderr)
			}
			info, err := os.Stat(filepath.Join(dir, "project", "go.mod"))
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("umask not preserved: %v %v", info, err)
			}
		})
		for _, mode := range []string{"json", "human"} {
			t.Run("private staging on write failure/"+mode, func(t *testing.T) {
				dir, err := filepath.EvalSymlinks(t.TempDir())
				if err != nil {
					t.Fatal(err)
				}
				keep := filepath.Join(dir, "keep")
				if err := os.WriteFile(keep, []byte("original"), 0o600); err != nil {
					t.Fatal(err)
				}
				before := snapshotSkillFixture(t, dir)
				// Limit only the child. Even the first nonempty write must fail.
				exit, stdout, stderr := invokeCLI(t, child(dir, "ulimit -f 0", mode == "json"), false)
				stages, err := filepath.Glob(filepath.Join(dir, ".skelefoo-*"))
				if err != nil || len(stages) != 1 {
					t.Fatalf("expected one staging directory: %v %v; exit=%d, stdout=%q, stderr=%q", stages, err, exit, stdout, stderr)
				}
				stage := stages[0]
				message := fmt.Sprintf(`Project initialization partially completed at %q; created ["." ".gitattributes"]: %q`, stage, `write file ".gitattributes": write .gitattributes: file too large`)
				if mode == "json" {
					if exit != 1 || stderr != "" {
						t.Errorf("exit=%d, stderr=%q; want exit=1 and empty stderr", exit, stderr)
					}
					assertJSON(t, stdout, fmt.Sprintf(`{"api_version":"v1","command":"init","ok":false,"error":{"id":"init.partial","message":%q}}`, message))
				} else {
					want := "Partial: " + message + "\nWarning: Retained entries may be incomplete.\nNext: Inspect the reported path before retrying.\n"
					if exit != 1 || stdout != "" || stderr != want {
						t.Errorf("exit=%d, stdout=%q, stderr=%q; want exit=1, empty stdout, stderr=%q", exit, stdout, stderr, want)
					}
				}
				after := snapshotSkillFixture(t, dir)
				if entry := after[stage]; !entry.mode.IsDir() || entry.mode.Perm() != 0o700 {
					t.Errorf("expected private staging directory: %+v", entry)
				}
				file := filepath.Join(stage, ".gitattributes")
				if entry := after[file]; !entry.mode.IsRegular() || entry.content != "" {
					t.Errorf("expected retained empty file: %+v", entry)
				}
				delete(after, stage)
				delete(after, file)
				oldRoot := before[dir]
				oldRoot.modified = after[dir].modified // Adding the staging directory changes the parent mtime.
				before[dir] = oldRoot
				if !maps.Equal(before, after) {
					t.Errorf("partial operation changed other entries: before=%v after=%v", before, after)
				}
			})
		}
		t.Run("generation failure", func(t *testing.T) {
			bad := append([]string{}, generate...)
			bad[1] = filepath.Join(root, "unused") + "/../invalid"
			const message = `Project initialization failed: "destination: parent traversal is not supported"`
			assertJSON(t, run(t, jsonArgs(bad), 1, ""), fmt.Sprintf(`{"api_version":"v1","command":"init","ok":false,"error":{"id":"init.generation-failed","message":%q}}`, message))
			if run(t, bad, 1, "Error: "+message+operationalNext) != "" {
				t.Error("human generation failure wrote to stdout")
			}
		})
		t.Run("generate projects", func(t *testing.T) {
			created := strings.Fields(`. .gitattributes .gitignore AGENTS.md GOVERNANCE.md README.md
				cmd cmd/exampletool cmd/exampletool/main.go cmd/exampletool/main_test.go
				docs docs/design.md docs/odd docs/odd/README.md docs/odd/SAMPLE-000.md go.mod`)
			for _, tt := range []struct {
				name                  string
				json, verbose, broken bool
			}{
				{name: "json", json: true},
				{name: "human"},
				{name: "verbose", verbose: true},
				{name: "json stdout failure", json: true, broken: true},
				{name: "human stdout failure", broken: true},
			} {
				t.Run(tt.name, func(t *testing.T) {
					gen := slices.Clone(generate)
					gen[1] = filepath.Join(root, tt.name)
					preview := append(append([]string{}, gen...), "--dry-run")
					var response struct{ Result map[string]json.RawMessage }
					if err := json.Unmarshal([]byte(run(t, jsonArgs(preview), 0, "")), &response); err != nil {
						t.Fatal(err)
					}
					jsonPreview := response.Result
					var files []map[string]string
					if err := json.Unmarshal(jsonPreview["files"], &files); err != nil {
						t.Fatal(err)
					}
					before := snapshotSkillFixture(t, root)
					invocation := gen
					if tt.json {
						invocation = jsonArgs(gen)
					} else if tt.verbose {
						invocation = append(gen, "--verbose")
					}
					cmd := command(invocation)
					if tt.broken {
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
						path := file["path"]
						entry := after[filepath.Join(gen[1], filepath.FromSlash(path))]
						if !entry.mode.IsRegular() || fmt.Sprintf("%x", sha256.Sum256([]byte(entry.content))) != file["sha256"] {
							t.Errorf("generated %q does not match preview", path)
						}
						wantCreated[path] = true
						for dir := filepath.Dir(path); dir != "."; dir = filepath.Dir(dir) {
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
					case tt.broken:
						want := fmt.Sprintf("Project initialization wrote entries at %q: %q. Could not report the result: %q. Inspect the destination before continuing.\n", gen[1], created, "write /dev/stdout: broken pipe")
						if exit != 1 || out != "" || stderr != want {
							t.Errorf("output failure after generation: exit=%d, stdout=%q, stderr=%q; want exit=1, empty stdout, stderr=%q", exit, out, stderr, want)
						}
					case exit != 0 || stderr != "":
						t.Errorf("generation: exit=%d, stdout=%q, stderr=%q", exit, out, stderr)
					case !tt.json:
						var entries strings.Builder
						entries.WriteString("Created:\n")
						for _, path := range created {
							fmt.Fprintf(&entries, "  %q\n", path)
						}
						var shownFiles []map[string]string
						if tt.verbose {
							entries.WriteString("Mode: generate\nStatus: generated\n")
							shownFiles = files
						}
						assertHuman(t, out, gen[1], "Generated: Project created.", entries.String(), "See README.md in the destination for build and test commands.", shownFiles, tt.verbose)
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
		for key, value := range map[string]string{
			"destination": destination, "profile": "go-cli", "name": "ExampleTool", "id": "sample",
			"module": "example.com/fixture", "executable": "exampletool", "prefix": "SAMPLE", "template": "skelefoo/go-cli@1",
		} {
			encoded, _ := json.Marshal(value)
			assertJSON(t, string(result[key]), string(encoded))
		}
		var files []map[string]string
		if err := json.Unmarshal(result["files"], &files); err != nil || len(files) == 0 {
			t.Fatalf("expected planned files: %v, %s", err, out)
		}
		for i, file := range files {
			path, hash := file["path"], file["sha256"]
			digest, err := hex.DecodeString(hash)
			if len(file) != 2 || !filepath.IsLocal(path) || strings.Contains(path, `\`) || (i > 0 && files[i-1]["path"] >= path) || err != nil || len(digest) != 32 || hash != strings.ToLower(hash) {
				t.Errorf("invalid planned file: %v", file)
			}
		}
		headline, entries, next := "Preview: No files written.", "", "Review the planned files before running init without --dry-run."
		if exit == 2 {
			conflict := "Destination already exists: " + destination
			encoded, _ := json.Marshal([]string{conflict})
			assertJSON(t, string(result["conflicts"]), string(encoded))
			if len(result) != 10 {
				t.Errorf("unexpected plan fields: %s", out)
			}
			assertJSON(t, string(result["files"]), string(plannedFiles))
			headline, entries, next = "Conflict: Preview only; no files written.", fmt.Sprintf("Conflicts:\n  %q\n", conflict), "Choose a different destination, then preview again. See skelefoo help init."
		} else if len(result) != 9 || run(t, jsonArgs(args), exit, "") != out {
			t.Errorf("unexpected plan fields or nondeterministic preview: %s", out)
		}
		assertHuman(t, run(t, args, exit, ""), destination, headline, entries, next, files, false)
		verbose := slices.Concat(args, []string{"--verbose", "--format", "human"})
		assertHuman(t, run(t, verbose, exit, ""), destination, headline, entries, next, files, true)
		if exit == 2 && (runtime.GOOS == "darwin" && runtime.GOARCH == "arm64") {
			occupied := append([]string{}, generate...)
			occupied[1] = destination
			result["mode"], result["status"] = json.RawMessage(`"generate"`), json.RawMessage(`"conflict"`)
			want, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			assertJSON(t, run(t, jsonArgs(occupied), 2, ""), fmt.Sprintf(`{"api_version":"v1","command":"init","ok":true,"result":%s}`, want))
			const blocked = "Conflict: Generation blocked; no files written."
			assertHuman(t, run(t, occupied, 2, ""), destination, blocked, entries, next, files, false)
			assertHuman(t, run(t, append(occupied, "--verbose"), 2, ""), destination, blocked, entries+"Mode: generate\nStatus: conflict\n", next, files, true)
		}
		if exit == 0 {
			plannedFiles = result["files"]
			if err := os.WriteFile(destination, []byte("sentinel"), 0600); err != nil {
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
