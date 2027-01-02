# Use SkeleFoo

These examples use [v0.5.0](../odd/FOO-REL-006.md). Run `skelefoo version` to check your binary.

This guide uses the [installed CLI](../../README.md#installation) on an Apple silicon Mac.
No Go toolchain is needed to generate files. To work on SkeleFoo itself, see [development](../developer/README.md).

Start in a fresh private directory on a local volume. Use a physical path without symbolic links or `..`.
The examples use relative paths from that directory. Stop if a command fails unexpectedly.

## Install an authenticated release

**Not available in the published v0.5.0 binary.** This checkout pins the
official Minisign identity, but the workflow below requires a later,
authenticated stable release with matching signed materials. A development
build cannot enroll a release. You do not need Go, a repository checkout, or
SkeleHub to install an eligible release.

1. Download the matching `skelefoo_vX.Y.Z_darwin_arm64.tar.gz`, `SHA256SUMS`,
   and `SHA256SUMS.minisig` into a fresh private directory. Before running any
   extracted executable, verify the manifest against the public key obtained
   through an independently trusted channel. Check the trusted comment is
   `skeleupdate-v1 github.com/pablobernardo/skelefoo skelefoo vX.Y.Z` with the
   exact tag, and check the archive against the signed digest. Stop if any
   check fails or macOS reports a security warning.
2. Inspect and extract the archive in that same directory. Leave all three
   original materials next to the extracted executable itself. A symlink used
   to run it does not change where SkeleFoo looks: it uses the resolved
   executable's directory, never your working directory or a fallback. The
   three original inputs must be regular files, not symlinks.
3. Run `./skelefoo install` offline. Read the two destination paths and answer
   `y` or `yes` to authorize; Enter or any other answer cancels. For automation
   use `./skelefoo install --yes --format json`, only after the same checks.
   JSON and nonterminal execution require `--yes`; selecting JSON is not consent.
4. Check `~/.local/bin/skelefoo version` from a different directory. It must
   report the exact release you selected. Ordinary portable commands do not
   install anything; the installed launcher no longer needs the download folder.

The initial verification establishes trust in the **bootstrap you execute**.
During installation SkeleUpdate independently authenticates the **original
archive** for that exact product and tag against the embedded key. It neither
fetches a second copy nor selects a newer release. Extracted files do not stand
in for the archive.

Use a native macOS ARM64 build with cgo and a normal account, not `sudo`. `HOME`
must be a clean physical absolute path. Keep it and the distribution directory
trusted and stable, and do not move or replace parents during the operation.
The installation uses one writable local APFS volume with ownership enabled.
Installation parents must be user-owned, not writable by group or others, and
free of extended ACLs. Once authorized, `install` can create missing parent
directories above `~/.skele/foo/` and `~/.local/bin/skelefoo`. It refuses an
existing managed, historical or occupied destination instead of adopting or
replacing it. Use the external package manager for an externally managed copy.
The command does not change `skelefoo-dev` or edit shell settings.

### Recover an interrupted transition

If the installation needs recovery, preserve both paths and wait for any active
installation process to finish. Run `skelefoo recover`, or invoke `recover`
by absolute path from a separately verified release executable with the same
pinned identity if the launcher is missing. Recovery works offline using
retained signed evidence; the original download files are not needed.
It replaces the unreleased `install --recover` form, which is not an alias.

Confirm explicitly (Enter declines), or pass `--yes` for automation. This
consent authorizes reconciling **whatever pending transition the engine finds
when it acquires the lock**, not a snapshot of an earlier observation. If a
concurrent operation already finished and the installation verifies, recovery
can succeed without making changes. Recovery does not start another update,
installation or rollback.

If an operation or its output fails, inspect the reported paths and observed
state before retrying. An error can follow a visible change. An unsuccessful
first install may leave empty parent directories. Do not edit administrative
records or delete existing paths to force a retry.

### Installation output and exit status

JSON v1 uses `command: "install"` or `command: "recover"` as invoked.
Success (`ok: true`, exit 0) has `result.status` (`installed` or `recovered`),
`result.version` (observed confirmed tag), `result.launcher`, and
`result.home` (the managed root). `recovered` includes the verified no-op.
Failures have `ok: false` and an `error` with `id` and `message`. Human
diagnostics go to stderr; JSON uses stdout and never prompts.

| Exit | Meaning |
| --- | --- |
| 1 | Operation, inspection after an attempt, or reporting failed. Check the observed state before retrying. |
| 2 | Refused: consent, build capability, pinned trust, local inputs or the destination state did not permit the requested operation. |
| 3 | Invalid command arguments. |

## Inventory an existing project

**Since v0.5.0.** From a project directory, run `skelefoo audit .`,
or give the path to another local project:

```sh
skelefoo audit ./project
skelefoo audit . --format json
skelefoo help audit
```

The report looks for the Go module name and declared version, plus recognizable
project and engineering docs, governance and agent instructions, licenses and
notices, and signs of builds, tests, CI and distribution. The same structural
checks are useful outside Go. Inspection is bounded, local and read-only; it
does not execute project code, contact the network or follow links outside the
inspection scope. A test file does not show that tests ran, a license does not
establish compliance, and a CI configuration does not show that CI passed.

Use `.` or a physical directory path without `..` or symbolic links. Only the
root `go.mod` is read (64 KiB maximum). Other checks use entry names and types:

- Root: `README.md`, `GOVERNANCE.md`, `AGENTS.md`, `LICENSE`, `LICENSE-TEMPLATES`,
  `NOTICE`, `THIRD_PARTY_NOTICES`, `Makefile`, `package.json`, `pyproject.toml`,
  `.gitlab-ci.yml`, `.goreleaser.yml` or `.goreleaser.yaml`, `dist/` and `tests/`.
- Documentation: `docs/README.md` and `docs/engineering/`.
- GitHub Actions: a visible YAML file directly in `.github/workflows/`.
- Go test indicators: `*_test.go` at the root, in `cmd/` or `internal/`, or one
  package level below those directories. Hidden and underscore-prefixed names,
  `vendor/` and `testdata/` are excluded from this search.

Listings are limited to 128 entries per directory and 16 package directories
per scope. An over-limit search returns `unknown`, not a sample. Evidence paths
for searches identify the scope, not individual files. Use a stable local tree:
the inventory is not an atomic snapshot.

JSON v1 returns `command: "audit"` and `result.facts`, in deterministic order.
Each fact has a stable `id`, a project-relative `path`, and a `status`:
`present` for observed evidence, `absent` for confirmed absence of `go.mod`,
or `unknown` when a check could not establish a result. An optional `value`
holds an observed value or a brief reason. An omitted fact does not prove
absence. Review paths and values before sharing a report.

A completed inventory, including one with `unknown` facts, exits 0. An unusable
root exits 1 (`audit.inspect-failed`); invalid arguments exit 3. Human reports
go to stdout and human diagnostics to stderr. JSON results and diagnostics go
to stdout as one v1 object.

## Plan your first project

```sh
skelefoo init ./example --profile go-cli --name Example \
  --id example --module example.com/example --dry-run
```

- `./example` is the project directory itself. The only profile, `go-cli`, creates a standalone Go starter.
- `--name` sets the display name. The executable name uses lowercase and replaces spaces with hyphens.
- `--id` starts with a lowercase ASCII letter and uses lowercase ASCII letters and digits only. It sets the task prefix (`EXAMPLE`).
- `--module` sets the Go module path. Use a lowercase dotted host followed by a project path. No host is contacted.

Look for `skelefoo/go-cli@1` and review the listed paths. Add `--verbose` to see planned SHA-256 digests.
A preview neither reserves the destination nor tests write access. Even an empty directory can pass preview but block generation.

The starter includes a Go module, a command with tests, and project documentation.
The development build adds an eleventh file to the ten in v0.5.0: `.gitattributes` keeps
`*.go`, `go.mod` and `go.sum` on LF during Git checkout. Existing projects are not updated.
For automation, use `--format json` and read the plan from the CLI version you will run rather than assuming a fixed file count.

## Generate the project

**Create the project (macOS ARM64 only).** Use a nonexistent destination under an existing writable parent.
Prevent concurrent changes to the parent chain and the entire workspace, including staging, until completion.
Only run this if you want to write the files:

```sh
skelefoo init ./example --profile go-cli --name Example \
  --id example --module example.com/example
```

After `Generated: Project created.` appears, open `example/README.md` for the starter's own instructions. It doesn't depend on SkeleFoo.

## Understand destination conflicts

| Destination before the command | Preview | Generation |
| --- | --- | --- |
| Missing under a suitable parent | Plan, exit 0 | Creates the project, exit 0 |
| Existing empty directory | Plan, exit 0 | Error, exit 1 |
| The project you just generated | Conflict, exit 2 | Conflict, exit 2; no overwrite |

Try a read-only check after generation:

```sh
skelefoo init ./example --profile go-cli --name Example \
  --id example --module example.com/example --dry-run --format json
```

Expect exit 2, not a second project. The preview completed (`ok: true`) but the destination is occupied.
Choose a new path rather than deleting an existing directory to make the command succeed.

## Inspect a local skill

Use one directory containing `SKILL.md`, not a collection. If you don't have one, these shell commands **create a sample** in your working directory:

```sh
mkdir example-skill &&
  printf '%s\n' '---' 'name: example-skill' 'description: A local example.' '---' 'Explain the example.' > example-skill/SKILL.md
```

Run the inspection on the directory, not the Markdown file:

```sh
skelefoo skills inspect ./example-skill
```

Expect the name `example-skill`, the description, a file list and a warning.
Inspection checks structure, not safety or compatibility.

## Preview a skill installation

```sh
skelefoo skills install ./example-skill --target ./my-skills --dry-run --format json
```

The target is a **root**: the preview proposes `./my-skills/example-skill` but writes nothing.
`skills install` requires `--dry-run`; actual installation is unavailable.

Look under `result` for the destination and planned operations. No installation root is created.

### Optional SkeleFoo guidance

Read [skelefoo-guidance v0.1.0](../../skills/skelefoo-guidance/SKILL.md) directly or
ask an agent to consult a specific guide for an unresolved engineering question.
The skill, executable and Knowledge snapshot are versioned independently.
The skill is not bundled or installed by the CLI. From a trusted checkout:

```sh
skelefoo skills inspect ./skills/skelefoo-guidance
skelefoo skills install ./skills/skelefoo-guidance --target ./my-skills --dry-run
```

The target is illustrative. For manual installation, first confirm your agent
supports this SKILL.md format and identify its documented skills directory.
Review the file and preview with that directory as the target. Stop on conflicts.
Copy the entire `skelefoo-guidance` directory there without replacing an existing
copy. Follow the agent's reload instructions and verify discovery. Use only a
verified CLI and check `skelefoo guides list` for available IDs.

## Automation and troubleshooting

Human output is the default. Try `skelefoo help --format json` for discovery.
With `--format json`, read one v1 object from stdout, including usage diagnostics. Check the exit code as well as `ok`.

| Exit | Meaning | Next step |
| --- | --- | --- |
| 0 | Success | Check whether you requested a preview or a write. |
| 1 | Input, operation (including a failed update check) or output failure | Discard incomplete output. Check paths and permissions. Inspect any reported partial directory before retrying. |
| 2 | Conflict | Review reported blockers before proceeding. A completed preview can have `ok: true`. |
| 3 | Incorrect usage | Compare required arguments with `skelefoo --help`, not `skelefoo help init`. |

If a temporary path is rejected because an ancestor is a symbolic link, check `pwd -P` and work from the trusted physical directory.

For a usage error such as a missing required option, correct the command before retrying.
Use `skelefoo --help` for global help or `skelefoo help init` for project help.

### Check for updates

Available since v0.3.0. Run:

```sh
skelefoo help update
skelefoo update --check
skelefoo update --check --format json
```

SkeleFoo is offline by default. Explicit update requests on versioned builds
can query public GitHub release metadata. Check mode never downloads release
assets, authenticates them or changes the installation. Help and usage errors
never query GitHub.

Read `result.status` in JSON v1. All four outcomes exit 0:

- `not_comparable`: a local `dev` build skipped the network.
- `up_to_date`: the installed version matches the highest stable release.
- `ahead`: the installed version is newer than the highest stable release.
- `update_available`: a newer stable release lists the exact uploaded archive for
  your platform. Its name is in `asset_name`.

Results include `current_version` and `channel` (`stable`). Completed remote checks
also include `latest_version` and `release_url`. A timeout, rate limit, missing or
ambiguous upgrade archive or other failed query returns `update.check-failed`
(exit 1), **not** an up-to-date result. Check connectivity or the release listing
before trying again.

### Preview an update

Since v0.4.0, choose `--dry-run` instead of `--check` to see whether a newer
release could apply to this installation:

```sh
skelefoo update --dry-run
skelefoo update --dry-run --format json
```

A preview downloads no artifacts, creates no directories, changes no links and
stores no update state. A `dev` build skips both the remote query and installation
inspection. The two update modes cannot be combined.

`--check` still reports the highest stable release. The preview instead selects
the highest newer stable release with the exact uploaded archive for this
platform. If the newest release conclusively lacks that archive, a lower,
still-newer release may be selected. For that preview, `Latest` and
`latest_version` refer to the selected candidate, not necessarily the newest
stable release. If discovery conclusively finds no candidate, the preview
still uses the existing check results to distinguish up-to-date, ahead, or a
missing archive. This reporting step cannot select a target. Incomplete
discovery fails rather than trying another candidate. Each lookup has its own
ten-second limit, so a preview that needs both lookups can spend about twenty
seconds querying release metadata.

This checkout also supports an exact newer target:

```sh
skelefoo update --dry-run --to vX.Y.Z
```

Replace `vX.Y.Z` with a stable tag such as `v1.2.3`. Reinstalling the running
version and downgrading are rejected, even if the requested version is retained.
For a remote target, the published engine only returns the highest eligible
tag; it cannot look up an arbitrary exact tag read-only. If it returns a
different tag or finds no candidate, the preview still evaluates the requested
target, but shows its availability as unverified. It makes no claim that the
release exists and never substitutes another tag. Discovery errors still fail
the request.

| Installation | What the preview reports |
| --- | --- |
| `managed` | Recognized versioned layout on macOS or Linux. Check management status separately; recognition is not authorization. |
| `portable` | A standalone or unknown executable. No adoption or update plan. |
| `external` | Positive evidence of an external installation (currently a Homebrew Cellar executable path with a regular installation receipt). Use the external manager; this preview does not authenticate it. |
| `development` | No comparison or plan for `dev`. |
| `inconsistent` | The versioned layout is incomplete, cannot be verified or disagrees with the running version. Always a conflict. |

The preview distinguishes three management states:

- **Legacy** (`legacy`): the launcher points directly to a verified version
  directory. A newer release needs a one-time migration (`migration_required`).
  Keep the existing installation. This preview does not migrate it.
- **Registered** (`registered`): the launcher uses the registered current link.
  The running version, active executable, legal files, ownership and modes must
  also pass local checks. A mismatch blocks the plan even with a valid record.
- **Recovery required** (`recovery_required`): preserve the installation.
  The last confirmed version may differ from the effective executable.
  No update is proposed, even if the running build is up to date.

Only a registered, matching installation with a compatible registration
and a macOS ARM64 build with cgo can yield a **conditional** plan. A remote
update needs a vacant destination; it does not need a previous version.
On supported builds an older read-only registration blocks the plan with
`incompatible_registration`. Other builds report `unsupported_build`.

If a newer target matches the exact retained tag, the preview describes
reactivation via the engine's reversible `Rollback` operation rather than
downloading that release again. An explicit matching `--to` stays offline;
without `--to`, discovery first selects the target. Reactivation would swap
the active and retained versions. A stale running identity, incompatible
registration or pending transition still blocks the plan. Inspection does not
verify either release, establish eligibility to write or authorize activation.

JSON v1 retains `current_version` (running build), `installation`, `applicability`
(`not_applicable`, `blocked` or `conditional`), `actions`, `blockers` and
`pending_checks`. Optional `management_status` describes the layout's
registration, not the running binary's identity. `active_version` describes
the observed active layout. Pending transitions report `confirmed_version`
instead when known. `previous_version` is the recorded previous tag, not
a guarantee of recoverability. Only explicit `--to` previews include
`requested_version`. An unverified target reports `status: "target_unverified"`,
omits remote release fields and includes `release_availability` in the pending
checks if the plan is conditional.

A retained target reports `status: "retained_target"`. Implicit selection
keeps the discovered release metadata; explicit offline selection does not
add remote release fields. The conditional plan uses `reactivate_retained_version`
and `retain_former_active_version`; both releases would still require
authenticity and integrity checks.

Only conditional plans list actions and pending checks. Blocked previews
exit 2 with `ok: true`, including inconsistent layouts and occupied destinations
(even dangling links). Other completed previews exit 0, including an unverified
target if local checks allow a conditional plan. Discovery or registration
inspection errors and non-newer exact targets exit 1 (`update.check-failed`);
usage errors exit 3.

### Apply an update

These forms are implemented in this checkout, not the published v0.5.0 binary.
They require a trusted native macOS ARM64 release build with cgo, the
embedded official public identity, and a compatible registered installation
running its active release.

```sh
skelefoo update
skelefoo update --to vX.Y.Z
skelefoo update --to vX.Y.Z --yes --format json
```

Without `--to`, `FindUpdate` selects the highest newer stable release with the
matching archive. With `--to`, only that exact newer tag is eligible:
application authenticates it or fails, even if preview could not confirm
availability. Equal and older tags are rejected, including retained tags.
An eligible exact retained target is reactivated offline instead of downloaded.
A successful transition retains the formerly active release. Use
[`rollback`](#roll-back-to-the-retained-release) to reactivate that release
regardless of version order.

The terminal prompt names both versions and defaults to no. Without a terminal
or with JSON, `--yes` is required; JSON alone is not consent. The engine verifies
the authorized pair under its lock. If the active version differs, the CLI
does not reuse consent, reselect a release or retry the operation. Tag equality
does not detect an intervening change back to the same tag. If recovery is
needed, run [`recover` separately](#recover-an-interrupted-transition).

On success, JSON v1 uses `command: "update"` and reports `status: "updated"` or
`"reactivated"` with the observed `version`, `previous_version`, `home` and
`launcher`. If default discovery finds no eligible target and the release
check confirms `up_to_date` or `ahead`, the command returns that read-only
release report without attempting activation. Refusals exit 2, including
`update.active-changed` for a stale source. Operation or output failure exits
1; an output failure does not undo a change. Check the observed state before
retrying.

### Roll back to the retained release

Use the active executable of a compatible registered installation. Rollback
has the same release build and pinned identity requirements as
[update](#apply-an-update), and is not in the published v0.5.0 binary.

```sh
skelefoo rollback
skelefoo rollback --to vX.Y.Z
skelefoo rollback --to vX.Y.Z --yes --format json
```

By default, rollback selects the registered previous version. Use `--to` to
require that exact tag; no other destination is eligible. Rollback reauthenticates
both releases under the engine's lock, without discovery or downloads. It
does not adopt historical or externally managed installations. On success
the releases swap roles; switching back requires fresh authorization.

The prompt names the retained and active versions and defaults to no.
Use `--yes` with JSON or without a terminal; selecting JSON alone does not
authorize changes. If the confirmed pair no longer matches, the CLI does
not choose another pair or retry. A tag pair does not detect intervening
changes back to that same pair. If a transition is pending, preserve the
installation and run [`recover` separately](#recover-an-interrupted-transition).

JSON v1 uses `command: "rollback"` and on success reports
`status: "reactivated"` with the observed `version`, `previous_version`,
`home` and `launcher`. Refusals exit 2 with
`rollback.authorization-required` or `rollback.blocked`, including a stale
pair or unavailable target. An operation error reports `rollback.failed`
and exits 1. After an operation or output failure, check the observed state
before retrying: failure does not guarantee that the active version stayed
unchanged.

### Read engineering guides offline

With `skelefoo` on your PATH, run these from any directory:

```sh
skelefoo guides list
skelefoo guides show documentation
skelefoo guides list --format json
skelefoo guides show cli-experience --format json
```

Choose an exact ID from the list. SkeleFoo v0.4.0 includes Knowledge `0.2.0`.
SkeleFoo v0.5.0 includes Knowledge `0.3.0` with `cli-experience`, `development-workflow`,
`documentation`, `filesystem-layout`, `intelligent-tooling`, `release-channels`, `release-engineering`
and `verification-and-evidence`. Compared with `0.2.0`, only the text of `verification-and-evidence`
changed. The earlier `0.1.0` snapshot contains the first six.

The list shows editorial status and a summary in ID order. The workflow moved from `proposed-pilot`
(experimental) in `0.1.0` to `recommended` (voluntary practice) in `0.2.0`. The other guides are
`proposed`. Treat status as descriptive text, not an adoption decision. Reading a guide does not change your project.
No checkout, network, configuration or AI provider is required. Relative links are optional references
in the source repository; the CLI neither follows them nor loads additional guides.

`show` prints the original Markdown. Unknown IDs, paths and missing or extra arguments are usage errors (exit 3).
For automation, JSON v1 uses `command: "guides.list"` with `result.guides` (id, title, summary, status)
or `command: "guides.show"` with `result.guide` (the same fields plus the full Markdown in `content`).
Both return `result.knowledge_version`, independent of the executable version and JSON API version.

**Snapshot policy:** Before publishing, compare the ordered catalog and every guide's exact content with
any previously published snapshot of that knowledge version. Never reuse a published version if an ID,
metadata, selection or Markdown byte changes. Assign a new knowledge version and update the CLI fixtures
instead. Executable-only changes may reuse an identical snapshot.

### Contextual help

Both forms show the same human help without running the operation:

| Task | Topic | Flag |
| --- | --- | --- |
| Start a Go CLI | `skelefoo help init` | `skelefoo init --help` |
| Inventory a project | `skelefoo help audit` | `skelefoo audit --help` |
| Explore guides | `skelefoo help guides` | `skelefoo guides --help` |
| List guides | `skelefoo help guides list` | `skelefoo guides list --help` |
| Read a guide | `skelefoo help guides show` | `skelefoo guides show --help` |
| Explore skills | `skelefoo help skills` | `skelefoo skills --help` |
| Inspect a skill | `skelefoo help skills inspect` | `skelefoo skills inspect --help` |
| Preview skill installation | `skelefoo help skills install` | `skelefoo skills install --help` |
| Install the official CLI | `skelefoo help install` | `skelefoo install --help` |
| Manage updates | `skelefoo help update` | `skelefoo update --help` |
| Roll back the official CLI | `skelefoo help rollback` | `skelefoo rollback --help` |
| Recover the official CLI | `skelefoo help recover` | `skelefoo recover --help` |

In human mode these topics now exit 0 instead of 3 after `help`. Invalid arguments still produce usage errors even with `--help`.
JSON v1 still rejects explicit topics (`help init --format json`, exit 3). `init --help --format json` returns the global catalog.
For automation, `skelefoo help --format json` returns the full v1 catalog, not a filtered view.

### Operational output

Human reports have changed since v0.1.0. Default shows the outcome, affected paths, conflicts and next steps.
Use `--verbose` once after `init`, `skills inspect` or `skills install` for technical details:

```sh
skelefoo init ./example --profile go-cli --name Example \
  --id example --module example.com/example --dry-run --verbose
skelefoo skills inspect ./example-skill --verbose
skelefoo skills install ./example-skill --target ./my-skills --dry-run --verbose
```

Project digests describe **planned bytes**, not a read-back verification of written files.
Verbose adds detail, not a safety check or a dry run. Choose it before generation; do not repeat a write to recover a missing report.
Skill reports keep files and conflicts visible by default; verbose includes technical metadata.

Human labels, field order and diagnostics are not compatible with scripts parsing the previous text.
Use `--format json` **without** `--verbose` for automation. JSON v1 still treats the flag as an invalid argument (exit 3).
Do not combine `--verbose` with `--help`: this is a usage error (exit 3), not an operation.
Human `init` and `skills` usage errors go to stderr with a help command. Conflicts are reports on stdout (exit 2).
After a partial operation or a failed output write, inspect any reported paths before retrying.
A retained entry may be incomplete, and a failed report does not mean generation failed.

[Documentation index](../README.md)
