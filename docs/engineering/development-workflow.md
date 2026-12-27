# Development workflow

**FOO-ENG-001 · Proposed — Pilot**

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

Before review, confirm the base, exact candidate and included files. Can a reviewer distinguish intentional changes from preserved behavior? Point to the request, reproducible examples and any untested conditions through supported channels.

## Review

Focus scrutiny on the consequences of failure. Follow required reviews even when tests pass. For a reported regression, compare the same case on both versions. Correct only within the authorized scope and revalidate the changed candidate.

If blocked, preserve the candidate, finding and available evidence. State what remains unknown and who can authorize the next step. A blocked review is neither approval nor proof of a defect.

## Integrate

Confirm the result still matches the reviewed candidate and delivery is authorized. Keep links to reusable evidence in the existing change record rather than copying logs.

## Learn from the pilot

Try this on the next 6–10 naturally occurring increments. Use only available observations, such as repeat reviews, post-approval edits, blocked cases, elapsed time or review tokens. Compare similar changes and check for escaped defects before calling a faster process better. Treat missing data as unknown. Keep practices that helped and drop unnecessary steps without weakening required controls.

See [governance](../../GOVERNANCE.md) for review and adoption policy and [engineering philosophy](../philosophy.md) for the reasoning behind deterministic checks.
