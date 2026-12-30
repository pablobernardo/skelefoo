# FOO-ENG-004 — Review readiness and discrepancy resolution

Proposed edits for Knowledge 0.4.0, not new gates. Apply each passage once and retire both editorial drafts when updating the catalog.

## [Development workflow](development-workflow-proposal.md)

**Agree on the outcome** — replace the sentence starting “Estimate effort”:

Estimate three budgets separately: engineering to build and maintain the product, verification to prepare, run and clean up checks and preserve evidence, and review to understand the change independently and decide. Line count alone predicts none of them. Watch for costs shifted between budgets; remove a step only if its guarantee still holds.

**Check and review** — replace the paragraph starting “Confirm the base”:

Show reviewers what should change, what must stay compatible and how to reproduce the comparison. Use permitted channels. Confirm the base, exact tree and included paths. Include intended new files; exclude unrelated work and private records.

If local commits are authorized and the project permits it, review the verified delivery range directly after confirming its tree. Don't assume identical diffs transfer approval between review targets. Follow required reviews and recheck affected behavior after authorized corrections.

Treat a finding as a claim to test. A blocked review is neither approval nor proof of a defect. Even decisive counterevidence cannot lift an administrative restriction. Preserve the candidate, finding and evidence; identify what remains unresolved and who can act.

**Hand off or finish** — replace the sentence starting “Keep practices”:

Keep practices whose benefits justify their cost. Compare similar changes, including rework and defects discovered after delivery. A shorter review that missed a regression may cost more overall. Missing measurements are unknown, not zero.

## [CLI experience](../engineering/cli-experience.md)

**Protect automation** — after the last paragraph:

Suppose only global help should expand. Check that an existing command is now discoverable instead of requiring byte-identical help. If the parser changed, compare affected commands on both versions. Choose relevant cases: `--` before a positional argument, an empty argument, repeated or unknown options, and command help. Preserve unaffected JSON, diagnostics, exit codes and filesystem behavior.

## [Verification and evidence](../engineering/verification-and-evidence.md)

**Design the comparison** — after the list:

A reviewer reports that `tool show ''` accepts an empty name. Use the simplest setup that can establish the claim. Check that the verifier can run the exact candidate and access the fixture. Pass one empty argument, not zero arguments. Compare both versions from equivalent state.

If the contract requires rejection, success only on the candidate is a regression. Success on both reveals an inherited defect. Rejection on both refutes that specific claim only if the target and conditions match. A different build is inconclusive; a fixture failure before launch says nothing about the parser.

A comparison answers what changed. A permanent regression test protects the contract: after a fix, assert the expected error, exit status and absence of unintended writes.
