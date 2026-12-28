package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

const updateHelp = `SkeleFoo dev  /  update
  skelefoo update --check
Query stable releases on GitHub.
Development builds skip the network.
No files downloaded or installed.

Options
  --check         Check only; never download or install.
  --help          Show help without writing.
  --format        human (default) or json. Specify once.

Learn more
  skelefoo help
` + docsHelp

const releaseURL = "https://github.com/pablobernardo/skelefoo/releases/tag/v0.2.0"

func testAsset() string {
	return "skelefoo_v0.2.0_" + runtime.GOOS + "_" + runtime.GOARCH + ".tar.gz"
}

// Isolate the CLI's exit, streams and process-wide HTTP transport in a child.
type releaseTransport struct {
	scenario string
	calls    int
}

func (rt *releaseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.calls++
	if req.Method != "GET" || req.URL.String() != "https://api.github.com/repos/pablobernardo/skelefoo/releases?per_page=100&page=1" {
		return nil, fmt.Errorf("unexpected request: %s", req.URL)
	}
	status := 200
	state := "uploaded"
	switch rt.scenario {
	case "timeout":
		deadline, ok := req.Context().Deadline()
		if remaining := time.Until(deadline); !ok || remaining <= 0 || remaining > 10*time.Second {
			return nil, fmt.Errorf("expected a live deadline within ten seconds, got %v", deadline)
		}
		return nil, context.DeadlineExceeded
	case "missing":
		state = "new"
	case "limited":
		status = 429
	case "failure":
		status = 500
	}
	const prerelease = `{"id":2,"tag_name":"v1.0.0-rc.1","draft":false,"prerelease":true,"assets":[]}`
	body := "[" + prerelease + "]"
	if rt.scenario != "prereleases" {
		body = fmt.Sprintf(`[{"id":1,"tag_name":"v0.2.0","draft":false,"prerelease":false,"assets":[{"name":%q,"state":%q}]},%s]`, testAsset(), state, prerelease)
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
}

func TestUpdateProcess(t *testing.T) {
	if len(os.Args) < 6 || os.Args[2] != "--" {
		return
	}
	version = os.Args[3]
	rt := &releaseTransport{scenario: os.Args[4]}
	http.DefaultTransport = rt
	code := run(os.Args[5:])
	want := 1
	if rt.scenario == "offline" {
		want = 0
	}
	if rt.calls != want {
		fmt.Fprintf(os.Stderr, "requests: %d, want %d", rt.calls, want)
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
	for _, args := range []string{"help update", "update --help", "update --check --help"} {
		probeUpdate(t, "v0.2.0", "offline", args, 0, strings.Replace(updateHelp, " dev ", " v0.2.0 ", 1), "")
	}
	for args, msg := range map[string]string{
		"update":                      "Specify update --check to check for stable releases.",
		"update --check extra":        `Invalid argument: "extra".`,
		"update --check --check":      "Specify --check only once.",
		"update --check --format xml": `Invalid format: "xml". Expected human or json.`,
	} {
		probeUpdate(t, "v0.2.0", "offline", args, 3, "", "Error: "+msg+"\nNext: skelefoo help update\n")
	}
	probeUpdate(t, "v0.2.0", "offline", "update --check --verbose --format json", 3, `{"api_version":"v1","command":"update","ok":false,"error":{"id":"usage.invalid-argument","message":"Invalid argument: \"--verbose\"."}}`, "")
	probeUpdate(t, "v0.2.0", "offline", "version", 0, "v0.2.0\n", "")
}

func probeUpdate(t *testing.T, ver, scenario, args string, code int, out, errOut string) {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, append([]string{"-test.run=^TestUpdateProcess$", "--", ver, scenario}, strings.Fields(args)...)...)
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"HOME=" + cmd.Dir, "TMPDIR=" + cmd.Dir}
	exit, stdout, stderr := invokeCLI(t, cmd, false)
	if exit != code || stderr != errOut {
		t.Errorf("%s: exit=%d stderr=%q", args, exit, stderr)
	}
	if strings.HasPrefix(out, "{") {
		assertJSON(t, stdout, out)
	} else if stdout != out {
		t.Errorf("%s: stdout=%q want %q", args, stdout, out)
	}
	if entries, err := os.ReadDir(cmd.Dir); err != nil || len(entries) != 0 {
		t.Errorf("%s: unexpected writes %v (%v)", args, entries, err)
	}
}
