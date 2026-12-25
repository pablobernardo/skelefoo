package projectinit

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	displayName = regexp.MustCompile(`^[A-Za-z0-9]+( [A-Za-z0-9]+)*$`)
	productID   = regexp.MustCompile(`^[a-z][a-z0-9]*$`)
	hostLabel   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	modulePart  = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*$`)
	versionLike = regexp.MustCompile(`^v[0-9.]+$`)
	deviceName  = regexp.MustCompile(`(?i)^(aux|con|nul|prn|com[0-9]|lpt[0-9])$`)
)

func validateIdentity(in Input) (string, error) {
	if in.Profile != "go-cli" {
		return "", fmt.Errorf("profile: expected go-cli")
	}
	if len(in.Name) > 128 || !displayName.MatchString(in.Name) {
		return "", fmt.Errorf("name: expected ASCII letters or digits separated by single spaces (up to 128 bytes)")
	}
	executable := strings.ReplaceAll(strings.ToLower(in.Name), " ", "-")
	// cmd and docs collide with root build output; Go skips vendor and testdata.
	if reserved(executable) || executable == "cmd" || executable == "docs" ||
		executable == "vendor" || executable == "testdata" {
		return "", fmt.Errorf("name: reserved executable name %q", executable)
	}
	if len(in.ID) > 248 || !productID.MatchString(in.ID) {
		return "", fmt.Errorf("id: expected a lowercase ASCII letter followed by lowercase ASCII letters or digits (up to 248 bytes)")
	}
	if !validModule(in.Module) {
		return "", fmt.Errorf("module: expected a supported Go module path (domain/path)")
	}
	return executable, nil
}

// Restrict module paths to ordinary DNS domains and safe Go path elements.
// gopkg.in has separate suffix rules and is outside this subset.
func validModule(module string) bool {
	parts := strings.Split(module, "/")
	host := parts[0]
	labels := strings.Split(host, ".")
	if len(parts) < 2 || len(labels) < 2 || len(host) > 253 || host == "gopkg.in" || reserved(host) {
		return false
	}
	for _, label := range labels {
		if !hostLabel.MatchString(label) {
			return false
		}
	}
	for _, part := range parts[1:] {
		if !modulePart.MatchString(part) || strings.HasSuffix(part, ".") || reserved(part) {
			return false
		}
	}
	last := parts[len(parts)-1]
	return !versionLike.MatchString(last) ||
		(last[1] != '0' && last != "v1" && !strings.Contains(last, "."))
}

func reserved(part string) bool {
	base, _, _ := strings.Cut(part, ".")
	return deviceName.MatchString(base)
}
