package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const auditHelp = `SkeleFoo dev  /  audit
  skelefoo audit <directory> [--format human|json]
Inventory a local project without writing files.

Examples
  skelefoo audit .
  skelefoo audit ./project --format json

Reports structural facts, not quality or compliance.
Unknown facts can appear in a successful report.

Options
  --help          Show help without writing.
  --format        human (default) or json. Specify once.
` + moreHelp

func testAuditCLI(t *testing.T, binary string) {
	run := func(t *testing.T, dir string, args ...string) (int, string, string) {
		t.Helper()
		cmd := exec.Command(binary, args...)
		cmd.Dir = dir
		return invokeCLI(t, cmd, false)
	}
	const emptyReport = `{"api_version":"v1","command":"audit","ok":true,"result":{"facts":[{"id":"go.module","path":"go.mod","status":"absent"}]}}`
	const badRoot = `{"api_version":"v1","command":"audit","ok":false,"error":{"id":"audit.inspect-failed","message":"Could not inspect the project directory."}}`
	const badOperand = `{"api_version":"v1","command":"audit","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"extra\"."}}`
	for _, tc := range []struct {
		name   string
		args   []string
		exit   int
		stdout string
		stderr string
		json   bool
	}{
		{name: "empty directory", args: []string{"audit", ".", "--format", "json"}, stdout: emptyReport, json: true},
		{name: "help topic", args: []string{"help", "audit"}, stdout: auditHelp},
		{name: "help flag", args: []string{"audit", "--help"}, stdout: auditHelp},
		{name: "help does not inspect", args: []string{"audit", "./missing", "--help"}, stdout: auditHelp},
		{name: "JSON flag help is global discovery", args: []string{"audit", "--help", "--format", "json"}, stdout: jsonHelp, json: true},
		{name: "JSON explicit topic is unsupported", args: []string{"help", "audit", "--format", "json"}, exit: 3, json: true,
			stdout: `{"api_version":"v1","command":"help","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"audit\"."}}`},
		{name: "empty operand before directory", args: []string{"audit", "", ".", "--format", "json"}, exit: 3, json: true,
			stdout: `{"api_version":"v1","command":"audit","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"\"."}}`},
		{name: "missing directory argument", args: []string{"audit"}, exit: 3, stderr: "Error: Specify a project directory.\nNext: skelefoo help audit\n"},
		{name: "extra operand with help", args: []string{"audit", ".", "extra", "--help", "--format", "json"}, exit: 3, stdout: badOperand, json: true},
		{name: "unsupported audit flag", args: []string{"audit", ".", "--verbose"}, exit: 3, stderr: "Error: Invalid argument: \"--verbose\".\nNext: skelefoo help audit\n"},
		{name: "invalid format", args: []string{"audit", ".", "--format", "xml"}, exit: 3, stderr: "Error: Invalid format: \"xml\". Expected human or json.\nNext: skelefoo help audit\n"},
		{name: "duplicate help", args: []string{"--help", "audit", "--help"}, exit: 3, stderr: "Error: Specify --help only once.\nNext: skelefoo help audit\n"},
		{name: "unusable root human", args: []string{"audit", "./missing"}, exit: 1, stderr: "Error: Could not inspect the project directory.\nNext: Check the path and permissions. See skelefoo help audit.\n"},
		{name: "unusable root JSON", args: []string{"audit", "./missing", "--format", "json"}, exit: 1, stdout: badRoot, json: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			exit, stdout, stderr := run(t, dir, tc.args...)
			if exit != tc.exit || stderr != tc.stderr {
				t.Errorf("exit=%d stderr=%q; want exit=%d stderr=%q", exit, stderr, tc.exit, tc.stderr)
			}
			if tc.json {
				assertJSON(t, stdout, tc.stdout)
			} else if stdout != tc.stdout {
				t.Errorf("stdout=%q; want %q", stdout, tc.stdout)
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
				t.Errorf("working directory must remain empty: %v (read: %v)", entries, err)
			}
		})
	}

	t.Run("Go module over a named directory", func(t *testing.T) {
		dir := t.TempDir()
		root := filepath.Join(dir, "library")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		const module = "module example.com/library\n\ngo 1.22\n"
		modPath := filepath.Join(root, "go.mod")
		if err := os.WriteFile(modPath, []byte(module), 0o600); err != nil {
			t.Fatal(err)
		}
		const wantHuman = "Project inventory (structural evidence only)\n\nGo\n  go.module: present [\"go.mod\"] — \"example.com/library\"\n  go.version: present [\"go.mod\"] — \"1.22\"\n"
		exit, human, stderr := run(t, dir, "audit", "./library")
		if exit != 0 || stderr != "" || human != wantHuman {
			t.Errorf("exit=%d stdout=%q stderr=%q; want exit=0 stdout=%q stderr empty", exit, human, stderr, wantHuman)
		}
		const wantJSON = `{"api_version":"v1","command":"audit","ok":true,"result":{"facts":[{"id":"go.module","path":"go.mod","status":"present","value":"example.com/library"},{"id":"go.version","path":"go.mod","status":"present","value":"1.22"}]}}`
		exit, stdout, stderr := run(t, dir, "audit", "./library", "--format", "json")
		if exit != 0 || stderr != "" {
			t.Errorf("exit=%d stderr=%q; want exit=0 stderr empty", exit, stderr)
		}
		assertJSON(t, stdout, wantJSON)
		exit, second, stderr := run(t, dir, "--format", "json", "audit", "./library")
		if exit != 0 || second != stdout || stderr != "" {
			t.Errorf("repeat: exit=%d stdout=%q stderr=%q; want first JSON stdout unchanged", exit, second, stderr)
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 || entries[0].Name() != "go.mod" {
			t.Errorf("unexpected entries after audit: %v (read: %v)", entries, err)
		}
		if content, err := os.ReadFile(modPath); err != nil || string(content) != module {
			t.Errorf("go.mod changed: %q (read: %v)", content, err)
		}
	})

	t.Run("hard-linked module keeps generic evidence", func(t *testing.T) {
		dir := t.TempDir()
		root := filepath.Join(dir, "project")
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
		source := filepath.Join(dir, "external.mod")
		if err := os.WriteFile(source, []byte("module example.com/linked-manifest\n\ngo 1.99.987\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(source, filepath.Join(root, "go.mod")); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# Project\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		const wantHuman = "Project inventory (structural evidence only)\n\nGo\n  go.module: unknown [\"go.mod\"] — \"expected one hard link\"\n\nDocumentation\n  docs.readme: present [\"README.md\"]\n"
		const wantJSON = `{"api_version":"v1","command":"audit","ok":true,"result":{"facts":[{"id":"docs.readme","path":"README.md","status":"present"},{"id":"go.module","path":"go.mod","status":"unknown","value":"expected one hard link"}]}}` + "\n"
		for _, tc := range []struct {
			name string
			args []string
			want string
		}{
			{name: "human", args: []string{"audit", "./project"}, want: wantHuman},
			{name: "json", args: []string{"audit", "./project", "--format", "json"}, want: wantJSON},
		} {
			t.Run(tc.name, func(t *testing.T) {
				exit, stdout, stderr := run(t, dir, tc.args...)
				if exit != 0 || stdout != tc.want || stderr != "" {
					t.Errorf("exit=%d stdout=%q stderr=%q; want exit=0 stdout=%q stderr empty", exit, stdout, stderr, tc.want)
				}
			})
		}
	})

	t.Run("partial report keeps generic evidence", func(t *testing.T) {
		dir := t.TempDir()
		const malformed = "module\nprivate-marker-that-must-not-be-printed\n"
		for name, data := range map[string]string{"go.mod": malformed, "README.md": "# Generic project\n"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		exit, stdout, stderr := run(t, dir, "audit", ".")
		if exit != 0 || stderr != "" || !strings.Contains(stdout, "\nGo\n  go.module: unknown [\"go.mod\"]") ||
			!strings.Contains(stdout, "\nDocumentation\n  docs.") || !strings.Contains(stdout, "present [\"README.md\"]") ||
			strings.Contains(stdout, "private-marker") {
			t.Errorf("expected grouped partial report without raw input; exit=%d stdout=%q stderr=%q", exit, stdout, stderr)
		}
	})
}
