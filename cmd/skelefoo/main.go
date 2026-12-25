package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const (
	apiVersion = "v1"
	version    = "dev"
	writeExit  = 1
	usageExit  = 3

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
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

type optionInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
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
		{helpCommand, "Show available commands and usage."},
		{versionCommand, "Show the development version."},
	},
	Options: []optionInfo{
		{helpFlag, "Show this help."},
		{formatFlag, "Select human (default) or json output; specify once."},
	},
	Formats:     []string{humanFormat, jsonFormat},
	Constraints: "No command takes positional arguments, needs a project or network, or writes files.",
	ExitCodes:   map[int]string{0: "success", writeExit: "output write failure", usageExit: "usage error (unknown command, invalid argument or invalid format)"},
	ErrorIDs:    []string{unknownCommand, invalidArgument, invalidFormat},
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

func parse(args []string) (command string, jsonMode bool, problem *diagnostic) {
	var showHelp, seenFormat bool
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
			showHelp = true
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
		case arg == "" || strings.HasPrefix(arg, "-") || command != "":
			fail(invalidArgument, "Invalid argument: %q.", arg)
		default:
			command = arg
			known := false
			for _, entry := range discovery.Commands {
				if entry.Name == command {
					known = true
					break
				}
			}
			if !known {
				fail(unknownCommand, "Unknown command: %q.", command)
			}
		}
	}
	if command == "" || (showHelp && problem == nil) {
		command = helpCommand
	}
	return
}

func helpText() string {
	var out strings.Builder
	var names []string
	for _, command := range discovery.Commands {
		names = append(names, command.Name)
	}
	fmt.Fprintf(&out, "Usage: skelefoo [%s] [%s] [%s %s]\n", strings.Join(names, "|"), helpFlag, formatFlag, strings.Join(discovery.Formats, "|"))
	out.WriteString("\nCommands:\n")
	for _, command := range discovery.Commands {
		fmt.Fprintf(&out, "  %-7s  %s\n", command.Name, command.Summary)
	}
	out.WriteString("\nOptions:\n")
	for _, option := range discovery.Options {
		fmt.Fprintf(&out, "  %-8s  %s\n", option.Name, option.Description)
	}
	fmt.Fprintf(&out, "\n%s\nExit codes: 0 %s; %d %s; %d %s.\n", discovery.Constraints, discovery.ExitCodes[0], writeExit, discovery.ExitCodes[writeExit], usageExit, discovery.ExitCodes[usageExit])
	return out.String()
}

func run(args []string) int {
	command, jsonMode, problem := parse(args)
	var err error
	if jsonMode {
		output := envelope{APIVersion: apiVersion, Command: command, OK: problem == nil, Error: problem}
		if problem == nil {
			switch command {
			case helpCommand:
				output.Result = discovery
			case versionCommand:
				output.Result = map[string]string{"version": version}
			}
		}
		err = json.NewEncoder(os.Stdout).Encode(output)
	} else if problem != nil {
		_, err = fmt.Fprintln(os.Stderr, problem.Message)
	} else if command == versionCommand {
		_, err = fmt.Println(version)
	} else {
		_, err = fmt.Print(helpText())
	}
	if err != nil {
		return writeExit
	}
	if problem != nil {
		return usageExit
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:]))
}
