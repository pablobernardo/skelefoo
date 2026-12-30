package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/pablobernardo/skelefoo/internal/audit"
	"github.com/pablobernardo/skelefoo/internal/skills"
	"github.com/pablobernardo/skeleupdate"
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
	verboseFlag    = "--verbose"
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
		listInfo, showInfo,
		updateInfo,
		initInfo,
		auditInfo,
		officialInstallInfo,
		rollbackInfo,
		recoverInfo,
	},
	Options: []optionInfo{
		{helpFlag, "Show this help."},
		{formatFlag, "Select human (default) or json output; specify once."},
	},
	Formats:     []string{humanFormat, jsonFormat},
	Constraints: "No existing project required. Only an explicit update mode on a versioned build can contact GitHub. Only init without --dry-run can write project files. Install, update (without --check or --dry-run), rollback, and recover require separate authorization. Install, rollback, and recover are offline. --help never writes. " + inspectionLimit,
	ExitCodes: map[int]string{
		0: "success", failureExit: "output write failure, local operation failure or update check failure", conflictExit: "operation has conflicts",
		usageExit: "usage error (unknown command, invalid argument or invalid format)",
	},
	ErrorIDs: []string{unknownCommand, invalidArgument, invalidFormat, inspectFailed, previewFailed, initPreviewFailed, initGenerationFailed, initPartial, updateFailed, auditFailed,
		installAuthorizationRequired, installUnsupported, installTrustUnconfigured, installBlocked, installFailed,
		"update.authorization-required", "update.unsupported", "update.trust-unconfigured", "update.blocked", updateApplyFailed, updateActiveChanged,
		"recover.authorization-required", "recover.unsupported", "recover.trust-unconfigured", "recover.blocked", recoverFailed,
		"rollback.authorization-required", rollbackBlocked, rollbackFailed},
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

