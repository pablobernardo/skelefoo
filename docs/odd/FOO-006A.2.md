# FOO-006A.2 — Safe project generation

**Candidate.** `init` now writes a standalone Go CLI unless you pass `--dry-run`. This replaces the earlier refusal to run without that flag. Skill installation remains preview-only.

## Generate a project

Use a stable, local working directory you control. First run the [preview example](../../README.md#preview-or-generate-a-new-go-cli). Check the destination, file list and hashes. To create that project, run:

```sh
./skelefoo init ./example --profile go-cli --name Example --id example --module example.com/example
```

Add `--format json` for the [v1 envelope](FOO-001.md). The [identity rules and ten starter files](FOO-006A.1.md) are the same in both modes. SkeleFoo does not initialize Git, run hooks, build the starter, install tools or contact the module host.

## Interpret the result

- **0:** unchanged preview (no `mode` or `status`), or `mode: generate` with `status: generated`. `created` lists new entries, including directories (`.` denotes the project root). Compare the ordered `files` entries by relative path and SHA-256. A digest covers the exact bytes, not timestamps or permissions.
- **2:** `conflicts` in either mode; generation also returns `status: conflict` (`ok: true`). A regular file or a nonempty directory, including one containing only `.git`, is not a place to merge a starter. Choose a different destination.
- **1:** `init.preview-failed` or `init.generation-failed` before creation. `init.partial` reports the paths created so far, not a guarantee of complete files. Inspect them before continuing. If stdout fails after writes, even a completed generation can exit 1. In this case a diagnostic goes to stderr even in JSON mode. Discard incomplete output and check the destination instead of retrying blindly.
- **3:** command usage error. There is no `--force`.

## Operator requirements

Generate only on macOS ARM64, on a trusted local volume supporting exclusive rename. Choose a nonexistent destination under an existing writable parent. All ancestors must be searchable and readable: generation opens each directory without following links. A search-only ancestor can allow preview but block generation.

You must have exclusive control of the workspace for the full operation. Prevent concurrent changes to the relevant parent directories, destination, temporary sibling and all its descendants, including moves or replacement by processes running as your user. If you cannot ensure this, use `--dry-run` only. The CLI does not enforce exclusive ownership or isolate other processes.

## What the writer checks

Each execution renders once. A previous preview is neither a lock nor authority to write. Generation checks the destination again and writes the current plan's bytes without rendering again.

- **Missing destination:** write exclusively in a private, randomly named `.skelefoo-*` sibling. Verify before publishing with `renameatx_np(RENAME_EXCL)`. No fallback replaces existing entries.
- **Existing empty directory:** preview remains available. Generation refuses it (exit 1) without adding files.

The writer uses descriptor-relative operations from `golang.org/x/sys/unix`. It opens directory components without following links and verifies the inventory, file identities and bytes against the plan. Other targets, including Linux, Windows and Intel macOS, support preview only. SkeleFoo requires Go 1.24 for the maintained binding without CGO; the starter still targets Go 1.22. Preview is not a writeability check: it can describe a destination even if a parent is missing.

Filesystem classification is not network isolation: opening a mount point can itself involve the OS, and a layered volume can hide remote storage. Use trusted local storage. Directory creation requests `0700` (owner read, write and search) for the staging root and every subdirectory. Publication retains those modes. File creation requests `0644` inside the private tree. The writer never widens permissions to defeat a restrictive umask. Use a parent whose inherited access policies allow private directories; mode bits alone do not audit ACLs. Shared projects are outside this scope.

This is not an atomic transaction. A failure or interruption before publication may leave a private staging directory. `init.partial` names the retained location. Nothing is written into the final directory after publication. The generator does not delete entries on failure: it cannot prove continuing ownership from a path alone. Inspect retained entries before deciding how to recover. Verification describes the observed result, not durability across crashes.

## Boundaries identified in review

The previous candidate (`30725e3`, rejected review `review-14da34f5d5727711`) exposed three concurrency limits. These remain possible if workspace exclusivity is violated:

- R1-001, R3-002, R4-001: creation and opening are separate. A substituted empty directory could become the baseline for identity checks.
- R1-002: an open descriptor follows a moved directory. Subsequent writes could land elsewhere and the reported recovery path could be stale.
- REG-001: exclusive rename prevents destination replacement but cannot bind the source name to a verified descriptor. A substituted source could be published before the final check detects it.

REG-002 through REG-005 concern intentional limits: no Linux writes, no existing empty targets, Go 1.24 for SkeleFoo and private directories. R3-003 concerns ancestor access; R3-004 concerns failure after file creation. The preview format fix (R3-001) remains in place.

## Verification

Run `GOTOOLCHAIN=local GOPROXY=off go test ./...`. Use disposable local directories for generation checks. Compare each actual file to the preview, test both destination cases, and confirm rejection preserves existing files. Build, test and run the starter only in an isolated workspace with an explicit output path.
