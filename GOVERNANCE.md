# Governance

The maintainer decides scope, exceptions and publication. A proposed rule becomes a shared default only after review and acceptance. Existing consumer repositories opt in to a specific version.

## Review proportionally

Functional checks exercise behavior. Independent verification checks the result against the request. Technical review looks for defects and risks beyond those checks. Authorization decides whether an action may proceed. None grants the others.

For a small documentation change, inspect the diff and verify references. For changes affecting writes, permissions, external sources or compatibility, include negative tests and independent review of the affected behavior. Reuse evidence only while the candidate, inputs, conditions and scope it covers remain valid. Recheck affected behavior after changes.

An infrastructure outage is not a product defect or a passing review. Report what remains unevaluated. A pending required review still blocks the action it governs. Proportionality never waives mandatory controls.

Keep one independently verifiable outcome together with its tests and documentation. Do not fragment it to meet an arbitrary line count. For stacked changes, inspect both the individual delta and cumulative integration. Report additions and deletions separately and distinguish fixtures and generated content.

### Two future review budgets

- **Engineering review budget:** estimate review effort from risk, complexity, scope and how easily the outcome can be verified.
- **Review infrastructure budget:** check what the chosen reviewer can process given its context, size, time and capacity limits.

A reviewer limit does not measure engineering risk. Neither budget has a calibrated universal threshold. Both are proposed capabilities, not current gates.

## Shared rules

Classify a rule on two independent axes:

- **Nature:** Core principle (design guidance), Recommended practice (preferred approach), Verifiable requirement (observable obligation when adopted), Local decision (left to the consumer) or Deprecated practice (discouraged for new work).
- **Scope:** Ecosystem, Project profile, Technology, Capability or Repository, as applicable.

For example, keeping a preview free of writes can be a Verifiable requirement for a particular Project profile. Scope does not determine enforcement. Reference the decision where it is maintained rather than duplicating it.

For each candidate, identify the problem, applicability, cost, evidence, verification method and exception policy. Prefer a recommendation when judgment is necessary. Remove rules whose upkeep outweighs their demonstrated benefit. A local override must be visible in the effective configuration.

Keep private repository names, internal paths, prompts, logs and customer data out of public evidence. Publish only approved, sanitized summaries. Licensing, releases and changes to hosting require separate decisions.

## Adoption without forced migration

Use four opt-in levels per project or capability. Observe records current behavior. Recommend explains opportunities. Adopt selects conventions and a pinned baseline. Enforce blocks only on explicitly selected requirements with defined applicability and evidence. A new recommendation never changes an existing project's selected baseline automatically.

Report existing deviations separately from regressions in the proposed change. Preserve documented local decisions during upgrades. Contract changes affecting existing consumers need a compatibility plan. A preference for Go, a CLI or a provider adapter is insufficient grounds for a rewrite.

For a future validator, distinguish PASS, FAIL, WARNING, NOT_APPLICABLE and NOT_EVALUATED. A missing prerequisite leaves a check unevaluated. If that check is required for approval, report the unresolved requirement. A passing structural check cannot certify semantic or creative quality.
