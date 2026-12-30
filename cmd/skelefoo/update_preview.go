package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/pablobernardo/skeleupdate"
	"golang.org/x/mod/semver"
)

const (
	retainedTarget   = "retained_target"
	unverifiedTarget = "target_unverified"
)

func validRequestedVersion(tag string) bool {
	return tag != "" && len(tag) <= 255 && semver.Canonical(tag) == tag && semver.Prerelease(tag) == ""
}

func newerUpdateTarget(requested, current string) string {
	running := "v" + strings.TrimPrefix(current, "v")
	if !semver.IsValid(running) {
		return "Could not compare the running version with --to."
	}
	if semver.Compare(requested, running) <= 0 {
		return "--to must name a version newer than the running version."
	}
	return ""
}

func previewUpdate(ctx context.Context, check releaseCheck, find releaseFinder, requested string) (updatePreviewResult, *diagnostic) {
	result := updateResult{CurrentVersion: version, Channel: "stable"}
	if version == "dev" {
		result.Status = "not_comparable"
		return planUpdate(result, requested), nil
	}
	if requested != "" {
		if message := newerUpdateTarget(requested, version); message != "" {
			return updatePreviewResult{}, &diagnostic{updateFailed, message}
		}
		p := planUpdate(result, requested)
		if p.inspectionError != nil || p.Status == retainedTarget {
			return p, nil
		}
		var problem *diagnostic
		p.updateResult, problem = findPreviewRelease(ctx, check, find, requested)
		if p.Status == unverifiedTarget && p.Applicability == "conditional" {
			p.PendingChecks = append([]string{"release_availability"}, p.PendingChecks...)
		}
		return p, problem
	}
	release, problem := findPreviewRelease(ctx, check, find, "")
	if problem != nil {
		return updatePreviewResult{}, problem
	}
	return planUpdate(release, ""), nil
}

func findPreviewRelease(ctx context.Context, check releaseCheck, find releaseFinder, requested string) (updateResult, *diagnostic) {
	cfg := releaseQuery()
	tag, err := find(ctx, cfg)
	if err != nil {
		return updateResult{}, releaseDiagnostic(err)
	}
	result := updateResult{CurrentVersion: cfg.CurrentVersion, Channel: "stable"}
	if requested != "" && tag != requested {
		// FindUpdate cannot establish whether the requested exact tag exists.
		// Report no metadata for either it or a different discovered tag.
		result.Status = unverifiedTarget
		return result, nil
	}
	if tag == "" {
		// FindUpdate cannot distinguish up-to-date and ahead when there is no
		// candidate. Keep the legacy report, but never let Check select one.
		report, problem := checkUpdate(ctx, check)
		if report.Status == "update_available" {
			return updateResult{}, releaseDiagnostic(skeleupdate.ErrIncompleteDiscovery)
		}
		return report, problem
	}
	result.Status = "update_available"
	result.setRelease(tag, cfg.AssetName(tag))
	return result, nil
}

type updatePreviewResult struct {
	updateResult
	RequestedVersion string `json:"requested_version,omitempty"`
	Installation     string `json:"installation"`
	ActiveVersion    string `json:"active_version,omitempty"`
	ManagementStatus string `json:"management_status,omitempty"`
	ConfirmedVersion string `json:"confirmed_version,omitempty"`
	PreviousVersion  string `json:"previous_version,omitempty"`
	inspectionError  error
	updateCompatible bool
	Applicability    string   `json:"applicability"`
	Actions          []string `json:"actions"`
	Blockers         []string `json:"blockers"`
	PendingChecks    []string `json:"pending_checks"`
}

