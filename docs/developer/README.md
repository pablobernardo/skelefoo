# Develop SkeleFoo

To run the released CLI without building it, follow the [user guide](../user/README.md).

## Prepare the checkout

From the repository root, use Go 1.27.5 or later. Check [go.mod](../../go.mod) for pinned versions.
This requirement applies to SkeleFoo, not the standalone Go 1.22 starter.
Cache the direct and indirect modules pinned in `go.mod` before running the offline commands below.
If they are missing, populate the cache through your usual trusted Go module source before continuing.
Do not change the pinned versions to work around an offline cache miss.

## Build and run

On Unix, with Make and the cached modules above:

```sh
make build
./bin/skelefoo-dev version
make install
~/.local/bin/skelefoo-dev version
```

Both commands build the current checkout offline. They use the configured Go
module cache (including `GOMODCACHE` in `GOENV`) but override `GOFLAGS` with
`-mod=readonly` so a saved dry run cannot replace a real build.
Both targets build for the host, even with a saved cross-compilation target.
Use an absolute `HOME`. Install resolves it through the filesystem before
appending `.local/bin`, so a link followed by `..` selects the physical parent.
If resolution fails, installation stops.
Use a trusted checkout: `make install` runs the newly built command's
`version` subcommand, including its initialization code, before replacement.
It must exit successfully within five seconds and print `dev`. Neither target
runs a pre-existing destination to identify it.

Install builds directly beside the destination, not from `./bin`. The installed
file survives removal of the checkout. Neither command manages the official
`skelefoo` or enrolls a release. Expect `dev`, including on a tagged commit.
Use `go version -m ~/.local/bin/skelefoo-dev` for `vcs.revision` and
`vcs.modified` when Go includes Git metadata.

Use private, stable directories and run one writer at a time. Make refuses
links at `.local`, `bin` or the executable. Replacement requires a single-link
executable owned by you with the CLI package path and the matching Make
target's Go build tag. This recognizes the procedure across worktrees; it
does not authenticate the file or detect all local edits. Inspect any
conflict before moving an unrelated file aside.

Run `sh scripts/test-dev-install.sh` to exercise both targets with temporary
sources and HOME. One deliberately broken build should fail.

Alternatively, the direct Go build writes `./skelefoo`. Check that the path is free first.

```sh
GOTOOLCHAIN=local GOPROXY=off go build -o skelefoo ./cmd/skelefoo
./skelefoo version
./skelefoo help --format json
```

Expect `dev` and a v1 discovery object. The explicit path selects the local build rather than a release on your PATH.

## Release and diagnostic builds

SkeleFoo defaults to `-s -w` **only for public release builds**. Do not put these
flags in GOFLAGS or apply them to development or tests. For the
[v0.5.0 release](../odd/FOO-REL-006.md), use Go 1.27.5 in a clean snapshot
of the recorded commit, with the pinned modules cached.
Set `OUT` to the absolute path of an empty temporary directory first:

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64
go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=v0.5.0" -o "$OUT/skelefoo" ./cmd/skelefoo
```

For a diagnostic rebuild use another directory and omit only `-s -w`. This restores
symbols and DWARF for debugging; it is not the distributed binary. Keep the Go
build IDs and record the commit alongside the checksum: `go version -m` shows
the toolchain and modules, not the revision with `-buildvcs=false`.

### Native macOS ARM64 compatibility probe (FOO-UPD-003C.1)

Use an explicit deployment target when comparing cgo with the no-cgo build.
On `7ecf5d9` (Go 1.27.5, macOS ARM64 27.3, Xcode and SDK 27.3, Apple Clang
21.0.0), leaving it unset raised the Mach-O minimum from 13.0 to 27.3.
This is a local experiment, not a release or a change to the v0.5.0 recipe.

Use two clean `git archive` snapshots of that commit at different paths.
Give each its own `HOME`, `TMPDIR`, empty `GOCACHE` and `GOMODCACHE` seeded
with the pinned module downloads. Run `go mod verify` offline. Set `OUT` to
an empty absolute directory per build, outside the source tree.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOENV=off GOOS=darwin GOARCH=arm64
unset GOFLAGS SDKROOT
export CGO_ENABLED=1 CC=clang MACOSX_DEPLOYMENT_TARGET=13.0
go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=v0.0.0-003c1" -o "$OUT/skelefoo" ./cmd/skelefoo
```

Repeat with the deployment target unset, both with and without cgo. Keep
unstripped diagnostics separate. Inspect `go version -m`, `xcrun vtool
-show-build` and `otool -L` on each binary. All three linked only libSystem,
libresolv, CoreFoundation and Security. The explicit minimum was 13.0;
execution was tested on 27.3 only.

