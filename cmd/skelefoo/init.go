package main

import (
	"fmt"
	"strings"

	"github.com/pablobernardo/skelefoo/internal/projectinit"
)

const (
	initCommand          = "init"
	initPreviewFailed    = "init.preview-failed"
	initGenerationFailed = "init.generation-failed"
	initPartial          = "init.partial"
	profileFlag          = "--profile"
	nameFlag             = "--name"
	idFlag               = "--id"
	moduleFlag           = "--module"
)

var initInfo = commandInfo{
	Name: initCommand, Summary: "Generate a standalone Go CLI project at a new path under a local parent under exclusive control (macOS ARM64 only).",
	Usage: initCommand + " <destination> " + profileFlag + " go-cli " + nameFlag + " <name> " + idFlag + " <id> " + moduleFlag + " <path> [" + dryRunFlag + "]",
	Options: []optionInfo{
		{profileFlag, "Project profile; go-cli is required."},
		{nameFlag, "Project display name; required."},
		{idFlag, "Product ID; required."},
		{moduleFlag, "Go module path; required."},
		{dryRunFlag, "Preview without writing files."},
	},
}

type initOptions struct {
	projectinit.Input
	dryRun bool
}

func (p *initOptions) values() [4]struct {
	flag, operand string
	value         *string
} {
	return [4]struct {
		flag, operand string
		value         *string
	}{
		{profileFlag, "go-cli", &p.Profile}, {nameFlag, "<name>", &p.Name},
		{idFlag, "<id>", &p.ID}, {moduleFlag, "<path>", &p.Module},
	}
}

// consume handles one init operand or option; the caller handles global options.
func (p *initOptions) consume(args []string) (int, string) {
	arg := args[0]
	if arg == dryRunFlag {
		if p.dryRun {
			return 1, "Specify --dry-run only once."
		}
		p.dryRun = true
		return 1, ""
	}
	for _, option := range p.values() {
		if arg != option.flag {
			continue
		}
		if *option.value != "" {
			return 1, fmt.Sprintf("Specify %s only once.", arg)
		}
		if len(args) == 1 || args[1] == "" || strings.HasPrefix(args[1], "-") {
			return 1, fmt.Sprintf("Missing value for %s.", arg)
		}
		*option.value = args[1]
		return 2, ""
	}
	if p.Destination == "" && arg != "" && !strings.HasPrefix(arg, "-") {
		p.Destination = arg
		return 1, ""
	}
	return 1, fmt.Sprintf("Invalid argument: %q.", arg)
}

func (p *initOptions) missing() string {
	if p.Destination == "" {
		return "Specify a project destination."
	}
	for _, option := range p.values() {
		if *option.value == "" {
			return fmt.Sprintf("Specify %s %s.", option.flag, option.operand)
		}
	}
	return ""
}

type initResult struct {
	projectinit.Plan
	Mode   string `json:"mode,omitempty"`
	Status string `json:"status,omitempty"`
}

func runInit(options initOptions) (initResult, *diagnostic, int) {
	var result initResult
	var err error
	if options.dryRun {
		result.Plan, err = projectinit.Preview(options.Input)
		if err != nil {
			return result, &diagnostic{initPreviewFailed, fmt.Sprintf("Project initialization preview failed: %q", err.Error())}, failureExit
		}
	} else {
		result.Mode, result.Status = "generate", "generated"
		result.Plan, err = projectinit.Generate(options.Input)
		if err != nil {
			return result, initGenerationFailure(result.Plan, err), failureExit
		}
	}
	if len(result.Conflicts) != 0 {
		if !options.dryRun {
			result.Status = "conflict"
		}
		return result, nil, conflictExit
	}
	return result, nil, 0
}

func initGenerationFailure(plan projectinit.Plan, err error) *diagnostic {
	if len(plan.Created) == 0 {
		return &diagnostic{initGenerationFailed, fmt.Sprintf("Project initialization failed: %q", err.Error())}
	}
	return &diagnostic{initPartial, fmt.Sprintf("Project initialization partially completed at %q; created %q: %q", plan.Destination, plan.Created, err.Error())}
}

func initText(plan initResult, verbose bool) string {
	var out strings.Builder
	next := "Review the planned files before running init without --dry-run."
	switch {
	case len(plan.Conflicts) != 0:
		if plan.Mode == "" {
			out.WriteString("Conflict: Preview only; no files written.\n")
		} else {
			out.WriteString("Conflict: Generation blocked; no files written.\n")
		}
		next = "Choose a different destination, then preview again. See skelefoo help init."
	case plan.Status == "generated":
		out.WriteString("Generated: Project created.\n")
		next = "See README.md in the destination for build and test commands."
	default:
		out.WriteString("Preview: No files written.\n")
	}
	fmt.Fprintf(&out, "Destination: %q\n", plan.Destination)
	if len(plan.Created) != 0 {
		out.WriteString("Created:\n")
		for _, path := range plan.Created {
			fmt.Fprintf(&out, "  %q\n", path)
		}
	}
	if len(plan.Conflicts) != 0 {
		out.WriteString("Conflicts:\n")
		for _, conflict := range plan.Conflicts {
			fmt.Fprintf(&out, "  %q\n", conflict)
		}
	}
	if verbose {
		if plan.Mode != "" {
			fmt.Fprintf(&out, "Mode: %s\nStatus: %s\n", plan.Mode, plan.Status)
		}
		for _, field := range []struct{ label, value string }{
			{"Profile", plan.Profile}, {"Name", plan.Name}, {"ID", plan.ID},
			{"Module", plan.Module}, {"Executable", plan.Executable}, {"Prefix", plan.Prefix},
		} {
			fmt.Fprintf(&out, "%s: %q\n", field.label, field.value)
		}
	}
	fmt.Fprintf(&out, "Template: %q\n", plan.Template)
	if verbose {
		out.WriteString("Files (SHA-256 of planned bytes):\n")
		for _, file := range plan.Files {
			fmt.Fprintf(&out, "  %q  %s\n", file.Path, file.SHA256)
		}
		out.WriteString("Note: These digests are not a post-write verification.\n")
	} else {
		if plan.Status != "generated" {
			out.WriteString("Files:\n")
			for _, file := range plan.Files {
				fmt.Fprintf(&out, "  %q\n", file.Path)
			}
		}
		out.WriteString("Note: Add --verbose for metadata and planned SHA-256 digests.\n")
	}
	fmt.Fprintf(&out, "Next: %s\n", next)
	return out.String()
}
