package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestUpdatePreviewCLI(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, installation, blocker string
		version, scenario, status   string
	}{
		{"managed", "managed", "migration_required", "v0.3.0", "preview", "update_available"},
		{"managed alias", "managed", "migration_required", "v0.3.0", "preview", "update_available"},
		{"registered mismatch", "inconsistent", "active_version_mismatch", "v0.2.0", "preview", "update_available"},
		{"empty state", "managed", "", "v0.3.0", "current", "up_to_date"},
		{"empty state upgrade", "managed", "migration_required", "v0.3.0", "preview", "update_available"},
		{"mixed", "inconsistent", "layout_unverified", "v0.3.0", "preview", "update_available"},
		{"registered", "managed", "", "v0.3.0", "preview", "update_available"},
		{"old record", "managed", "incompatible_registration", "v0.3.0", "preview", "update_available"},
		{"bad parent", "inconsistent", "layout_unverified", "v0.3.0", "preview", "update_available"},
		{"previous", "managed", "", "v0.3.0", "preview", "update_available"},
		{"initial pending", "managed", "recovery_required", "v0.3.0", "preview", "update_available"},
		{"pending", "managed", "recovery_required", "v0.3.0", "current", "up_to_date"},
		{"broken record", "inconsistent", "layout_unverified", "v0.3.0", "preview", "update_available"},
		{"unreadable", "inconsistent", "error", "v0.3.0", "preview", "update_available"},
		{"current", "managed", "", "v0.3.0", "current", "up_to_date"},
		{"independent discovery budgets", "portable", "", "v0.3.0", "budget", "up_to_date"},
		{"ahead", "managed", "", "v0.3.0", "ahead", "ahead"},
		{"portable", "portable", "unmanaged_installation", "v0.3.0", "preview", "update_available"},
		{"portable current", "portable", "", "v0.3.0", "current", "up_to_date"},
		{"bin regular", "portable", "unmanaged_installation", "v0.3.0", "preview", "update_available"},
		{"external", "external", "external_installation", "v0.3.0", "preview", "update_available"},
		{"external bin link", "external", "external_installation", "v0.3.0", "preview", "update_available"},
		{"external bin link no receipt", "portable", "unmanaged_installation", "v0.3.0", "preview", "update_available"},
		{"no receipt", "portable", "unmanaged_installation", "v0.3.0", "preview", "update_available"},
		{"linked receipt", "portable", "unmanaged_installation", "v0.3.0", "preview", "update_available"},
		{"development", "development", "", "dev", "offline", "not_comparable"},
		{"missing notice", "inconsistent", "layout_unverified", "v0.3.0", "preview", "update_available"},
		{"linked notice", "inconsistent", "layout_unverified", "v0.3.0", "preview", "update_available"},
		{"linked versions", "inconsistent", "layout_unverified", "v0.3.0", "preview", "update_available"},
		{"writable version", "inconsistent", "layout_unverified", "v0.3.0", "preview", "update_available"},
		{"relative active link", "inconsistent", "unexpected_active_link", "v0.3.0", "preview", "update_available"},
		{"missing active link", "inconsistent", "unexpected_active_link", "v0.3.0", "preview", "update_available"},
		{"outside active link", "inconsistent", "unexpected_active_link", "v0.3.0", "preview", "update_available"},
		{"active mismatch", "inconsistent", "active_version_mismatch", "v0.3.0", "current", "up_to_date"},
		{"inactive executable", "inconsistent", "active_version_mismatch", "v0.3.0", "preview", "update_available"},
		{"occupied version", "managed", "destination_occupied", "v0.3.0", "preview", "update_available"},
		{"dangling destination", "managed", "destination_occupied", "v0.3.0", "preview", "update_available"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, launch := previewFixture(t, binary, tc.name)
			before := previewTree(t, home)
			activeVersion := ""
			switch {
			case tc.installation == "managed" && tc.blocker != "recovery_required", tc.name == "inactive executable", tc.name == "registered mismatch", tc.name == "mixed":
				activeVersion = "v0.3.0"
			case tc.name == "active mismatch":
				activeVersion = "v0.2.0"
			}
			if (tc.name == "registered" || tc.name == "previous" || tc.name == "old record") && !supportsActivation {
				tc.blocker = "unsupported_build"
			}
			human, result, wantExit := previewExpected(tc.name, tc.version, tc.scenario, tc.status, tc.installation, activeVersion, tc.blocker)
			for _, invocation := range []struct{ args, want string }{
				{"update --dry-run", human},
				{"update --dry-run --format json", `{"api_version":"v1","command":"update","ok":true,"result":` + result + `}`},
			} {
				wantErr := ""
				if tc.blocker == "error" {
					wantExit = 1
					invocation.want = ""
					wantErr = "Error: Could not inspect the installation.\nNext: skelefoo help update\n"
					if strings.HasSuffix(invocation.args, "json") {
						wantErr = ""
						invocation.want = `{"api_version":"v1","command":"update","ok":false,"error":{"id":"update.check-failed","message":"Could not inspect the installation."}}`
					}
				}
				record := filepath.Join(home, ".skele/foo/state/installation.json")
				if tc.name == "unreadable" {
					if os.Geteuid() == 0 {
						t.Skip("requires ordinary user")
					}
					requireFixture(t, os.Chmod(record, 0))
				}
				probeUpdateAt(t, home, launch, tc.version, tc.scenario, invocation.args, wantExit, invocation.want, wantErr)
				if tc.name == "unreadable" {
					requireFixture(t, os.Chmod(record, 0600))
				}
				if after := previewTree(t, home); !reflect.DeepEqual(before, after) {
					t.Fatalf("preview changed the fixture: before %v; after %v", before, after)
				}
			}
			if tc.name == "active mismatch" {
				probeUpdateAt(t, home, launch, tc.version, tc.scenario, "update --check --format json", 0,
					`{"api_version":"v1","command":"update","ok":true,"result":{"status":"up_to_date","current_version":"v0.3.0","channel":"stable","latest_version":"v0.3.0","release_url":"https://github.com/pablobernardo/skelefoo/releases/tag/v0.3.0"}}`, "")
				if after := previewTree(t, home); !reflect.DeepEqual(before, after) {
					t.Fatalf("check changed the fixture: before %v; after %v", before, after)
				}
			}
		})
	}
}

