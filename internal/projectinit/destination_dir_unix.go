//go:build aix || darwin || dragonfly || freebsd || linux || netbsd || openbsd || solaris

package projectinit

import (
	"os"

	"golang.org/x/sys/unix"
)

const readDirFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_NOFOLLOW | unix.O_NONBLOCK | unix.O_CLOEXEC

func openPreviewDir(name string) (*os.File, error) {
	fd, err := unix.Open(name, readDirFlags, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: name, Err: err}
	}
	return os.NewFile(uintptr(fd), name), nil
}
