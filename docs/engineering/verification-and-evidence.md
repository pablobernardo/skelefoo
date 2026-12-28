# Verification and evidence

Status: Proposed

Start with the result the user depends on. What should change, what should stay the same, and what observation would reveal a failure?

Use these recommendations to choose checks within the project's existing controls. The [development workflow](development-workflow.md) covers when to run them.

## Choose a check

**Artifact-level verification.** When acceptance depends on an observable property of the final artifact, automated regression tests should verify that property directly on the resulting artifact whenever technically feasible.

| If the task concerns… | Check the result where it is used |
| --- | --- |
| A CLI executable | Launch the built binary through the supported entry point. Check exit status, standard output and standard error separately. |
| A generated document | Render the affected page and check that the longest supported caption fits inside the page bounds. |
| Graphics or audiovisual assets | Composite an exported graphic over a known background, or measure audio and video alignment at several points in the rendered output. |
| A distribution package | Extract the final archive into an empty directory. Compare its contents with the expected file list and run the packaged tool there. |
| A persistent operation | Read the result through the public interface after reopening it. On rejection, compare records and counters with their values before the attempt. |

A simulation can isolate a rare error. It cannot establish behavior it bypasses. Passing a different program name to a function, for example, does not test how the operating system resolves a launcher.

## Design the comparison

Prefer a deterministic check when the expected result is known. For a wording change, reading the diff and checking links may suffice. For a write that could destroy data, exercise both success and rejection on disposable copies.

- **Independent verification:** derive the expected result from the request. Where practical, use a different reader or a known fixture rather than the calculation that produced the output.
- **Differential checks:** run the baseline and candidate with equivalent inputs and starting state. Identify intended differences in advance. Agreement on those inputs can hide a defect shared by both versions.
- **Properties and combinations:** state a rule that holds across inputs, then vary interacting conditions. If a preview promises no writes, try both empty and occupied destinations through direct paths and aliases. Check for writes during execution if a final snapshot could miss temporary changes.

## Isolate local verification

Choose isolation according to what the check can affect. Prefer facilities the project already uses.

- **Basic:** use an independent copy of the intended candidate. Give concurrent runs separate working directories, homes, temporary files and writable caches. Setting `HOME` and `TMPDIR` is not a sandbox.
- **Filesystem:** if a tool could write outside its working area, restrict writable paths to disposable locations and protect the checkout and personal files. Check for unexpected writes or denied access.
- **Specialized:** use a suitable VM, native host or device when the property depends on platform behavior or hardware.

Account for concurrent resource use, make network and service access explicit, and clean up only resources owned by the run.

## Reuse evidence

Keep enough context in the existing change record to tell what a result covers. For example:

> The executable extracted from the candidate archive passed direct launch on macOS. Launch through an alias and native Linux execution remain untested.

Identify the source candidate by its commit or exact workspace snapshot, including relevant untracked files. Identify the tested artifact separately, for example by its digest. Matching bytes do not establish equivalent behavior across environments. Passing the same examples does not establish identical bytes.

Reuse a result only while the candidate, inputs, conditions and claim it covers remain valid. Repeat affected checks after changes. If only the archive layout changes, recheck extraction and launch from the package even if the executable is unchanged.

## Coverage and limits

Compare local and CI checks by platform, tool versions, fixtures and cases actually run. The same command can skip different cases. Use each environment to cover gaps in the other and report missing prerequisites as unevaluated.

A measured property does not settle every question. A caption can fit and still be hard to read. State what needs human judgment. Evidence does not replace required review or authorize delivery; see [governance](../../GOVERNANCE.md).
