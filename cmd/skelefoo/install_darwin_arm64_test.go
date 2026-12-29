//go:build cgo && !ios

package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/pablobernardo/skeleupdate"
)

func TestInstallParents(t *testing.T) {
	for _, tc := range []struct {
		name   string
		linked string
	}{
		{"fresh HOME", ""},
		{"linked HOME", "."},
		{"linked state parent", ".skele"},
		{"linked launcher ancestor", ".local"},
		{"linked launcher parent", ".local/bin"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			requireFixture(t, err)
			home := filepath.Join(root, "home")
			outside := filepath.Join(root, "outside")
			if tc.linked == "." {
				requireFixture(t, os.Mkdir(outside, 0o700))
				requireFixture(t, os.Symlink(outside, home))
			} else {
				requireFixture(t, os.Mkdir(home, 0o700))
				if err := prepareInstallParents(home, false); errors.Is(err, errors.ErrUnsupported) {
					t.Skipf("no supported APFS fixture: %v", err)
				} else {
					requireFixture(t, err)
				}
				if tc.linked != "" {
					requireFixture(t, os.Mkdir(outside, 0o700))
					path := filepath.Join(home, tc.linked)
					requireFixture(t, os.MkdirAll(filepath.Dir(path), 0o700))
					requireFixture(t, os.Symlink(outside, path))
				}
			}
			before := previewTree(t, root)
			if tc.linked != "" {
				if err := prepareInstallParents(home, true); err == nil {
					t.Fatal("an unsafe parent path must block creation")
				}
				if after := previewTree(t, root); !reflect.DeepEqual(before, after) {
					t.Fatalf("unsafe preparation changed the fixture: before %v, after %v", before, after)
				}
				return
			}
			cfg := skeleupdate.InspectConfig{Product: "skelefoo", Executable: "skelefoo", Home: filepath.Join(home, ".skele/foo"), Launcher: filepath.Join(home, ".local/bin/skelefoo")}
			info, err := inspectOfficialInstall(home, cfg)
			if err != nil || info.Status != skeleupdate.Absent || !reflect.DeepEqual(before, previewTree(t, root)) {
				t.Fatalf("read-only inspection: got %+v, %v; want absent with an unchanged tree", info, err)
			}
			requireFixture(t, prepareInstallParents(home, true))
			for _, name := range []string{".skele", ".local", ".local/bin"} {
				info, err := os.Lstat(filepath.Join(home, name))
				if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
					t.Fatalf("%s: got %v, %v; want physical 0700 directory", name, info, err)
				}
			}
			for _, path := range []string{cfg.Home, cfg.Launcher, cfg.Launcher + "-dev"} {
				if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("parent preparation must not create %q: %v", path, err)
				}
			}
		})
	}
}