func TestUpdatePreviewPATH(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("requires the Darwin or Linux installation recognizer")
	}
	bin, err := os.Executable()
	requireFixture(t, err)
	binary, err := os.ReadFile(bin)
	requireFixture(t, err)
	home, portable := previewFixture(t, binary, "portable current")
	entry := filepath.Join(home, ".local", "bin", "skelefoo")
	requireFixture(t, os.MkdirAll(filepath.Dir(entry), 0o755))
	requireFixture(t, os.Symlink(portable, entry))
	unrelated := filepath.Join(home, "unrelated", "skelefoo")
	requireFixture(t, os.Mkdir(filepath.Dir(unrelated), 0o755))
	requireFixture(t, os.WriteFile(unrelated, binary, 0o755))
	binDir := filepath.Dir(entry)
	alias := filepath.Join(home, "bin-alias")
	requireFixture(t, os.Symlink(binDir, alias))
	aliasEntry := filepath.Join(alias, "skelefoo")
	otherName := "skelefoo-other"
	requireFixture(t, os.Symlink(portable, filepath.Join(binDir, otherName)))
	shadow := filepath.Join(home, "shadow-bin")
	requireFixture(t, os.Mkdir(shadow, 0o755))
	requireFixture(t, os.Symlink(portable, filepath.Join(shadow, "skelefoo")))
	managedHome, managed := previewFixture(t, binary, "current")
	managedAlias := filepath.Join(managedHome, "bin-alias")
	requireFixture(t, os.Symlink(filepath.Dir(managed), managedAlias))
	active := filepath.Join(managedHome, ".skele", "foo", "versions", "v0.3.0", "skelefoo")
	hardlink := filepath.Join(managedHome, "skelefoo")
	requireFixture(t, os.Link(active, hardlink))
	wrongBasename := filepath.Join(filepath.Dir(managed), otherName)
	requireFixture(t, os.Link(active, wrongBasename))
	outside := filepath.Join(managedHome, "outside")
	requireFixture(t, os.MkdirAll(filepath.Join(outside, "child"), 0o755))
	outsideExe := filepath.Join(outside, "skelefoo")
	requireFixture(t, os.WriteFile(outsideExe, binary, 0o755))
	outHop := filepath.Join(filepath.Dir(managed), "hop")
	requireFixture(t, os.Symlink(filepath.Join(outside, "child"), outHop))
	inHop := filepath.Join(home, "hop")
	requireFixture(t, os.Mkdir(filepath.Join(binDir, "child"), 0o755))
	requireFixture(t, os.Symlink(filepath.Join(binDir, "child"), inHop))
	regularHome, regular := previewFixture(t, binary, "bin regular")
	regularAlias := filepath.Join(regularHome, "bin-alias")
	requireFixture(t, os.Symlink(filepath.Dir(regular), regularAlias))

	for _, tc := range []struct {
		name, executable, argv0, envHome, dir, path, installation, activeVersion, blocker string
	}{
		// Launch the target directly so os.Executable reports the target on Darwin too.
		{"broken active link via PATH", portable, "skelefoo", home, home, binDir, "inconsistent", "", "unexpected_active_link"},
		{"relative bin on PATH", portable, "skelefoo", home, home, ".local/bin:/usr/bin", "inconsistent", "", "unexpected_active_link"},
		{"current bin on PATH", portable, "skelefoo", home, binDir, ".:/usr/bin", "inconsistent", "", "unexpected_active_link"},
		{"aliased bin on PATH", portable, "skelefoo", home, home, alias, "inconsistent", "", "unexpected_active_link"},
		{"actual alias with unexpected target", aliasEntry, "", home, home, home, "inconsistent", "", "unexpected_active_link"},
		{"actual alias of regular bin executable", filepath.Join(regularAlias, "skelefoo"), "", regularHome, regularHome, regularHome, "portable", "", ""},
		// Keep the raw path in argv[0]; execute its target to model Linux's resolved executable on Darwin.
		{"dotdot physically outside managed bin", outsideExe, outHop + "/../skelefoo", managedHome, managedHome, managedHome, "portable", "", ""},
		{"dotdot physically inside managed bin", portable, inHop + "/../skelefoo", home, home, home, "inconsistent", "", "unexpected_active_link"},
		{"explicit absolute alias", portable, aliasEntry, home, home, home, "inconsistent", "", "unexpected_active_link"},
		{"explicit relative alias", portable, filepath.Join("bin-alias", "skelefoo"), home, home, home, "inconsistent", "", "unexpected_active_link"},
		{"explicit canonical entry", unrelated, entry, home, home, home, "inconsistent", "", "unexpected_active_link"},
		{"explicit alias with wrong basename", portable, filepath.Join(alias, otherName), home, home, home, "portable", "", ""},
		{"explicit alias with unrelated executable", unrelated, aliasEntry, home, home, home, "portable", "", ""},
		{"explicit same target in unrelated bin", portable, filepath.Join(shadow, "skelefoo"), home, home, home, "portable", "", ""},
		{"same target in unrelated bin", portable, "skelefoo", home, home, shadow, "portable", "", ""},
		{"unrelated executable", unrelated, "skelefoo", home, home, binDir, "portable", "", ""},
		{"unrelated with relative PATH", unrelated, "skelefoo", home, home, ".local/bin:/usr/bin", "portable", "", ""},
		{"unrelated with aliased PATH", unrelated, "skelefoo", home, home, alias, "portable", "", ""},
		{"explicit portable path", portable, portable, home, home, binDir, "portable", "", ""},
		{"no PATH match", portable, "skelefoo", home, home, home, "portable", "", ""},
		{"ordinary external hardlink", hardlink, "", managedHome, managedHome, managedAlias, "portable", "", ""},
		{"REG-001 external hardlink with aliased PATH", hardlink, "skelefoo", managedHome, managedHome, managedAlias, "inconsistent", "v0.3.0", "active_version_mismatch"},
		{"same bin hardlink with wrong basename", wrongBasename, "skelefoo", managedHome, managedHome, managedAlias, "inconsistent", "v0.3.0", "active_version_mismatch"},
		{"HOME trailing slashes", managed, managed, managedHome + "//", managedHome, managedHome, "managed", "v0.3.0", ""},
		{"HOME unclean component", managed, managed, managedHome + "/./", managedHome, managedHome, "portable", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fixture := filepath.Clean(tc.envHome)
			before := previewTree(t, fixture)
			human, result, wantExit := previewExpected("", "v0.3.0", "current", "up_to_date", tc.installation, tc.activeVersion, tc.blocker)
			for _, probe := range []struct {
				formatArgs []string
				stdout     string
			}{
				{nil, human},
				{[]string{"--format", "json"}, `{"api_version":"v1","command":"update","ok":true,"result":` + result + "}\n"},
			} {
				args := []string{"-test.run=^TestUpdateProcess$", "--", "v0.3.0", "current", "update", "--dry-run"}
				cmd := exec.Command(tc.executable, append(args, probe.formatArgs...)...)
				if tc.argv0 != "" {
					cmd.Args[0] = tc.argv0
				}
				cmd.Dir = tc.dir
				cmd.Env = []string{"HOME=" + tc.envHome, "TMPDIR=" + fixture, "PATH=" + tc.path}
				exit, stdout, stderr := invokeCLI(t, cmd, false)
				if exit != wantExit || stdout != probe.stdout || stderr != "" {
					t.Errorf("%v: exit=%d, stdout=%q, stderr=%q; want %d, %q, empty stderr", probe.formatArgs, exit, stdout, stderr, wantExit, probe.stdout)
				}
				if after := previewTree(t, fixture); !reflect.DeepEqual(before, after) {
					t.Fatalf("preview changed the fixture: before %v; after %v", before, after)
				}
			}
		})
	}
}

