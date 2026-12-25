# Tools for people, automation and agents

Proposed patterns for [the seven principles](../philosophy.md). Select the rows relevant to an actual capability. Examples are design probes, not a released protocol.

## Example — a turn with optional narration

A model proposes an action for turn 14. The engine checks actor permissions, turn number, movement and available resources. It rejects a stale proposal if another player has advanced the game. A legal action is resolved using the game rules and any recorded random outcomes. The engine persists the resulting event once. Narration consumes that event.

A failed narrator can be retried without replaying the action. An independent test supplies a fixed event sequence, then compares the expected state with and without narration. The prose can differ. The authoritative state must agree. Games requiring live model decisions should declare what pauses when that dependency fails.

## Candidate profiles

| Capability | Candidate guarantee when adopted | Independent check |
| --- | --- | --- |
| Automated CLI | A caller can distinguish results from diagnostics and identify failures without parsing translated prose. | Run success, invalid input and unavailable dependency cases in a clean environment. |
| Agent discovery | Published discovery describes the available operations and their constraints. | Compare the command registry, help and examples with the implementation. |
| Multiple interfaces | Shared operations enforce the same domain rules within each caller's permitted scope. | Exercise equivalent inputs through each exposed adapter. Check restricted operations separately. |
| Stateful execution | Only an authorized, current operation can change authoritative state. | Try stale, denied and repeated requests. Check state and external effects. |
| Artifact production | Source, draft, output and evidence have distinct roles. | Trace an output to inputs and verify declared integrity and format guarantees. |
| Optional intelligence | The documented fallback works without a model. | Substitute an unavailable provider and compare the promised behavior. |
| Required intelligence | An unavailable provider returns an explicit outcome without inventing success. | Simulate failure or timeout and check persisted state and charges known to the tool. |
| Simulation | Replay guarantees and sources of randomness are stated. | Reuse recorded outcomes or a supported seed and compare the declared invariants. |

## Contracts and discovery

Use a single authoritative definition of operations where practical. CLI, API, MCP and UI adapters may expose different subsets. Preserve protocol-specific error and streaming conventions. Share the underlying business rules. Test documented examples against the same fixtures.

### Proposed CLI profile for SkeleFoo

FOO-001 will refine this proposal based on an existing CLI contract. It does not change existing projects or prescribe formats for MCP, APIs or other interfaces.

Use the same command definitions for human help and `help --format json`. Advertise only implemented commands, with arguments, constraints, effects, prerequisites, output formats, exit codes and stable error identifiers.

Human output is the default. In JSON mode, emit exactly one JSON document on stdout on success or failure, without terminal formatting, and leave stderr empty. Keep human diagnostics outside JSON mode.

Illustrative inspection (exit 0):

```json
{
  "api_version": "v1",
  "command": "skills.inspect",
  "ok": true,
  "result": { "name": "example-skill", "requirements": [] }
}
```

Illustrative installation refusal (exit 1):

```json
{
  "api_version": "v1",
  "command": "skills.install",
  "ok": false,
  "error": {
    "id": "skill.destination-conflict",
    "message": "The destination already exists."
  }
}
```

Use `ok` to distinguish a completed command with a `result` from a failed command with an `error`. Branch on `error.id`, not the human-readable `error.message`. A successful query can report an unavailable target with `ok: true` and exit 2. That is a negative operational outcome, not a failure to run the query.

| Exit | Meaning |
| --- | --- |
| 0 | Success or effective validation |
| 1 | Invalid input, verification mismatch or local failure |
| 2 | Valid but not currently effective, unavailable or blocked |
| 3 | Usage error, such as an unknown command, flag or format |

Within an `api_version`, allow additive fields but do not remove, rename or change the types of existing fields. Breaking changes require a new contract version independent of the executable version.

## Intent, authority and effects

Inspection describes an input. Validation checks rules. Preflight checks current prerequisites. A plan describes expected effects. A dry run previews without committing the declared changes. Simulation models behavior under assumptions. Verification checks actual outcomes. Implement the subset that answers a real user question.

A proposal carries no authority by itself. Evaluate actor, operation, target, inputs, current state and budget at execution. Existing policy can authorize routine work. Reassess material changes after preview or approval. A tool can enforce only its own boundary. Keep broader agent permissions separate.

For skill installation, inspect an inert fixture before writing. A preview must leave the destination untouched and run no hooks. If the destination changes between preview and execution, recheck ownership and collision rules. A digest identifies content. Trust in instructions is a separate decision.

## Resource limits and model boundaries

Distinguish review estimates from execution limits. For applicable budgets, identify the unit, scope, accounting source and behavior at exhaustion. Consider tokens, money, wall time, attempts, concurrency, storage or compute only where they matter. Bound retries within the same allowance. Report unknown usage as unknown. An estimated monetary cost cannot guarantee a hard cap.

Keep provider-specific choices at the integration boundary. A simple external command can suffice. Add a provider abstraction only when multiple implementations or testing needs justify it. Treat returned content as a proposal. Validate it before execution. Preserve drafts when useful and permitted. Avoid logging sensitive inputs by default.

## Evidence and artifacts

Identify the editable source of truth. When useful, record input references, format version, producer version, integrity and validation outcome in the product's own manifest. Keep portable content separate from machine-specific settings. A shared package format is optional.

Determinism concerns defined outputs under fixed conditions. Reproducibility requires enough recorded conditions to repeat work. Traceability identifies origins. Verification tests a stated property. A render may allow numerical tolerance. A generated image may pass structural checks while its visual quality remains unassessed. Record those limits explicitly.
