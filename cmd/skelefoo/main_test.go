package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"aead.dev/minisign"
)

const humanHelp = `SkeleFoo dev  /  Developer tools (offline by default)
  skelefoo <command> [options]

Start a Go CLI
  init            Preview or generate a project.
  Only init without --dry-run writes project files.
  Generation requires macOS ARM64.
  skelefoo init ./example --profile go-cli --name Example \
    --id example --module example.com/example --dry-run

Inventory a project
  audit           Inventory a local project without writing files.
  skelefoo audit .

Review a local skill
  skills inspect  Check structure, not safety.
  skills install  Preview only. Requires --dry-run.
  skelefoo skills inspect ./example-skill

Read engineering guides
  guides list     List guides and editorial status.
  guides show     Read one guide as Markdown.

Manage SkeleFoo
  install         Enroll an authenticated release from local materials.
  update          Check, preview or apply an update.
  rollback        Reactivate the retained SkeleFoo release offline.
  recover         Reconcile a pending SkeleFoo transition offline.
  update --check  Query stable releases on GitHub.
  update --dry-run  Preview a possible update without changes.

Reference
  help            Show available commands and usage.
  version         Show the development version.
` + commonHelp + `Exit: 0 success  1 failure  2 conflict  3 usage error

Learn more
  skelefoo help init
  skelefoo help audit
  skelefoo help skills
  skelefoo help guides
  skelefoo help update
  skelefoo help install
  skelefoo help rollback
  skelefoo help recover
  skelefoo help --format json
` + docsHelp

const commonHelp = `
Options
  --help          Show help without writing.
  --format        human (default) or json. Specify once.
  --verbose       Human operations only; not with --help.
`

const docsHelp = "Docs: github.com/pablobernardo/skelefoo\n      docs/user/README.md\n"

const initHelp = `SkeleFoo dev  /  init
Preview or generate a standalone Go CLI.
  skelefoo init <destination> --profile go-cli \
    --name <name> --id <id> --module <path> [--dry-run]

Required
  <destination>   New path for generation.
  --profile       Project profile; go-cli is required.
  --name          Project display name; required.
  --id            Product ID; required.
  --module        Go module path; required.
Optional
  --dry-run       Preview without writing files.

Preview first
  skelefoo init ./example --profile go-cli --name Example \
    --id example --module example.com/example --dry-run
Without --dry-run, init creates the project.
Use macOS ARM64 and a local parent directory under
your exclusive control. Even an empty destination
may pass preview but fail generation.
` + commonHelp + moreHelp

const moreHelp = "\nLearn more\n  skelefoo help\n" + docsHelp

const skillsHelp = `SkeleFoo dev  /  skills
  skelefoo skills <command>
Source: a local directory containing SKILL.md.

Inspect without running the skill
  skelefoo skills inspect ./example-skill
Note: Structure only. Safety and compatibility
      are not verified.

Preview installation
  skelefoo skills install ./example-skill \
    --target ./skills --dry-run
Requires <source>, --target and --dry-run.
Target is the installation root. No files written.
` + commonHelp + "\nLearn more\n  skelefoo help skills inspect\n  skelefoo help skills install\n" + docsHelp

const skillMore = commonHelp + "\nLearn more\n  skelefoo help skills\n" + docsHelp

const inspectHelp = `SkeleFoo dev  /  skills inspect
  skelefoo skills inspect <source>
Source: a local directory containing SKILL.md.

Inspect without running the skill
  skelefoo skills inspect ./example-skill
Note: Structure only. Safety and compatibility
      are not verified.
` + skillMore

const installHelp = `SkeleFoo dev  /  skills install
  skelefoo skills install <source> \
    --target <directory> --dry-run
Source: a local directory containing SKILL.md.

Preview installation
  skelefoo skills install ./example-skill \
    --target ./skills --dry-run
Requires <source>, --target and --dry-run.
Target is the installation root. No files written.
` + skillMore

const officialInstallHelp = `SkeleFoo dev  /  install
  ./skelefoo install [--yes] [--format human|json]
Enroll an authenticated release from local materials.

Verify the bootstrap before running it. Keep the original archive,
SHA256SUMS and SHA256SUMS.minisig beside the resolved executable.
Installs to ~/.local/bin/skelefoo and ~/.skele/foo/ without a download.
Requires a trusted macOS ARM64 release build with cgo.

Options
  --yes           Authorize this operation; required for JSON or without a terminal.
  --help          Show help without writing.
  --format        human (default) or json. Specify once.
` + moreHelp

