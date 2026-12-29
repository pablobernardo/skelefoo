.PHONY: build install

# Reject relative HOME before Go itself can write telemetry in the checkout.
build install:
	case "$$HOME" in /*) ;; *) echo "$@" "requires an absolute HOME" >&2; exit 1 ;; esac
	export GOTOOLCHAIN=local GOPROXY=off GOFLAGS=-mod=readonly; \
	GOOS="$$(go env GOHOSTOS)" && GOARCH="$$(go env GOHOSTARCH)" && \
	export GOOS GOARCH && go run ./scripts/dev.go "$@"