func planUpdate(release updateResult, requested string) updatePreviewResult {
	p := updatePreviewResult{
		updateResult: release, RequestedVersion: requested, Installation: "development", Applicability: "not_applicable",
		Actions: []string{}, Blockers: []string{}, PendingChecks: []string{},
	}
	if release.Status == "not_comparable" {
		return p
	}
	destination := requested
	if destination == "" && release.Status == "update_available" {
		destination = release.LatestVersion
	}
	var blocker string
	p.Installation, p.ActiveVersion, blocker = p.inspectInstallation(release.CurrentVersion, destination)
	if p.hasRetainedTarget(destination) {
		p.Status = retainedTarget
	}
	if destination != "" && blocker == "" {
		blocker = p.activationBlocker()
	}
	switch {
	case blocker != "":
		p.Applicability = "blocked"
		p.Blockers = append(p.Blockers, blocker)
	case destination != "" && p.ManagementStatus == "registered":
		p.Applicability = "conditional"
		if p.Status == retainedTarget {
			p.Actions = []string{"reactivate_retained_version", "retain_former_active_version"}
			p.PendingChecks = []string{"retained_release_authenticity_and_integrity", "write_authorization", "installation_revalidation"}
		} else {
			p.Actions = []string{"stage_version", "switch_active_link", "retain_previous_version"}
			p.PendingChecks = []string{"artifact_integrity_and_authenticity", "archive_contents", "write_authorization", "installation_revalidation"}
		}
	}
	return p
}

func (p *updatePreviewResult) activationBlocker() string {
	switch p.Installation {
	case "managed":
		switch {
		case p.ManagementStatus == "legacy":
			return "migration_required"
		case !supportsActivation:
			return "unsupported_build"
		case !p.updateCompatible:
			return "incompatible_registration"
		}
	case "portable":
		return "unmanaged_installation"
	case "external":
		return "external_installation"
	}
	return ""
}

func (p *updatePreviewResult) hasRetainedTarget(destination string) bool {
	return destination != "" && destination == p.PreviousVersion
}

func updateBlockerMessage(blocker string) string {
	return map[string]string{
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
	}[blocker]
}

func (p updatePreviewResult) text() string {
	installation := map[string]string{
		"managed":      "Recognized versioned layout",
		"portable":     "Portable or unknown executable",
		"external":     "Externally managed (Homebrew layout and receipt found)",
		"development":  "Development build",
		"inconsistent": "Inconsistent versioned layout",
	}
	var out strings.Builder
	out.WriteString(p.updateResult.text("Running"))
	switch p.Status {
	case retainedTarget:
		fmt.Fprintf(&out, "Target: %s\n", p.PreviousVersion)
	case unverifiedTarget:
		fmt.Fprintf(&out, "Target: %s\n", p.RequestedVersion)
	}
	fmt.Fprintf(&out, "Installation: %s\n", installation[p.Installation])
	if p.ActiveVersion != "" {
		fmt.Fprintf(&out, "Active layout version: %q\n", p.ActiveVersion)
	}
	switch p.ManagementStatus {
	case "legacy":
		out.WriteString("Management: Legacy installation\n")
	case "registered":
		out.WriteString("Management: Registered installation\n")
	case "recovery_required":
		out.WriteString("Management: Recovery required\n")
	}
	if p.ConfirmedVersion != "" {
		fmt.Fprintf(&out, "Last confirmed version: %s\n", p.ConfirmedVersion)
	}
	if p.PreviousVersion != "" {
		fmt.Fprintf(&out, "Previous version: %s\n", p.PreviousVersion)
	}
	switch p.Applicability {
	case "blocked":
		out.WriteString("Applicability: Blocked\n")
		for _, blocker := range p.Blockers {
			fmt.Fprintf(&out, "Blocker: %s\n", updateBlockerMessage(blocker))
		}
	case "conditional":
		out.WriteString("Applicability: Conditional\n")
		if p.Status == retainedTarget {
			out.WriteString("Would: Reactivate the retained version using Rollback and retain the formerly active version.\n")
			out.WriteString("Not verified: Authenticity and integrity of both releases, write authorization and installation state at execution time.\n")
		} else {
			out.WriteString("Would: Stage the new version, switch the active link and retain the previous version.\n")
			out.WriteString("Not verified: Artifact authenticity and integrity, archive contents, write authorization and installation state at execution time.\n")
		}
	default:
		out.WriteString("Applicability: Not applicable\n")
	}
	out.WriteString("Preview only. No files written or artifacts downloaded.\n")
	return out.String()
}
