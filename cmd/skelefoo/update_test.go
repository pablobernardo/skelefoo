package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/pablobernardo/skeleupdate"
)

const updateHelp = `SkeleFoo dev  /  update
  skelefoo update [--to vX.Y.Z] [--yes]
  skelefoo update --check
  skelefoo update --dry-run [--to vX.Y.Z]
Check, preview or apply an update.
Applying requires an authorized exact source and target.
Without --yes, decline by default. Check and preview never write.

Options
  --check         Check only; never download or install.
  --dry-run       Preview applicability and planned actions; never write files.
  --to            Select an exact newer stable version for preview or application.
  --yes           Authorize this operation; required for JSON or without a terminal.
  --help          Show help without writing.
  --format        human (default) or json. Specify once.

Learn more
  skelefoo help
` + docsHelp

const releaseURL = "https://github.com/pablobernardo/skelefoo/releases/tag/v0.2.0"

func testAsset() string {
	return "skelefoo_v0.2.0_" + runtime.GOOS + "_" + runtime.GOARCH + ".tar.gz"
}

// Exercise the CLI streams and exit codes in a child with discovery stubs.
func TestUpdateProcess(t *testing.T) {
	if len(os.Args) < 6 || os.Args[2] != "--" {
		return
	}
	version = os.Args[3]
	scenario := os.Args[4]
	calls, badConfig := "", false
	var cancelCaller context.CancelFunc
	validate := func(cfg skeleupdate.Config, tag string) bool {
		wantAsset := fmt.Sprintf("skelefoo_%s_%s_%s.tar.gz", tag, runtime.GOOS, runtime.GOARCH)
		ok := cfg.Owner == "pablobernardo" && cfg.Repository == "skelefoo" && cfg.CurrentVersion == os.Args[3] &&
			cfg.AssetName != nil && cfg.AssetName(tag) == wantAsset
		badConfig = badConfig || !ok
		return ok
	}
	check := func(ctx context.Context, cfg skeleupdate.Config) (skeleupdate.Result, error) {
		calls += "C"
		tag := "v0.2.0"
		switch scenario {
		case "changed":
			tag = "v0.4.0"
		case "current", "budget", "caller-cancel":
			tag = "v0.3.0"
		}
		if !validate(cfg, tag) {
			return skeleupdate.Result{}, skeleupdate.ErrInvalidConfig
		}
		if scenario == "budget" {
			time.Sleep(2 * time.Second)
		}
		if err := ctx.Err(); err != nil {
			return skeleupdate.Result{}, err
		}
		result := skeleupdate.Result{CurrentVersion: cfg.CurrentVersion, LatestVersion: tag}
		switch scenario {
		case "upgrade", "changed":
			result.Status, result.AssetName = skeleupdate.UpdateAvailable, cfg.AssetName(tag)
		case "equal", "current", "budget", "caller-cancel":
			result.Status = skeleupdate.UpToDate
		case "ahead":
			result.Status = skeleupdate.Ahead
		case "timeout":
			return skeleupdate.Result{}, context.DeadlineExceeded
		case "prereleases":
			return skeleupdate.Result{}, skeleupdate.ErrNoStableRelease
		case "missing":
			return skeleupdate.Result{}, skeleupdate.ErrAssetNotFound
		case "limited":
			return skeleupdate.Result{}, skeleupdate.ErrRateLimited
		case "failure":
			return skeleupdate.Result{}, errors.New("release check failed")
		}
		return result, nil
	}
	find := func(ctx context.Context, cfg skeleupdate.Config) (string, error) {
		calls += "F"
		// Discovery may ask for names for different releases before selecting.
		if !validate(cfg, "v0.5.0") || !validate(cfg, "v0.4.0") {
			return "", skeleupdate.ErrInvalidConfig
		}
		switch scenario {
		case "budget":
			time.Sleep(9 * time.Second)
		case "caller-deadline":
			time.Sleep(2 * time.Second)
		case "caller-cancel":
			// Discovery completed just as the caller canceled; Check must observe it.
			cancelCaller()
			return "", nil
		case "preview":
			return "v0.4.0", nil
		case "incomplete":
			return "", skeleupdate.ErrIncompleteDiscovery
		case "find-timeout":
			return "", errors.Join(skeleupdate.ErrIncompleteDiscovery, context.DeadlineExceeded)
		case "failure":
			return "", errors.New("release discovery failed")
		}
		return "", ctx.Err()
	}
	args := os.Args[5:]
	var code int
	invoke := func(t *testing.T) {
		ctx := t.Context()
		switch scenario {
		case "caller-deadline":
			deadlineCtx, cancel := context.WithTimeout(ctx, time.Second)
			defer cancel()
			ctx = deadlineCtx
		case "caller-cancel":
			ctx, cancelCaller = context.WithCancel(ctx)
			defer cancelCaller()
		}
		code = run(ctx, args, check, find)
	}
	if scenario == "budget" || scenario == "caller-deadline" {
		// Advance discovery and check deadlines without waiting in real time.
		synctest.Test(t, invoke)
	} else {
		invoke(t)
	}
	want := "C"
	switch {
	case scenario == "offline":
		want = ""
	case slices.Contains(args, "--dry-run"):
		want = "F"
		switch scenario {
		case "current", "ahead", "missing", "changed", "budget", "caller-cancel":
			want = "FC"
		}
	}
	if calls != want || badConfig {
		fmt.Fprintf(os.Stderr, "Discovery calls: %q, want %q (invalid configuration: %t)", calls, want, badConfig)
		os.Exit(99)
	}
	os.Exit(code)
}

