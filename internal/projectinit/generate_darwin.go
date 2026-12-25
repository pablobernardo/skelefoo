//go:build arm64 && !ios

package projectinit

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

const (
	anchorFlags = readDirFlags
	entryFlags  = unix.AT_SYMLINK_NOFOLLOW
)

func requireLocal(fd int) error {
	var stat unix.Statfs_t
	if err := unix.Fstatfs(fd, &stat); err != nil {
		return err
	}
	if stat.Flags&unix.MNT_LOCAL == 0 {
		return errors.New("generation requires a local filesystem")
	}
	return nil
}

// Exclusivity protects the destination, not the source. The operator must
// control the workspace until publication completes.
func publish(parent *os.File, stage, destination string) error {
	fd := int(parent.Fd())
	return unix.RenameatxNp(fd, stage, fd, destination, unix.RENAME_EXCL)
}
