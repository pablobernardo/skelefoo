# Versioning, release channels and distribution

**FOO-REL-000 · Proposed convention.** Products adopt the parts they need under
[governance](../../GOVERNANCE.md). Existing installations keep their contracts.
This document creates no channels, branches, installers, storage or migration
requirements. Local SkeleFoo development builds report `dev`; release builds report their version. SkeleFoo has no updater.

## What is being versioned?

A branch organizes work. A commit identifies source. A product version names
a build for users. A channel determines who should receive it. A branch name
alone establishes neither the version nor permission to publish.

| Identifier | What changes it |
| --- | --- |
| Product version | A release of the application. Prefer [Semantic Versioning](https://semver.org/) where the public contract is defined. |
| Machine-readable API | A change in the interface's compatibility contract. JSON `api_version: "v1"` is not a product version. |
| Template identity and version | A revision of a starter such as `skelefoo/go-cli@1`. Record the template used; a new CLI does not rewrite generated projects. |
| Engineering standard | A revision of a convention. Record which version a product adopts, separately from its release number. |
| Storage and data formats | Changes to how data is persisted or interpreted. Declare which versions each reader and writer supports, including downgrade limits. |

For SemVer releases, use patch for compatible fixes, minor for compatible
features and major for breaking public changes once the contract is stable.
During 0.x, state compatibility and breaking changes explicitly. A stable
distribution channel does not turn an experimental 0.x product into a 1.0 API.

## Choose only the channels you need

| Channel | Example build or tag | Delivery |
| --- | --- | --- |
| Local | `dev` | Unpublished build; no release tag. |
| Development | `v0.2.0-dev.1` | Explicit opt-in; publish as a prerelease, never Latest. |
| Preview | `v0.2.0-alpha.1`, `v0.2.0-beta.1`, `v0.2.0-rc.1` | Opt-in validation stages, not required milestones. Mark as prereleases, never Latest. |
| Stable | `v0.1.0` | Regular release eligible for default distribution within a compatible line. |

The tag prefix `v` is not part of the SemVer number. Reserve `next` for an
incompatible line that must coexist with a maintained generation. It is not
a mandatory channel or a reason to create a `next-dev` branch by default.

## Keep installations independent

A stable update must never select an experimental release. An experimental
installation must never automatically replace stable. Apply the same checks to
an explicit tag, a direct download and an automatic selection:

1. Check the intended product, channel, supported generation and upgrade path.
   Reject drafts, contradictory tag and prerelease metadata, and unknown
   compatibility. GitHub Latest, publication time and the highest version are
   not compatibility checks. If no eligible asset exists, leave the installation alone.
2. Match the exact OS, architecture, version and asset. Check what existing
   clients actually select: a legacy client may recognize a familiar asset
   even when the publisher intended a separate generation. Test mixed release
   lists before publishing alongside older clients. If selection is unsafe,
   separate distribution locations or defer publication.
3. Keep executable names and destinations distinct. For example, under
   `~/.local/bin/`, use `skelefoo`, `skelefoo-dev`, `skelefoo-preview` or
   `skelefoo-next`. Check PATH, ownership, links and existing managers before
   installing. A new filename alone does not isolate state.
4. Consider [Skele Filesystem Layout v1](filesystem-layout.md) if it fits
   your product. Keep a stable
   product ID. Isolate incompatible configuration, caches and persistent
   state within product-owned storage. Never silently migrate shared data or
   user documents. Require an explicit migration decision and recovery plan
   before an incompatible write; restoring a binary may not restore old data.

**Example:** if a feed lists stable `v0.1.0`, preview `v0.2.0-rc.1` and a
newer incompatible stable generation, a client restricted to the first line
must not install either newer build. An explicit preview request targets a
separate installation, not an exception to the stable update rule.

## Close a release

Use the smallest process that proves the following. Link to the authoritative
commit, checks and release instead of copying their history into another ledger.

- **Scope.** Check all worktrees, staged and unstaged edits, untracked maintainer
  work and pending branches. Reconcile intended edits, preserve unrelated work
  and confirm the README, examples and release notes describe the actual build.
- **Source.** Confirm the reviewed commit and applicable tests, reviews and
  independent verification. Prefer an annotated tag such as `v0.1.0` on that
  exact commit. Do not move a published tag. Record the full commit ID in the
  release metadata and check the tag resolves to it.
- **Build.** Pin the toolchain and dependencies. Inject the release version at
  build time, retaining `dev` locally. Compare the executable's human and
  structured version output with the tag. Record OS, architecture and build
  settings. Distinguish cross-compilation from native validation; matching
  local builds alone do not prove reproducibility across environments.
- **Package.** Use explicit names such as `skelefoo_v0.1.0_darwin_arm64.tar.gz`.
  Include the approved license and required third-party notices. Test the
  unpacked binary. Generate `SHA256SUMS` from the final assets after any signing
  or packaging. A matching checksum detects corruption, not publisher identity.
- **Authorize and publish.** Obtain explicit maintainer approval for tagging
  and public distribution. State the channel, compatibility, verified targets,
  limitations and migration needs in release notes. Keep release permissions
  and triggers separate from Pages. A manual release is sufficient when it
  can be checked reliably; a website deployment is not release authorization.
- **Verify delivery.** Check the public release flags, tag, asset names and
  source. Download the published archive and checksums, verify them against
  the approved digests, then smoke-test the extracted binary on a supported
  target. Local installation is a separate, optional decision.