func TestUpdateCLI(t *testing.T) {
	for _, tc := range []struct{ version, scenario, status, headline string }{
		{"dev", "offline", "not_comparable", "Development builds cannot be compared with releases."},
		{"v0.1.0", "upgrade", "update_available", "A new version of SkeleFoo is available."},
		{"v0.2.0", "equal", "up_to_date", "SkeleFoo is up to date."},
		{"v0.3.0", "ahead", "ahead", "SkeleFoo is ahead of the latest stable release."},
	} {
		t.Run(tc.status, func(t *testing.T) {
			text := tc.headline + "\nInstalled: " + tc.version + "\nChannel: stable\n"
			fields := fmt.Sprintf(`"status":%q,"current_version":%q,"channel":"stable"`, tc.status, tc.version)
			if tc.version != "dev" {
				text += "Latest: v0.2.0\nRelease: " + releaseURL + "\n"
				fields += `,"latest_version":"v0.2.0","release_url":"` + releaseURL + `"`
			}
			if tc.status == "update_available" {
				fields += `,"asset_name":"` + testAsset() + `"`
			}
			probeUpdate(t, tc.version, tc.scenario, "update --check", 0, text, "")
			probeUpdate(t, tc.version, tc.scenario, "update --check --format json", 0, `{"api_version":"v1","command":"update","ok":true,"result":{`+fields+`}}`, "")
		})
	}
	for scenario, message := range map[string]string{
		"timeout":     "GitHub release check timed out.",
		"prereleases": "No stable release found on GitHub.",
		"missing":     "No uploaded archive for this platform on the latest stable release.",
		"limited":     "GitHub rate limit reached. Try again later.",
		"failure":     "Could not check stable releases on GitHub.",
	} {
		t.Run(scenario, func(t *testing.T) {
			probeUpdate(t, "v0.1.0", scenario, "update --check", 1, "", "Error: "+message+"\nNext: skelefoo help update\n")
			probeUpdate(t, "v0.1.0", scenario, "update --check --format json", 1, `{"api_version":"v1","command":"update","ok":false,"error":{"id":"update.check-failed","message":"`+message+`"}}`, "")
		})
	}
	for _, args := range []string{"help update", "update --help", "update --check --help", "update --to v0.4.0 --yes --help"} {
		probeUpdate(t, "v0.2.0", "offline", args, 0, strings.Replace(updateHelp, " dev ", " v0.2.0 ", 1), "")
	}
	for args, msg := range map[string]string{
		"update --check extra":        `Invalid argument: "extra".`,
		"update --check --check":      "Specify --check only once.",
		"update --check --format xml": `Invalid format: "xml". Expected human or json.`,
	} {
		probeUpdate(t, "v0.2.0", "offline", args, 3, "", "Error: "+msg+"\nNext: skelefoo help update\n")
	}
	probeUpdate(t, "v0.2.0", "offline", "update --check --verbose --format json", 3, `{"api_version":"v1","command":"update","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"--verbose\"."}}`, "")
	probeUpdate(t, "v0.2.0", "offline", "version", 0, "v0.2.0\n", "")
}

