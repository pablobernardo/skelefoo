//go:build cgo && !ios

package main

/*
#include <errno.h>
#include <sys/acl.h>

// A parent with an extended ACL may pass mode checks or give unexpected
// access to newly created children. Do not prepare installation paths there.
static int install_parent_acl(int fd) {
	acl_t acl = acl_get_fd_np(fd, ACL_TYPE_EXTENDED);
	if (acl == NULL) {
		return errno == ENOENT ? 0 : (errno != 0 ? errno : EIO);
	}
	acl_free(acl);
	return EACCES;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

func installTerminal() bool {
	for _, stream := range []*os.File{os.Stdin, os.Stderr} {
		if _, err := unix.IoctlGetTermios(int(stream.Fd()), unix.TIOCGETA); err != nil {
			return false
		}
	}
	return true
}

func externalInstallBootstrap(exe string) bool { return hasHomebrewReceipt(exe) }

// Prepare only the engine's required parents, never its Home or Launcher. Use
// descriptors for the walk and mkdir, so a link can't redirect parent creation.
// Calling the engine by pathname still requires trusted, stable ancestors.
func prepareInstallParents(home string, create bool) error {
	fd, err := openAbsoluteDir(home)
	if err != nil {
		return &os.PathError{Op: "open physical HOME", Path: home, Err: err}
	}
	defer unix.Close(fd)
	var info unix.Stat_t
	if err := unix.Fstat(fd, &info); err != nil {
		return err
	}
	if err := checkInstallParent(fd, info.Dev); err != nil {
		return &os.PathError{Op: "check HOME", Path: home, Err: err}
	}
	// Verify both existing branches before creating either one.
	branches := [][]string{{".skele"}, {".local", "bin"}}
	for _, branch := range branches {
		if err := walkInstallParents(fd, info.Dev, home, false, branch); err != nil {
			return err
		}
	}
	if create {
		for _, branch := range branches {
			if err := walkInstallParents(fd, info.Dev, home, true, branch); err != nil {
				return err
			}
		}
	}
	return nil
}

func walkInstallParents(fd int, device int32, path string, create bool, parts []string) error {
	parent := fd
	defer func() {
		if fd != parent {
			unix.Close(fd)
		}
	}()
	for _, part := range parts {
		path = filepath.Join(path, part)
		next, err := openInstallDirs(fd, false, part)
		if errors.Is(err, unix.ENOENT) {
			if !create {
				return nil
			}
			if err := unix.Mkdirat(fd, part, 0o700); err != nil && !errors.Is(err, unix.EEXIST) {
				return &os.PathError{Op: "create installation parent", Path: path, Err: err}
			}
			next, err = openInstallDirs(fd, false, part)
		}
		if err != nil {
			return &os.PathError{Op: "open installation parent", Path: path, Err: err}
		}
		if fd != parent {
			unix.Close(fd)
		}
		fd = next
		if err := checkInstallParent(fd, device); err != nil {
			return &os.PathError{Op: "check installation parent", Path: path, Err: err}
		}
	}
	return nil
}

func checkInstallParent(fd int, device int32) error {
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil {
		return err
	}
	var fs unix.Statfs_t
	if err := unix.Fstatfs(fd, &fs); err != nil {
		return err
	}
	if stat.Dev != device || fs.Flags&unix.MNT_LOCAL == 0 || fs.Flags&(unix.MNT_IGNORE_OWNERSHIP|unix.MNT_RDONLY) != 0 || unix.ByteSliceToString(fs.Fstypename[:]) != "apfs" {
		return fmt.Errorf("installation parents require one local writable APFS volume with ownership enabled: %w", errors.ErrUnsupported)
	}
	if !ownedInstallEntry(stat) || stat.Mode&0o700 != 0o700 || stat.Mode&0o7000 != 0 ||
		stat.Flags&(unix.UF_IMMUTABLE|unix.SF_IMMUTABLE|unix.UF_APPEND|unix.SF_APPEND|unix.SF_NOUNLINK) != 0 {
		return os.ErrPermission
	}
	if status := C.install_parent_acl(C.int(fd)); status != 0 {
		return syscall.Errno(status)
	}
	return nil
}
