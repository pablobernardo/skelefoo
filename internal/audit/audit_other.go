//go:build !aix && !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !solaris

package audit

import "errors"

// Inspect rejects inspection on platforms without the required no-follow operations.
func Inspect(string) (Report, error) {
	return Report{}, errors.New("project inventory is not supported on this platform")
}