func TestMutationCLI(t *testing.T) {
	const authorization = " requires --yes without an interactive terminal or with JSON output."
	for _, tc := range []struct {
		args, command, id, message string
		exit                       int
	}{
		{"update", "update", "update.authorization-required", "Update" + authorization, 2},
		{"update --to v0.4.0", "update", "update.authorization-required", "Update" + authorization, 2},
		{"recover", "recover", "recover.authorization-required", "Recovery" + authorization, 2},
		{"install --recover --yes", "install", "usage.invalid-argument", `Invalid argument: "--recover".`, 3},
		{"update --check --yes", "update", "usage.invalid-argument", "Cannot combine --yes with --check or --dry-run.", 3},
		{"update --dry-run --yes", "update", "usage.invalid-argument", "Cannot combine --yes with --check or --dry-run.", 3},
		{"update --yes --yes", "update", "usage.invalid-argument", "Specify --yes only once.", 3},
		{"recover --yes --yes", "recover", "usage.invalid-argument", "Specify --yes only once.", 3},
		{"recover --check", "recover", "usage.invalid-argument", `Invalid argument: "--check".`, 3},
		{"recover --to v0.4.0", "recover", "usage.invalid-argument", `Invalid argument: "--to".`, 3},
		{"version --yes", "version", "usage.invalid-argument", `Invalid argument: "--yes".`, 3},
	} {
		t.Run(tc.args, func(t *testing.T) {
			stderr := tc.message + "\n"
			if tc.command != "version" {
				stderr = "Error: " + stderr + "Next: skelefoo help " + tc.command + "\n"
			}
			probeUpdate(t, "v0.3.0", "offline", tc.args, tc.exit, "", stderr)
			encoded := fmt.Sprintf(`{"api_version":"v1","command":%q,"ok":false,"error":{"id":%q,"message":%q}}`, tc.command, tc.id, tc.message)
			probeUpdate(t, "v0.3.0", "offline", tc.args+" --format json", tc.exit, encoded, "")
		})
	}
}

func probeUpdate(t *testing.T, ver, scenario, args string, code int, out, errOut string) {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	probeUpdateAt(t, home, bin, ver, scenario, args, code, out, errOut)
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Errorf("%s: unexpected writes %v (%v)", args, entries, err)
	}
}

func probeUpdateAt(t *testing.T, home, binary, ver, scenario, args string, wantExit int, wantStdout, wantStderr string) {
	t.Helper()
	cmd := exec.Command(binary, append([]string{"-test.run=^TestUpdateProcess$", "--", ver, scenario}, strings.Fields(args)...)...)
	cmd.Dir = home
	cmd.Env = []string{"HOME=" + home, "USERPROFILE=" + home, "TMPDIR=" + home}
	exit, stdout, stderr := invokeCLI(t, cmd, false)
	if exit != wantExit || stderr != wantStderr {
		t.Errorf("%s: exit=%d, stderr=%q; want %d, %q", args, exit, stderr, wantExit, wantStderr)
	}
	if strings.HasPrefix(wantStdout, "{") {
		assertJSON(t, stdout, wantStdout)
	} else if stdout != wantStdout {
		t.Errorf("%s: stdout=%q; want %q", args, stdout, wantStdout)
	}
}