func TestUpdatePreviewDiagnostics(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	probeUpdateAt(t, home, bin, "v0.3.0", "offline", "update --dry-run --help", 0, strings.Replace(updateHelp, " dev ", " v0.3.0 ", 1), "")
	probeUpdateAt(t, home, bin, "v0.3.0", "offline", "update --dry-run --help --format json", 0, jsonHelp, "")
	for _, tc := range []struct {
		args, scenario, id, message string
		exit                        int
	}{
		{"update --check --dry-run", "offline", "usage.invalid-argument", "Cannot combine --check and --dry-run.", 3},
		{"update --dry-run --check --help", "offline", "usage.invalid-argument", "Cannot combine --check and --dry-run.", 3},
		{"update --dry-run --dry-run", "offline", "usage.invalid-argument", "Specify --dry-run only once.", 3},
		{"update --dry-run extra", "offline", "usage.invalid-argument", `Invalid argument: "extra".`, 3},
		{"update --dry-run", "failure", "update.check-failed", "Could not check stable releases on GitHub.", 1},
		{"update --dry-run", "find-timeout", "update.check-failed", "GitHub release check timed out.", 1},
		{"update --dry-run", "caller-cancel", "update.check-failed", "Could not check stable releases on GitHub.", 1},
		{"update --dry-run --to v0.4.0", "caller-deadline", "update.check-failed", "GitHub release check timed out.", 1},
		{"update --dry-run", "incomplete", "update.check-failed", "Could not establish update availability from GitHub release metadata.", 1},
		{"update --dry-run", "changed", "update.check-failed", "Could not establish update availability from GitHub release metadata.", 1},
		{"update --dry-run", "missing", "update.check-failed", "No uploaded archive for this platform on the latest stable release.", 1},
		{"update --dry-run --to", "offline", "usage.invalid-argument", "Missing value for --to. Expected vX.Y.Z.", 3},
		{"update --dry-run --to 0.4.0", "offline", "usage.invalid-argument", "Invalid --to version: \"0.4.0\". Expected vX.Y.Z.", 3},
		{"update --dry-run --to v0.4.0-rc.1", "offline", "usage.invalid-argument", "Invalid --to version: \"v0.4.0-rc.1\". Expected vX.Y.Z.", 3},
		{"update --dry-run --to v0.4.0 --to v0.5.0", "offline", "usage.invalid-argument", "Specify --to only once.", 3},
		{"update --check --to v0.4.0", "offline", "usage.invalid-argument", "--to requires update --dry-run.", 3},
		{"update --to v0.4.0 --check", "offline", "usage.invalid-argument", "--to requires update --dry-run.", 3},
		{"update --dry-run --to v0.2.0", "offline", "update.check-failed", "--to must name a version newer than the running version.", 1},
		{"update --dry-run --to v0.3.0", "offline", "update.check-failed", "--to must name a version newer than the running version.", 1},
		{"update --dry-run --to v0.4.0", "find-timeout", "update.check-failed", "GitHub release check timed out.", 1},
		{"update --dry-run --to v0.4.0", "incomplete", "update.check-failed", "Could not establish update availability from GitHub release metadata.", 1},
	} {
		t.Run(tc.args, func(t *testing.T) {
			probeUpdateAt(t, home, bin, "v0.3.0", tc.scenario, tc.args, tc.exit, "", "Error: "+tc.message+"\nNext: skelefoo help update\n")
			want := fmt.Sprintf(`{"api_version":"v1","command":"update","ok":false,"error":{"id":%q,"message":%q}}`, tc.id, tc.message)
			probeUpdateAt(t, home, bin, "v0.3.0", tc.scenario, tc.args+" --format json", tc.exit, want, "")
		})
	}
	if entries, err := os.ReadDir(home); err != nil || len(entries) != 0 {
		t.Fatalf("expected empty home: %v (%v)", entries, err)
	}
}

