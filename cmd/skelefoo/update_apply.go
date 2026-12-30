package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/pablobernardo/skeleupdate"
)

const (
	updateApplyFailed   = "update.failed"
	updateActiveChanged = "update.active-changed"
)

func runOfficialUpdate(ctx context.Context, requested string, yes, jsonMode bool, check releaseCheck, find releaseFinder) (installResult, updateResult, *diagnostic, int) {
	home, cfg, problem := mutationConfig(updateCommand, "Update", yes, jsonMode)
	if problem != nil {
		return installResult{}, updateResult{}, problem, conflictExit
	}
	if err := prepareInstallParents(home, false); err != nil {
		return installResult{}, updateResult{}, &diagnostic{"update.blocked", fmt.Sprintf("Could not verify safe installation paths: %q.", err)}, conflictExit
	}

	// Explicit targets do not depend on discovery: Update authenticates the
	// exact tag, or Rollback reauthorizes the exact retained pair.
	release := updateResult{CurrentVersion: version, Channel: "stable", Status: unverifiedTarget}
	if requested == "" {
		release, problem = findPreviewRelease(ctx, check, find, "")
		if problem != nil {
			return installResult{}, updateResult{}, problem, failureExit
		}
	} else if message := newerUpdateTarget(requested, version); message != "" {
		return installResult{}, updateResult{}, &diagnostic{"update.blocked", message}, conflictExit
	}

	plan := planUpdate(release, requested)
	if plan.inspectionError != nil {
		return installResult{}, updateResult{}, &diagnostic{updateApplyFailed, "Could not inspect the installation."}, failureExit
	}
	if len(plan.Blockers) != 0 {
		return installResult{}, updateResult{}, &diagnostic{"update.blocked", activationBlockerMessage(plan.Blockers[0])}, conflictExit
	}
	target := requested
	if target == "" {
		if release.Status != "update_available" {
			return installResult{}, release, nil, 0
		}
		target = release.LatestVersion
	}
	if plan.Applicability != "conditional" {
		return installResult{}, updateResult{}, &diagnostic{"update.blocked", "This installation does not support the requested update."}, conflictExit
	}

	from := plan.ActiveVersion
	if plan.hasRetainedTarget(target) {
		result, problem, code := reactivateOfficialInstallation(ctx, home, cfg, yes, updateCommand, "Update", from, target)
		return result, updateResult{}, problem, code
	}
	action := fmt.Sprintf("Update SkeleFoo from %s to %s", from, target)
	result, problem, code := changeOfficialInstallation(ctx, home, cfg, yes, updateCommand, "Update", "updated", action, target, from,
		func(ctx context.Context) error { return skeleupdate.Update(ctx, cfg, from, target) })
	return result, updateResult{}, problem, code
}

func reactivateOfficialInstallation(ctx context.Context, home string, cfg skeleupdate.InstallConfig, yes bool,
	command, operation, from, target string,
) (installResult, *diagnostic, int) {
	action := fmt.Sprintf("Reactivate retained SkeleFoo %s (currently %s)", target, from)
	return changeOfficialInstallation(ctx, home, cfg, yes, command, operation, "reactivated", action, target, from,
		func(ctx context.Context) error { return skeleupdate.Rollback(ctx, cfg, from, target) })
}

func activationBlockerMessage(blocker string) string {
	message := updateBlockerMessage(blocker)
	if blocker == "recovery_required" {
		message += " Run recover separately from a trusted release build."
	}
	return message
}

// These mutations share enrollment's product trust and terminal requirements,
// but never create the installation's parent directories.
func mutationConfig(command, operation string, yes, jsonMode bool) (string, skeleupdate.InstallConfig, *diagnostic) {
	refuse := func(reason, message string) (string, skeleupdate.InstallConfig, *diagnostic) {
		if command == rollbackCommand && reason != "authorization-required" {
			reason = "blocked"
		}
		return "", skeleupdate.InstallConfig{}, &diagnostic{command + "." + reason, message}
	}
	switch {
	case needsAuthorization(yes, jsonMode):
		return refuse("authorization-required", operation+" requires --yes without an interactive terminal or with JSON output.")
	case !validRequestedVersion(version):
		return refuse("unsupported", operation+" requires an exact stable release build (vX.Y.Z).")
	case !supportedInstallUser():
		return refuse("unsupported", operation+" requires macOS ARM64 with cgo and a non-elevated user.")
	case !configuredInstallPin(officialInstallPublicKey):
		return refuse("trust-unconfigured", "This build has no valid pinned public identity for "+command+".")
	default:
		return officialInstallConfig(command + ".blocked")
	}
}

