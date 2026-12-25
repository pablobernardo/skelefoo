//go:build (darwin && !ios) || (linux && !android)

package projectinit_test

import (
	"os"
	"runtime"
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
	operations := []func(projectinit.Input) (projectinit.Plan, error){projectinit.Preview}
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		operations = append(operations, projectinit.Generate)
	}
	for _, operation := range operations {
		if plan, err := operation(in); err == nil || !strings.Contains(err.Error(), "not a regular file or directory") || len(plan.Created) != 0 {
			t.Fatalf("want FIFO rejection, got %v (%v)", err, plan.Created)
		}
	}
	if info, err := os.Lstat(in.Destination); err != nil || info.Mode()&os.ModeNamedPipe == 0 {
		t.Fatalf("FIFO changed: %v (%v)", info, err)
	}
}
