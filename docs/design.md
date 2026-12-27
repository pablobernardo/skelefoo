# Design and roadmap

The [philosophy](philosophy.md) describes the ecosystem. This document describes SkeleFoo itself. The [engineering patterns](engineering/intelligent-tooling.md) are candidates for selective adoption. Commands and formats remain provisional.

## Two independent entry points

A developer should be able to inspect or install a skill in a directory with no Skele configuration. A team should be able to validate its project with no skill manager, AI account or network access. Both workflows can share a Go binary. Start with standard library packages and simple functions. Add interfaces at demonstrated boundaries.

## Project standards

Start with explicitly adopted requirements and show why each applies. Keep local choices visible. Defer advanced policy resolution until real conflicts justify it.

A documentation repository should never need a database policy. A Go CLI with no UI should never need translation scaffolding. A hybrid application can opt into API, database and UI checks without inheriting irrelevant desktop conventions.

Start adoption with a read-only report. Separate existing deviations from changes introduced by a PR. Preview fixes, preserve user edits and verify idempotence. Reserve semantic changes for human approval. Keep AI assistance optional. Generate task-specific context from the same rules used by the CLI.

## Skill management

Installing third-party skills from local directories or Git repositories without requiring npx is an identified need. Keep the source with its author. A registry is not a prerequisite.

First exercise a synthetic SKILL.md with one inert resource against an isolated destination. The preview should list source, selected skill, destination, files, conflicts and requirements. Reject ambiguous selections, path escapes, links and unsupported entries. Never execute skill code or installation hooks. Installing files does not establish trust in their instructions.

For local installation, stage a complete copy before publication. Refuse unmanaged collisions and preserve edited files. Test interruption and recovery. Track ownership and file digests. A repeated installation of identical content should be a no-op.

For Git, resolve a requested ref to an immutable commit and record the selected subdirectory and content digest. Show changes before updates. Keep credentials outside manifests and logs. Verify private-source support separately. A verified digest only establishes content identity.

Validate agent discovery in isolation before touching real profiles. The installer should need neither Node.js nor npx. Individual skills may still require their own runtimes.

## Roadmap

These priorities guide exploration, not detailed implementation commitments. Defer registries, bundles, plugins, multi-agent support and automation until a concrete workflow warrants them.

### First priorities

| Task | Direction | Example check |
| --- | --- | --- |
| FOO-001 | Standalone Go CLI | Discover help and version offline outside a repository; distinguish usage errors using the [proposed CLI profile](engineering/intelligent-tooling.md). |
| FOO-001A | [Skele Filesystem Layout v1](engineering/filesystem-layout.md) | Review proposed paths and ownership against existing contracts without changing the CLI. |
| FOO-002A | Local skill inspection and preview | Compare human and machine previews without writes or execution. |
| [FOO-006A.1](odd/FOO-006A.1.md) | Preview a new Go CLI before FOO-002B for the first planned consumer, SkeleQuill | Compare deterministic plans and compile the rendered starter in isolation. |
| [FOO-006A.2](odd/FOO-006A.2.md) | Generate a local Go CLI from the same plan | Compare the files against preview hashes; preserve existing content on conflicts and failures. |
| FOO-002B | Safe local skill installation | Check authorization, stale previews, repeats, collisions and interruptions in an isolated directory. |
| FOO-002C | Installation from Git repositories | Reproduce pinned content after upstream changes. |
| FOO-003 | Inventory, removal and updates | Identify owned files and preserve local edits. |

### Later directions

- FOO-004 — Standards and project adoption.
- FOO-005 — Validation and [review budgets](../GOVERNANCE.md).
- FOO-006 — Remaining initialization work and AI context. Only the offline Go CLI starter moves forward; standards adoption and skill management stay separate.

#### Selective access to engineering guides (future exploration)

Examples of proposed guidance: [documentation](engineering/documentation.md) and [CLI experience](engineering/cli-experience.md).

Explore read-only lookup for people and agents in any project. Keep versioned Markdown authoritative.
List short summaries, optionally filtered by profile, then retrieve only the relevant guide or section.
Possible CLI examples, not available in v0.1.0: `skelefoo guides list`, `skelefoo guides list --profile go-cli`,
`skelefoo guides show <guide>` and `skelefoo guides show <guide> --format json`.

Where useful, explain purpose, applicability, recommendations, rationale, examples, exceptions, verification
and related guides. Evaluate shipping a versioned offline snapshot with the CLI. JSON, optional skills and MCP
could expose selected content and its source version without maintaining separate copies. Prefer references
over copying guides into agent instructions or consumer repositories. Keep consumers independent of SkeleFoo.

For FOO-006, `init` could suggest guides without adopting them. For FOO-004, `adopt` could record an explicit
selection and pinned baseline. For FOO-005, `audit` could check adopted requirements without applying fixes.
Transformations need separate authorization. Updating the CLI or guides must not change a project's baseline
or override local decisions. See [adoption without forced migration](../GOVERNANCE.md#adoption-without-forced-migration).