func parse(args []string) (command, topic, source, target, versionTarget string, project initOptions, yes, jsonMode, verbose, check, updatePreview bool, problem *diagnostic) {
	var helpCount int
	var jsonArgumentError *diagnostic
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
			if helpCount > 1 && (command == updateCommand || command == rollbackCommand || command == recoverCommand || command == officialInstallCommand || command == guidesGroup || command == listCommand || command == showCommand || command == skillsGroup || command == inspectCommand || command == installCommand || command == initCommand || command == auditCommand) {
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
		case arg == verboseFlag && isOperation(command):
			if verbose {
				fail(invalidArgument, "Specify --verbose only once.")
			} else if problem == nil {
				jsonArgumentError = &diagnostic{invalidArgument, fmt.Sprintf("Invalid argument: %q.", arg)}
			}
			verbose = true
		case command == initCommand:
			consumed, message := project.consume(args[i:])
			i += consumed - 1
			if message != "" {
				fail(invalidArgument, "%s", message)
			}
		case arg == yesFlag && (command == officialInstallCommand || command == updateCommand || command == rollbackCommand || command == recoverCommand):
			if yes {
				fail(invalidArgument, "Specify --yes only once.")
			}
			yes = true
		case command == updateCommand && arg == checkFlag:
			if check {
				fail(invalidArgument, "Specify --check only once.")
			} else if updatePreview {
				fail(invalidArgument, "Cannot combine --check and --dry-run.")
			}
			check = true
		case command == updateCommand && arg == dryRunFlag:
			if updatePreview {
				fail(invalidArgument, "Specify --dry-run only once.")
			} else if check {
				fail(invalidArgument, "Cannot combine --check and --dry-run.")
			}
			updatePreview = true
		case (command == updateCommand || command == rollbackCommand) && arg == toVersionFlag:
			if versionTarget != "" {
				fail(invalidArgument, "Specify --to only once.")
			}
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				fail(invalidArgument, "Missing value for --to. Expected vX.Y.Z.")
				continue
			}
			i++
			versionTarget = args[i]
			if !validRequestedVersion(versionTarget) {
				fail(invalidArgument, "Invalid --to version: %q. Expected vX.Y.Z.", versionTarget)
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
		case command == guidesGroup:
			switch arg {
			case "list":
				command = listCommand
			case "show":
				command = showCommand
			default:
				fail(unknownCommand, "Unknown command: %q.", guidesGroup+" "+arg)
			}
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
		case (command == inspectCommand || command == installCommand || command == showCommand || command == auditCommand) && source == "":
			source = arg
		case command == helpCommand:
			switch {
			case topic == "" && (arg == officialInstallCommand || arg == updateCommand || arg == rollbackCommand || arg == recoverCommand || arg == initCommand || arg == skillsGroup || arg == guidesGroup || arg == auditCommand):
				if problem == nil {
					jsonArgumentError = &diagnostic{invalidArgument, fmt.Sprintf("Invalid argument: %q.", arg)}
				}
				topic = arg
			case topic == guidesGroup && (arg == "list" || arg == "show"):
				topic += " " + arg
			case topic == skillsGroup && (arg == inspectVerb || arg == installVerb):
				topic += " " + arg
			default:
				fail(invalidArgument, "Invalid argument: %q.", arg)
			}
		case command != "":
			fail(invalidArgument, "Invalid argument: %q.", arg)
		case arg == officialInstallCommand || arg == updateCommand || arg == rollbackCommand || arg == recoverCommand || arg == skillsGroup || arg == initCommand || arg == guidesGroup || arg == auditCommand:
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
	// Explicit topics and --verbose are human-only. Preserve the first v1 diagnostic
	// even when --format json follows other invalid arguments.
	if jsonMode && jsonArgumentError != nil {
		problem = jsonArgumentError
	}
	if verbose && helpCount > 0 {
		fail(invalidArgument, "Cannot combine --verbose with --help.")
	}
	if command == initCommand {
		if helpCount == 0 || project != (initOptions{}) {
			if message := project.missing(); message != "" {
				fail(invalidArgument, "%s", message)
			}
		}
		if helpCount > 0 && problem == nil {
			topic, command = initCommand, helpCommand
		}
		return
	}
	if command == "" {
		command = helpCommand
	}
	if command == updateCommand {
		if versionTarget != "" && check && !updatePreview {
			fail(invalidArgument, "--to requires update --dry-run.")
		}
		if yes && (check || updatePreview) {
			fail(invalidArgument, "Cannot combine --yes with --check or --dry-run.")
		}
	}
	if helpCount > 0 && problem == nil && source == "" && !seenTarget && !dryRun {
		if command != helpCommand {
			topic, command = commandTopic(command), helpCommand
		}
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
	case command == guidesGroup:
		fail(invalidArgument, "Specify guides list or guides show.")
	case command == showCommand && source == "":
		fail(invalidArgument, "Specify a guide.")
	case command == skillsGroup:
		fail(invalidArgument, "Specify skills inspect or skills install.")
	case (command == inspectCommand || command == installCommand) && source == "":
		fail(invalidArgument, "Specify a skill source.")
	case command == auditCommand && source == "":
		fail(invalidArgument, "Specify a project directory.")
	}
	// A supplied guide ID must be valid even when requesting help.
	if helpCount > 0 && problem == nil && command == showCommand {
		_, problem = queryGuides(command, source)
	}
	if helpCount > 0 && problem == nil {
		topic, command = commandTopic(command), helpCommand
	}
	return
}

func commandTopic(command string) string {
	switch command {
	case officialInstallCommand, updateCommand, rollbackCommand, recoverCommand, auditCommand:
		return command
	case guidesGroup:
		return guidesGroup
	case listCommand:
		return listName
	case showCommand:
		return showName
	case skillsGroup:
		return skillsGroup
	case inspectCommand:
		return inspectName
	case installCommand:
		return installName
	}
	return ""
}

const projectExample = `  skelefoo init ./example --profile go-cli --name Example \
    --id example --module example.com/example --dry-run
`
const inspectExample = "  skelefoo skills inspect ./example-skill\n"

func helpText(topic string) string {
	var out strings.Builder
	label := topic
	if label == "" {
		label = "Developer tools (offline by default)"
	}
	fmt.Fprintf(&out, "SkeleFoo %s  /  %s\n", version, label)
	row := func(name, description string) {
		fmt.Fprintf(&out, "  %-16s%s\n", name, description)
	}
	more := "  skelefoo help\n"
	switch topic {
	case "":
		out.WriteString("  skelefoo <command> [options]\n\nStart a Go CLI\n")
		row(initCommand, "Preview or generate a project.")
		out.WriteString("  Only init without --dry-run writes project files.\n  Generation requires macOS ARM64.\n")
		out.WriteString(projectExample)
		out.WriteString("\nInventory a project\n")
		row(auditCommand, auditInfo.Summary)
		out.WriteString("  skelefoo audit .\n")
		out.WriteString("\nReview a local skill\n")
		row(inspectName, "Check structure, not safety.")
		row(installName, "Preview only. Requires --dry-run.")
		out.WriteString(inspectExample)
		out.WriteString("\nRead engineering guides\n")
		row(listName, listInfo.Summary)
		row(showName, showInfo.Summary)
		out.WriteString("\nManage SkeleFoo\n")
		row(officialInstallCommand, officialInstallInfo.Summary)
		row(updateCommand, updateInfo.Summary)
		row(rollbackCommand, rollbackInfo.Summary)
		row(recoverCommand, recoverInfo.Summary)
		row("update --check", "Query stable releases on GitHub.")
		out.WriteString("  update --dry-run  Preview a possible update without changes.\n")
		out.WriteString("\nReference\n")
		for _, entry := range discovery.Commands {
			if entry.Usage == "" {
				row(entry.Name, entry.Summary)
			}
		}
		more = "  skelefoo help init\n  skelefoo help audit\n  skelefoo help skills\n  skelefoo help guides\n  skelefoo help update\n  skelefoo help install\n  skelefoo help rollback\n  skelefoo help recover\n  skelefoo help --format json\n"
	case auditCommand:
		fmt.Fprintf(&out, "  skelefoo %s [--format human|json]\n%s\n", auditInfo.Usage, auditInfo.Summary)
		out.WriteString("\nExamples\n  skelefoo audit .\n  skelefoo audit ./project --format json\n")
		out.WriteString("\nReports structural facts, not quality or compliance.\nUnknown facts can appear in a successful report.\n")
	case initCommand:
		out.WriteString("Preview or generate a standalone Go CLI.\n")
		writeUsage(&out, initInfo.Usage, nameFlag)
		out.WriteString("\nRequired\n")
		row("<destination>", "New path for generation.")
		for _, option := range initInfo.Options {
			if option.Name == dryRunFlag {
				out.WriteString("Optional\n")
			}
			row(option.Name, option.Description)
		}
		out.WriteString("\nPreview first\n")
		out.WriteString(projectExample)
		out.WriteString(`Without --dry-run, init creates the project.
Use macOS ARM64 and a local parent directory under
your exclusive control. Even an empty destination
may pass preview but fail generation.
`)
	case officialInstallCommand:
		fmt.Fprintf(&out, "  ./skelefoo %s [--format human|json]\n%s\n", officialInstallInfo.Usage, officialInstallInfo.Summary)
		out.WriteString(`
Verify the bootstrap before running it. Keep the original archive,
SHA256SUMS and SHA256SUMS.minisig beside the resolved executable.
Installs to ~/.local/bin/skelefoo and ~/.skele/foo/ without a download.
Requires a trusted macOS ARM64 release build with cgo.
`)
	case updateCommand:
		out.WriteString("  skelefoo update [--to vX.Y.Z] [--yes]\n  skelefoo update --check\n  skelefoo update --dry-run [--to vX.Y.Z]\n")
		out.WriteString(updateInfo.Summary)
		out.WriteString("\nApplying requires an authorized exact source and target.\nWithout --yes, decline by default. Check and preview never write.\n")
	case rollbackCommand:
		fmt.Fprintf(&out, "  skelefoo %s [--format human|json]\n%s\n", rollbackInfo.Usage, rollbackInfo.Summary)
		out.WriteString("Only the registered previous version is eligible.\nWithout --yes, decline by default. Use recover for a pending transition.\n")
	case recoverCommand:
		fmt.Fprintf(&out, "  skelefoo %s [--format human|json]\n%s\n", recoverInfo.Usage, recoverInfo.Summary)
		out.WriteString("Authorizes the pending transition found under lock, if any.\nUse a trusted release executable by path if the launcher is unavailable.\n")
	case guidesGroup, listName, showName:
		if topic != showName {
			fmt.Fprintf(&out, "  skelefoo %s\n%s\n", listInfo.Usage, listInfo.Summary)
		}
		if topic != listName {
			fmt.Fprintf(&out, "  skelefoo %s\n%s\n  skelefoo guides show documentation\n", showInfo.Usage, showInfo.Summary)
		}
		out.WriteString("Use an exact guide ID from guides list.\nReading offline does not adopt recommendations.\n")
		more = "  skelefoo help guides list\n  skelefoo help guides show\n"
	case skillsGroup, inspectName, installName:
		if topic == skillsGroup {
			out.WriteString("  skelefoo skills <command>\n")
			more = "  skelefoo help skills inspect\n  skelefoo help skills install\n"
		} else {
			for _, entry := range discovery.Commands {
				if entry.Name == topic {
					writeUsage(&out, entry.Usage, targetFlag)
				}
			}
			more = "  skelefoo help skills\n"
		}
		out.WriteString("Source: a local directory containing SKILL.md.\n")
		if topic != installName {
			out.WriteString("\nInspect without running the skill\n")
			out.WriteString(inspectExample)
			out.WriteString("Note: Structure only. Safety and compatibility\n      are not verified.\n")
		}
		if topic != inspectName {
			out.WriteString(`
Preview installation
  skelefoo skills install ./example-skill \
    --target ./skills --dry-run
Requires <source>, --target and --dry-run.
Target is the installation root. No files written.
`)
		}
	}
	out.WriteString("\nOptions\n")
	switch topic {
	case officialInstallCommand:
		for _, option := range officialInstallInfo.Options {
			row(option.Name, option.Description)
		}
	case updateCommand:
		for _, option := range updateInfo.Options {
			row(option.Name, option.Description)
		}
	case rollbackCommand:
		for _, option := range rollbackInfo.Options {
			row(option.Name, option.Description)
		}
	case recoverCommand:
		row(yesFlag, yesDescription)
	}
	row(helpFlag, "Show help without writing.")
	row(formatFlag, "human (default) or json. Specify once.")
	if topic != officialInstallCommand && topic != updateCommand && topic != rollbackCommand && topic != recoverCommand && topic != guidesGroup && topic != listName && topic != showName && topic != auditCommand {
		row(verboseFlag, "Human operations only; not with --help.")
	}
	if topic == "" {
		out.WriteString("Exit: 0 success  1 failure  2 conflict  3 usage error\n")
	}
	out.WriteString("\nLearn more\n")
	out.WriteString(more)
	out.WriteString("Docs: github.com/pablobernardo/skelefoo\n      docs/user/README.md\n")
	return out.String()
}

func writeUsage(out *strings.Builder, usage, breakBefore string) {
	fmt.Fprintf(out, "  skelefoo %s\n", strings.Replace(usage, " "+breakBefore, " \\\n    "+breakBefore, 1))
}

func isOperation(command string) bool {
	return command == initCommand || command == inspectCommand || command == installCommand
}

func humanDiagnostic(command string, problem *diagnostic) string {
	if problem.ID == initPartial {
		return "Partial: " + problem.Message + "\nWarning: Retained entries may be incomplete.\nNext: Inspect the reported path before retrying."
	}
	topic := commandTopic(command)
	if command == initCommand {
		topic = initCommand
	}
	if topic == "" {
		return problem.Message
	}
	help := "skelefoo help " + topic
	next := help
	switch problem.ID {
	case inspectFailed, previewFailed, initPreviewFailed, initGenerationFailed, auditFailed:
		next = "Check the path and permissions. See " + help + "."
	}
	return "Error: " + problem.Message + "\nNext: " + next
}

func run(ctx context.Context, args []string, check releaseCheck, find releaseFinder) int {
	command, topic, source, target, versionTarget, project, yes, jsonMode, verbose, updateCheck, updatePreview, problem := parse(args)
	var report skills.Report
	var inventory audit.Report
	var plan initResult
	var guides guideResult
	var update updateResult
	var preview updatePreviewResult
	var installed installResult
	exit := 0
	if problem != nil {
		exit = usageExit
	} else if command == updateCommand {
		if updatePreview {
			preview, problem = previewUpdate(ctx, check, find, versionTarget)
			if preview.inspectionError != nil {
				problem = &diagnostic{updateFailed, "Could not inspect the installation."}
			}
			if preview.Applicability == "blocked" {
				exit = conflictExit
			}
		} else if updateCheck {
			update, problem = checkUpdate(context.Background(), check)
		} else {
			installed, update, problem, exit = runOfficialUpdate(ctx, versionTarget, yes, jsonMode, check, find)
		}
		if (updateCheck || updatePreview) && problem != nil {
			exit = failureExit
		}
	} else if command == officialInstallCommand {
		installed, problem, exit = runOfficialInstall(yes, jsonMode)
	} else if command == rollbackCommand {
		installed, problem, exit = runOfficialRollback(ctx, versionTarget, yes, jsonMode)
	} else if command == recoverCommand {
		installed, problem, exit = runOfficialRecovery(ctx, yes, jsonMode)
	} else if command == auditCommand {
		var err error
		inventory, err = audit.Inspect(source)
		if err != nil {
			problem = &diagnostic{auditFailed, "Could not inspect the project directory."}
			exit = failureExit
		}
	} else if command == initCommand {
		plan, problem, exit = runInit(project)
	} else if command == listCommand || command == showCommand {
		guides, problem = queryGuides(command, source)
		if problem != nil {
			exit = usageExit
		}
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
			case officialInstallCommand, rollbackCommand, recoverCommand:
				output.Result = installed
			case updateCommand:
				if updatePreview {
					output.Result = preview
				} else if installed.attempted {
					output.Result = installed
				} else {
					output.Result = update
				}
			case versionCommand:
				output.Result = map[string]string{"version": version}
			case inspectCommand, installCommand:
				output.Result = report
			case auditCommand:
				output.Result = inventory
			case initCommand:
				output.Result = plan
			case listCommand, showCommand:
				output.Result = guides
			}
		}
		err = json.NewEncoder(os.Stdout).Encode(output)
	} else {
		switch {
		case problem != nil:
			_, err = fmt.Fprintln(os.Stderr, humanDiagnostic(command, problem))
		case command == versionCommand:
			_, err = fmt.Println(version)
		case command == helpCommand:
			_, err = fmt.Print(helpText(topic))
		case installed.attempted:
			_, err = fmt.Print(installed.text())
		case command == updateCommand && updatePreview:
			_, err = fmt.Print(preview.text())
		case command == updateCommand:
			_, err = fmt.Print(update.text("Installed"))
		case command == listCommand || command == showCommand:
			_, err = fmt.Print(guides.text())
		case command == auditCommand:
			_, err = fmt.Print(auditText(inventory))
		case command == initCommand:
			_, err = fmt.Print(initText(plan, verbose))
		default:
			_, err = fmt.Print(skillText(report, verbose))
		}
	}
	if err != nil {
		if len(plan.Created) != 0 {
			if problem != nil && jsonMode {
				fmt.Fprintln(os.Stderr, problem.Message)
			}
			fmt.Fprintf(os.Stderr, "Project initialization wrote entries at %q: %q. Could not report the result: %q. Inspect the destination before continuing.\n",
				plan.Destination, plan.Created, err.Error())
		} else if installed.attempted {
			if problem != nil && jsonMode {
				fmt.Fprintln(os.Stderr, problem.Message)
			}
			if command == officialInstallCommand {
				fmt.Fprintf(os.Stderr, "Could not report installation result. Inspect %q and %q before retrying.\n", installed.Home, installed.Launcher)
			} else {
				outcome := "Operation completed."
				if !installed.engineCompleted {
					outcome = "Operation reported a failure."
				}
				fmt.Fprintf(os.Stderr, "Could not report %s result. %s Observed state: %s. Inspect %q and %q before retrying.\n",
					command, outcome, installed.observed, installed.Home, installed.Launcher)
			}
		} else if !jsonMode && problem == nil && isOperation(command) {
			fmt.Fprintln(os.Stderr, "Error: Could not write output.\nNext: Check the output destination.")
		}
		return failureExit
	}
	return exit
}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], skeleupdate.Check, skeleupdate.FindUpdate))
}
