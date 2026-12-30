//go:build cgo && !ios

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/pablobernardo/skeleupdate"
)

func exerciseNativeRollback(t *testing.T, home, cwd string, first, next integrationDistribution) {
	t.Helper()
	cfg := integrationLayout(home)
	versions := filepath.Join(cfg.Home, "versions")
	payloads := previewTree(t, versions)
	// Rollback and retained update must use only the installed signed evidence.
	profile := offlineSandbox + fmt.Sprintf(" (deny file-read* (subpath %q) (subpath %q) (subpath %q))", filepath.Dir(first.exe), filepath.Dir(next.exe), first.source)
	run := func(args ...string) integrationOutput {
		return runIntegrationCommand(t, integrationCommand(t, home, cwd, profile, cfg.Launcher, append(args, "--format", "json")...))
	}
	assertPair := func(active, previous integrationDistribution) {
		t.Helper()
		requireNativeInstallation(t, cfg, skeleupdate.Managed, active.tag, previous.tag)
		requireNativeVersionDirs(t, cfg, active.tag, previous.tag)
		requireNativeActive(t, home, cwd, active)
		requireNativePayload(t, cfg, previous)
		requireUnchangedIntegrationTree(t, versions, payloads)
	}
	assertReactivation := func(got integrationOutput, command string, active, previous integrationDistribution) {
		t.Helper()
		wantNativeMutationJSON(t, got, command, 0, "", "", nativeUpdateResult("reactivated", active.tag, previous.tag, cfg))
		assertPair(active, previous)
	}
	prompt := func(active, target integrationDistribution) string {
		return fmt.Sprintf("Reactivate retained SkeleFoo %s (currently %s) at %q and %q? [y/N] ", target.tag, active.tag, cfg.Launcher, cfg.Home)
	}

	before := previewTree(t, home)
	wantNativeMutationJSON(t, run("rollback"), "rollback", 2, "rollback.authorization-required", "Rollback requires --yes without an interactive terminal or with JSON output.", nil)
	requireUnchangedIntegrationTree(t, home, before)

	cmd := integrationCommand(t, home, cwd, profile, cfg.Launcher, "rollback")
	declined := runIntegrationPTY(t, cmd, prompt(next, first), "\n", func() { requireUnchangedIntegrationTree(t, home, before) })
	declined.want(t, 2, "", prompt(next, first)+"Error: Rollback was not authorized; no files were written.\nNext: skelefoo help rollback\n")
	requireUnchangedIntegrationTree(t, home, before)

	wantNativeMutationJSON(t, run("rollback", "--yes", "--to", "v1.2.5"), "rollback", 2, "rollback.blocked", "Only the registered previous version can be reactivated.", nil)
	requireUnchangedIntegrationTree(t, home, before)

	assertReactivation(run("rollback", "--yes"), "rollback", first, next)
	before = previewTree(t, home)
	cmd = integrationCommand(t, home, cwd, profile, cfg.Launcher, "rollback", "--to", next.tag)
	explicit := runIntegrationPTY(t, cmd, prompt(first, next), "y\n", func() { requireUnchangedIntegrationTree(t, home, before) })
	explicit.want(t, 0, fmt.Sprintf("Reactivated SkeleFoo %s.\nLauncher: %q\nManaged home: %q\nPrevious version: %s\n", next.tag, cfg.Launcher, cfg.Home, first.tag), prompt(first, next))
	assertPair(next, first)

	// Pause the older approval at its terminal, then commit a competing swap
	// using the real CLI. The older approval must not reverse the new pair.
	before = previewTree(t, home)
	cmd = integrationCommand(t, home, cwd, profile, cfg.Launcher, "rollback")
	var afterWinner map[string]string
	stale := runIntegrationPTY(t, cmd, prompt(next, first), "y\n", func() {
		requireUnchangedIntegrationTree(t, home, before)
		assertReactivation(run("rollback", "--yes"), "rollback", first, next)
		afterWinner = previewTree(t, home)
	})
	stale.want(t, 2, "", prompt(next, first)+fmt.Sprintf("Error: The authorized rollback pair is no longer available. Authorization is stale; select and authorize the rollback again. Observed state: managed (confirmed %s). Inspect %q and %q before retrying.\nNext: skelefoo help rollback\n", first.tag, cfg.Home, cfg.Launcher))
	requireUnchangedIntegrationTree(t, home, afterWinner)
	assertPair(first, next)

	assertReactivation(run("update", "--yes", "--to", next.tag), "update", next, first)

	// Deny just the active-link replacement, after the engine records rollback
	// intent. This simulates a filesystem failure before the swap, not a crash.
	current := filepath.Join(cfg.Home, "current")
	failProfile := profile + fmt.Sprintf(" (deny file-write* (literal %q))", current)
	failed := runIntegrationCommand(t, integrationCommand(t, home, cwd, failProfile, cfg.Launcher, "rollback", "--yes", "--format", "json"))
	message := fmt.Sprintf("Rollback operation failed: %q. Observed state: recovery required. Inspect %q and %q before retrying. Run recover separately from a trusted release build.", "skeleupdate: replace current link: operation not permitted", cfg.Home, cfg.Launcher)
	wantNativeMutationJSON(t, failed, "rollback", 1, "rollback.failed", message, nil)
	requireNativeInstallation(t, cfg, skeleupdate.RecoveryRequired, next.tag, first.tag)
	requireNativeActive(t, home, cwd, next)
	requireUnchangedIntegrationTree(t, versions, payloads)
	pending := previewTree(t, home)
	wantNativeMutationJSON(t, run("rollback", "--yes"), "rollback", 2, "rollback.blocked", "Recovery is required. Preserve the installation before proceeding. Run recover separately from a trusted release build.", nil)
	requireUnchangedIntegrationTree(t, home, pending)

	bootstrap := filepath.Join(cwd, "skelefoo")
	copyIntegrationFile(t, next.exe, bootstrap, 0755)
	recovered := runIntegrationCommand(t, integrationCommand(t, home, cwd, profile, bootstrap, "recover", "--yes", "--format", "json"))
	wantNativeMutationJSON(t, recovered, "recover", 0, "", "", integrationResult("recovered", next.tag, cfg))
	assertPair(next, first) // Reconcile; do not retry an unswitched rollback.

	// The retained directory still has the correct shape and tag, but its
	// contents must be reauthenticated before making it active.
	license := filepath.Join(versions, first.tag, "LICENSE")
	data, err := os.ReadFile(license)
	requireFixture(t, err)
	data[0] ^= 1
	requireFixture(t, os.WriteFile(license, data, 0600))
	before = previewTree(t, home)
	cause := fmt.Sprintf("skeleupdate: reauthorize version %q: verify prepared %q: skeleupdate: checksum mismatch", first.tag, "LICENSE")
	message = fmt.Sprintf("Rollback operation failed: %q. Observed state: managed (confirmed %s). Inspect %q and %q before retrying.", cause, next.tag, cfg.Home, cfg.Launcher)
	wantNativeMutationJSON(t, run("rollback", "--yes", "--to", first.tag), "rollback", 1, "rollback.failed", message, nil)
	requireUnchangedIntegrationTree(t, home, before)
	requireNativeInstallation(t, cfg, skeleupdate.Managed, next.tag, first.tag)
	requireNativeActive(t, home, cwd, next)
}
