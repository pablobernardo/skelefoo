# Documentation by reader and task

**Proposed recommendations.** Select what helps a real reader. No required directory tree, generator or new review gate.

## Start with the question

- Visitors: use the root README to explain the product, its current limits and the shortest useful first action.
- End users: walk through one successful task. For experienced users, offer short recipes for specific outcomes and recovery.
- Developers and contributors: separate source setup, builds and tests from installation. Link the design and contribution policy.
- Integrators and agents: point to authoritative inputs, outputs, errors, compatibility and side effects. Keep repository instructions separate from product automation.
- Operators and maintainers: explain deployment, recovery and release responsibilities where those exist.

A README may be enough. Add a `docs/README.md` navigation page when readers need different paths.
Possible destinations under `docs/` include `user/`, `developer/`, `reference/`, `integration/` and `operations/`.
Create a page for useful content, never to complete a template.

## Write for a task

Use the Diátaxis distinction when it helps: a tutorial teaches by doing, a how-to solves a task,
a reference states exact facts and an explanation gives reasons. These need not be separate files.

State prerequisites and effects before the command. Give a copyable example, expected result,
limitations, recovery and a next step. Try examples against the named version with disposable inputs.
Use consistent terms. Separate shipped behavior from experiments and plans.

Keep one authority per fact. Adapt the explanation and link to that authority instead of copying a specification.
Keep design decisions in ADRs where used, increment history in ODD, policy in governance,
reusable practices in engineering and identity assets with their brand owner.
Prefer Markdown readable on GitHub without a publishing tool. Select public material explicitly for any other format.

## Adapt to the product

For a [CLI](cli-experience.md), show invocation and exit status; for a library, a minimal caller and supported versions.
For APIs, show requests and error responses; for servers, configuration and recovery.
For graphical apps, show accessible interaction paths; for creative tools, formats, rights and preservation of originals.
For experiments, explain what can be reproduced and what remains uncertain.

## Share a lesson when it matters

At the end of a significant increment, optionally ask:

> Did we learn anything that could prevent future problems in other Skele projects?

If not, nothing needs recording. Otherwise, use an existing issue, task or relevant guide to explain the problem,
where the solution applies, its cost and how to check it. Share only approved, non-sensitive evidence.
For example, archive contents can match while headers expose local metadata. A distribution profile could inspect both.
Follow [Observe → Recommend → Adopt → Enforce](../../GOVERNANCE.md#adoption-without-forced-migration);
an observation is not an ecosystem requirement.

**Future study, not an audit result:** compare real Skele increments to find practices that prevented or resolved
recurring defects, unnecessary reviews, avoidable time and token use, compatibility problems, coordination overhead,
overengineering, security or content loss risks, and distribution or maintenance problems.
Look for counterexamples and distinguish local solutions from transferable ones.
