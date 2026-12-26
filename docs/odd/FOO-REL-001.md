# FOO-REL-001 — Prepare SkeleFoo v0.1.0

**Local candidate only.** No release, tag or installation is authorized by
this document. Follow the [release checks](../engineering/release-channels.md).
Before distributing, verify the [license scope](../../README.md#licensing) and
[third-party notices](../../THIRD_PARTY_NOTICES) against the final archive.

## Candidate checks

Use a clean source snapshot of the reviewed commit. Record its full ID, the
toolchain and the target. For the proposed macOS ARM64 archive, use Go 1.27.5
and the pinned modules. Set `OUT` to an absolute, private, empty scratch
directory outside the checkout.

```sh
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 GOOS=darwin GOARCH=arm64
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -ldflags="-X main.version=v0.1.0" -o "$OUT/skelefoo" ./cmd/skelefoo
file "$OUT/skelefoo"
go version -m "$OUT/skelefoo"
"$OUT/skelefoo" version
"$OUT/skelefoo" version --format json
```

Require a Mach-O arm64 executable with CGO disabled. Expect `v0.1.0` in both formats and `api_version: "v1"` in JSON. An ordinary
build must still report `dev`. Check the version against the proposed annotated
tag, not just the build exit code. Recheck notices if dependencies or Go change.

Package the executable, `LICENSE`, `LICENSE-TEMPLATES` and
`THIRD_PARTY_NOTICES` in `skelefoo_v0.1.0_darwin_arm64.tar.gz`. Generate
`SHA256SUMS` from the final archive. Check the digest, extract to a fresh
directory and verify the binary there. Do not claim Developer ID signing,
notarization or cross-machine reproducibility without separate evidence.

## Draft release notes — SkeleFoo v0.1.0

First experimental build for the stable channel, for Apple silicon Macs.
Stable identifies the distribution channel, not a 1.0 compatibility promise.

- Discover commands and report the executable version in human or JSON v1 format.
- Inspect one local skill and preview its installation. No skills are installed.
- Preview a standalone Go CLI from `skelefoo/go-cli@1`. Its Go 1.22 module
  needs no SkeleFoo runtime. A preview is not a reservation or write-access test.
- Generate only on macOS ARM64. Other platforms, including Linux, Windows
  and Intel macOS, support project preview only, not generation.

### Verify and install locally

Obtain `skelefoo_v0.1.0_darwin_arm64.tar.gz` and `SHA256SUMS` from the
same trusted release in a fresh private directory. Compare the digest with
the trusted release record. Checksums alone do not authenticate the publisher.
Stop on any error or unexpected archive entry. Expect only `skelefoo`,
`LICENSE`, `LICENSE-TEMPLATES` and `THIRD_PARTY_NOTICES`.

```sh
shasum -a 256 -c SHA256SUMS
tar -tzf skelefoo_v0.1.0_darwin_arm64.tar.gz
```

Extract into a new directory and run in place; no global installation is needed.
Keep the license files with the binary. This build does not claim Developer ID
signing or notarization.

```sh
mkdir skelefoo-v0.1.0 &&
  tar -xzf skelefoo_v0.1.0_darwin_arm64.tar.gz -C skelefoo-v0.1.0 &&
  ./skelefoo-v0.1.0/skelefoo version --format json
```

Expect version `v0.1.0` and API `v1`. Use `init --dry-run` with the required
project arguments to preview. For generation, use a nonexistent destination
under an existing writable parent on a compatible local volume with readable,
searchable ancestors. Prevent concurrent changes to the parent chain and
workspace, including staging. Inspect any retained partial directory before
retrying. See the [workspace requirements](FOO-006A.2.md).

### Licensing

MIT covers the original CLI, engine and engineering documentation. The original
built-in templates use 0BSD, with no template attribution requirement or
license imposed on generated projects. See the bundled license files and
third-party notices. Brand assets, trademarks, external templates and user
content are not licensed by these grants.
