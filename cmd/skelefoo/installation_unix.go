//go:build darwin || linux

package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/pablobernardo/skeleupdate"
	"golang.org/x/sys/unix"
)

func (p *updatePreviewResult) inspectInstallation(current, destination string) (state, activeVersion, blocker string) {
	exe, err := os.Executable()
	if err != nil || !filepath.IsAbs(exe) || exe != filepath.Clean(exe) {
		return "portable", "", ""
	}
	home, _ := os.UserHomeDir()
	home = strings.TrimRight(home, "/")
	if filepath.IsAbs(home) && home == filepath.Clean(home) {
		entry := filepath.Join(home, ".local/bin/skelefoo")
		root := filepath.Join(home, ".skele/foo")
		var verifiedAlias bool
		if exe == entry || strings.HasPrefix(exe, root+"/") || invokedFromEntry(exe, entry, &verifiedAlias) {
			return p.inspectVersioned(home, exe, entry, root, current, destination, verifiedAlias)
		}
	}
	if hasHomebrewReceipt(exe) || hasHomebrewBinLink(exe) {
		return "external", "", ""
	}
	return "portable", "", ""
}

func invokedFromEntry(exe, entry string, verifiedAlias *bool) bool {
	invocation := os.Args[0]
	explicit := strings.ContainsRune(invocation, filepath.Separator)
	if !explicit {
		if invocation != filepath.Base(entry) {
			return false
		}
		found, err := exec.LookPath(invocation)
		// Use ErrDot's path only for identity checks, never for execution.
		if found == "" || (err != nil && !errors.Is(err, exec.ErrDot)) {
			return false
		}
		invocation = found
	}
	dir, basename := filepath.Split(invocation)
	invoked, err := filepath.Abs(invocation)
	if err != nil || basename != filepath.Base(entry) {
		return false
	}
	// The raw parent must match even when cleaning a symlink followed by .. yields entry.
	if invocation != entry && !sameDirectory(dir+".", filepath.Dir(entry)) {
		return false
	}
	if explicit && invoked == entry {
		return true
	}
	// The invocation names a candidate, not necessarily the file that was launched.
	selected, err := os.Stat(invocation)
	if err != nil {
		return false
	}
	running, err := os.Stat(exe)
	sameFile := err == nil && os.SameFile(selected, running)
	// A matching inode can corroborate an invocation, but a hardlink can share it
	// from anywhere. Only the reported executable's launcher path qualifies as an alias.
	*verifiedAlias = invoked != entry && sameFile && filepath.Base(exe) == filepath.Base(entry) &&
		sameDirectory(filepath.Dir(exe), filepath.Dir(entry))
	return sameFile
}

func sameDirectory(path, other string) bool {
	dir, err := os.Stat(path)
	if err != nil || !dir.IsDir() {
		return false
	}
	otherDir, err := os.Stat(other)
	return err == nil && os.SameFile(dir, otherDir)
}

func (p *updatePreviewResult) inspectVersioned(home, exe, entry, root, current, destination string, verifiedAlias bool) (state, activeVersion, blocker string) {
	homeFD, err := openAbsoluteDir(home)
	if err != nil {
		return "inconsistent", "", "layout_unverified"
	}
	defer unix.Close(homeFD)
	var info unix.Stat_t
	if unix.Fstat(homeFD, &info) != nil || !ownedInstallEntry(info) {
		return "inconsistent", "", "layout_unverified"
	}
	// Initial publication may need recovery before the launcher exists.
	bin, binErr := openInstallDirs(homeFD, true, ".local", "bin")
	if binErr == nil {
		defer unix.Close(bin)
	} else if binErr != unix.ENOENT {
		return "inconsistent", "", "layout_unverified"
	}
	admin, compatible, inspectErr := skeleupdate.InspectForUpdate(skeleupdate.InspectConfig{
		Product: repository, Executable: "skelefoo", Home: root, Launcher: entry,
	})
	if inspectErr != nil {
		p.inspectionError = inspectErr
		return "inconsistent", "", ""
	}
	if admin.Status == skeleupdate.RecoveryRequired {
		p.ManagementStatus = "recovery_required"
		p.ConfirmedVersion = admin.ActiveTag
		p.PreviousVersion = admin.PreviousTag
		return "managed", "", "recovery_required"
	}
	if binErr != nil {
		return "inconsistent", "", "layout_unverified"
	}
	info, err = installStat(bin, "skelefoo")
	if err == nil && info.Mode&unix.S_IFMT == unix.S_IFREG && (exe == entry || verifiedAlias) {
		return "portable", "", ""
	}
	if err != nil || info.Mode&unix.S_IFMT != unix.S_IFLNK || int(info.Uid) != os.Geteuid() {
		return "inconsistent", "", "unexpected_active_link"
	}
	// Do not follow the link. Verify its literal target through the known layout.
	versions := filepath.Join(root, "versions")
	target := make([]byte, len(versions)+unix.PathMax)
	n, err := unix.Readlinkat(bin, "skelefoo", target)
	if err != nil || n >= len(target) {
		return "inconsistent", "", "unexpected_active_link"
	}
	link := string(target[:n])
	registered := admin.Status == skeleupdate.Managed
	currentLink := filepath.Join(root, "current", "skelefoo")
	if registered {
		if link != currentLink {
			return "inconsistent", "", "unexpected_active_link"
		}
		p.ManagementStatus = "registered"
		p.updateCompatible = compatible
		p.PreviousVersion = admin.PreviousTag
		link = filepath.Join(versions, admin.ActiveTag, "skelefoo")
	} else if link == currentLink {
		return "inconsistent", "", "layout_unverified"
	}
	tag, hasPrefix := strings.CutPrefix(link, versions+"/")
	tag, hasSuffix := strings.CutSuffix(tag, "/skelefoo")
	if !hasPrefix || !hasSuffix || !isVersionComponent(tag) {
		return "inconsistent", "", "unexpected_active_link"
	}

	versionsFD, err := openInstallDirs(homeFD, true, ".skele", "foo", "versions")
	if err != nil {
		return "inconsistent", "", "layout_unverified"
	}
	defer unix.Close(versionsFD)
	active, err := openInstallDirs(versionsFD, true, tag)
	if err != nil {
		return "inconsistent", "", "layout_unverified"
	}
	defer unix.Close(active)
	for _, name := range []string{"skelefoo", "LICENSE", "LICENSE-TEMPLATES", "THIRD_PARTY_NOTICES"} {
		info, err := installStat(active, name)
		if err != nil || info.Mode&unix.S_IFMT != unix.S_IFREG || !ownedInstallEntry(info) || name == "skelefoo" && info.Mode&0o111 == 0 {
			return "inconsistent", "", "layout_unverified"
		}
	}
	if tag != current || exe != entry && exe != link && !(registered && exe == currentLink) && !verifiedAlias {
		return "inconsistent", tag, "active_version_mismatch"
	}
	if !registered {
		// A direct historical launcher must not mask a damaged registration.
		if _, err := os.Lstat(filepath.Join(root, "current")); !os.IsNotExist(err) || !emptyOrMissingState(root) {
			return "inconsistent", tag, "layout_unverified"
		}
		p.ManagementStatus = "legacy"
	}
	// A reactivation target is already present by design. Staging still
	// requires a vacant destination.
	if destination != "" && !p.hasRetainedTarget(destination) {
		if !isVersionComponent(destination) {
			return "inconsistent", tag, "layout_unverified"
		}
		if _, err := installStat(versionsFD, destination); err == nil {
			return "managed", tag, "destination_occupied"
		} else if err != unix.ENOENT {
			return "inconsistent", tag, "layout_unverified"
		}
	}
	return "managed", tag, ""
}

