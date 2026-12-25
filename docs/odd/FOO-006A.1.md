# FOO-006A.1 — Deterministic project initialization preview

**Implemented (unreleased).** SkeleQuill is the first planned consumer. SkeleBoard illustrates a second identity, not a second profile. Neither is required to run [the example](../../README.md#preview-or-generate-a-new-go-cli).

## Inputs and identity

`init <destination> --profile go-cli --name <display> --id <product> --module <path> --dry-run`

All inputs are explicit. The destination names the project directory, not its parent. The module path is supplied independently; it is not a request to contact a host or initialize Git. Neither the directory nor the module determines the executable or task prefix.

- Name: 1–128 ASCII letters, digits and spaces, with one space between words. Lowercase the name and replace spaces with hyphens for the executable. The limit leaves room for Go test and executable suffixes. Reserved device names, `cmd`, `docs`, `vendor` and `testdata` are not supported.
- ID: a lowercase ASCII letter followed by up to 247 lowercase ASCII letters or digits. Uppercase it for the ODD prefix. No brand-specific prefix is stripped.
- Module: use a lowercase dotted DNS host and one or more slash-separated components made from ASCII letters, digits, underscores, hyphens and internal dots. Use a valid major suffix such as `/v2`, not `/v1`. This conservative subset excludes `gopkg.in` and device names.

| Display name | Product ID | Executable | First task |
| --- | --- | --- | --- |
| SkeleQuill | quill | skelequill | QUILL-000 |
| SkeleBoard | board | skeleboard | BOARD-000 |

## What a preview means

The built-in `skelefoo/go-cli@1` template produces an in-memory plan. Human output and `--format json` report the same identities, destination, conflicts and sorted relative file paths. Each SHA-256 digest covers the exact rendered bytes, not a template or a future re-render. Compare the file list for identical inputs across different working directories; the absolute destination can differ.

- Root: `AGENTS.md`, `GOVERNANCE.md`, `README.md`, `.gitignore` and `go.mod`.
- Starter: `cmd/<executable>/main.go` and `main_test.go`, independent of SkeleFoo.
- Design and tasks: `docs/design.md`, `docs/odd/README.md` and `docs/odd/<PREFIX>-000.md`. A short synthesis of principles avoids a second philosophy document. No invented architectural decisions or prior approvals.

A missing or empty local directory is clear (exit 0). A regular file or nonempty directory at the destination is a completed preview with conflicts (exit 2, `ok: true`), not permission to merge. Use stable local paths without links or parent traversal. Local path checks cannot detect remote mounts or prevent concurrent changes.

The [v1 CLI contract](FOO-001.md) applies. Invalid project data or filesystem errors exit 1 (`init.preview-failed`). Missing required inputs exit 3. Preview does not create directories, invoke Git or run generated code. **Without `--dry-run`, `init` now requests [generation](FOO-006A.2.md).**

## Evidence and boundary

Run `GOTOOLCHAIN=local GOPROXY=off go test ./...`. Use isolated tests to materialize the plan and verify the starter. Compare repeated previews and check the filesystem before and after both successful and rejected commands.
