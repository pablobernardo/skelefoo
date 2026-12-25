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
	"testing"
)

const humanHelp = `Usage: skelefoo [help|version] [--help] [--format human|json]

Commands:
  help     Show available commands and usage.
  version  Show the development version.

Options:
  --help    Show this help.
  --format  Select human (default) or json output; specify once.

No command takes positional arguments, needs a project or network, or writes files.
Exit codes: 0 success; 1 output write failure; 3 usage error (unknown command, invalid argument or invalid format).
`

const jsonHelp = `{
  "api_version":"v1","command":"help","ok":true,"result":{
    "commands":[
      {"name":"help","summary":"Show available commands and usage."},
      {"name":"version","summary":"Show the development version."}
    ],
    "options":[
      {"name":"--help","description":"Show this help."},
      {"name":"--format","description":"Select human (default) or json output; specify once."}
    ],
    "formats":["human","json"],
    "constraints":"No command takes positional arguments, needs a project or network, or writes files.",
    "exit_codes":{"0":"success","1":"output write failure","3":"usage error (unknown command, invalid argument or invalid format)"},
    "error_ids":["usage.unknown-command","usage.invalid-argument","usage.invalid-format"]
  }
}`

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
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if tt.readOnlyStdout {
				sink, err := os.Open(os.DevNull)
				if err != nil {
					t.Fatal(err)
				}
				defer sink.Close()
				cmd.Stdout = sink
			}

			exit := 0
			if err := cmd.Run(); err != nil {
				var exited *exec.ExitError
				if !errors.As(err, &exited) {
					t.Fatalf("run CLI: %v", err)
				}
				exit = exited.ExitCode()
			}
			if exit != tt.exit || stderr.String() != tt.stderr {
				t.Errorf("exit=%d stderr=%q; want exit=%d stderr=%q", exit, stderr.String(), tt.exit, tt.stderr)
			}
			if tt.jsonOutput {
				var got, want any
				if err := json.Unmarshal([]byte(tt.stdout), &want); err != nil {
					t.Fatalf("invalid expected JSON: %v", err)
				}
				if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("stdout=%s; want one JSON document %s (decode: %v)", &stdout, tt.stdout, err)
				}
			} else if stdout.String() != tt.stdout {
				t.Errorf("stdout=%q; want %q", stdout.String(), tt.stdout)
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 0 {
				t.Errorf("working directory must remain empty: %v (read: %v)", entries, err)
			}
		})
	}
}
