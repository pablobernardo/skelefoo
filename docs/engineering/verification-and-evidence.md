# Verification and evidence

Status: Proposed

Start with the result the user depends on. What should change, what should stay the same, and what observation would reveal a failure?

Use these optional recommendations to choose checks within the project's existing controls. The [development workflow](development-workflow.md) covers when to run them.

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

A reviewer reports that `tool show ''` accepts an empty name. Use the simplest setup that can establish the claim. Check that the verifier can run the exact candidate and access the fixture. Pass one empty argument, not zero arguments. Compare both versions from equivalent state.

If the contract requires rejection, success only on the candidate is a regression. Success on both reveals an inherited defect. Rejection on both refutes that specific claim only if the target and conditions match. A different build is inconclusive; a fixture failure before launch says nothing about the parser.

A comparison answers what changed. A permanent regression test protects the contract: after a fix, assert the expected error, exit status and absence of unintended writes.

## Materialize the intended candidate

Identify the source by commit and tree, or record the base and exact snapshot for uncommitted work.
In Git, distinguish the selected worktree, its index and the committed tree. Include authorized new
files explicitly. Check the resulting paths, contents, executable bits and links against the selection.

Start from that selection rather than copying the whole checkout. Leave unrelated local dependencies,
`node_modules`, virtual environments and caches behind. Prepare required dependencies as the project
documents. If the check depends on Git metadata or platform-specific links, use a copy that preserves them.

## Isolate local verification

Choose isolation according to what the check can affect. Prefer facilities the project already uses.

- **Basic:** use an independent copy of the intended candidate. Give concurrent runs separate working directories, homes, temporary files and writable caches. Setting `HOME` and `TMPDIR` is not a sandbox.
- **Filesystem:** if a tool could write outside its working area, restrict writable paths to disposable locations and protect the checkout and personal files. Check for unexpected writes or denied access.
- **Specialized:** use a suitable VM, native host or device when the property depends on platform behavior or hardware.

Keep code, fixtures, logs and temporary output separate. Leave empty test destinations empty:
even a verifier's own report can change the result. Check explicit output paths and shell redirections;
an absolute path can bypass the temporary directory. Make network and service access explicit.

## Preserve test conditions

The verification procedure must preserve the conditions it is intended to verify.

For a directory that allows traversal but not listing, take a baseline on a disposable fixture,
apply the restriction and run the actual program with the intended privileges. Observe the result
before restoring access in a cleanup step. Then compare contents. If permissions themselves matter,
record them before restoration. Do not relax restrictions just to let the verifier inspect the fixture.

Distinguish a wrong result under the intended conditions from a verifier error (such as trying to
list that directory before launch). If the host cannot enforce the restriction, report the case
as unevaluated. Neither setup failure establishes a product defect or a pass.

## Preserve evidence beyond the run

Evidence required after verification must outlive the verification environment.

Decide what a later reader will need before starting. A routine check may need only a note in the
change record. For a disputed CLI result, retain the relevant cases, argument arrays (including empty
strings), exit codes, separate output streams and observations of protected state.

1. Choose an authorized private destination outside the candidate and temporary environment.
   For example, use `~/.skele/evidence/<product>/<work-item>/<run-id>/` or an existing equivalent.
   Use a unique run ID across worktrees and concurrent runs. Check that the destination will survive teardown.
2. Identify the candidate and tested artifact separately (for example, by tree and binary digest).
   Record the date, verifier, platform, relevant tool versions, inputs
   and procedure. Include results, skips and limits. Reuse existing reports; exclude secrets and personal
   data before export. Restrict access to intended readers using platform permissions.
3. Export only what supports the claim. Before the verifier exits, reopen the destination copy and
   check its identity, readability and completeness (for example, all expected case IDs). For transferred
   artifacts or multi-file reports, consider checking SHA-256 digests against a source manifest.
   Matching digests establish byte integrity, not authorship.
4. Record a private reference in the existing work record. Report any missing evidence separately
   from the functional verdict. Clean up only resources owned by this run. Retain evidence while it
   supports a decision, investigation or maintenance need, then follow the project's disposal policy.

**Example independent verification request:**

> Check the specified candidate against the acceptance examples using the built executable.
> Preserve the fixture restrictions. Export the case results to the agreed private destination,
> reopen them there before exit and report the reference, functional result and any gaps.

## Reuse evidence

Keep enough context in the existing change record to tell what a result covers. For example:

> The executable extracted from the candidate archive passed direct launch on macOS. Launch through an alias and native Linux execution remain untested.

A repeated verification produces new evidence. It does not recover the original evidence.

Give a repeat its own record and reference the earlier run where available. Matching bytes do not establish equivalent behavior across environments. Passing the same examples does not establish identical bytes.

Reuse a result only while the candidate, inputs, conditions and claim it covers remain valid. Repeat affected checks after changes. If only the archive layout changes, recheck extraction and launch from the package even if the executable is unchanged.

## Coverage and limits

Compare local and CI checks by platform, tool versions, fixtures and cases actually run. The same command can skip different cases. Use each environment to cover gaps in the other and report missing prerequisites as unevaluated.

A measured property does not settle every question. A caption can fit and still be hard to read. State what needs human judgment. Neither a functional pass nor confirmed evidence export replaces required technical review or authorizes delivery; see [governance](../../GOVERNANCE.md).
