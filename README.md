# SkeleFoo

**Deterministic engines. Composable tools. Intelligence on demand.**

SkeleFoo brings together engineering practices and developer tools for Skele projects. It covers both how we build software and how our products expose capabilities to people and agents.

**Status — Unreleased.** The offline Go CLI provides discovery, version information and read-only local skill inspection and installation previews. Standards remain proposals unless explicitly adopted.

## Try the CLI

Build from the repository root with Go 1.22 or later. The offline build requires the pinned YAML module in the Go module cache:

```sh
GOTOOLCHAIN=local GOPROXY=off go build -o skelefoo ./cmd/skelefoo
./skelefoo --help
./skelefoo version             # dev
./skelefoo help --format json
```

The executable works offline outside a repository. Human output is the default. Use `--format json` for one v1 JSON object on stdout, including usage diagnostics. Exit codes: `0` success, `1` input or local failure (discard incomplete output), `2` completed preview with conflicts, `3` incorrect usage. See [CLI basics](docs/odd/FOO-001.md).

### Inspect a local skill

Point to one directory containing `SKILL.md`, not a repository of skills. The target is a **root**: the following preview proposes `./my-skills/example-skill`. It never installs anything.

```sh
./skelefoo skills inspect ./example-skill
./skelefoo skills install ./example-skill --target ./my-skills --dry-run --format json
```

See [inspection and preview](docs/odd/FOO-002A.md) for accepted inputs and limitations.

## What we want to make easier

- Start a project with conventions appropriate to its stack, maturity and risks.
- Adopt those conventions gradually in existing repositories, preserving local decisions.
- Estimate review effort before changes become difficult to split.
- Install reusable skills from Skele and third-party repositories without requiring Node.js or npx for the installer itself.

Writing skills and validating standards are future work. Any future network operations, such as retrieving a remote skill, must be explicit. Consumer applications remain independent of SkeleFoo at build and runtime.

## Start here

1. Explore the [philosophy](docs/philosophy.md), [engineering patterns](docs/engineering/intelligent-tooling.md) and [roadmap](docs/design.md).
2. Read the [assessment findings](docs/odd/FOO-000.md) and their limits.
3. Check [governance](GOVERNANCE.md) before proposing a rule or publishing work.

See the [task index](docs/odd/README.md) for status. Agent instructions live in [AGENTS.md](AGENTS.md).
