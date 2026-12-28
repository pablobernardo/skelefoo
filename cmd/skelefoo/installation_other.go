//go:build !darwin && !linux

package main

// There is no recognized versioned layout on this platform.
func inspectInstallation(_, _ string) (state, activeVersion, blocker string) {
	return "portable", "", ""
}
