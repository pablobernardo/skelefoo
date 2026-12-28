# FOO-REL-005 — SkeleFoo v0.4.0

**[Published v0.4.0](https://github.com/pablobernardo/skelefoo/releases/tag/v0.4.0).**
Repeat the two independent builds and packaging checks from [v0.3.0](FOO-REL-004.md) using the
[release build procedure](../developer/README.md#release-and-diagnostic-builds).
Keep the diagnostic binary and `knowledge-0.2.0.json` (commit, catalog and
eight source SHA-256 digests) separate from the distribution.

## Release notes — SkeleFoo v0.4.0

- Experimental macOS ARM64 CLI. Offline by default. Explicit
  [update preview](../user/README.md#preview-an-update) with `skelefoo update --dry-run`
  checks stable releases, recognizes installation layouts and reports whether
  an update could apply. A conditional plan does not verify assets or authorize
  writes. No asset download, installation or activation. `update --check` is unchanged.
- Knowledge 0.2.0 retains all six IDs and adds `release-engineering` and
  `verification-and-evidence`. JSON API v1 clients should accept the new
  `recommended` status for `development-workflow`. Adoption remains voluntary.
- [skelefoo-guidance v0.1.0](../user/README.md#optional-skelefoo-guidance) is
  independently versioned and optional, available from the repository only.
- Same `skelefoo/go-cli@1` starter and Go 1.22 requirement for generated projects.
  Release builds retain SkeleUpdate v0.1.0 and omit debug symbols.

### Verify the download before use

Compare the digest of `skelefoo_v0.4.0_darwin_arm64.tar.gz` with a trusted
record and run `shasum -a 256 -c SHA256SUMS` in a fresh directory. Checksums
alone do not authenticate the publisher. Inspect before extraction: expect only
`skelefoo`, `LICENSE`, `LICENSE-TEMPLATES` and `THIRD_PARTY_NOTICES`. Keep the
legal files with the binary. Stop on any mismatch.

Expect `./skelefoo version --format json` to report `v0.4.0` and API `v1`.
The ad hoc signature is not Developer ID signing or notarization. Gatekeeper
may block execution; do not bypass system protections.
