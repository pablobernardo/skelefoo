//go:build !aix && !darwin && !dragonfly && !freebsd && !linux && !netbsd && !openbsd && !solaris

package projectinit

import "os"

func openPreviewDir(name string) (*os.File, error) {
	return os.Open(name)
}