// An empty directory alone is not evidence of registration. Never follow
// a link or read the contents of any administrative file.
func emptyOrMissingState(root string) bool {
	path := filepath.Join(root, "state")
	fd, err := openAbsoluteDir(path)
	if err != nil {
		return errors.Is(err, unix.ENOENT)
	}
	dir := os.NewFile(uintptr(fd), path)
	defer dir.Close()
	_, err = dir.Readdirnames(1)
	return err == io.EOF
}

// macOS may report the bin link rather than the Cellar executable.
func hasHomebrewBinLink(exe string) bool {
	bin := filepath.Dir(exe)
	if filepath.Base(exe) != "skelefoo" || filepath.Base(bin) != "bin" {
		return false
	}
	fd, err := openAbsoluteDir(bin)
	if err != nil {
		return false
	}
	defer unix.Close(fd)
	target := make([]byte, unix.PathMax)
	n, err := unix.Readlinkat(fd, "skelefoo", target)
	if err != nil || n >= len(target) {
		return false
	}
	// Accept only Homebrew's direct relative link within the same prefix.
	tag, hasPrefix := strings.CutPrefix(string(target[:n]), "../Cellar/skelefoo/")
	tag, hasSuffix := strings.CutSuffix(tag, "/bin/skelefoo")
	if !hasPrefix || !hasSuffix || !isVersionComponent(tag) {
		return false
	}
	return hasHomebrewReceipt(filepath.Join(filepath.Dir(bin), "Cellar", "skelefoo", tag, "bin", "skelefoo"))
}

func hasHomebrewReceipt(exe string) bool {
	bin := filepath.Dir(exe)
	keg := filepath.Dir(bin)
	formula := filepath.Dir(keg)
	if filepath.Base(exe) != "skelefoo" || filepath.Base(bin) != "bin" ||
		filepath.Base(formula) != "skelefoo" || filepath.Base(filepath.Dir(formula)) != "Cellar" {
		return false
	}
	fd, err := openAbsoluteDir(keg)
	if err != nil {
		return false
	}
	defer unix.Close(fd)
	receipt, err := installStat(fd, "INSTALL_RECEIPT.json")
	if err != nil || receipt.Mode&unix.S_IFMT != unix.S_IFREG {
		return false
	}
	binFD, err := openInstallDirs(fd, false, "bin")
	if err != nil {
		return false
	}
	defer unix.Close(binFD)
	info, err := installStat(binFD, "skelefoo")
	return err == nil && info.Mode&unix.S_IFMT == unix.S_IFREG
}

func isVersionComponent(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsRune(name, '/')
}

func installStat(parent int, name string) (unix.Stat_t, error) {
	var info unix.Stat_t
	err := unix.Fstatat(parent, name, &info, unix.AT_SYMLINK_NOFOLLOW)
	return info, err
}

func ownedInstallEntry(info unix.Stat_t) bool {
	return int(info.Uid) == os.Geteuid() && info.Mode&0o022 == 0
}

func openAbsoluteDir(path string) (int, error) {
	parts := strings.Split(path, "/")
	parts[0] = "/"
	return openInstallDirs(unix.AT_FDCWD, false, parts...)
}

// Walk one component at a time so an intermediate symlink cannot redirect a probe.
func openInstallDirs(parent int, checkOwner bool, parts ...string) (int, error) {
	fd := parent
	for _, part := range parts {
		next, err := unix.Openat(fd, part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		if fd != parent {
			unix.Close(fd)
		}
		if err != nil {
			return -1, err
		}
		if checkOwner {
			var info unix.Stat_t
			if err := unix.Fstat(next, &info); err != nil || !ownedInstallEntry(info) {
				unix.Close(next)
				return -1, unix.EACCES
			}
		}
		fd = next
	}
	return fd, nil
}
