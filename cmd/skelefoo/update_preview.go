package main

import (
	"fmt"
	"strings"
)

type updatePreviewResult struct {
	updateResult
	Installation  string   `json:"installation"`
	ActiveVersion string   `json:"active_version,omitempty"`
	Applicability string   `json:"applicability"`
	Actions       []string `json:"actions"`
	Blockers      []string `json:"blockers"`
	PendingChecks []string `json:"pending_checks"`
}

func previewUpdate(release updateResult) updatePreviewResult {
	p := updatePreviewResult{
		updateResult: release, Installation: "development", Applicability: "not_applicable",
		Actions: []string{}, Blockers: []string{}, PendingChecks: []string{},
	}
	if release.Status == "not_comparable" {
		return p
	}
	var destination string
	if release.Status == "update_available" {
		destination = release.LatestVersion
	}
	var blocker string
	p.Installation, p.ActiveVersion, blocker = inspectInstallation(release.CurrentVersion, destination)
	if destination != "" && blocker == "" {
		switch p.Installation {
		case "portable":
			blocker = "unmanaged_installation"
		case "external":
			blocker = "external_installation"
		}
	}
	switch {
	case blocker != "":
		p.Applicability = "blocked"
		p.Blockers = append(p.Blockers, blocker)
	case destination != "" && p.Installation == "managed":
		p.Applicability = "conditional"
		p.Actions = []string{"stage_version", "switch_active_link", "retain_previous_version"}
		p.PendingChecks = []string{"artifact_integrity_and_authenticity", "archive_contents", "write_authorization", "installation_revalidation"}
	}
	return p
}

func (p updatePreviewResult) text() string {
	installation := map[string]string{
		"managed":      "Recognized versioned layout",
		"portable":     "Portable or unknown executable",
		"external":     "Externally managed (Homebrew layout and receipt found)",
		"development":  "Development build",
		"inconsistent": "Inconsistent versioned layout",
	}
	reasons := map[string]string{
		"unmanaged_installation":  "The executable is not in a recognized versioned installation.",
		"external_installation":   "Use the external package manager to update this installation.",
		"layout_unverified":       "The versioned installation could not be verified structurally.",
		"unexpected_active_link":  "The active link is missing or does not point directly to a versioned executable.",
		"active_version_mismatch": "The active link, running executable and reported version do not agree.",
		"destination_occupied":    "The destination for the new version is already occupied.",
	}
	var out strings.Builder
	out.WriteString(p.updateResult.text("Running"))
	fmt.Fprintf(&out, "Installation: %s\n", installation[p.Installation])
	if p.ActiveVersion != "" {
		fmt.Fprintf(&out, "Active layout version: %q\n", p.ActiveVersion)
	}
	switch p.Applicability {
	case "blocked":
		out.WriteString("Applicability: Blocked\n")
		for _, blocker := range p.Blockers {
			fmt.Fprintf(&out, "Blocker: %s\n", reasons[blocker])
		}
	case "conditional":
		out.WriteString("Applicability: Conditional\n")
		out.WriteString("Would: Stage the new version, switch the active link and retain the previous version.\n")
		out.WriteString("Not verified: Artifact authenticity and integrity, archive contents, write authorization and installation state at execution time.\n")
	default:
		out.WriteString("Applicability: Not applicable\n")
	}
	out.WriteString("Preview only. No files written or artifacts downloaded.\n")
	return out.String()
}
