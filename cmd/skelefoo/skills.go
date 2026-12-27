package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/pablobernardo/skelefoo/internal/skills"
)

const (
	skillsGroup = "skills"
	inspectVerb = "inspect"
	installVerb = "install"

	inspectName    = skillsGroup + " " + inspectVerb
	installName    = skillsGroup + " " + installVerb
	inspectCommand = skillsGroup + "." + inspectVerb
	installCommand = skillsGroup + "." + installVerb
	targetFlag     = "--target"
	dryRunFlag     = "--dry-run"

	inspectFailed   = "skills.inspect-failed"
	previewFailed   = "skills.preview-failed"
	inspectionLimit = "Structural inspection is not a safety guarantee or a complete compatibility check."
)

func runSkill(command, source, target string) (skills.Report, *diagnostic, int) {
	var report skills.Report
	var err error
	id, title := inspectFailed, "Inspection failed"
	if command == installCommand {
		id, title = previewFailed, "Installation preview failed"
		report, err = skills.Preview(source, target)
	} else {
		report, err = skills.Inspect(source)
	}
	if err != nil {
		return skills.Report{}, &diagnostic{id, fmt.Sprintf("%s: %q", title, err.Error())}, failureExit
	}
	exit := 0
	if len(report.Conflicts) != 0 {
		exit = conflictExit
	}
	return report, nil, exit
}

func skillText(result skills.Report, verbose bool) string {
	var out strings.Builder
	status, next := "Inspected:", "Review the listed files before use."
	switch {
	case len(result.Conflicts) != 0:
		status, next = "Conflict: installation preview for", "Choose a different --target and preview again."
	case result.Destination != "":
		status, next = "Preview: install", "Review the planned operations. Actual installation is unavailable."
	}
	fmt.Fprintf(&out, "%s %q\n", status, result.Name)
	out.WriteString("Effects: No files written.\n")
	field := func(label, value string) {
		if value != "" {
			fmt.Fprintf(&out, "%s: %q\n", label, value)
		}
	}
	list := func(label string, values []string) {
		if len(values) != 0 {
			fmt.Fprintf(&out, "%s:\n", label)
			for _, value := range values {
				fmt.Fprintf(&out, "  %q\n", value)
			}
		}
	}
	field("Source", result.Source)
	field("Destination", result.Destination)
	field("Description", result.Description)
	list("Files", result.Files)
	list("Conflicts", result.Conflicts)
	list("Planned operations", result.Operations)
	if verbose {
		field("License", result.License)
		field("Declared compatibility", result.Compatibility)
		field("Declared allowed tools", result.AllowedTools)
		if len(result.Metadata) != 0 {
			keys := make([]string, 0, len(result.Metadata))
			for key := range result.Metadata {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			out.WriteString("Metadata:\n")
			for _, key := range keys {
				fmt.Fprintf(&out, "  %q: %q\n", key, result.Metadata[key])
			}
		}
		list("Scripts", result.Scripts)
		list("Resources", result.Resources)
	} else {
		next += " Add --verbose for technical details."
	}
	// The engine supplies the structural inspection limitation in warnings.
	for _, note := range result.Warnings {
		fmt.Fprintf(&out, "Note: %s\n", note)
	}
	fmt.Fprintf(&out, "Next: %s\n", next)
	return out.String()
}
