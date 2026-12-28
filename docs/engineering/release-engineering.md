# Release engineering

Status: Proposed

Can you trace the download back to the reviewed source, run it on the intended target and recover if installation fails? Use the project's existing tools to answer those questions. See [release channels](release-channels.md) for versioning, eligibility and publication policy.

## Identify and reproduce the build

Distinguish the source revision, the executable and the final package. A version label alone identifies none of them uniquely. Link the reviewed commit to the target OS and architecture, toolchain version, resolved dependencies, build settings and resulting digests in the existing release record.

Build from clean copies in different paths with the same inputs. Compare executables first, then archives. If only the archives differ, inspect their headers and compression settings. If signing adds a timestamp, compare unsigned inputs separately and verify each signed output. State which stages and environments reproduced identical bytes.

## Control the archive

Package an explicit list rather than a working directory. For example, a CLI might ship the executable, its license and required third-party notices. Check the obligations of the components actually distributed, including bundled assets.

- Use stable entry order, timestamps and compression settings. Normalize owner and group fields and set permissions by role, preserving executable bits where needed.
- Inspect filenames, archive headers and embedded build information for private paths, account names and unintended host metadata. Check for extra files and extended attributes.
- Inspect entry paths and link targets before extracting into an empty, isolated directory. Compare the extracted tree with the list, including file types and modes.

Run the extracted executable by its explicit path on a supported target. Check its reported version and a representative operation that uses packaged resources. Cross-compilation alone does not test either. See [verification and evidence](verification-and-evidence.md).

## Verify trust and delivery

- **Integrity:** compute digests after the last operation that changes the delivered bytes. Compare downloads with the approved digests. A checksum from the same download location alone does not establish publisher identity.
- **Authenticity:** verify signatures against the expected publisher using the project's trust policy. Test platform acceptance separately. For example, a valid ad hoc macOS signature does not establish Developer ID signing, notarization or Gatekeeper acceptance.
- **Provenance:** check that the available build evidence connects the artifact digest to the expected source, builder and inputs. A signature on a file alone does not explain how it was built.

Once authorized, publish the verified package without rebuilding it. Follow the public download path for the intended target, check the selected asset and its digest, then repeat a smoke test on the downloaded package.

## Exercise installation and recovery

Use a disposable installation managed the same way as the intended one. Check which executable actually runs after activation. Simulate a failed update and confirm the previous version still works. Test restoration separately if persistent data changes: switching binaries back may not restore compatible data.

## Measure size before optimizing

Measure executable and download bytes separately under matched build and packaging conditions. Change one factor at a time. To estimate the marginal cost of a new network client, compare a baseline, a build with HTTPS support alone and one with the client using that support. The last difference isolates the additional cost better than comparing two releases.

## Go release builds

Evaluate these choices per target, independently of development and test builds:

- Use `-trimpath` to remove local filesystem paths from Go build output. If VCS stamping is unwanted, consider `-buildvcs=false` and retain the source revision in release metadata.
- For a program with a suitable string variable, `-ldflags="-X main.version=v1.2.3"` can replace a local `dev` default. Check the version in the packaged binary.
- Choose `CGO_ENABLED` according to native dependencies and target behavior. Test the resulting binary on the target rather than assuming a build without cgo behaves identically.
- Compare a full build with a distribution build using `-s -w` in the linker flags. Keep the smaller profile only if the savings justify losing symbol and DWARF information. Check representative workloads, runtime stack traces and signing on the actual distribution build.

Keep development and test builds unstripped. Retain a diagnostic build or a tested way to reproduce it. Record build IDs and digests separately: a full build is not the shipped binary, and its symbols may not match the deployed executable.
