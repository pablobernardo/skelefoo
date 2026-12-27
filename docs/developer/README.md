# Develop SkeleFoo

To run the released CLI without building it, follow the [user guide](../user/README.md).

## Prepare the checkout

From the repository root, use Go 1.24 or later. Check [go.mod](../../go.mod) for pinned versions.
The offline commands below require the YAML and `golang.org/x/sys` modules in your Go module cache.
If they are missing, populate the cache through your usual trusted Go module source before continuing.
Do not change the pinned versions to work around an offline cache miss.

## Build and run

The build writes `./skelefoo`. Check that the path is free first.

```sh
GOTOOLCHAIN=local GOPROXY=off go build -o skelefoo ./cmd/skelefoo
./skelefoo version
./skelefoo help --format json
```

Expect `dev` and a v1 discovery object. The explicit path selects the local build rather than a release on your PATH.

## Test

```sh
GOTOOLCHAIN=local GOPROXY=off go test ./...
```

Expect passing packages for the CLI, project initialization and skills.
For manual checks, run the [user examples](../user/README.md) in a fresh private workspace
using the absolute path to your build. A passing preview on another platform does not demonstrate macOS ARM64 generation.

## Trace a command

1. Start at [main.go](../../cmd/skelefoo/main.go) for command discovery, parsing and output. Human and JSON help share metadata; check the parser as well when changing a flag.
2. Follow [init.go](../../cmd/skelefoo/init.go) into [project initialization](../../internal/projectinit/) to compare planning with writing. The [starter](../../internal/projectinit/starter/) is the source of generated content.
3. For skill inspection and preview, follow [skills.go](../../cmd/skelefoo/skills.go) into [local skill handling](../../internal/skills/).

## Contribute

Read the [design and roadmap](../design.md) for intent and the [task index](../odd/README.md) for implemented scope.
Keep one observable outcome with its tests and documentation. For CLI changes compare stdout, stderr,
exit status and filesystem effects, including rejection. Preserve the v1 contract for existing callers.
See [governance](../../GOVERNANCE.md) for review and authorization and [agent instructions](../../AGENTS.md) for assisted work.

[Documentation index](../README.md)