func TestUpdateExactPreviewCLI(t *testing.T) {
	bin, err := os.Executable()
	requireFixture(t, err)
	binary, err := os.ReadFile(bin)
	requireFixture(t, err)

	t.Run("development", func(t *testing.T) {
		human, result, wantExit := previewExpected("", "dev", "offline", "not_comparable", "development", "", "")
		result = strings.Replace(result, `"installation"`, `"requested_version":"v0.4.0","installation"`, 1)
		probeUpdate(t, "dev", "offline", "update --dry-run --to v0.4.0", wantExit, human, "")
		probeUpdate(t, "dev", "offline", "update --dry-run --to v0.4.0 --format json", wantExit,
			`{"api_version":"v1","command":"update","ok":true,"result":`+result+`}`, "")
	})

	t.Run("remote exact match", func(t *testing.T) {
		home, launch := previewFixture(t, binary, "portable")
		before := previewTree(t, home)
		human, result, wantExit := previewExpected("", "v0.3.0", "preview", "update_available", "portable", "", "unmanaged_installation")
		result = strings.Replace(result, `"installation"`, `"requested_version":"v0.4.0","installation"`, 1)
		probeUpdateAt(t, home, launch, "v0.3.0", "preview", "update --to v0.4.0 --dry-run", wantExit, human, "")
		probeUpdateAt(t, home, launch, "v0.3.0", "preview", "update --dry-run --to v0.4.0 --format json", wantExit,
			`{"api_version":"v1","command":"update","ok":true,"result":`+result+`}`, "")
		if after := previewTree(t, home); !reflect.DeepEqual(before, after) {
			t.Fatal("exact preview changed the installation")
		}
	})

	for _, tc := range []struct{ name, scenario string }{
		{"different remote candidate", "preview"},
		{"no remote candidate", "absent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, launch := previewFixture(t, binary, "registered")
			before := previewTree(t, home)
			blocker := ""
			if !supportsActivation {
				blocker = "unsupported_build"
			}
			human, result, wantExit := previewExpected("registered", "v0.3.0", "preview", "update_available", "managed", "v0.3.0", blocker)
			human = strings.Replace(human, "A new version of SkeleFoo is available.", "The requested release's availability is unverified.", 1)
			human = strings.Replace(human, "Latest: v0.4.0\nRelease: https://github.com/pablobernardo/skelefoo/releases/tag/v0.4.0\n", "Target: v0.3.1\n", 1)
			result = `{"status":"target_unverified","current_version":"v0.3.0","channel":"stable","requested_version":"v0.3.1",` + result[strings.Index(result, `"installation"`):]
			result = strings.Replace(result, `["artifact_integrity_and_authenticity"`, `["release_availability","artifact_integrity_and_authenticity"`, 1)
			probeUpdateAt(t, home, launch, "v0.3.0", tc.scenario, "update --dry-run --to v0.3.1", wantExit, human, "")
			probeUpdateAt(t, home, launch, "v0.3.0", tc.scenario, "update --dry-run --to v0.3.1 --format json", wantExit,
				`{"api_version":"v1","command":"update","ok":true,"result":`+result+`}`, "")
			if after := previewTree(t, home); !reflect.DeepEqual(before, after) {
				t.Fatal("unverified target preview changed the installation")
			}
		})
	}

	for _, tc := range []struct {
		name, version, installation, blocker string
		implicit                             bool
	}{
		{"explicit retained newer", "v0.3.0", "managed", "", false},
		{"implicit retained newer", "v0.3.0", "managed", "", true},
		{"stale running version", "v0.2.0", "inconsistent", "active_version_mismatch", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, launch := previewFixture(t, binary, "retained newer")
			before := previewTree(t, home)
			blocker := tc.blocker
			if blocker == "" && !supportsActivation {
				blocker = "unsupported_build"
			}
			human := "The target version is retained locally.\nRunning: " + tc.version + "\nChannel: stable\n"
			args, scenario := "update --dry-run --to v0.4.0", "offline"
			targetFields := `"requested_version":"v0.4.0"`
			if tc.implicit {
				args, scenario = "update --dry-run", "preview"
				human += "Latest: v0.4.0\nRelease: https://github.com/pablobernardo/skelefoo/releases/tag/v0.4.0\n"
				targetFields = fmt.Sprintf(`"latest_version":"v0.4.0","release_url":"https://github.com/pablobernardo/skelefoo/releases/tag/v0.4.0","asset_name":"skelefoo_v0.4.0_%s_%s.tar.gz"`, runtime.GOOS, runtime.GOARCH)
			}
			human += "Target: v0.4.0\n"
			if tc.installation == "managed" {
				human += "Installation: Recognized versioned layout\n"
			} else {
				human += "Installation: Inconsistent versioned layout\n"
			}
			human += "Active layout version: \"v0.3.0\"\nManagement: Registered installation\nPrevious version: v0.4.0\n"
			application, actions, blockers, pending, exit := "conditional", `["reactivate_retained_version","retain_former_active_version"]`, `[]`,
				`["retained_release_authenticity_and_integrity","write_authorization","installation_revalidation"]`, 0
			if blocker == "" {
				human += "Applicability: Conditional\nWould: Reactivate the retained version using Rollback and retain the formerly active version.\n"
				human += "Not verified: Authenticity and integrity of both releases, write authorization and installation state at execution time.\n"
			} else {
				application, actions, blockers, pending, exit = "blocked", `[]`, fmt.Sprintf(`[%q]`, blocker), `[]`, 2
				reason := "The active link, running executable and reported version do not agree."
				if blocker == "unsupported_build" {
					reason = "Automatic updates require a macOS ARM64 build with cgo."
				}
				human += "Applicability: Blocked\nBlocker: " + reason + "\n"
			}
			human += "Preview only. No files written or artifacts downloaded.\n"
			result := fmt.Sprintf(`{"status":"retained_target","current_version":%q,"channel":"stable",%s,"installation":%q,"active_version":"v0.3.0","management_status":"registered","previous_version":"v0.4.0","applicability":%q,"actions":%s,"blockers":%s,"pending_checks":%s}`,
				tc.version, targetFields, tc.installation, application, actions, blockers, pending)
			probeUpdateAt(t, home, launch, tc.version, scenario, args, exit, human, "")
			probeUpdateAt(t, home, launch, tc.version, scenario, args+" --format json", exit,
				`{"api_version":"v1","command":"update","ok":true,"result":`+result+`}`, "")
			if after := previewTree(t, home); !reflect.DeepEqual(before, after) {
				t.Fatal("retained preview changed the installation")
			}
		})
	}
}

