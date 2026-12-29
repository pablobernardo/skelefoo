//go:build !darwin && !linux

package main

// There is no recognized versioned layout on this platform.
func (p *updatePreviewResult) inspectInstallation(_, _ string) (state, activeVersion, blocker string) {
	return "portable", "", ""
}