func changeOfficialInstallation(ctx context.Context, home string, cfg skeleupdate.InstallConfig, yes bool,
	command, operation, status, action, target, from string, mutate func(context.Context) error,
) (installResult, *diagnostic, int) {
	if err := ctx.Err(); err != nil {
		return installResult{}, &diagnostic{command + ".failed", fmt.Sprintf("%s cancelled: %q.", operation, err)}, failureExit
	}
	if !yes {
		approved, err := confirmInstall(os.Stdin, os.Stderr, action, cfg.InspectConfig)
		if err != nil {
			return installResult{}, &diagnostic{command + ".failed", fmt.Sprintf("Could not obtain terminal confirmation: %q.", err)}, failureExit
		}
		if !approved {
			return installResult{}, &diagnostic{command + ".authorization-required", operation + " was not authorized; no files were written."}, conflictExit
		}
	}
	// Recheck paths, not the chosen versions. The engine is authoritative
	// under lock; if an approved pair is stale, never choose another one.
	if err := prepareInstallParents(home, false); err != nil {
		return installResult{}, &diagnostic{command + ".blocked", fmt.Sprintf("Could not verify safe installation paths: %q.", err)}, conflictExit
	}
	if err := ctx.Err(); err != nil {
		return installResult{}, &diagnostic{command + ".failed", fmt.Sprintf("%s cancelled: %q.", operation, err)}, failureExit
	}
	signal.Ignore(syscall.SIGPIPE)
	err := mutate(ctx)
	info, inspectErr := inspectOfficialInstall(home, cfg.InspectConfig)
	result := installResult{
		Home: cfg.Home, Launcher: cfg.Launcher, Status: status, attempted: true,
		observed: observedInstallation(info, inspectErr), engineCompleted: err == nil,
	}
	if err == nil && inspectErr == nil && info.Status == skeleupdate.Managed && info.ActiveTag != "" &&
		(target == "" || info.ActiveTag == target && info.PreviousTag == from) {
		result.Version = info.ActiveTag
		if target != "" {
			result.PreviousVersion = info.PreviousTag
		}
		return result, nil, 0
	}

	id, code := command+".failed", failureExit
	message := fmt.Sprintf("%s operation failed: %q.", operation, err)
	switch {
	case err == nil:
		message = operation + " completed, but the expected confirmed installation could not be observed."
	case command == rollbackCommand && (errors.Is(err, skeleupdate.ErrRollbackUnavailable) || errors.Is(err, skeleupdate.ErrActiveChanged)):
		id, code = rollbackBlocked, conflictExit
		message = "The authorized rollback pair is no longer available. Authorization is stale; select and authorize the rollback again."
	case errors.Is(err, skeleupdate.ErrActiveChanged):
		id, code = updateActiveChanged, conflictExit
		message = "The active version changed after selection. Authorization is stale; select and authorize the update again."
	case errors.Is(err, skeleupdate.ErrUpdateUnavailable), errors.Is(err, skeleupdate.ErrRollbackUnavailable):
		id, code = "update.blocked", conflictExit
		message = fmt.Sprintf("The authorized update is no longer available: %q.", err)
	}
	message = fmt.Sprintf("%s Observed state: %s. Inspect %q and %q before retrying.", message, result.observed, cfg.Home, cfg.Launcher)
	if command == rollbackCommand && inspectErr == nil && info.Status == skeleupdate.RecoveryRequired {
		message += " Run recover separately from a trusted release build."
	}
	return result, &diagnostic{id, message}, code
}
