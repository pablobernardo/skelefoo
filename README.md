# SkeleFoo

**Deterministic engines. Composable tools. Intelligence on demand.**

SkeleFoo brings together engineering practices and developer tools for Skele projects. It covers both how we build software and how our products expose capabilities to people and agents.

**[v0.5.0](https://github.com/pablobernardo/skelefoo/releases/tag/v0.5.0) is an experimental release for Apple silicon Macs.** The CLI works offline by default. It can inspect local skills, preview skill installations, and preview or generate Go CLI projects. Standards remain proposals unless explicitly adopted.

**[New in v0.5.0](docs/odd/FOO-REL-006.md):** inventory a local project with `audit` and consult updated verification guidance. The [optional guidance skill](docs/user/README.md#optional-skelefoo-guidance) is available separately from this repository.

## Try the CLI

Already installed? Run these from any directory. You don't need Go, a repository or a network connection.

```sh
skelefoo version
skelefoo --help
```

Expect `v0.5.0` and a list of commands. Try `skelefoo help init`, `skelefoo skills --help` or `skelefoo guides list`.
Start with a [project preview](#preview-or-generate-a-new-go-cli) or [inspect a skill](#inspect-a-local-skill).

### Installation

Get the Darwin ARM64 archive and `SHA256SUMS` from the [v0.5.0 release](https://github.com/pablobernardo/skelefoo/releases/tag/v0.5.0).
In a fresh private directory, check the archive against the trusted release checksum and inspect its contents before extracting it.
Keep `skelefoo`, `LICENSE`, `LICENSE-TEMPLATES` and `THIRD_PARTY_NOTICES` together in a new directory.
Stop on discrepancies or a macOS security warning. This build is not notarized.
Use the full path to the executable instead of `skelefoo` below if its directory isn't on your `PATH`.

This checkout adds [authenticated first installation](docs/user/README.md#install-an-authenticated-release),
[authorized updates](docs/user/README.md#apply-an-update),
[offline rollback](docs/user/README.md#roll-back-to-the-retained-release) and
[offline recovery](docs/user/README.md#recover-an-interrupted-transition).
These operations are absent in the published v0.5.0 binary and disabled until
a release build pins the production public identity.
Portable use and `make install` for `skelefoo-dev` are separate workflows.

### Inventory an existing project

Run `skelefoo audit .` from the project directory.
The report groups local structural facts without running the project or writing files.
See the [audit examples and JSON contract](docs/user/README.md#inventory-an-existing-project).

### Preview or generate a new Go CLI

Work in a private local directory you control. Use physical paths without symbolic links or `..`.
First, **preview without writing**:

```sh
skelefoo init ./example --profile go-cli --name Example \
  --id example --module example.com/example --dry-run
```

Look for the `skelefoo/go-cli@1` plan and review the listed paths. Add `--verbose` for planned SHA-256 digests. Nothing is written.
[Understand the arguments and generate your project](docs/user/README.md#plan-your-first-project).
Generation requires a new destination, even if an empty directory passes preview.

### Inspect a local skill

Point `skelefoo skills inspect ./example-skill` at one directory containing `SKILL.md`.
[Create a sample and preview its installation](docs/user/README.md#inspect-a-local-skill).
Inspection does not certify safety. Actual skill installation is unavailable.

### Automation and troubleshooting

Use `skelefoo help --format json` for discovery. See [JSON, exit codes and recovery](docs/user/README.md#automation-and-troubleshooting).

See [update statuses and errors](docs/user/README.md#check-for-updates).
Use [`update --dry-run`](docs/user/README.md#preview-an-update) to check whether a release could apply, or add `--to vX.Y.Z` to preview an exact newer target. Check and preview never download release assets or change the installation.

## Build and test from source

Follow the [developer guide](docs/developer/README.md) for the offline build, tests and a tour of the implementation.

## What we want to make easier

- Start a project with conventions appropriate to its stack, maturity and risks.
- Adopt those conventions gradually in existing repositories, preserving local decisions.
- Estimate review effort before changes become difficult to split.
- Install reusable skills from Skele and third-party repositories without requiring Node.js or npx for the installer itself.

Writing skills and validating standards are future work. There is no `adopt` command in v0.5.0. Any future network operations, such as retrieving a remote skill, must be explicit. Consumer applications remain independent of SkeleFoo at build and runtime.

## Start here

Browse the [documentation by task and reader](docs/README.md).

1. Explore the [philosophy](docs/philosophy.md), [engineering patterns](docs/engineering/intelligent-tooling.md) and [roadmap](docs/design.md).
2. Read the [assessment findings](docs/odd/FOO-000.md) and their limits.
3. Check [governance](GOVERNANCE.md) before proposing a rule or publishing work.

See the [task index](docs/odd/README.md) for status. Agent instructions live in [AGENTS.md](AGENTS.md).

## Licensing

The original SkeleFoo engine, CLI, implementation, validators and engineering
documentation are covered by the [MIT License](LICENSE). The original built-in
[starter templates](internal/projectinit/starter/) are instead covered by
[0BSD](LICENSE-TEMPLATES), including their text and code in generated files.
You can use them in private, proprietary, commercial or open source projects
without attribution for those templates. SkeleFoo does not choose a license
for your project.

[Third-party materials](THIRD_PARTY_NOTICES) and external templates retain
their own terms. User content remains subject to its owners' rights. Neither
license grants rights to brand assets or trademarks.

## Built with Gentle AI

SkeleFoo is being built with [Gentle AI](https://github.com/Gentleman-Programming/gentle-ai#built-with-gentle-ai).

<a href="https://github.com/Gentleman-Programming/gentle-ai">
  <img width="220" src="https://raw.githubusercontent.com/Gentleman-Programming/gentle-ai/main/docs/assets/brand/built-with-gentle-ai.png" alt="Built with Gentle-AI" />
</a>
