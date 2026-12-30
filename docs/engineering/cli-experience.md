# CLI experience for people and automation

**Proposed recommendations, not a feature list or a mandatory profile.**
These ideas extend the [tooling patterns](intelligent-tooling.md) and [documentation guidance](documentation.md).
They do not change any CLI contract.

## Design general and contextual help together

Start with the task a person wants to complete. General help answers “what can I do?”;
command help answers “what will this do and how do I run it?”.

- Group commands by task. Give each a short verb-led description and a safe first example.
- For a command, show the invocation, required inputs, optional flags, defaults and a copyable example.
  Explain effects before a write, then the expected result and the next step.
- For a command group, list its operations rather than repeating the entire program's help.

For example, consider `help init` and `init --help` as two routes to the same content,
with `help skills` and `help skills inspect` for groups and nested commands.
When adding contextual help to a CLI that previously showed only global help, review parsing and exit-status changes separately from layout changes.

Prefer existing command metadata for names, descriptions and supported options across help and structured discovery.
Check it against actual parsing and execution. Link task guides to the reference rather than maintaining a second grammar.

## Make the outcome visible

A preview should lead with what would change, where and whether anything was written.
Distinguish a valid plan from permission to write: an empty destination may still block creation.
Keep detailed paths and digests available for review.

On success, identify the result and a useful next action. For a warning, explain what was not verified.
For a conflict, name the affected resource and a non-destructive alternative.
For an error, explain what failed, known partial effects and how to recover.
Only claim that nothing changed when the operation can establish that fact.

## Keep color optional

Design readable plain text first. Keep styling separate from content and layout.
Use headings, indentation, labels and short lines that work on narrow terminals.
Consider an accent for commands, restrained headings, neutral arguments and paths,
and labeled success, warning and error states. Check contrast on light and dark backgrounds.

A possible policy is automatic detection per stream, respecting non-empty `NO_COLOR` and avoiding
color in pipes, redirects, CI and limited terminals by default. If explicit controls are warranted,
consider `--color auto|always|never` for human output only. Document precedence and test supported platforms.
Do not depend on color, Unicode symbols or a particular terminal theme to convey meaning.

## Protect automation

Keep stdout and stderr distinct. Preserve structured discovery, established diagnostic routing,
exit codes and machine contracts. Never add presentation escapes to JSON, even with forced human color.
Compare representative invocations before and after a presentation change, checking both streams,
exit status and filesystem effects. Treat changes to accepted syntax or structured output as compatibility decisions.

Suppose only global help should expand. Check that an existing command is now discoverable instead of requiring byte-identical help. If the parser changed, compare affected commands on both versions. Choose relevant cases: `--` before a positional argument, an empty argument, repeated or unknown options, and command help. Preserve unaffected JSON, diagnostics, exit codes and filesystem behavior.