func previewFixture(t *testing.T, binary []byte, layout string) (home, launch string) {
	t.Helper()
	// Use a physical path (macOS system temp may be reached through /var).
	home, err := filepath.EvalSymlinks(t.TempDir())
	requireFixture(t, err)
	versions := filepath.Join(home, ".skele", "foo", "versions")
	active := filepath.Join(versions, "v0.3.0")
	if layout == "active mismatch" {
		active = filepath.Join(versions, "v0.2.0")
	}
	entry := filepath.Join(home, ".local", "bin", "skelefoo")
	file := filepath.Join(active, "skelefoo")
	var receipt string
	switch layout {
	case "external", "external bin link", "external bin link no receipt", "no receipt", "linked receipt":
		keg := filepath.Join(home, "brew", "Cellar", "skelefoo", "0.3.0")
		file = filepath.Join(keg, "bin", "skelefoo")
		receipt = filepath.Join(keg, "INSTALL_RECEIPT.json")
	case "bin regular":
		file = entry
	case "portable", "portable current", "independent discovery budgets", "development":
		file = filepath.Join(home, "standalone", "skelefoo")
	}
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" &&
		(strings.HasPrefix(file, versions+string(os.PathSeparator)) || receipt != "") {
		t.Skip("requires the Darwin or Linux installation recognizer")
	}
	if runtime.GOOS == "windows" {
		file += ".exe"
	}
	if layout == "linked versions" {
		requireFixture(t, os.MkdirAll(filepath.Dir(versions), 0o755))
		requireFixture(t, os.Mkdir(filepath.Join(home, "elsewhere"), 0o755))
		requireFixture(t, os.Symlink(filepath.Join(home, "elsewhere"), versions))
	}
	requireFixture(t, os.MkdirAll(filepath.Dir(file), 0o755))
	requireFixture(t, os.WriteFile(file, binary, 0o755))
	if receipt != "" && layout != "no receipt" && layout != "external bin link no receipt" {
		if layout == "linked receipt" {
			requireFixture(t, os.Symlink(file, receipt))
		} else {
			requireFixture(t, os.WriteFile(receipt, []byte("{}\n"), 0o644))
		}
	}
	switch layout {
	case "external bin link", "external bin link no receipt":
		link := filepath.Join(home, "brew", "bin", "skelefoo")
		requireFixture(t, os.MkdirAll(filepath.Dir(link), 0o755))
		requireFixture(t, os.Symlink("../Cellar/skelefoo/0.3.0/bin/skelefoo", link))
		return home, link
	}
	if filepath.Dir(file) != active {
		return home, file
	}
	for _, name := range []string{"LICENSE", "LICENSE-TEMPLATES", "THIRD_PARTY_NOTICES"} {
		path := filepath.Join(active, name)
		switch {
		case layout == "missing notice" && name == "LICENSE":
		case layout == "linked notice" && name == "LICENSE":
			requireFixture(t, os.Symlink("LICENSE-TEMPLATES", path))
		default:
			requireFixture(t, os.WriteFile(path, []byte(name), 0o644))
		}
	}
	if layout == "initial pending" {
		root := filepath.Dir(versions)
		requireFixture(t, os.Symlink("versions/v0.3.0", filepath.Join(root, "current")))
		requireFixture(t, os.Mkdir(filepath.Join(root, "state"), 0700))
		record := fmt.Sprintf(`{"schema":2,"product":"skelefoo","home":%q,"launcher":%q,"executable":"skelefoo","active":"","pending":"v0.3.0"}`, root, entry)
		requireFixture(t, os.WriteFile(filepath.Join(root, "state", "installation.json"), []byte(record), 0600))
		return home, file
	}
	if layout == "bad parent" {
		requireFixture(t, os.WriteFile(filepath.Join(home, ".local"), []byte("file"), 0600))
		return home, file
	}
	requireFixture(t, os.MkdirAll(filepath.Dir(entry), 0o755))
	target := file
	launch = entry
	switch layout {
	case "empty state", "empty state upgrade", "mixed":
		state := filepath.Join(filepath.Dir(versions), "state")
		requireFixture(t, os.Mkdir(state, 0700))
		if layout == "mixed" {
			requireFixture(t, os.WriteFile(filepath.Join(state, "installation.json"), []byte("{}"), 0600))
		}
	case "old record", "registered mismatch", "registered", "previous", "retained newer", "pending", "broken record", "unreadable":
		root := filepath.Dir(versions)
		target = filepath.Join(root, "current", "skelefoo")
		requireFixture(t, os.Symlink("versions/v0.3.0", filepath.Dir(target)))
		state := filepath.Join(root, "state")
		requireFixture(t, os.Mkdir(state, 0700))
		record := fmt.Sprintf(`{"schema":2,"product":"skelefoo","home":%q,"launcher":%q,"executable":"skelefoo","active":"v0.3.0"`, root, entry)
		switch layout {
		case "previous", "retained newer":
			tag := "v0.2.0"
			if layout == "retained newer" {
				tag = "v0.4.0"
			}
			old := filepath.Join(versions, tag)
			requireFixture(t, os.Mkdir(old, 0700))
			requireFixture(t, os.WriteFile(filepath.Join(old, "skelefoo"), binary, 0700))
			record += fmt.Sprintf(`,"previous":%q`, tag)
		case "pending":
			record += `,"pending":"v0.4.0"`
		case "old record":
			record = `{"schema":1,"product":"skelefoo","active":"v0.3.0"`
		case "broken record":
			record = "invalid"
		}
		path := filepath.Join(state, "installation.json")
		requireFixture(t, os.WriteFile(path, []byte(record+"}"), 0600))

	case "inactive executable":
		launch = filepath.Join(versions, "v0.2.0", "skelefoo")
		requireFixture(t, os.Mkdir(filepath.Dir(launch), 0o755))
		requireFixture(t, os.WriteFile(launch, binary, 0o755))
	case "outside active link":
		target = filepath.Join(home, "somewhere", "skelefoo")
		launch = file
	case "relative active link":
		target, err = filepath.Rel(filepath.Dir(entry), file)
		requireFixture(t, err)
	case "missing active link":
		return home, file
	case "writable version":
		requireFixture(t, os.Chmod(active, 0o775))
	case "occupied version":
		requireFixture(t, os.Mkdir(filepath.Join(versions, "v0.4.0"), 0o755))
	case "dangling destination":
		requireFixture(t, os.Symlink("missing", filepath.Join(versions, "v0.4.0")))
	}
	requireFixture(t, os.Symlink(target, entry))
	if layout == "managed alias" {
		alias := filepath.Join(home, "bin-alias")
		requireFixture(t, os.Symlink(filepath.Dir(entry), alias))
		launch = filepath.Join(alias, "skelefoo")
	}
	return home, launch
}