const recoverHelp = `SkeleFoo dev  /  recover
  skelefoo recover [--yes] [--format human|json]
Reconcile a pending SkeleFoo transition offline.
Authorizes the pending transition found under lock, if any.
Use a trusted release executable by path if the launcher is unavailable.

Options
  --yes           Authorize this operation; required for JSON or without a terminal.
  --help          Show help without writing.
  --format        human (default) or json. Specify once.
` + moreHelp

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
      {"name":"guides list","summary":"List guides and editorial status.","usage":"guides list"},
      {"name":"guides show","summary":"Read one guide as Markdown.","usage":"guides show <guide>"},
      {"name":"update","summary":"Check, preview or apply an update.","usage":"update [--to vX.Y.Z] [--yes] | update --check | update --dry-run [--to vX.Y.Z]","options":[{"name":"--check","description":"Check only; never download or install."},{"name":"--dry-run","description":"Preview applicability and planned actions; never write files."},{"name":"--to","description":"Select an exact newer stable version for preview or application."},{"name":"--yes","description":"Authorize this operation; required for JSON or without a terminal."}]},
      {"name":"init","summary":"Generate a standalone Go CLI project at a new path under a local parent under exclusive control (macOS ARM64 only).","usage":"init <destination> --profile go-cli --name <name> --id <id> --module <path> [--dry-run]","options":[
        {"name":"--profile","description":"Project profile; go-cli is required."}, {"name":"--name","description":"Project display name; required."},
        {"name":"--id","description":"Product ID; required."}, {"name":"--module","description":"Go module path; required."},
        {"name":"--dry-run","description":"Preview without writing files."}
      ]},
      {"name":"audit","summary":"Inventory a local project without writing files.","usage":"audit <directory>"},
      {"name":"install","summary":"Enroll an authenticated release from local materials.","usage":"install [--yes]","options":[{"name":"--yes","description":"Authorize this operation; required for JSON or without a terminal."}]},
      {"name":"rollback","summary":"Reactivate the retained SkeleFoo release offline.","usage":"rollback [--to vX.Y.Z] [--yes]","options":[{"name":"--to","description":"Require this exact retained version."},{"name":"--yes","description":"Authorize this operation; required for JSON or without a terminal."}]},
      {"name":"recover","summary":"Reconcile a pending SkeleFoo transition offline.","usage":"recover [--yes]","options":[{"name":"--yes","description":"Authorize this operation; required for JSON or without a terminal."}]}
    ],
    "options":[
      {"name":"--help","description":"Show this help."},
      {"name":"--format","description":"Select human (default) or json output; specify once."}
    ],
    "formats":["human","json"],
    "constraints":"No existing project required. Only an explicit update mode on a versioned build can contact GitHub. Only init without --dry-run can write project files. Install, update (without --check or --dry-run), rollback, and recover require separate authorization. Install, rollback, and recover are offline. --help never writes. Structural inspection is not a safety guarantee or a complete compatibility check.",
    "exit_codes":{"0":"success","1":"output write failure, local operation failure or update check failure","2":"operation has conflicts","3":"usage error (unknown command, invalid argument or invalid format)"},
    "error_ids":["usage.unknown-command","usage.invalid-argument","usage.invalid-format","skills.inspect-failed","skills.preview-failed","init.preview-failed","init.generation-failed","init.partial","update.check-failed","audit.inspect-failed","install.authorization-required","install.unsupported","install.trust-unconfigured","install.blocked","install.failed","update.authorization-required","update.unsupported","update.trust-unconfigured","update.blocked","update.failed","update.active-changed","recover.authorization-required","recover.unsupported","recover.trust-unconfigured","recover.blocked","recover.failed","rollback.authorization-required","rollback.blocked","rollback.failed"]
  }
}`

func TestRollbackCLI(t *testing.T) {
	const rollbackHelp = `SkeleFoo v0.3.0  /  rollback
  skelefoo rollback [--to vX.Y.Z] [--yes] [--format human|json]