Package `skelefoo` (0755), `LICENSE`, `LICENSE-TEMPLATES` and
`THIRD_PARTY_NOTICES` (0644) in that order as flat regular Python USTAR
entries, UID/GID zero, empty owner names. Use gzip level 9 without a filename;
set both TAR and gzip timestamps to the commit time (1798544899). With Python
3.15.3 and zlib 1.2.12, binaries, archives and SHA-256 manifests matched
byte for byte **within each profile**. Compare the four extracted files with
the inputs, then run the offline suite and CLI examples in an isolated home.
This checks structure and behavior, not publisher authentication, Gatekeeper
acceptance or installation through SkeleUpdate.

## Build for official installation, update, rollback and recovery

This checkout pins the official Minisign Ed25519 identity (`2E8A0047C7F27DFA`)
in the compile-time `officialInstallPublicKey` constant in
[install.go](../../cmd/skelefoo/install.go). Only the canonical public key
line is embedded. There is no linker, environment or CLI override for the key.
The pin lets eligible stable native builds proceed to the existing enrollment,
update, rollback and recovery checks; it does not authorize an operation or
publish a release. The published v0.5.0 binary and normal `dev` builds cannot
use these operations. `main.version` still identifies the exact stable
`vX.Y.Z` tag selected for enrollment.

For this capability use the native Apple silicon profile evaluated above:
`GOOS=darwin GOARCH=arm64 CGO_ENABLED=1 MACOSX_DEPLOYMENT_TARGET=13.0`,
`-trimpath -buildvcs=false`, and `-s -w` for distribution. Build with a fresh
`GOCACHE` outside the worktree and check the Mach-O deployment target as in the
probe above; cached cgo objects built for a higher minimum can survive a change
to `MACOSX_DEPLOYMENT_TARGET`. Keep the published v0.5.0 recipe separate.
No-cgo binaries can check and preview updates but cannot enroll, update, roll back or recover.

