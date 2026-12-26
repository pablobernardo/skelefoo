package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/pablobernardo/skelefoo/internal/skills"
)

// Release builds set this with -ldflags "-X main.version=...".
var version = "dev"

const (
	apiVersion   = "v1"
	failureExit  = 1
	conflictExit = 2
	usageExit    = 3

	helpCommand    = "help"
	versionCommand = "version"
	helpFlag       = "--help"
	formatFlag     = "--format"
	humanFormat    = "human"
	jsonFormat     = "json"

	unknownCommand  = "usage.unknown-command"
	invalidArgument = "usage.invalid-argument"
	invalidFormat   = "usage.invalid-format"
)

type commandInfo struct {
	Name    string       `json:"name"`
	Summary string       `json:"summary"`
	Usage   string       `json:"usage,omitempty"`
	Options []optionInfo `json:"options,omitempty"`
}

type optionInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func versionSummary() string {
	if version == "dev" {
		return "Show the development version."
	}
	return "Show the executable version."
}

var discovery = struct {
	Commands    []commandInfo  `json:"commands"`
	Options     []optionInfo   `json:"options"`
	Formats     []string       `json:"formats"`
	Constraints string         `json:"constraints"`
	ExitCodes   map[int]string `json:"exit_codes"`
	ErrorIDs    []string       `json:"error_ids"`
}{
	Commands: []commandInfo{
		{Name: helpCommand, Summary: "Show available commands and usage."},
		{Name: versionCommand, Summary: versionSummary()},
		{Name: inspectName, Summary: "Inspect a local skill structurally.", Usage: inspectName + " <source>"},
		{
			Name: installName, Summary: "Preview installation of a local skill without writing files.",
			Usage: installName + " <source> " + targetFlag + " <directory> " + dryRunFlag,
			Options: []optionInfo{
				{targetFlag, "Installation root; required for preview."},
				{dryRunFlag, "Preview only; required. Actual installation is unavailable."},
			},
		},
		initInfo,
	},
	Options: []optionInfo{
		{helpFlag, "Show this help."},
		{formatFlag, "Select human (default) or json output; specify once."},
	},
	Formats:     []string{humanFormat, jsonFormat},
	Constraints: "No command needs an existing project or network. Only init without --dry-run can write project files; --help never writes. " + inspectionLimit,
	ExitCodes: map[int]string{
		0: "success", failureExit: "output write failure or local operation failure", conflictExit: "operation has conflicts",
		usageExit: "usage error (unknown command, invalid argument or invalid format)",
	},
	ErrorIDs: []string{unknownCommand, invalidArgument, invalidFormat, inspectFailed, previewFailed, initPreviewFailed, initGenerationFailed, initPartial},
}

type diagnostic struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

type envelope struct {
	APIVersion string      `json:"api_version"`
	Command    string      `json:"command"`
	OK         bool        `json:"ok"`
	Result     any         `json:"result,omitempty"`
	Error      *diagnostic `json:"error,omitempty"`
}

func parse(args []string) (command, source, target string, project initOptions, jsonMode bool, problem *diagnostic) {
	var helpCount int
	var seenFormat, seenSkillVerb, seenTarget, dryRun bool
	fail := func(id, format string, values ...any) {
		if problem == nil {
			problem = &diagnostic{id, fmt.Sprintf(format, values...)}
		}
	}
	// Keep parsing after an error so a later JSON request still selects JSON diagnostics.
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == helpFlag:
			helpCount++
			if helpCount > 1 && (command == skillsGroup || command == inspectCommand || command == installCommand || command == initCommand) {
				fail(invalidArgument, "Specify --help only once.")
			}
		case arg == formatFlag:
			if seenFormat {
				fail(invalidArgument, "Specify --format only once.")
			}
			seenFormat = true
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "--") {
				fail(invalidFormat, "Missing value for --format. Expected human or json.")
				continue
			}
			i++
			switch args[i] {
			case jsonFormat:
				jsonMode = true
			case humanFormat:
			default:
				fail(invalidFormat, "Invalid format: %q. Expected human or json.", args[i])
			}
		case command == initCommand:
			consumed, message := project.consume(args[i:])
			i += consumed - 1
			if message != "" {
				fail(invalidArgument, "%s", message)
			}
		case command == installCommand && arg == dryRunFlag:
			if dryRun {
				fail(invalidArgument, "Specify --dry-run only once.")
			}
			dryRun = true
		case command == installCommand && arg == targetFlag:
			if seenTarget {
				fail(invalidArgument, "Specify --target only once.")
			}
			seenTarget = true
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				fail(invalidArgument, "Missing value for --target. Expected an installation root directory.")
				continue
			}
			i++
			target = args[i]
		case arg == "" || strings.HasPrefix(arg, "-"):
			fail(invalidArgument, "Invalid argument: %q.", arg)
		case command == skillsGroup && !seenSkillVerb:
			seenSkillVerb = true
			switch arg {
			case inspectVerb:
				command = inspectCommand
			case installVerb:
				command = installCommand
			default:
				fail(unknownCommand, "Unknown command: %q.", skillsGroup+" "+arg)
			}
		case (command == inspectCommand || command == installCommand) && source == "":
			source = arg
		case command != "":
			fail(invalidArgument, "Invalid argument: %q.", arg)
		case arg == skillsGroup || arg == initCommand:
			command = arg
			if helpCount > 1 {
				fail(invalidArgument, "Specify --help only once.")
			}
		default:
			command = arg
			known := false
			for _, entry := range discovery.Commands {
				if entry.Usage == "" && entry.Name == command {
					known = true
					break
				}
			}
			if !known {
				fail(unknownCommand, "Unknown command: %q.", command)
			}
		}
	}
	if command == initCommand {
		if helpCount == 0 || project != (initOptions{}) {
			if message := project.missing(); message != "" {
				fail(invalidArgument, "%s", message)
			}
		}
		if helpCount > 0 && problem == nil {
			command = helpCommand
		}
		return
	}
	if command == "" || (helpCount > 0 && problem == nil && source == "" && !seenTarget && !dryRun) {
		command = helpCommand
		return
	}
	if command == installCommand {
		if !dryRun {
			fail(invalidArgument, "Specify --dry-run. Actual installation is unavailable.")
		}
		if target == "" {
			fail(invalidArgument, "Specify --target <directory>.")
		}
	}
	switch {
	case command == skillsGroup:
		fail(invalidArgument, "Specify skills inspect or skills install.")
	case (command == inspectCommand || command == installCommand) && source == "":
		fail(invalidArgument, "Specify a skill source.")
	}
	if helpCount > 0 && problem == nil {
		command = helpCommand
	}
	return
}

