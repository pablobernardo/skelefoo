//go:build darwin || linux

package skills_test

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/pablobernardo/skelefoo/internal/skills"
)

func TestSpecialEntries(t *testing.T) {
	for _, entry := range []string{"manifest", "resource", "destination"} {
		t.Run(entry, func(t *testing.T) {
			root := physicalTemp(t)
			source := filepath.Join(root, "example")
			target := filepath.Join(root, "install")
			var fifo string
			switch entry {
			case "manifest":
				fixture(t, filepath.Join(source, "notes.txt"), "inert fixture")
				fifo = filepath.Join(source, "SKILL.md")
			case "resource":
				skill(t, source, valid)
				fifo = filepath.Join(source, "resource")
			case "destination":
				skill(t, source, valid)
				fixture(t, filepath.Join(target, "notes.txt"), "inert fixture")
				fifo = filepath.Join(target, "example")
			}
			if err := syscall.Mkfifo(fifo, 0o600); err != nil {
				t.Fatal(err)
			}
			var err error
			if entry == "destination" {
				_, err = skills.Preview(source, target)
			} else {
				_, err = skills.Inspect(source)
			}
			if err == nil || !strings.Contains(err.Error(), "not a regular file") {
				t.Fatalf("got %v; want error for special %s", err, entry)
			}
		})
	}
}