SkeleFoo chooses the release tag and archive name, locates local materials,
obtains consent and prepares missing parent directories. The published
[SkeleUpdate v0.6.0 engine](https://github.com/pablobernardo/skeleupdate/blob/v0.6.0/README.md#enroll-from-local-release-materials)
owns authentication, managed extraction, exclusive first publication,
activation, registration and recovery. Use `InspectInstallation` to observe
state after an operation, including errors; never edit the administrative
record to simulate or force recovery. The same product trust and layout policy
applies to enrollment, update, reactivation and recovery.

For a synthetic test build only, use a temporary `go build -overlay` mapping
for `cmd/skelefoo/install.go` that replaces the official `officialInstallPublicKey`
value with the fixture's distinct public line. Set `-ldflags='-X main.version=vX.Y.Z'` to the
matching fixture tag. Use a fresh physical temporary `HOME` and distribution
on local APFS. Keep the key, overlay, build output and signed fixtures outside
the worktree. The signed trusted comment is
`skeleupdate-v1 github.com/pablobernardo/skelefoo skelefoo vX.Y.Z`; the archive
must include `skelefoo`, `LICENSE`, `LICENSE-TEMPLATES`, and `THIRD_PARTY_NOTICES`.
Follow the [user workflow](../user/README.md#install-an-authenticated-release)
with the synthetic public identity substituted for production trust.

[TestOfficialUpdateNative](../../cmd/skelefoo/update_integration_darwin_arm64_test.go)
also overlays the discovery result and routes release requests to a loopback
TLS fixture in the experimental binaries only. It tests the published engine's
exact-tag lookup, download, authentication and activation, not live GitHub
discovery. Denying replacement of the active link after intent is recorded
exercises offline recovery from a filesystem failure, not a process crash.

## Sign a release manifest (maintainers)

This procedure was exercised with disposable fixtures, not a production
identity. It does not authenticate existing releases. See the shared
[SkeleUpdate v0.6.0 contract](https://github.com/pablobernardo/skeleupdate/blob/v0.6.0/README.md#authenticate-a-release).
[Minisign 2.0.1](https://github.com/jedisct1/minisign/releases/tag/2.0.1)
defaults to SLH-DSA. Select Ed25519 explicitly; use modern prehashed signatures
(`ED`), never legacy `-l`. Minisign is not an end-user runtime dependency.
Neither SkeleFoo nor its release verification requires `skelesign` or
`pb-macos-scripts`.

### Once per product — human only

SkeleFoo verifies the release manifest against its pinned public key. The
maintainer alone controls production signing and must keep the private key
and passphrase out of repositories, test VMs, agent access, logs and evidence.
Use trusted Minisign in a terminal you control. You may use your usual
development account while agents work on unrelated materials. This operational
separation does not isolate you from hostile processes running as the same
user. A separate signing environment is optional. Do not regenerate the pinned
SkeleFoo identity. For a new product identity, use a new private directory
outside the repository:

```sh
umask 077
minisign -G -E -s ./skelefoo.key -p ./skelefoo.pub
```

Enter a strong unique passphrase at the prompt. Never use `-W`, pass secrets
through arguments or environment variables, or record them in logs, chats or
build evidence. Keep two independent encrypted recovery copies and recoverable
access to the passphrase separately. Rehearse restoration before relying on it.
Pin the public key's canonical 56-character Base64 line in the consumer before
building. Provide an independently authenticated copy to verifiers; never take
the trust root from the release being verified.

### Each release — prepare, sign, verify

1. The agent prepares the final archive and `SHA256SUMS` (64 lowercase hex
   digits, two spaces, exact basename, LF). Independently verify the candidate.
   Record the approved commit, exact stable tag, archive name and digest, and
   manifest digest. Do not sign two different manifests for the same identity.
2. The maintainer copies only the manifest into a fresh private signing directory.
   Set `TAG` and `APPROVED_SHA256` from the independent approval record (the
   latter is the **manifest** digest), and `KEY_PATH` to the product key's
   absolute path. Check the identity, then run this block directly in the
   trusted Terminal session:

```sh
(
  set -eu
  identity="skeleupdate-v1 github.com/pablobernardo/skelefoo skelefoo ${TAG:?}"
  printf '%s  SHA256SUMS\n' "${APPROVED_SHA256:?}" | shasum -a 256 -c -
  minisign -S -s "${KEY_PATH:?}" -m SHA256SUMS -x SHA256SUMS.minisig -t "$identity"
)
```

3. Return only `SHA256SUMS.minisig`. The agent uses a clean directory containing
   the approved files, the approved `TAG` and the independently pinned public
   line `PUBLIC_KEY`. Check the expected names and digests against the approved
   record, then verify both signature **and** exact authenticated comment:

```sh
(
  set -eu
  expected="skeleupdate-v1 github.com/pablobernardo/skelefoo skelefoo ${TAG:?}"
  test "${#PUBLIC_KEY}" -eq 56
  test "$(printf '%s' "$PUBLIC_KEY" | base64 -D | head -c 2)" = Ed
  test "$(wc -c < SHA256SUMS.minisig)" -le 4096
  actual=$(minisign -V -H -Q -P "${PUBLIC_KEY:?}" -m SHA256SUMS -x SHA256SUMS.minisig)
  test "$actual" = "$expected"
  shasum -a 256 -c SHA256SUMS
)
```

Stop on any error or mismatch. On macOS the decoded key must start with
`Ed`; length alone is insufficient and `-H` also accepts SLH-DSA. This check
does not replace the engine's strict parser. After separate publication approval,
publish only the verified bytes. Download again, compare all three files with
the approved set and repeat verification. A valid signature does not establish
build provenance, freshness or Gatekeeper acceptance.

### Recovery and collaborators

For loss without suspected exposure, restore in isolation and confirm the pinned
public identity before signing again. If recovery is impossible, re-establish
trust independently. On suspected compromise, suspend signing, notify users
independently and reassess historical evidence before rebootstrap. v0.4.0 has
no automatic revocation; replacing the key can break offline recovery and
rollback. Give collaborators public verification material, not the signing key.

## Test

```sh
GOTOOLCHAIN=local GOPROXY=off go test ./...
```

Expect passing packages for the CLI, project initialization and skills.
For manual checks, run the [user examples](../user/README.md) in a fresh private workspace
using the absolute path to your build. A passing preview on another platform does not demonstrate macOS ARM64 generation.

## Check release discovery

Both read-only update modes return `not_comparable` for the default `dev`
build without contacting GitHub. Only a valid explicit update request on a versioned build
can query GitHub. The CLI passes `skeleupdate.Check` and `skeleupdate.FindUpdate`
to its dispatcher; tests inject stubs in isolated child processes and assert the
call order and inputs. No test request reaches GitHub.

[update.go](../../cmd/skelefoo/update.go) supplies the repository and the exact
`skelefoo_<tag>_<GOOS>_<GOARCH>.tar.gz` asset name. The published SkeleUpdate v0.6.0
owns stable release selection and pagination. Keep it pinned; do not use local
replacements. `FindUpdate` and `Check` each have an internal ten-second lookup
limit. The preview forwards the caller's context to both, so cancellation and
any earlier deadline still apply. Only a conclusive empty result from default
selection permits a classification-only `Check`. When both calls run, their
lookup time can total about twenty seconds. A candidate reported by that later
`Check` is not accepted; the two observations disagree.

`FindUpdate` returns the highest eligible tag, not the availability of an
arbitrary exact release. Do not filter its asset callback to simulate exact
discovery or use download APIs to fill the gap. A non-retained `--to` is
confirmed by discovery metadata only when the returned tag matches verbatim.
A different tag or a conclusive empty result leaves the requested target
unverified, without substituting a tag or attaching release metadata.
An `ErrIncompleteDiscovery` result is a failure, even if it also wraps a
timeout or rate-limit error.

[The preview](../../cmd/skelefoo/update_preview.go) adds product-specific
applicability to discovery. On macOS and Linux,
[installation inspection](../../cmd/skelefoo/installation_unix.go) walks
directories without following links and checks the active link by its literal
target. SkeleUpdate's `InspectForUpdate` returns registration, confirmed tags
and administrative compatibility in one observation. When the selected newer
target matches the retained tag verbatim, explicit and implicit previews
describe a conditional `Rollback` plan if local policy permits. An explicit retained target needs no
network; an implicitly selected retained target keeps the metadata from
`FindUpdate`. The preview does not authenticate either release or write.
Platform support and executable identity are separate checks. The preview does
not read archive or Homebrew receipt contents.

[`update` application](../../cmd/skelefoo/update_apply.go) shares preview's
selection and policy. Default application selects only through `FindUpdate`;
explicit application does not ask discovery to verify an exact tag. It calls
`Update(ctx, cfg, expectedActiveTag, targetTag)` for that authorized target or
`Rollback(ctx, cfg, fromTag, toTag)` for the compatible newer retained tag.
No additional timeout wraps the caller's context. A different active tag
(`ErrActiveChanged`), ineligible installation (`ErrUpdateUnavailable`), or
rejected retained pair is not retried or replaced. Update still requires a
newer version.

[`rollback`](../../cmd/skelefoo/rollback.go) reuses the same installation
identity and compatibility checks and exact-pair activation path as retained
update. It selects only the reported retained version, without release
discovery or a version-order check. `--to` constrains that selection; it
does not override the retained tag. The engine rechecks the approved pair
under lock and authenticates both versions offline. The CLI uses the
public inspection and rollback interfaces, not the administrative record.

[`recover`](../../cmd/skelefoo/recover.go) uses only `Recover(ctx, cfg)`; it
does not require the executable to be the active managed one or read private
transition records. Run it from a separately trusted executable with the
same pinned identity when necessary. Consent refers to the pending transition
observed by the engine under lock. All mutations report only observed confirmed
state on success, and report observations after engine errors without assuming
the installation was unchanged. Broken output does not initiate a retry.

`TestUpdatePreviewCLI` and `TestUpdateExactPreviewCLI` exercise both streams
and exit codes through a copy of the CLI test binary in an isolated home, and
compare the fixture before and after the invocations. To reproduce a stream, build the test binary with
`GOTOOLCHAIN=local GOPROXY=off go test -c -o "$OUT/skelefoo.test" ./cmd/skelefoo`,
with `OUT` an empty private temporary directory. Copy it to
`$FIXTURE/.skele/foo/versions/v0.3.0/skelefoo`, add regular files named
`LICENSE`, `LICENSE-TEMPLATES` and `THIRD_PARTY_NOTICES` alongside it, and
create `$FIXTURE/.local/bin/skelefoo` as a direct absolute symlink to the
copy. Use a physical (not symlinked) temporary path for `FIXTURE`. Run:

```sh
HOME="$FIXTURE" "$FIXTURE/.local/bin/skelefoo" -test.run='^TestUpdateProcess$' -- v0.3.0 preview update --dry-run
```

Append `--format json` for the JSON stream. The stubbed `preview` result
advertises v0.4.0. Expect a legacy layout and a migration blocker (exit 2).
Use `current` for v0.3.0, `ahead` for v0.2.0, `failure` for
a failed check, or `dev offline` in place of `v0.3.0 preview` to require zero
Check calls. The invocation parameters are for the test binary only.

## Trace a command

1. Start at [main.go](../../cmd/skelefoo/main.go) for command discovery, parsing and output. Human and JSON help share metadata; check the parser as well when changing a flag.
2. Follow [init.go](../../cmd/skelefoo/init.go) into [project initialization](../../internal/projectinit/) to compare planning with writing. The [starter](../../internal/projectinit/starter/) is the source of generated content.
3. For skill inspection and preview, follow [skills.go](../../cmd/skelefoo/skills.go) into [local skill handling](../../internal/skills/).

## Contribute

Read the [design and roadmap](../design.md) for intent and the [task index](../odd/README.md) for implemented scope.
Keep one observable outcome with its tests and documentation. For CLI changes compare stdout, stderr,
exit status and filesystem effects, including rejection. Preserve the v1 contract for existing callers.
See [governance](../../GOVERNANCE.md) for review and authorization and [agent instructions](../../AGENTS.md) for assisted work.

[Documentation index](../README.md)
