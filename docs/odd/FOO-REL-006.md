# FOO-REL-006 — SkeleFoo v0.5.0

**[Published v0.5.0](https://github.com/pablobernardo/skelefoo/releases/tag/v0.5.0)** from commit `8798971fb3f69b8f17c1752a90d2c2ff364eb73b`.
Repeat the [packaging checks](FOO-REL-005.md) with the
[release build procedure](../developer/README.md#release-and-diagnostic-builds).
Keep diagnostic builds and the eight-guide snapshot (`knowledge-0.3.0.json`) private.

## Release notes — SkeleFoo v0.5.0

Run [`skelefoo audit .`](../user/README.md#inventory-an-existing-project) to
inventory a local project's structure without writing files, executing project
code or contacting the network. It looks for indicators such as tests and CI
configuration, not whether tests passed. Only the root `go.mod` is read
(up to 64 KiB). Searches inspect at most 128 entries per directory and
16 package directories per scope. Use a stable physical directory, not a symlink.

**Exit 0 can mean a partial inventory.** With `--format json`, inspect each
fact in `result.facts`: `present` means observed, `absent` confirms a missing
`go.mod`, and `unknown` means the check was inconclusive, for example because
of permissions or inspection limits. Missing facts do not establish absence.

Knowledge 0.3.0 keeps all eight guide IDs. Only
[verification and evidence](../engineering/verification-and-evidence.md)
changed: isolate the candidate and fixtures, preserve test conditions and
reopen exported evidence before deleting temporary environments. These are
recommendations, not new requirements.

Experimental macOS ARM64 only. JSON API v1 adds `audit`. SkeleUpdate v0.1.0
still checks or previews updates without installing them. The standalone
`skelefoo/go-cli@1` starter still targets Go 1.22.
[skelefoo-guidance v0.1.0](../user/README.md#optional-skelefoo-guidance)
remains optional and separate. Distribution builds omit debug symbols.

### Verify the download before use

Compare the digest of `skelefoo_v0.5.0_darwin_arm64.tar.gz` with a trusted
record and run `shasum -a 256 -c SHA256SUMS` in a fresh directory. Checksums
alone do not authenticate the publisher. Inspect before extraction: expect only
`skelefoo`, `LICENSE`, `LICENSE-TEMPLATES` and `THIRD_PARTY_NOTICES`. Keep the
legal files with the binary. Stop on any mismatch.

Expect `./skelefoo version --format json` to report `v0.5.0` and API `v1`.
The ad hoc signature is not Developer ID signing or notarization. Gatekeeper
rejected this build during local assessment; do not bypass system protections.
