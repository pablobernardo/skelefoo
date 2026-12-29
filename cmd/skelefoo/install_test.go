package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/pablobernardo/skeleupdate"
)

func TestInstallConfirmation(t *testing.T) {
	cfg := skeleupdate.InspectConfig{Launcher: "/fixture/.local/bin/skelefoo", Home: "/fixture/.skele/foo"}
	const prompt = `Install SkeleFoo v1.2.3 at "/fixture/.local/bin/skelefoo" and "/fixture/.skele/foo"? [y/N] `
	for _, tc := range []struct {
		name, answer string
		want         bool
	}{
		{"explicit approval", "y\n", true},
		{"explicit full approval", "YES\n", true},
		{"empty answer defaults to no", "\n", false},
		{"declined", "no\n", false},
		{"closed before a complete answer", "y", false},
		{"ambiguous answer", "yes please\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output strings.Builder
			got, err := confirmInstall(strings.NewReader(tc.answer), &output, "Install SkeleFoo v1.2.3", cfg)
			if err != nil || got != tc.want || output.String() != prompt {
				t.Fatalf("approval=%t, err=%v, prompt=%q; want %t, nil, %q", got, err, output.String(), tc.want, prompt)
			}
		})
	}
}

func TestInstallMaterials(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	requireFixture(t, err)
	physical := filepath.Join(root, "download")
	requireFixture(t, os.Mkdir(physical, 0o700))
	exe := filepath.Join(physical, "skelefoo")
	requireFixture(t, os.WriteFile(exe, []byte("not executed"), 0o700))
	alias := filepath.Join(root, "skelefoo")
	if err := os.Symlink(exe, alias); err != nil {
		t.Skipf("symlink creation unavailable: %v", err)
	}
	const archive = "skelefoo_v1.2.3_darwin_arm64.tar.gz"
	for _, name := range []string{archive, "SHA256SUMS", "SHA256SUMS.minisig"} {
		requireFixture(t, os.WriteFile(filepath.Join(root, name), nil, 0o600))
	}
	t.Run("does not search beside invocation alias", func(t *testing.T) {
		if dir, err := installMaterials(alias, "v1.2.3"); dir != "" || !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("directory=%q, err=%v; want missing exact archive", dir, err)
		}
	})
	requireFixture(t, os.WriteFile(filepath.Join(physical, archive), nil, 0o600))
	requireFixture(t, os.WriteFile(filepath.Join(physical, "SHA256SUMS"), nil, 0o600))
	t.Run("rejects symlinked signature", func(t *testing.T) {
		requireFixture(t, os.Symlink(filepath.Join(root, "SHA256SUMS.minisig"), filepath.Join(physical, "SHA256SUMS.minisig")))
		if dir, err := installMaterials(alias, "v1.2.3"); dir != "" || err == nil || !strings.Contains(err.Error(), "not a regular distribution file") {
			t.Fatalf("directory=%q, err=%v; want non-regular signature", dir, err)
		}
	})
	// Use a second bootstrap directory; the first fixture remains untouched.
	verified := t.TempDir()
	verified, err = filepath.EvalSymlinks(verified)
	requireFixture(t, err)
	for _, name := range []string{"skelefoo", archive, "SHA256SUMS", "SHA256SUMS.minisig"} {
		requireFixture(t, os.WriteFile(filepath.Join(verified, name), nil, 0o600))
	}
	target := filepath.Join(root, "verified")
	requireFixture(t, os.Symlink(filepath.Join(verified, "skelefoo"), target))
	t.Run("selects only the exact archive at the resolved path", func(t *testing.T) {
		if dir, err := installMaterials(target, "v1.2.3"); dir != verified || err != nil {
			t.Fatalf("directory=%q, err=%v; want %q", dir, err, verified)
		}
		if dir, err := installMaterials(target, "v1.2.4"); dir != "" || !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("directory=%q, err=%v; want version mismatch to be missing", dir, err)
		}
	})
}

func TestInstallLayoutBlockers(t *testing.T) {
	for _, tc := range []struct {
		name, active, want string
		state              skeleupdate.InstallationStatus
		recover            bool
	}{
		{"vacant enrollment", "", "", skeleupdate.Absent, false},
		{"no pending recovery", "", "No interrupted first installation was found. Recovery does not install a release.", skeleupdate.Absent, true},
		{"first enrollment already pending", "", "First installation is pending. Wait for any active installation process to finish. If it is still pending, run install --recover from a trusted release build.", skeleupdate.RecoveryRequired, false},
		{"first enrollment recovery", "", "", skeleupdate.RecoveryRequired, true},
		{"update pending", "v1.2.3", "A non-enrollment transition is pending. This command can recover first installation only.", skeleupdate.RecoveryRequired, true},
		{"already managed", "v1.2.3", "SkeleFoo v1.2.3 is already managed. First installation does not replace or update it.", skeleupdate.Managed, false},
		{"occupied or historical", "", "An official destination is occupied or inconsistent. Existing and historical installations are not adopted or replaced.", skeleupdate.Inconsistent, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := installLayoutBlocker(skeleupdate.InstallationInfo{Status: tc.state, ActiveTag: tc.active}, tc.recover); got != tc.want {
				t.Fatalf("blocker=%q; want %q", got, tc.want)
			}
		})
	}
}
