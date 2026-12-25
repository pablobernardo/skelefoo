# SkeleFoo

**Deterministic engines. Composable tools. Intelligence on demand.**

SkeleFoo brings together engineering practices and developer tools for Skele projects. It covers both how we build software and how our products expose capabilities to people and agents.

**Status — FOO-000 accepted; FOO-001 implemented (unreleased).** The standalone Go CLI provides help and version only. Standards remain proposals unless explicitly adopted.

## Try the CLI

With Go 1.22 or later installed, build from the repository root using only the standard library:

```sh
GOTOOLCHAIN=local GOPROXY=off go build -o skelefoo ./cmd/skelefoo
./skelefoo --help
./skelefoo version             # dev
./skelefoo help --format json
```

The executable also works offline outside the repository. Human output is the default. `--format json` returns one v1 JSON object on stdout, even for usage errors, and leaves stderr empty. Exit `0` means success; exit `1` means an output write failed (discard any partial output); exit `3` means an unknown command, invalid argument or invalid format. See [FOO-001](docs/odd/FOO-001.md) for the contract.

## What we want to make easier

- Start a project with conventions appropriate to its stack, maturity and risks.
- Adopt those conventions gradually in existing repositories, preserving local decisions.
- Estimate review effort before changes become difficult to split.
- Install reusable skills from Skele and third-party repositories without requiring Node.js or npx for the installer itself.

Skill management and standards validation are future work. Any future network operations, such as retrieving a remote skill, must be explicit. Consumer applications remain independent of SkeleFoo at build and runtime.

## Start here

1. Explore the [philosophy](docs/philosophy.md), [engineering patterns](docs/engineering/intelligent-tooling.md) and [roadmap](docs/design.md).
2. Read the [assessment findings](docs/odd/FOO-000.md) and their limits.
3. Check [governance](GOVERNANCE.md) before proposing a rule or publishing work.

See the [task index](docs/odd/README.md) for status. Agent instructions live in [AGENTS.md](AGENTS.md).
