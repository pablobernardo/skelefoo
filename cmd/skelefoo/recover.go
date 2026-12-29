package main

import (
	"context"
	"fmt"

	"github.com/pablobernardo/skeleupdate"
)

const (
	recoverCommand = "recover"
	recoverFailed  = "recover.failed"
)

var recoverInfo = commandInfo{
	Name: recoverCommand, Usage: "recover [--yes]",
	Summary: "Reconcile a pending SkeleFoo transition offline.",
	Options: []optionInfo{{yesFlag, yesDescription}},
}

func runOfficialRecovery(ctx context.Context, yes, jsonMode bool) (installResult, *diagnostic, int) {
	home, cfg, problem := mutationConfig(recoverCommand, "Recovery", yes, jsonMode)
	if problem != nil {
		return installResult{}, problem, conflictExit
	}
	info, err := inspectOfficialInstall(home, cfg.InspectConfig)
	if err != nil {
		return installResult{}, &diagnostic{"recover.blocked", fmt.Sprintf("Could not inspect safe installation paths: %q.", err)}, conflictExit
	}
	switch info.Status {
	case skeleupdate.Absent:
		return installResult{}, &diagnostic{"recover.blocked", "No managed installation or pending transition was found. Recovery does not install a release."}, conflictExit
	case skeleupdate.Managed, skeleupdate.RecoveryRequired:
		// Consent is intentionally not bound to this read-only observation.
		// Recover reconciles the transition, if any, found under its lock.
	default:
		return installResult{}, &diagnostic{"recover.blocked", "An official destination is occupied or inconsistent. Recovery cannot adopt or replace it."}, conflictExit
	}
	return changeOfficialInstallation(ctx, home, cfg, yes, recoverCommand, "Recovery", "recovered",
		"Reconcile any pending SkeleFoo transition found when the recovery lock is acquired", "", "",
		func(ctx context.Context) error { return skeleupdate.Recover(ctx, cfg) })
}
