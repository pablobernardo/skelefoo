.PHONY: build install

build install:
	case "$$HOME" in /*) ;; *) echo "$@" "requires an absolute HOME" >&2; exit 1 ;; esac
	GOTOOLCHAIN=local GOPROXY=off GOFLAGS='' go run ./scripts/dev.go "$@"
