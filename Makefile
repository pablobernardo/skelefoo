.PHONY: build install

build install:
	GOTOOLCHAIN=local GOPROXY=off GOFLAGS= go run ./scripts/dev.go "$@"
