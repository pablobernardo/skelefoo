# Development workflow

Status: Recommended practice · Voluntary adoption

Use the project's existing controls and records. These practices add no approval gates.

## Agree on the outcome

The maintainer sets the outcome and limits. The agent checks the baseline, affected consumers and prior decisions. Estimate three budgets separately: engineering to build and maintain the product, verification to prepare, run and clean up checks and preserve evidence, and review to understand the change independently and decide. Line count alone predicts none of them. Watch for costs shifted between budgets; remove a step only if its guarantee still holds.

If the request already defines scope, acceptance and permissions, proceed. Otherwise propose only what's missing. For example, proposal A adds examples to global help and checks that JSON and exit codes stay unchanged. If both parties can identify the exact proposal, a brief reply works:

> Authorize A as written. Edit and test locally. Stop before committing.

Resolve routine failures within scope without asking again. Pause affected work at required stops or when scope or authority becomes unclear.

## Check and review

Prefer deterministic checks through the public interface. For a wording fix, inspect the diff and links. For a shared parser, compare affected commands against the baseline, including diagnostics and unintended writes on rejection.

Stabilize one outcome with its tests and documentation. Where permitted, complete applicable independent verification before final review. Reuse [evidence](verification-and-evidence.md) only while the candidate, inputs, scope and conditions it covers still match.

Show reviewers what should change, what must stay compatible and how to reproduce the comparison. Use permitted channels. Confirm the base, exact tree and included paths. Include intended new files; exclude unrelated work and private records.

If local commits are authorized and the project permits it, review the verified delivery range directly after confirming its tree. Don't assume identical diffs transfer approval between review targets. Follow required reviews and recheck affected behavior after authorized corrections.

Treat a finding as a claim to test. A blocked review is neither approval nor proof of a defect. Even decisive counterevidence cannot lift an administrative restriction. Preserve the candidate, finding and evidence; identify what remains unresolved and who can act.

## Hand off or finish

For work spanning sessions, link the request, decisions and evidence in the existing record. Note open questions. On resumption, check the current tree and authorization against those sources. Session memory helps locate them but grants no permission.

Tailor the report to the decision. A wording fix may need only the result and check. For acceptance, identify the candidate, evidence, limitations and decision needed. If none is needed, don't ask for confirmation.

Technical approval is not acceptance. Before integration, confirm delivery authorization and match the result to the reviewed candidate.

Keep practices whose benefits justify their cost. Compare similar changes, including rework and defects discovered after delivery. A shorter review that missed a regression may cost more overall. Missing measurements are unknown, not zero.

See [governance](../../GOVERNANCE.md) and [engineering philosophy](../philosophy.md).
