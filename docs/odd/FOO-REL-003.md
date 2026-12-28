# FOO-REL-003 — Prepare SkeleFoo v0.2.0

**[Published v0.2.0](https://github.com/pablobernardo/skelefoo/releases/tag/v0.2.0).** Use the [release checks](../engineering/release-channels.md)
and the [v0.1.0 build procedure](FOO-REL-001.md#candidate-checks) with version
`v0.2.0` on a clean snapshot of the final integrated commit.

Package only the four files below in the stated order. Use regular USTAR entries,
mode 0755 for the executable and 0644 for the notices and licenses, numeric owners
0:0, empty owner names and no extended attributes or PAX records. Use the commit
timestamp for tar and gzip, with no gzip filename. Compare two independent archives
byte for byte and verify the extracted executable outside the source tree.

Keep the commit ID, ordered JSON catalog and SHA-256 of each Markdown file together
as the knowledge baseline. Compare both metadata and content before reusing a
published knowledge version.

## Release notes — SkeleFoo v0.2.0

Experimental build for Apple silicon Macs. Discover commands by task and read
engineering guidance offline, without a checkout, network connection or AI provider.

- Try `skelefoo help init` or `skelefoo skills inspect --help` for contextual help.
- Use `--verbose` with human project and skill reports for technical details.
- Run `skelefoo guides list` and `skelefoo guides show documentation` to read one
  of six embedded guides. Knowledge snapshot `0.1.0` includes the proposed development
  workflow pilot. Reading guidance does not adopt it or change your project.

### Moving from v0.1.0

Human output and diagnostics have changed. Scripts should use `--format json`,
not parse human text. JSON API v1 keeps the existing envelope and exit codes;
discovery adds guide commands. JSON help remains global. Explicit help topics
and `--verbose` are human-only. The standalone starter remains `skelefoo/go-cli@1`.
Skill installation remains preview-only. Project generation requires macOS ARM64.

### Verify the download before use

For `skelefoo_v0.2.0_darwin_arm64.tar.gz`, compare the digest with a trusted
release record and run `shasum -a 256 -c SHA256SUMS` in a fresh directory.
A checksum alone does not authenticate the publisher. Inspect the archive before
extracting: expect only `skelefoo`, `LICENSE`, `LICENSE-TEMPLATES` and
`THIRD_PARTY_NOTICES`. Stop on any mismatch. Keep the legal files with the binary.

Run the extracted `./skelefoo version --format json` and expect version `v0.2.0`
and API `v1`. No Developer ID signature or notarization is claimed. Gatekeeper
may block execution; do not bypass system protections.
