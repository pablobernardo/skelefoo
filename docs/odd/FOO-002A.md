# FOO-002A — Local skill inspection and installation preview

**Implemented (unreleased).** Inspect one local skill or plan its placement. No command in this increment installs a skill. See the [CLI examples](../../README.md#inspect-a-local-skill).

## Inputs and trust boundary

The [Agent Skills specification](https://agentskills.io/specification) defines a directory with a `SKILL.md` file, YAML frontmatter and a Markdown body. The required `name` matches the directory and the `description` explains when to use the skill. No Skele metadata is required.

- Treat `compatibility` as a declaration, not a verified prerequisite. Show optional license, string metadata and experimental `allowed-tools` without granting permissions.
- List relative files, scripts and resources. A filename does not establish a runtime requirement. Do not infer dependencies, run code, interpret the body as instructions or fetch references.
- The consuming agent decides where it discovers skills. SkeleFoo does not search profiles, select an agent or certify safety or compatibility.

### SkeleFoo's local subset

Pass the skill directory itself. A missing root `SKILL.md` does not trigger a repository search. Nested manifests or case variants are ambiguous. Use a single YAML mapping between `---` lines (at most 1 MiB including delimiters). Use lowercase ASCII letters, digits and single internal hyphens for the name (1–64 characters). Provide a nonblank description (up to 1,024 characters) and, when present, compatibility text (1–500 characters). Quote numeric or boolean-looking metadata keys and values to keep them strings. Duplicate keys, aliases, merge keys, custom tags and unknown top-level fields are unsupported.

Use ordinary local paths, absolute or relative to the working directory. Paths and file names must be valid UTF-8 so JSON preserves them exactly. Avoid parent traversal (`..`), remote paths and symlink aliases, including linked ancestors. Use the physical path on systems with linked temporary directories. Only regular files and directories are supported; links and special entries are rejected. Keep the source and proposed destination disjoint. The report lists files, not empty directories. Files under `scripts/` are classified by location; other files besides the manifest are resources.

## Preview contract

`--target` is the installation root, not the final skill directory. The proposed destination is the root joined with the validated name. Both `--target` and `--dry-run` are mandatory for `skills install`. A missing root on disk is not an instruction to create it. Never merge with or overwrite an occupied destination.

Use `--format json` for the [v1 envelope](FOO-001.md). A completed inspection or clear preview exits 0. A completed preview with conflicts exits 2 with `ok: true`; inspect the result rather than treating it as permission to install. An existing regular file or directory at the destination yields a conflict and no planned operations. Invalid local inputs or I/O failures exit 1 (error IDs `skills.inspect-failed` and `skills.preview-failed`). Incorrect command usage exits 3.

The [read-only rules](../engineering/filesystem-layout.md#read-only-guarantees-and-evidence) apply to success and failure. Neither operation needs a product home, persistent inventory or configuration. Use stable local directories. The checks do not isolate concurrent changes or detect remote mounts behind local paths. A plan is not authorization or a guarantee of later write access.

## Implementation and verification

The Go standard library does not parse YAML. The pinned `go.yaml.in/yaml/v4` module handles YAML syntax and typing, including multiline and quoted values, instead of a custom parser. The project identifies v4 as its active stable line. Retain applicable Apache-2.0 and MIT notices when distributing binaries.

Use synthetic local fixtures and run the [CLI checks](FOO-001.md#verification). Compare human and JSON results, check the exit code and both output streams, and verify that the source, target, working directory and user storage remain unchanged.
