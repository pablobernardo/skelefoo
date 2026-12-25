# Engineering philosophy

**Deterministic engines. Composable tools. Intelligence on demand.**

> We build specialized tools that capable AI agents can use, rather than building specialized AI agents for every problem.

People and automation should have access to the same well-defined capabilities where their permissions allow it. The product owns its rules and state. A model can contribute ideas, interpretation or decisions within a declared scope.

These seven principles guide design reviews. They become enforceable only through applicable, explicitly adopted requirements. See [governance](../GOVERNANCE.md).

| Principle | Design question | Practical consequence |
| --- | --- | --- |
| P01 · Deterministic foundations | What decides whether an operation is valid? | Let the domain engine enforce rules. Identify the authoritative state and the inputs that affect it. |
| P02 · Intelligence on demand | What improves when a model participates? | Isolate the task that benefits. Make the dependency and its absence explicit for each operation. |
| P03 · Explicit contracts | How can a caller discover and use a capability? | Define inputs, results, errors and compatibility. Prefer a CLI for automation where appropriate. |
| P04 · Bounded execution | Who can do what, with which resources? | Enforce permissions and limits at the execution boundary. Minimize access and disclosure by default. |
| P05 · Verifiable outcomes | What can an independent check establish? | Test observable guarantees. State what still requires human judgment. |
| P06 · Local-first and composable | What can run or be reused independently? | Avoid unnecessary remote services. Let users retain and exchange usable artifacts. |
| P07 · Progressive complexity | Which demonstrated need justifies this abstraction? | Keep administrative, documentation and coordination costs proportional to the benefit. Start small and share examples and tests before extracting libraries. |

## Three independent uses of AI

| Mode | Question | Example |
| --- | --- | --- |
| Development | How was the product built? | An agent writes tests. Running them needs no model. |
| Authoring | How was the input created? | A model drafts a campaign. The engine can load its validated content offline. |
| Runtime | What does this operation need now? | A player requests live narration. Its availability is separate from the ability to resolve a turn. |

A product may use any combination. Document dependencies at the operation where they matter. For a required model, explain the unavailable state. For an optional model, describe what still works. A local model also consumes resources and can be unavailable.

## Technology choices

Prefer Go for portable engines, standalone CLIs and orchestrators when it fits. Native APIs, creative tools, existing runtimes and user workflows can justify other choices. A desktop recorder can expose a native UI. A data service can prioritize an API. Neither choice implies a second interface.

Keep product builds and execution independent of SkeleFoo. Share conventions before code. Extract implementation only after several projects demonstrate compatible needs and a clear maintenance benefit. No common runtime, agent orchestrator or provider gateway is assumed.

See [engineering patterns](engineering/intelligent-tooling.md) for examples and independent checks.
