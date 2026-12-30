package main

import (
	"context"
	"fmt"
)

const (
	rollbackCommand = "rollback"
	rollbackBlocked = "rollback.blocked"
	rollbackFailed  = "rollback.failed"
)

var rollbackInfo = commandInfo{
	Name: rollbackCommand, Usage: "rollback [--to vX.Y.Z] [--yes]",
	Summary: "Reactivate the retained SkeleFoo release offline.",
	Options: []optionInfo{
		{toVersionFlag, "Require this exact retained version."},
		{yesFlag, yesDescription},
	},
}

func runOfficialRollback(ctx context.Context, requested string, yes, jsonMode bool) (installResult, *diagnostic, int) {
	home, cfg, problem := mutationConfig(rollbackCommand, "Rollback", yes, jsonMode)
	if problem != nil {
		return installResult{}, problem, conflictExit
	}
	if err := prepareInstallParents(home, false); err != nil {
		return installResult{}, &diagnostic{rollbackBlocked, fmt.Sprintf("Could not verify safe installation paths: %q.", err)}, conflictExit
	}

	// Inspect identity and registration together, without checking for a vacant
	// destination: rollback may only use the version already retained.
	var plan updatePreviewResult
	var blocker string
	plan.Installation, plan.ActiveVersion, blocker = plan.inspectInstallation(version, "")
	if plan.inspectionError != nil {
		return installResult{}, &diagnostic{rollbackFailed, "Could not inspect the installation."}, failureExit
	}
	if blocker == "" {
		blocker = plan.activationBlocker()
	}
	if blocker != "" {
		return installResult{}, &diagnostic{rollbackBlocked, activationBlockerMessage(blocker)}, conflictExit
	}
	if !validRequestedVersion(plan.PreviousVersion) {
		return installResult{}, &diagnostic{rollbackBlocked, "No valid previous version is registered for rollback."}, conflictExit
	}
	if requested != "" && !plan.hasRetainedTarget(requested) {
		return installResult{}, &diagnostic{rollbackBlocked, "Only the registered previous version can be reactivated."}, conflictExit
	}
	return reactivateOfficialInstallation(ctx, home, cfg, yes, rollbackCommand, "Rollback", plan.ActiveVersion, plan.PreviousVersion)
}
