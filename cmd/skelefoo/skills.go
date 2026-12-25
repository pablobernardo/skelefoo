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

func skillText(result skills.Report) string {
	var out strings.Builder
	for _, field := range []struct{ label, value string }{
		{"Name", result.Name}, {"Description", result.Description}, {"Source", result.Source},
		{"License", result.License}, {"Declared compatibility", result.Compatibility},
		{"Declared allowed tools", result.AllowedTools}, {"Destination", result.Destination},
	} {
		if field.value != "" {
			fmt.Fprintf(&out, "%s: %q\n", field.label, field.value)
		}
	}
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
	for _, list := range []struct {
		label  string
		values []string
	}{
		{"Files", result.Files}, {"Scripts", result.Scripts}, {"Resources", result.Resources},
		{"Warnings", result.Warnings}, {"Conflicts", result.Conflicts}, {"Planned operations", result.Operations},
	} {
		if len(list.values) != 0 {
			fmt.Fprintln(&out, list.label+":")
			for _, value := range list.values {
				fmt.Fprintf(&out, "  %q\n", value)
			}
		}
	}
	return out.String()
}