func requireFixture(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func previewTree(t *testing.T, home string) map[string]string {
	t.Helper()
	state := make(map[string]string)
	err := filepath.WalkDir(home, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		identity := fmt.Sprintf("%v/%v", info.Mode(), info.ModTime())
		switch {
		case info.Mode().IsRegular():
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			identity += fmt.Sprintf("/%x", sha256.Sum256(data))
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			identity += "/" + target
		}
		state[path] = identity
		return nil
	})
	requireFixture(t, err)
	return state
}

func previewExpected(layout, ver, scenario, status, installation, activeVersion, blocker string) (human, result string, exit int) {
	headline := map[string]string{
		"update_available": "A new version of SkeleFoo is available.",
		"up_to_date":       "SkeleFoo is up to date.",
		"ahead":            "SkeleFoo is ahead of the latest stable release.",
		"not_comparable":   "Development builds cannot be compared with releases.",
	}
	human = fmt.Sprintf("%s\nRunning: %s\nChannel: stable\n", headline[status], ver)
	result = fmt.Sprintf(`{"status":%q,"current_version":%q,"channel":"stable"`, status, ver)
	if status != "not_comparable" {
		latest := map[string]string{"preview": "v0.4.0", "current": "v0.3.0", "budget": "v0.3.0", "ahead": "v0.2.0"}[scenario]
		url := "https://github.com/pablobernardo/skelefoo/releases/tag/" + latest
		human += fmt.Sprintf("Latest: %s\nRelease: %s\n", latest, url)
		result += fmt.Sprintf(`,"latest_version":%q,"release_url":%q`, latest, url)
		if status == "update_available" {
			result += fmt.Sprintf(`,"asset_name":"skelefoo_%s_%s_%s.tar.gz"`, latest, runtime.GOOS, runtime.GOARCH)
		}
	}
	label := map[string]string{
		"managed":      "Recognized versioned layout",
		"portable":     "Portable or unknown executable",
		"external":     "Externally managed (Homebrew layout and receipt found)",
		"development":  "Development build",
		"inconsistent": "Inconsistent versioned layout",
	}
	human += "Installation: " + label[installation] + "\n"
	result += fmt.Sprintf(`,"installation":%q`, installation)
	if activeVersion != "" {
		human += fmt.Sprintf("Active layout version: %q\n", activeVersion)
		result += fmt.Sprintf(`,"active_version":%q`, activeVersion)
	}
	if installation == "managed" || layout == "registered mismatch" {
		switch layout {
		case "old record", "registered mismatch", "registered", "previous":
			result += `,"management_status":"registered"`
			human += "Management: Registered installation\n"
			if layout == "previous" {
				result += `,"previous_version":"v0.2.0"`
				human += "Previous version: v0.2.0\n"
			}
		case "initial pending":
			result += `,"management_status":"recovery_required"`
			human += "Management: Recovery required\n"
		case "pending":
			result += `,"management_status":"recovery_required","confirmed_version":"v0.3.0"`
			human += "Management: Recovery required\nLast confirmed version: v0.3.0\n"
		default:
			result += `,"management_status":"legacy"`
			human += "Management: Legacy installation\n"
		}
	}
	state, actions, blockers, pending := "not_applicable", `[]`, `[]`, `[]`
	if blocker != "" {
		state, exit = "blocked", 2
		blockers = fmt.Sprintf(`[%q]`, blocker)
		reasons := map[string]string{
			"incompatible_registration": "This registration does not support automatic updates. Keep the existing installation.",
			"migration_required":        "A one-time migration is required before automatic updates.",
			"recovery_required":         "Recovery is required. Preserve the installation before proceeding.",
			"unsupported_build":         "Automatic updates require a macOS ARM64 build with cgo.",
			"unmanaged_installation":    "The executable is not in a recognized versioned installation.",
			"external_installation":     "Use the external package manager to update this installation.",
			"layout_unverified":         "The versioned installation could not be verified structurally.",
			"unexpected_active_link":    "The active link is missing or does not point directly to a versioned executable.",
			"active_version_mismatch":   "The active link, running executable and reported version do not agree.",
			"destination_occupied":      "The destination for the new version is already occupied.",
		}
		human += "Applicability: Blocked\nBlocker: " + reasons[blocker] + "\n"
	} else if status == "update_available" {
		state = "conditional"
		actions = `["stage_version","switch_active_link","retain_previous_version"]`
		pending = `["artifact_integrity_and_authenticity","archive_contents","write_authorization","installation_revalidation"]`
		human += "Applicability: Conditional\nWould: Stage the new version, switch the active link and retain the previous version.\nNot verified: Artifact authenticity and integrity, archive contents, write authorization and installation state at execution time.\n"
	} else {
		human += "Applicability: Not applicable\n"
	}
	human += "Preview only. No files written or artifacts downloaded.\n"
	result += fmt.Sprintf(`,"applicability":%q,"actions":%s,"blockers":%s,"pending_checks":%s}`, state, actions, blockers, pending)
	return
}
