# Skele Filesystem Layout v1

**Proposed convention for new, compatible installations.** The paths below are recommendations, not a required directory tree. Existing products keep their contracts. Under [governance](../../GOVERNANCE.md), each product explicitly adopts the requirements that apply to it. This proposal adds no flags, environment variables or storage to the [standalone CLI](../odd/FOO-001.md).

## Ownership comes before location

> Installing, updating or removing a product must preserve user-owned content unless its removal has been explicitly authorized.

Keep editable projects in locations chosen by the user. Project sources, presets and accepted deliverables belong to the project, even when a tool produced them. Write generated artifacts to distinct outputs without overwriting inputs or earlier accepted results. A package update replaces distributed resources, not customized copies.

| Recommended location | Purpose and boundary |
| --- | --- |
| `~/.local/bin/` | Per-user executables or launchers on compatible macOS and Linux installations. A standalone executable can also run elsewhere. |
| `~/.skele/` | Ecosystem root. Sharing a parent grants no ownership of that root or of sibling products. |
| `~/.skele/<product>/` | Product home. Use a short, stable, lowercase ID such as `foo`, independent of the display name and version. Reserve `shared` for common resources. |
| `~/.skele/shared/` | Optional resources with identified consumers and an explicit owner. Not a default search path for executable code. |
| `<project>/.skele/` | Optional project metadata. Version portable decisions as appropriate; keep machine-specific paths, credentials and private history out of shared metadata. |

A manual installation belongs to its operator. A distribution manager owns only the files it installed and can verify. Do not silently adopt an existing executable, change another manager's launcher or require the manager at runtime for an otherwise standalone product.

## Resolve a product home only when needed

For products adopting this convention, select the first applicable source. A state-directory argument selects state only. An operation's destination selects its output, not the product home.

| Priority | Source | Interpretation |
| --- | --- | --- |
| 1 | Applicable explicit product-home argument | Complete product path |
| 2 | `SKELE_<PRODUCT>_HOME` | Complete product path, with the ID uppercased in the variable name |
| 3 | `SKELE_HOME` | Ecosystem root; append the product ID once |
| 4 | Platform default | Use the product's documented default, such as `~/.skele/<product>/` for a compatible CLI |

Treat unset or empty environment values as absent. Reject an empty explicit argument or an invalid selected override. Configured roots must be absolute under native path rules. Here `~` denotes the OS user home, not a literal absolute path. Preserve spaces and Unicode as part of a single path. Resolution creates nothing. If the selected location is inaccessible, report the failure without trying a lower priority or writing elsewhere.

Examples for a hypothetical adopter with ID `foo` (not current CLI options):

| Inputs | Expected outcome |
| --- | --- |
| Explicit home `/work/My Tools/日本語`, product override `/srv/foo` | Use `/work/My Tools/日本語` unchanged. |
| `SKELE_FOO_HOME=/srv/custom`, `SKELE_HOME=/opt/tools` | Use `/srv/custom`, not `/srv/custom/foo`. |
| Empty `SKELE_FOO_HOME`, `SKELE_HOME=/opt/tools` | Use `/opt/tools/foo`. |
| No overrides, compatible CLI default | Resolve `~/.skele/foo/` without creating it. |
| `SKELE_FOO_HOME=relative`, valid ecosystem root | Reject the relative path. Do not fall back. |
| Selected root denies access | Report the error. Leave all alternatives untouched. |

## Optional product directories

Create a directory only when an authorized feature needs it. A product with no persistent storage needs none.

> If deleting a file causes the loss of user content that cannot be reconstructed, that file is not a cache.

| Directory | Owner, purpose and lifetime |
| --- | --- |
| `versions/` | Installer-managed executables and bundled resources. Keep versions needed for rollback; remove only verified, unmodified and unreferenced packages. |
| `config/` | User preferences. Preserve across upgrades and removal. |
| `data/` | Durable user information managed by the product. Preserve independently of installed versions. |
| `state/` | Operational history, inventory and recovery records. Retain what is needed to explain or recover operations. |
| `cache/` | Product-owned, regenerable content only. An empty cache must be safe. |
| `assets/` | User-managed reusable resources. Preserve edits; keep factory originals with the distribution. |
| `logs/` | Optional product diagnostics. Minimize disclosure and define retention before persisting logs. |
| `tmp/` | Private operation scratch space. Prefer system temporaries unless, for example, publication requires the same volume. Clean up only the operation's own inactive files. |
| `backups/` | Recovery copies for user data. Preserve until explicitly retired; a copy on the same disk does not protect against disk loss. |

For shared libraries and resources, identify the maintainer, versions, consumers and update authority. Preserve reproducible references where needed. Do not replace a version in use by another consumer or remove it while references remain. When ownership is unclear, leave it in place. No universal resource format is implied.

## Platform choices

Native packaging, sandbox boundaries and the storage policy of an existing product take precedence over a cosmetic match. These are design choices, not verified installation support claims.

- **macOS:** A CLI may use the recommended layout. Native applications may use Application Support and Caches within the appropriate user or sandbox container.
- **Linux:** The single Skele root is not the XDG layout. An XDG application may separate configuration, data, state and cache using the corresponding base directories. Do not mirror both layouts.
- **Windows:** Use native known folders, such as LocalAppData for machine-local user data. Use roaming storage only for suitable portable preferences. Respect volumes, case rules, junctions and ACLs; do not assume POSIX links or modes.

## Skills and external agents

The author controls the original skill source. The consuming agent defines its discovery directory. A future SkeleFoo inventory would record only managed copies, their destinations and enough information to detect local edits. It would not own the source, the agent directory, its configuration or neighboring installations.

Preview collisions before writing. Preserve unmanaged files and modified copies on update or removal. Installing a skill does not authorize running it or trusting its instructions. See the [skill roadmap](../design.md#skill-management).

## Safe access and removal

A hidden directory such as `~/.skele/` is not a secure credential store. Use an appropriate platform credential service or a supported process-scoped mechanism. Keep secrets out of manifests, logs and shared metadata. Restrict private files to their intended users with native permissions or ACLs.

Before writing or deleting, verify the physical destination, ownership, access and containment, including linked ancestors. Never follow a symlink or junction into an unverified location. Recheck if the target changes after preview. Stop on uncertainty rather than changing permissions or overwriting another owner's files.

By default, uninstall only verified package files, owned launchers and disposable product caches. Preserve external installations, user content and recovery information. Never recursively remove an ecosystem root or assume an overridden path is safe to delete.

Keep existing locations and overrides working. A migration requires an explicit plan and authorization. Detect conflicts first; never silently combine populated old and new locations. Copy, verify content and permissions, then switch the active location. Keep a usable rollback path and verify recovery before separately authorizing retirement of the original.

## Read-only guarantees and evidence

For an adopting local tool, `help`, `version`, `inspect`, `dry-run` and path resolution must not create or modify files, including configuration, caches, logs, inventory and temporary files. Inspection and preview must not run hooks. A missing directory is not permission to initialize it.

[FOO-001 tests](../../cmd/skelefoo/main_test.go) exercise help, version and diagnostics in empty working directories and check that those directories remain empty. This does not prove the absence of writes everywhere or detect every transient write. Inspection, dry runs and home resolution are future guarantees, not tested features of FOO-001.

For future adopters, check absent, populated and inaccessible locations. Compare sources, destinations and alternate roots before and after each operation, including failures. Observe write attempts separately when claiming that no transient writes occur.
