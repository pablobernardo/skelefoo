# Pragmatic Architecture

> Editorial draft outside Knowledge 0.4.0. ID: `architecture`. Status: `proposed`.
> Catalog summary: Decide where rules belong, what to share and when to separate responsibilities.

Share rules, not layers. Separate responsibilities, not directories. Abstract when the need is real.

## What changes together?

Keep decisions that change for the same reason together. A small tool may need only a few functions in one package. Separate responsibilities when changing one repeatedly disturbs another. Changing a diagnostic's wording, for example, should not require editing the rule that rejects an invalid request.

Choose technology for the product's needs. A desktop framework can handle interaction without deciding which documents are valid. Neither the framework nor the language dictates a package layout or a second interface.

## Who owns the rule?

Find where the product already decides whether an operation may proceed. A CLI can call a concrete engine directly. If a GUI adds the same operation, let both call the same validation logic. The GUI can flag an error early, but execution still checks the request and the caller's authority.

Let each interface translate its inputs into values the engine understands, so the engine need not import a GUI framework or parse CLI flags. For differences in exposed operations, permissions and results, see [Tools for people, automation and agents](../engineering/intelligent-tooling.md).

## What should be shared?

- Within one product, an internal package can serve several interfaces that ship together.
- Across independent products, consider a process boundary with structured results and documented errors when separate releases or isolation matter.
- Extract a library when consumers need compatible behavior in the same process and the benefit justifies maintaining a shared API.

When a second renderer arrives, compare the actual rules. Both might share chapter ordering but need different layout decisions. Share the ordering rule without forcing both through a common rendering interface.

## Which dependencies get in the way?

Make relevant effects explicit when they affect safety, reuse or verification. If a plan depends on today's date, passing the date as an argument can make the decision reproducible without a clock interface. Keep platform-specific file access where it protects native security guarantees.

In Go, start with functions, concrete types and explicit parameters. Let the consumer define a small interface when it needs to substitute or isolate a dependency.

## What would the change prove?

Name the guarantee at risk and choose the smallest change that protects it. Compare equivalent requests across interfaces, including rejected requests and their effects. If a project adopts an import restriction, check the relevant build configurations. That check establishes a dependency constraint, not the quality of the design.

Keep the current design when it meets the need. Report unrelated refactoring opportunities separately rather than expanding the authorized scope.
