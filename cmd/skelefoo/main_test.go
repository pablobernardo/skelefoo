package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

const humanHelp = `Usage: skelefoo [help|version] [--help] [--format human|json]
       skelefoo skills inspect <source> [--help] [--format human|json]
       skelefoo skills install <source> --target <directory> --dry-run [--help] [--format human|json]
       skelefoo init <destination> --profile go-cli --name <name> --id <id> --module <path> [--dry-run] [--help] [--format human|json]

Commands:
  help     Show available commands and usage.
  version  Show the development version.
  skills inspect  Inspect a local skill structurally.
  skills install  Preview installation of a local skill without writing files.
    --target  Installation root; required for preview.
    --dry-run  Preview only; required. Actual installation is unavailable.
  init     Generate a standalone Go CLI project at a new path under a local parent under exclusive control (macOS ARM64 only).
    --profile  Project profile; go-cli is required.
    --name  Project display name; required.
    --id  Product ID; required.
    --module  Go module path; required.
    --dry-run  Preview without writing files.

Options:
  --help    Show this help.
  --format  Select human (default) or json output; specify once.

No command needs an existing project or network. Only init without --dry-run can write project files; --help never writes. Structural inspection is not a safety guarantee or a complete compatibility check.
Exit codes: 0 success; 1 output write failure or local operation failure; 2 operation has conflicts; 3 usage error (unknown command, invalid argument or invalid format).
`

const jsonHelp = `{
  "api_version":"v1","command":"help","ok":true,"result":{
    "commands":[
      {"name":"help","summary":"Show available commands and usage."},
      {"name":"version","summary":"Show the development version."},
      {"name":"skills inspect","summary":"Inspect a local skill structurally.","usage":"skills inspect <source>"},
      {"name":"skills install","summary":"Preview installation of a local skill without writing files.","usage":"skills install <source> --target <directory> --dry-run","options":[
        {"name":"--target","description":"Installation root; required for preview."},
        {"name":"--dry-run","description":"Preview only; required. Actual installation is unavailable."}
      ]},
      {"name":"init","summary":"Generate a standalone Go CLI project at a new path under a local parent under exclusive control (macOS ARM64 only).","usage":"init <destination> --profile go-cli --name <name> --id <id> --module <path> [--dry-run]","options":[
        {"name":"--profile","description":"Project profile; go-cli is required."}, {"name":"--name","description":"Project display name; required."},
        {"name":"--id","description":"Product ID; required."}, {"name":"--module","description":"Go module path; required."},
        {"name":"--dry-run","description":"Preview without writing files."}
      ]}
    ],
    "options":[
      {"name":"--help","description":"Show this help."},
      {"name":"--format","description":"Select human (default) or json output; specify once."}
    ],
    "formats":["human","json"],
    "constraints":"No command needs an existing project or network. Only init without --dry-run can write project files; --help never writes. Structural inspection is not a safety guarantee or a complete compatibility check.",
    "exit_codes":{"0":"success","1":"output write failure or local operation failure","2":"operation has conflicts","3":"usage error (unknown command, invalid argument or invalid format)"},
    "error_ids":["usage.unknown-command","usage.invalid-argument","usage.invalid-format","skills.inspect-failed","skills.preview-failed","init.preview-failed","init.generation-failed","init.partial"]
  }
}`

func TestInjectedVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the standalone executable")
	}

	dir := t.TempDir()
	binary := filepath.Join(dir, "skelefoo")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-ldflags", "-X main.version=v0.1.0", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("versioned build: %v\n%s", err, output)
	}

	const oldSummary = "Show the development version."
	const newSummary = "Show the executable version."
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"help"}, strings.Replace(humanHelp, oldSummary, newSummary, 1)},
		{[]string{"help", "--format", "json"}, strings.Replace(jsonHelp, oldSummary, newSummary, 1)},
		{[]string{"version"}, "v0.1.0\n"},
		{[]string{"version", "--format", "json"}, `{"api_version":"v1","command":"version","ok":true,"result":{"version":"v0.1.0"}}` + "\n"},
	} {
		cmd := exec.Command(binary, tc.args...)
		cmd.Dir = dir
		exit, stdout, stderr := invokeCLI(t, cmd, false)
		if exit != 0 || stderr != "" {
			t.Fatalf("%v: exit %d, stderr %q", tc.args, exit, stderr)
		}
		if len(tc.args) > 1 {
			assertJSON(t, stdout, tc.want)
		} else if stdout != tc.want {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want %q", tc.args, exit, stdout, stderr, tc.want)
		}
	}
}

