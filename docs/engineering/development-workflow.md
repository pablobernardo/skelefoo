# Development workflow

Status: Recommended practice · Voluntary adoption

Aim to review one stable outcome with its tests and documentation. Use these steps within your project's existing controls, not as extra approval gates. For a wording fix, reading the diff and checking links may be enough. For a shared parser, compare affected commands against the previous version.

## Define

Agree on the observable result and what must stay the same. Identify affected consumers and choose a baseline before editing. Estimate engineering effort from the contracts at risk and review effort from the decisions and evidence a reviewer needs, not just line count.

Use the relevant prompts in an existing request:

```text
Objective: What should the user be able to do?
Scope: Which behaviors change?
Compatibility: What must still work as before?
Acceptance: Which examples demonstrate success or rejection?
Out of scope: What should stay untouched?
Authorization: Which actions are allowed, and where should work stop?
```

## Build and check

Exercise the requested behavior through its public interface. Prefer deterministic checks. For example, when adding human-readable output, run the same inputs against the baseline and candidate to compare unchanged JSON, exit codes and diagnostics. Check for unintended writes on rejection.

## Verify and stabilize

Where the project allows, complete applicable independent verification against the request before final technical review. Resolve foreseeable changes first. Reuse results only while the relevant code, inputs and conditions still match; repeat affected checks after edits.

Identify the candidate that delivery controls will evaluate. Confirm the baseline, included files and treatment of untracked work before freezing the change. Do not assume approval transfers between different candidate representations.

See [verification and evidence](verification-and-evidence.md) for choosing checks and deciding which results to reuse.

Can a reviewer distinguish intentional changes from preserved behavior? Point to the request, reproducible examples and any untested conditions through supported channels.

## Review

Focus scrutiny on the consequences of failure. Follow required reviews even when tests pass. For a reported regression, compare the same case on both versions. Correct only within the authorized scope and revalidate the changed candidate.

If blocked, preserve the candidate, finding and available evidence. State what remains unknown and who can authorize the next step. A blocked review is neither approval nor proof of a defect.

## Integrate

Confirm the result still matches the reviewed candidate and delivery is authorized. Keep links to reusable evidence in the existing change record rather than copying logs.

## Improve the workflow

Use evidence from real changes to identify avoidable rework. Compare similar outcomes, account for escaped defects and keep only practices whose benefits justify their cost. Missing measurements remain unknown.

See [governance](../../GOVERNANCE.md) for review and adoption policy and [engineering philosophy](../philosophy.md) for the reasoning behind deterministic checks.
