//go:build darwin || linux

package projectinit_test

import (
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/pablobernardo/skelefoo/internal/projectinit"
)

func TestRejectFIFO(t *testing.T) {
	in := fixture(t)
	if err := os.MkdirAll(in.Destination, 0o700); err != nil {
		t.Fatal(err)
	}
	in.Destination += "/pipe"
	if err := syscall.Mkfifo(in.Destination, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := projectinit.Preview(in); err == nil || !strings.Contains(err.Error(), "not a regular file or directory") {
		t.Fatalf("want FIFO rejection, got %v", err)
	}
	if info, err := os.Lstat(in.Destination); err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		t.Fatalf("FIFO changed: %v (%v)", info, err)
	}
}