func TestStandaloneCLI(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs the standalone executable")
	}

	binary := filepath.Join(t.TempDir(), "skelefoo")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if output, err := exec.Command("go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("standalone executable unavailable: %v\n%s", err, output)
	}

	tests := []struct {
		name           string
		args           []string
		exit           int
		stdout         string
		stderr         string
		jsonOutput     bool
		readOnlyStdout bool
	}{
		{name: "default help", stdout: humanHelp},
		{name: "human help", args: []string{"help"}, stdout: humanHelp},
		{name: "help flag", args: []string{"--help"}, stdout: humanHelp},
		{name: "command help", args: []string{"version", "--help"}, stdout: humanHelp},
		{name: "legacy repeated help", args: []string{"version", "--help", "--help"}, stdout: humanHelp},
		{name: "skills group help", args: []string{"skills", "--help"}, stdout: humanHelp},
		{name: "preview help without operands", args: []string{"skills", "install", "--help", "--format", "json"}, stdout: jsonHelp, jsonOutput: true},
		{name: "inspect help without operands", args: []string{"skills", "inspect", "--help"}, stdout: humanHelp},
		{name: "init help without operands", args: []string{"init", "--help"}, stdout: humanHelp},
		{name: "JSON init help without operands", args: []string{"--format", "json", "init", "--help"}, stdout: jsonHelp, jsonOutput: true},
		{name: "human version", args: []string{"version"}, stdout: "dev\n"},
		{name: "explicit human", args: []string{"--format", "human", "version"}, stdout: "dev\n"},
		{name: "JSON discovery", args: []string{"help", "--format", "json"}, stdout: jsonHelp, jsonOutput: true},
		{name: "JSON help flag", args: []string{"--format", "json", "--help"}, stdout: jsonHelp, jsonOutput: true},
		{
			name: "JSON version", args: []string{"--format", "json", "version"}, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"version","ok":true,"result":{"version":"dev"}}`,
		},
		{name: "help write failure", args: []string{"help"}, readOnlyStdout: true, exit: 1},
		{name: "version write failure", args: []string{"version"}, readOnlyStdout: true, exit: 1},
		{name: "JSON write failure", args: []string{"version", "--format", "json"}, readOnlyStdout: true, exit: 1},
		{name: "unknown command", args: []string{"nope"}, exit: 3, stderr: "Unknown command: \"nope\".\n"},
		{name: "invalid argument", args: []string{"version", "extra"}, exit: 3, stderr: "Invalid argument: \"extra\".\n"},
		{name: "unknown flag", args: []string{"--bogus"}, exit: 3, stderr: "Invalid argument: \"--bogus\".\n"},
		{name: "invalid format", args: []string{"help", "--format", "xml"}, exit: 3, stderr: "Invalid format: \"xml\". Expected human or json.\n"},
		{name: "missing format", args: []string{"--format"}, exit: 3, stderr: "Missing value for --format. Expected human or json.\n"},
		{
			name: "JSON unknown command", args: []string{"nope", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"nope","ok":false,"error":{"id":"usage.unknown-command","message":"Unknown command: \"nope\"."}}`,
		},
		{
			name: "JSON invalid argument", args: []string{"--format", "json", "version", "extra"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"version","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"extra\"."}}`,
		},
		{
			name: "help does not mask invalid arguments", args: []string{"version", "extra", "--help", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"version","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"extra\"."}}`,
		},
		{
			name: "JSON invalid format", args: []string{"help", "--format", "xml", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"help","ok":false,"error":{"id":"usage.invalid-format","message":"Invalid format: \"xml\". Expected human or json."}}`,
		},
		{
			name: "JSON duplicate formats", args: []string{"--format", "human", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"help","ok":false,"error":{"id":"usage.invalid-argument","message":"Specify --format only once."}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command(binary, tt.args...)
			cmd.Dir = dir
			cmd.Env = []string{"GOTOOLCHAIN=local", "GOPROXY=off"}
			exit, stdout, stderr := invokeCLI(t, cmd, tt.readOnlyStdout)
			if exit != tt.exit || stderr != tt.stderr {
				t.Errorf("exit=%d stderr=%q; want exit=%d stderr=%q", exit, stderr, tt.exit, tt.stderr)
			}
			if tt.jsonOutput {
				assertJSON(t, stdout, tt.stdout)
			} else if stdout != tt.stdout {
				t.Errorf("stdout=%q; want %q", stdout, tt.stdout)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 0 {
				t.Errorf("working directory must remain empty: %v (read: %v)", entries, err)
			}
		})
	}
	t.Run("local skills", func(t *testing.T) { testSkillCLI(t, binary) })
	t.Run("project init", func(t *testing.T) { testInitCLI(t, binary) })
}

func assertJSON(t *testing.T, stdout, expected string) {
	t.Helper()
	var got, want any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("stdout=%s; want one JSON document %s (decode: %v)", stdout, expected, err)
	}
}

func invokeCLI(t *testing.T, cmd *exec.Cmd, readOnlyStdout bool) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if cmd.Stdout == nil {
		cmd.Stdout = &stdout
	}
	cmd.Stderr = &stderr
	if readOnlyStdout {
		sink, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		defer sink.Close()
		cmd.Stdout = sink
	}
	if err := cmd.Run(); err != nil {
		var exited *exec.ExitError
		if !errors.As(err, &exited) {
			t.Fatalf("run CLI: %v", err)
		}
		return exited.ExitCode(), stdout.String(), stderr.String()
	}
	return 0, stdout.String(), stderr.String()
}
