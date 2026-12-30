# Development workflow

Status: Recommended practice · Voluntary adoption

> Editorial draft replacing [Development workflow](../engineering/development-workflow.md) in a future snapshot. Not part of [Knowledge 0.3.0](../user/README.md#read-engineering-guides-offline).

Use the project's existing controls and records. These practices add no approval gates.

## Agree on the outcome

The maintainer sets the outcome and limits. The agent checks the baseline, affected consumers and prior decisions. Estimate effort by contracts at risk and evidence needed, not just line count.

If the request already defines scope, acceptance and permissions, proceed. Otherwise propose only what's missing. For example, proposal A adds examples to global help and checks that JSON and exit codes stay unchanged. If both parties can identify the exact proposal, a brief reply works:

> Authorize A as written. Edit and test locally. Stop before committing.

Resolve routine failures within scope without asking again. Pause affected work at required stops or when scope or authority becomes unclear.

## Check and review

Prefer deterministic checks through the public interface. For a wording fix, inspect the diff and links. For a shared parser, compare affected commands against the baseline, including diagnostics and unintended writes on rejection.

Stabilize one outcome with its tests and documentation. Where permitted, complete applicable independent verification before final review. Reuse [evidence](../engineering/verification-and-evidence.md) only while the candidate, inputs, scope and conditions it covers still match.

Confirm the base, included files and treatment of untracked work. Follow required reviews. Don't assume approval transfers between candidate representations. Compare reported regressions on both versions. Recheck affected behavior after authorized corrections. If blocked, preserve the candidate, finding and evidence; explain what's unknown and who can unblock it.

## Hand off or finish

For work spanning sessions, link the request, decisions and evidence in the existing record. Note open questions. On resumption, check the current tree and authorization against those sources. Session memory helps locate them but grants no permission.

Tailor the report to the decision. A wording fix may need only the result and check. For acceptance, identify the candidate, evidence, limitations and decision needed. If none is needed, don't ask for confirmation.

Technical approval is not acceptance. Before integration, confirm delivery authorization and match the result to the reviewed candidate.

Keep practices that prevent defects or demonstrably reduce rework. See [governance](../../GOVERNANCE.md) and [engineering philosophy](../philosophy.md).