func helpText() string {
	var out strings.Builder
	var names []string
	for _, command := range discovery.Commands {
		if command.Usage == "" {
			names = append(names, command.Name)
		}
	}
	globalUsage := fmt.Sprintf("[%s] [%s %s]", helpFlag, formatFlag, strings.Join(discovery.Formats, "|"))
	fmt.Fprintf(&out, "Usage: skelefoo [%s] %s\n", strings.Join(names, "|"), globalUsage)
	for _, command := range discovery.Commands {
		if command.Usage != "" {
			fmt.Fprintf(&out, "       skelefoo %s %s\n", command.Usage, globalUsage)
		}
	}
	out.WriteString("\nCommands:\n")
	for _, command := range discovery.Commands {
		fmt.Fprintf(&out, "  %-7s  %s\n", command.Name, command.Summary)
		for _, option := range command.Options {
			fmt.Fprintf(&out, "    %s  %s\n", option.Name, option.Description)
		}
	}
	out.WriteString("\nOptions:\n")
	for _, option := range discovery.Options {
		fmt.Fprintf(&out, "  %-8s  %s\n", option.Name, option.Description)
	}
	fmt.Fprintf(&out, "\n%s\nExit codes: 0 %s; %d %s; %d %s; %d %s.\n", discovery.Constraints, discovery.ExitCodes[0], failureExit, discovery.ExitCodes[failureExit], conflictExit, discovery.ExitCodes[conflictExit], usageExit, discovery.ExitCodes[usageExit])
	return out.String()
}

func run(args []string) int {
	command, source, target, project, jsonMode, problem := parse(args)
	var report skills.Report
	var plan initResult
	exit := 0
	if problem != nil {
		exit = usageExit
	} else if command == initCommand {
		plan, problem, exit = runInit(project)
	} else if command == inspectCommand || command == installCommand {
		report, problem, exit = runSkill(command, source, target)
	}

	// After writes, a broken output pipe must not kill the process before it can report the side effects.
	if len(plan.Created) != 0 {
		signal.Ignore(syscall.SIGPIPE)
	}
	var err error
	if jsonMode {
		output := envelope{APIVersion: apiVersion, Command: command, OK: problem == nil, Error: problem}
		if problem == nil {
			switch command {
			case helpCommand:
				output.Result = discovery
			case versionCommand:
				output.Result = map[string]string{"version": version}
			case inspectCommand, installCommand:
				output.Result = report
			case initCommand:
				output.Result = plan
			}
		}
		err = json.NewEncoder(os.Stdout).Encode(output)
	} else {
		switch {
		case problem != nil:
			_, err = fmt.Fprintln(os.Stderr, problem.Message)
		case command == versionCommand:
			_, err = fmt.Println(version)
		case command == helpCommand:
			_, err = fmt.Print(helpText())
		case command == initCommand:
			_, err = fmt.Print(initText(plan))
		default:
			_, err = fmt.Print(skillText(report))
		}
	}
	if err != nil {
		if len(plan.Created) != 0 {
			if problem != nil && jsonMode {
				fmt.Fprintln(os.Stderr, problem.Message)
			}
			fmt.Fprintf(os.Stderr, "Project initialization wrote entries at %q: %q. Could not report the result: %q. Inspect the destination before continuing.\n",
				plan.Destination, plan.Created, err.Error())
		}
		return failureExit
	}
	return exit
}

func main() {
	os.Exit(run(os.Args[1:]))
}
