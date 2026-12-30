//go:build darwin && arm64 && cgo && !ios

package main

import (
	"crypto/rand"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"aead.dev/minisign"
)

func TestRollbackLayoutsCLI(t *testing.T) {
	root := nativeIntegrationRoot(t)
	source, err := filepath.Abs("../..")
	requireFixture(t, err)
	public, _, err := minisign.GenerateEdDSAKey(rand.Reader)
	requireFixture(t, err)
	overlay := installIntegrationOverlay(t, root, source, public.String(), nil)
	binary := filepath.Join(root, "skelefoo")
	build := exec.CommandContext(t.Context(), "go", "build", "-overlay", overlay, "-ldflags", "-X main.version=v0.3.0", "-o", binary, ".")
	build.Env = append(build.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off", "GOENV=off", "GOTELEMETRY=off", "GOFLAGS=-mod=readonly")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build rollback layout fixture: %v\n%s", err, output)
	}
	contents, err := os.ReadFile(binary)
	requireFixture(t, err)

	for _, tc := range []struct{ name, layout, target, message string }{
		{"historical layout", "managed", "", "A one-time migration is required before automatic updates."},
		{"external layout", "external bin link", "", "Use the external package manager to update this installation."},
		{"incompatible registration", "old record", "", "This registration does not support automatic updates. Keep the existing installation."},
		{"stale executable", "previous", "", "The active link, running executable and reported version do not agree."},
		{"no previous version", "registered", "", "No valid previous version is registered for rollback."},
		{"not the retained target", "previous", "v0.1.0", "Only the registered previous version can be reactivated."},
		{"pending transition", "pending", "", "Recovery is required. Preserve the installation before proceeding. Run recover separately from a trusted release build."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, launch := previewFixture(t, contents, tc.layout)
			if tc.name == "stale executable" {
				launch = filepath.Join(home, ".skele", "foo", "versions", "v0.2.0", "skelefoo")
			}
			before := previewTree(t, home)
			args := []string{"rollback", "--yes"}
			if tc.target != "" {
				args = append(args, "--to", tc.target)
			}
			human := runIntegrationCommand(t, integrationCommand(t, home, home, offlineSandbox, launch, args...))
			human.want(t, 2, "", "Error: "+tc.message+"\nNext: skelefoo help rollback\n")
			requireUnchangedIntegrationTree(t, home, before)
			got := runIntegrationCommand(t, integrationCommand(t, home, home, offlineSandbox, launch, append(args, "--format", "json")...))
			wantNativeMutationJSON(t, got, "rollback", 2, "rollback.blocked", tc.message, nil)
			requireUnchangedIntegrationTree(t, home, before)
		})
	}
}
