package skills

import "testing"

func TestRejectResolvedUNC(t *testing.T) {
	// Simulate the result of resolving a relative operand in a UNC working directory.
	if path, err := resolvedLocalPath("//server/share/example", nil); err == nil || path != "" {
		t.Fatalf("accepted resolved UNC path: %q, %v", path, err)
	}
}