Reactivate the retained SkeleFoo release offline.
Only the registered previous version is eligible.
Without --yes, decline by default. Use recover for a pending transition.

Options
  --to            Require this exact retained version.
  --yes           Authorize this operation; required for JSON or without a terminal.
  --help          Show help without writing.
  --format        human (default) or json. Specify once.
` + moreHelp
	for _, args := range []string{"help rollback", "rollback --help", "rollback --to v0.2.0 --yes --help"} {
		probeUpdate(t, "v0.3.0", "offline", args, 0, rollbackHelp, "")
	}
	for _, tc := range []struct {
		args, id, message string
		code              int
	}{
		{"rollback", "rollback.authorization-required", "Rollback requires --yes without an interactive terminal or with JSON output.", 2},
		{"rollback --to v0.2.0", "rollback.authorization-required", "Rollback requires --yes without an interactive terminal or with JSON output.", 2},
		{"rollback --from v0.3.0", "usage.invalid-argument", `Invalid argument: "--from".`, 3},
		{"rollback --check", "usage.invalid-argument", `Invalid argument: "--check".`, 3},
		{"rollback --dry-run", "usage.invalid-argument", `Invalid argument: "--dry-run".`, 3},
		{"rollback --yes --yes", "usage.invalid-argument", "Specify --yes only once.", 3},
		{"rollback --help --help", "usage.invalid-argument", "Specify --help only once.", 3},
		{"rollback --to", "usage.invalid-argument", "Missing value for --to. Expected vX.Y.Z.", 3},
		{"rollback --to 0.2.0", "usage.invalid-argument", `Invalid --to version: "0.2.0". Expected vX.Y.Z.`, 3},
		{"rollback --to v0.2.0-rc.1", "usage.invalid-argument", `Invalid --to version: "v0.2.0-rc.1". Expected vX.Y.Z.`, 3},
		{"rollback --to v0.2.0 --to v0.1.0", "usage.invalid-argument", "Specify --to only once.", 3},
	} {
		t.Run(tc.args, func(t *testing.T) {
			probeUpdate(t, "v0.3.0", "offline", tc.args, tc.code, "", "Error: "+tc.message+"\nNext: skelefoo help rollback\n")
			want := fmt.Sprintf(`{"api_version":"v1","command":"rollback","ok":false,"error":{"id":%q,"message":%q}}`, tc.id, tc.message)
			probeUpdate(t, "v0.3.0", "offline", tc.args+" --format json", tc.code, want, "")
		})
	}
	probeUpdate(t, "dev", "offline", "rollback --yes --format json", 2, `{"api_version":"v1","command":"rollback","ok":false,"error":{"id":"rollback.blocked","message":"Rollback requires an exact stable release build (vX.Y.Z)."}}`, "")
}

func TestOfficialInstallPublicIdentity(t *testing.T) {
	const publicLine = "RWT6ffLHRwCKLsc7FhUmwbTHaP/wlhigmqMSATvp97hrsKoUX4bHDJ4R"
	const publicFile = "untrusted comment: minisign public key 2E8A0047C7F27DFA\n" + publicLine + "\n"
	if officialInstallPublicKey != publicLine {
		t.Errorf("official pin = %q; want exact public line %q", officialInstallPublicKey, publicLine)
	}
	if !configuredInstallPin(officialInstallPublicKey) {
		t.Error("official pin does not pass the canonical Ed25519 pin check")
	}
	var public minisign.PublicKey
	if err := public.UnmarshalText([]byte(officialInstallPublicKey)); err != nil {
		t.Fatalf("Minisign could not parse the official pin: %v", err)
	}
	got, err := public.MarshalText()
	if err != nil || string(got) != publicFile {
		t.Errorf("Minisign public file = %q (error: %v); want %q", got, err, publicFile)
	}
}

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
		{[]string{"help"}, strings.NewReplacer("SkeleFoo dev", "SkeleFoo v0.1.0", oldSummary, newSummary).Replace(humanHelp)},
		{[]string{"help", "--format", "json"}, strings.Replace(jsonHelp, oldSummary, newSummary, 1)},
		{[]string{"version"}, "v0.1.0\n"},
		{[]string{"version", "--format", "json"}, `{"api_version":"v1","command":"version","ok":true,"result":{"version":"v0.1.0"}}` + "\n"},
	} {
		cmd := exec.Command(binary, tc.args...)
		cmd.Dir = dir
		cmd.Env = []string{"HOME=" + dir}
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

	for _, tc := range []struct {
		command, label string
		options        []string
	}{
		{"install", "Official installation", nil},
		{"update", "Update", []string{"--to", "v0.2.0"}},
		{"recover", "Recovery", nil},
		{"rollback", "Rollback", nil},
	} {
		t.Run(tc.command, func(t *testing.T) {
			id, message := tc.command+".unsupported", tc.label+" requires macOS ARM64 with cgo and a non-elevated user."
			if supportsActivation && os.Geteuid() > 0 && os.Geteuid() == os.Getuid() && os.Getegid() == os.Getgid() {
				id, message = tc.command+".blocked", "HOME must be a clean absolute path to a private, physical directory."
			}
			if tc.command == "rollback" {
				id = "rollback.blocked"
			}
			for _, format := range []string{"human", "json"} {
				t.Run(format, func(t *testing.T) {
					args := append([]string{tc.command, "--yes", "--format", format}, tc.options...)
					cmd := exec.Command(binary, args...)
					cmd.Dir = t.TempDir()
					// With a pin, the relative HOME is refused before any path inspection or discovery.
					cmd.Env = []string{"HOME=."}
					wantOut, wantErr := "", "Error: "+message+"\nNext: skelefoo help "+tc.command+"\n"
					if format == "json" {
						wantOut = fmt.Sprintf(`{"api_version":"v1","command":%q,"ok":false,"error":{"id":%q,"message":%q}}`+"\n", tc.command, id, message)
						wantErr = ""
					}
					exit, stdout, stderr := invokeCLI(t, cmd, false)
					if exit != 2 || stdout != wantOut || stderr != wantErr {
						t.Errorf("exit=%d stdout=%q stderr=%q; want exit=2 stdout=%q stderr=%q", exit, stdout, stderr, wantOut, wantErr)
					}
					entries, err := os.ReadDir(cmd.Dir)
					if err != nil || len(entries) != 0 {
						t.Errorf("working directory (HOME) must remain empty: %v (read: %v)", entries, err)
					}
				})
			}
		})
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
		{
			name: "explicit init topic before JSON", args: []string{"help", "init", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"help","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"init\"."}}`,
		},
		{
			name: "explicit skill topic after JSON", args: []string{"--format", "json", "help", "skills", "install"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"help","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"skills\"."}}`,
		},
		{
			name: "explicit JSON topic precedes extra argument", args: []string{"help", "skills", "inspect", "extra", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"help","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"skills\"."}}`,
		},
		{name: "help init", args: []string{"help", "init"}, stdout: initHelp},
		{name: "official install topic", args: []string{"help", "install"}, stdout: officialInstallHelp},
		{name: "official install help never operates", args: []string{"install", "--yes", "--help"}, stdout: officialInstallHelp},
		{name: "recovery topic", args: []string{"help", "recover"}, stdout: recoverHelp},
		{name: "recovery help never operates", args: []string{"recover", "--yes", "--help"}, stdout: recoverHelp},
		{name: "recovery JSON discovery", args: []string{"recover", "--help", "--format", "json"}, stdout: jsonHelp, jsonOutput: true},
		{name: "official install JSON discovery", args: []string{"install", "--help", "--format", "json"}, stdout: jsonHelp, jsonOutput: true},
		{name: "official install no terminal", args: []string{"install"}, exit: 2, stderr: "Error: Installation requires --yes without an interactive terminal or with JSON output.\nNext: skelefoo help install\n"},
		{name: "official install rejects dev with authorization", args: []string{"install", "--yes", "--format", "json"}, exit: 2, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"install","ok":false,"error":{"id":"install.unsupported","message":"Official installation requires an exact stable release build (vX.Y.Z)."}}`},
		{name: "official install duplicate authorization with help", args: []string{"install", "--yes", "--yes", "--help", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"install","ok":false,"error":{"id":"usage.invalid-argument","message":"Specify --yes only once."}}`},
		{name: "no material path override", args: []string{"install", "./elsewhere"}, exit: 3, stderr: "Error: Invalid argument: \"./elsewhere\".\nNext: skelefoo help install\n"},
		{name: "skill install remains preview-only", args: []string{"skills", "install", "--yes"}, exit: 3, stderr: "Error: Invalid argument: \"--yes\".\nNext: skelefoo help skills install\n"},
		{name: "help skills", args: []string{"help", "skills"}, stdout: skillsHelp},
		{name: "help inspect", args: []string{"help", "skills", "inspect"}, stdout: inspectHelp},
		{name: "help install", args: []string{"help", "skills", "install"}, stdout: installHelp},
		{name: "install help", args: []string{"skills", "install", "--help"}, stdout: installHelp},
		{name: "verbose version", args: []string{"version", "--verbose"}, exit: 3, stderr: "Invalid argument: \"--verbose\".\n"},
		{name: "duplicate verbose", args: []string{"init", "--verbose", "--verbose"}, exit: 3, stderr: "Error: Specify --verbose only once.\nNext: skelefoo help init\n"},
		{name: "verbose with help", args: []string{"init", "--verbose", "--help"}, exit: 3, stderr: "Error: Cannot combine --verbose with --help.\nNext: skelefoo help init\n"},
		{name: "help before verbose", args: []string{"skills", "inspect", "--help", "--verbose"}, exit: 3, stderr: "Error: Cannot combine --verbose with --help.\nNext: skelefoo help skills inspect\n"},
		{name: "verbose install help", args: []string{"skills", "install", "--verbose", "--help"}, exit: 3, stderr: "Error: Cannot combine --verbose with --help.\nNext: skelefoo help skills install\n"},
		{name: "generation verbose help", args: []string{"init", "./example", "--profile", "go-cli", "--name", "Example", "--id", "example", "--module", "example.com/example", "--verbose", "--help"}, exit: 3, stderr: "Error: Cannot combine --verbose with --help.\nNext: skelefoo help init\n"},
		{name: "inspection verbose help", args: []string{"skills", "inspect", "./example-skill", "--verbose", "--help"}, exit: 3, stderr: "Error: Cannot combine --verbose with --help.\nNext: skelefoo help skills inspect\n"},
		{name: "installation verbose help", args: []string{"skills", "install", "./example-skill", "--target", "./my-skills", "--dry-run", "--verbose", "--help"}, exit: 3, stderr: "Error: Cannot combine --verbose with --help.\nNext: skelefoo help skills install\n"},
		{name: "verbose before JSON", args: []string{"init", "--verbose", "--force", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"init","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"--verbose\"."}}`},
		{name: "verbose after JSON", args: []string{"--format", "json", "skills", "inspect", "--verbose"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"skills.inspect","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"--verbose\"."}}`},
		{name: "earlier error before verbose", args: []string{"init", "--bad", "--verbose", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"init","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"--bad\"."}}`},
		{name: "unknown topic", args: []string{"help", "adopt"}, exit: 3, stderr: "Invalid argument: \"adopt\".\n"},
		{name: "new command does not change version operands", args: []string{"version", "audit", "--format", "json"}, exit: 3, jsonOutput: true,
			stdout: `{"api_version":"v1","command":"version","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"audit\"."}}`},
		{name: "new command does not change existing help operands", args: []string{"help", "init", "audit"}, exit: 3, stderr: "Invalid argument: \"audit\".\n"},
		{name: "extra topic", args: []string{"help", "init", "extra"}, exit: 3, stderr: "Invalid argument: \"extra\".\n"},
		{name: "skills group help", args: []string{"skills", "--help"}, stdout: skillsHelp},
		{name: "preview help without operands", args: []string{"skills", "install", "--help", "--format", "json"}, stdout: jsonHelp, jsonOutput: true},
		{name: "inspect help without operands", args: []string{"skills", "inspect", "--help"}, stdout: inspectHelp},
		{name: "init help without operands", args: []string{"init", "--help"}, stdout: initHelp},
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
			cmd.Env = []string{"GOTOOLCHAIN=local", "GOPROXY=off", "HOME=" + dir}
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
	t.Run("guides", func(t *testing.T) { testGuides(t, binary) })
	t.Run("local skills", func(t *testing.T) { testSkillCLI(t, binary) })
	t.Run("project init", func(t *testing.T) { testInitCLI(t, binary) })
	t.Run("project audit", func(t *testing.T) { testAuditCLI(t, binary) })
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
