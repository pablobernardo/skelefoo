package main

import (
	"fmt"
	"strings"

	"github.com/pablobernardo/skelefoo/internal/projectinit"
)

const (
	initCommand       = "init"
	initPreviewFailed = "init.preview-failed"
	profileFlag       = "--profile"
	nameFlag          = "--name"
	idFlag            = "--id"
	moduleFlag        = "--module"
)

var initInfo = commandInfo{
	Name: initCommand, Summary: "Preview a standalone Go CLI project without writing files.",
	Usage: initCommand + " <destination> " + profileFlag + " go-cli " + nameFlag + " <name> " + idFlag + " <id> " + moduleFlag + " <path> " + dryRunFlag,
	Options: []optionInfo{
		{profileFlag, "Project profile; go-cli is required."},
		{nameFlag, "Project display name; required."},
		{idFlag, "Product ID; required."},
		{moduleFlag, "Go module path; required."},
		{dryRunFlag, "Preview only; required. Actual initialization is unavailable."},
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
	if !p.dryRun {
		return "Specify --dry-run. Actual initialization is unavailable."
	}
	for _, option := range p.values() {
		if *option.value == "" {
			return fmt.Sprintf("Specify %s %s.", option.flag, option.operand)
		}
	}
	return ""
}

func runInit(input projectinit.Input) (projectinit.Plan, *diagnostic, int) {
	plan, err := projectinit.Preview(input)
	if err != nil {
		return projectinit.Plan{}, &diagnostic{initPreviewFailed, fmt.Sprintf("Project initialization preview failed: %q", err.Error())}, failureExit
	}
	if len(plan.Conflicts) != 0 {
		return plan, nil, conflictExit
	}
	return plan, nil, 0
}

func initText(plan projectinit.Plan) string {
	var out strings.Builder
	for _, field := range []struct{ label, value string }{
		{"Destination", plan.Destination}, {"Profile", plan.Profile}, {"Name", plan.Name}, {"ID", plan.ID},
		{"Module", plan.Module}, {"Executable", plan.Executable}, {"Prefix", plan.Prefix}, {"Template", plan.Template},
	} {
		fmt.Fprintf(&out, "%s: %q\n", field.label, field.value)
	}
	out.WriteString("Files:\n")
	for _, file := range plan.Files {
		fmt.Fprintf(&out, "  %q  %s\n", file.Path, file.SHA256)
	}
	if len(plan.Conflicts) != 0 {
		out.WriteString("Conflicts:\n")
		for _, conflict := range plan.Conflicts {
			fmt.Fprintf(&out, "  %q\n", conflict)
		}
	}
	return out.String()
}
