# FOO-REL-001 — Prepare SkeleFoo v0.1.0

**Local candidate only.** No release, tag or installation is authorized by
this document. Follow the [release checks](../engineering/release-channels.md).
Do not distribute until the maintainer decides the license and template terms
and verifies the [third-party notices](../../THIRD_PARTY_NOTICES).

## Candidate checks

Use a clean source snapshot of the reviewed commit. Record its full ID, the
toolchain and the target. For the proposed macOS ARM64 archive, use Go 1.27.5
and the pinned modules. Set `OUT` to an absolute, private, empty scratch
directory outside the checkout.

```sh
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -ldflags="-X main.version=v0.1.0" -o "$OUT/skelefoo" ./cmd/skelefoo
"$OUT/skelefoo" version
"$OUT/skelefoo" version --format json
```

Expect `v0.1.0` in both formats and `api_version: "v1"` in JSON. An ordinary
build must still report `dev`. Check the version against the proposed annotated
tag, not just the build exit code. Recheck notices if dependencies or Go change.

After license approval, package the executable, approved license material and
`THIRD_PARTY_NOTICES` in `skelefoo_v0.1.0_darwin_arm64.tar.gz`. Generate
`SHA256SUMS` from the final archive. Check the digest, extract to a fresh
directory and verify the binary there. Do not claim Developer ID signing,
notarization or cross-machine reproducibility without separate evidence.

## Draft release notes

SkeleFoo v0.1.0 is the first experimental public build, intended for the
stable distribution channel. The product is pre-1.0; interfaces may evolve.

- Discover commands and report the executable version in human or JSON v1 format.
- Inspect one local skill and preview installation. No skills are installed.
- Preview a standalone Go CLI project from `skelefoo/go-cli@1`. The generated
  module targets Go 1.22 and needs no SkeleFoo runtime.
- Generate only on macOS ARM64 under the [workspace requirements](FOO-006A.2.md).
  Use a nonexistent destination on a compatible local volume. Prevent concurrent
  changes to the parent chain and staging tree. Inspect retained partial staging
  before retrying. Linux, Windows and Intel macOS do not support generation.

Only the macOS ARM64 archive is planned. Verify it against `SHA256SUMS` before use.
