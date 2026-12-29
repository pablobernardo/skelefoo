//go:build !darwin || !arm64 || !cgo || ios

package main

import "errors"

const supportsActivation = false

func installTerminal() bool { return false }

func externalInstallBootstrap(string) bool { return false }

func prepareInstallParents(string, bool) error { return errors.ErrUnsupported }
