.PHONY: build install

build install:
	case "$$HOME/" in */../*) echo "refusing ambiguous HOME containing .." >&2; exit 1 ;; esac
	case "$$HOME" in /*) ;; *) echo "$@" "requires an absolute HOME" >&2; exit 1 ;; esac
	GOTOOLCHAIN=local GOPROXY=off GOENV=off GOFLAGS='' GOOS='' GOARCH='' go run ./scripts/dev.go "$@"
