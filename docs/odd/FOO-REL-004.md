# FOO-REL-004 — SkeleFoo v0.3.0

**[Published v0.3.0](https://github.com/pablobernardo/skelefoo/releases/tag/v0.3.0).**
Follow the [release checks](../engineering/release-channels.md) and
[release build procedure](../developer/README.md#release-and-diagnostic-builds).
Build twice from separate clean snapshots of the same integrated commit.
Compare both executables and packages byte for byte.

Use the [v0.2.0 packaging and knowledge checks](FOO-REL-003.md) with the four
files below in order. Use the commit timestamp, USTAR and gzip level 9 without
a filename. Keep the diagnostic build and knowledge record out of the archive.

On Darwin ARM64 with Go 1.27.5, stripping reduced the executable from 13,018,450
to 8,826,754 bytes. Eight offline comparisons preserved exit codes and both
streams. Go stack traces retained functions and source lines. The text section
matched except for the embedded build ID. Keep that ID for diagnosis; compressing
DWARF cannot shrink a build without DWARF. No performance gain is assumed.

## Release notes — SkeleFoo v0.3.0

Experimental build for Apple silicon Macs. Run `skelefoo update --check` to
compare your version with stable GitHub releases. No background checks, downloads
or installations. Other commands work offline.

- Use `skelefoo update --check --format json` for automation. An available
  update exits 0. Check [statuses and errors](../user/README.md#check-for-updates)
  before acting. Release metadata does not authenticate an archive.
- JSON API v1 adds discovery for the new command. Knowledge remains `0.1.0`
  and the standalone `skelefoo/go-cli@1` starter still targets Go 1.22.
- Building SkeleFoo from source now requires Go 1.27.5 or later and uses
  SkeleUpdate v0.1.0. The distributed binary omits debug symbols.

### Verify the download before use

Compare the digest of `skelefoo_v0.3.0_darwin_arm64.tar.gz` with a trusted
record and run `shasum -a 256 -c SHA256SUMS` in a fresh directory. Checksums
alone do not authenticate the publisher. Inspect before extraction: expect only
`skelefoo`, `LICENSE`, `LICENSE-TEMPLATES` and `THIRD_PARTY_NOTICES`. Keep the
legal files with the binary. Stop on any mismatch.

Expect `./skelefoo version --format json` to report `v0.3.0` and API `v1`.
The ad hoc signature is not Developer ID signing or notarization. Gatekeeper
may block execution; do not bypass system protections.
