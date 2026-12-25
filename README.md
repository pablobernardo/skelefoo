# SkeleFoo

**Deterministic engines. Composable tools. Intelligence on demand.**

SkeleFoo brings together engineering practices and developer tools for Skele projects. It covers both how we build software and how our products expose capabilities to people and agents.

**Status — FOO-000 accepted.** The assessment is complete. Standards remain proposals unless explicitly adopted. The standalone Go CLI is next; no CLI has been released.

## What we want to make easier

- Start a project with conventions appropriate to its stack, maturity and risks.
- Adopt those conventions gradually in existing repositories, preserving local decisions.
- Estimate review effort before changes become difficult to split.
- Install reusable skills from Skele and third-party repositories without requiring Node.js or npx for the installer itself.

The planned Go CLI will work locally. Network operations such as retrieving a remote skill must be explicit. A project can use skill management independently of the engineering standards. Consumer applications remain independent of SkeleFoo at build and runtime.

## Start here

1. Explore the [philosophy](docs/philosophy.md), [engineering patterns](docs/engineering/intelligent-tooling.md) and [roadmap](docs/design.md).
2. Read the [assessment findings](docs/odd/FOO-000.md) and their limits.
3. Check [governance](GOVERNANCE.md) before proposing a rule or publishing work.

See the [task index](docs/odd/README.md) for status. Agent instructions live in [AGENTS.md](AGENTS.md).
