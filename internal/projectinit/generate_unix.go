//go:build darwin && arm64 && !ios

package projectinit

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"golang.org/x/sys/unix"
)

// Keep the checked parent and, if present, destination open so their inode
// identities cannot be recycled between planning and execution.
type location struct {
	parent, dir *os.File
	name        string
	occupied    bool
}

func locate(dest string) (_ *location, err error) {
	if dest == "/" {
		return nil, errors.New("filesystem root is not a generation destination")
	}
	parent, err := openDirectory(unix.AT_FDCWD, "/")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			parent.Close()
		}
	}()
	for _, part := range strings.Split(strings.Trim(path.Dir(dest), "/"), "/") {
		if part == "" {
			continue
		}
		next, err := openDirectory(int(parent.Fd()), part)
		if err != nil {
			return nil, fmt.Errorf("destination parent %q: %w", path.Dir(dest), err)
		}
		parent.Close()
		parent = next
	}
	loc := &location{parent: parent, name: path.Base(dest)}
	var entry unix.Stat_t
	if err := unix.Fstatat(int(parent.Fd()), loc.name, &entry, entryFlags); err != nil {
		if errors.Is(err, unix.ENOENT) {
			return loc, nil
		}
		return nil, err
	}
	switch entry.Mode & unix.S_IFMT {
	case unix.S_IFREG:
		loc.occupied = true
	case unix.S_IFLNK:
		return nil, fmt.Errorf("symbolic link is not supported: %q", dest)
	case unix.S_IFDIR:
		loc.dir, err = openDirectory(int(parent.Fd()), loc.name)
		if err != nil {
			return nil, err
		}
		names, err := directoryNames(loc.dir, 1)
		if err != nil {
			loc.dir.Close()
			return nil, err
		}
		loc.occupied = len(names) != 0
	default:
		return nil, fmt.Errorf("not a regular file or directory: %q", dest)
	}
	return loc, nil
}

func openDirectory(parent int, name string) (*os.File, error) {
	fd, err := unix.Openat(parent, name, anchorFlags, 0)
	if err != nil {
		var entry unix.Stat_t
		if unix.Fstatat(parent, name, &entry, entryFlags) == nil && entry.Mode&unix.S_IFMT == unix.S_IFLNK {
			return nil, fmt.Errorf("symbolic link is not supported: %q", name)
		}
		return nil, &os.PathError{Op: "open directory", Path: name, Err: err}
	}
	f := os.NewFile(uintptr(fd), name)
	if err := requireLocal(fd); err != nil {
		f.Close()
		return nil, fmt.Errorf("directory %q: %w", name, err)
	}
	return f, nil
}

func directoryNames(dir *os.File, limit int) ([]string, error) {
	fd, err := unix.Openat(int(dir.Fd()), ".", readDirFlags, 0)
	if err != nil {
		return nil, err
	}
	reader := os.NewFile(uintptr(fd), dir.Name())
	defer reader.Close()
	names, err := reader.Readdirnames(limit)
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return names, err
}

func sameEntry(dir *os.File, name string, file *os.File) error {
	var opened, current unix.Stat_t
	if err := unix.Fstat(int(file.Fd()), &opened); err != nil {
		return err
	}
	if err := unix.Fstatat(int(dir.Fd()), name, &current, entryFlags); err != nil {
		return err
	}
	if opened.Dev != current.Dev || opened.Ino != current.Ino || opened.Mode&unix.S_IFMT != current.Mode&unix.S_IFMT {
		return fmt.Errorf("entry changed: %q", name)
	}
	return nil
}

func (loc *location) close() {
	if loc.dir != nil {
		loc.dir.Close()
	}
	loc.parent.Close()
}

func generate(plan Plan) (Plan, error) {
	initial, err := locate(plan.Destination)
	if err != nil {
		return Plan{}, fmt.Errorf("destination: %w", err)
	}
	defer initial.close()
	if err := plan.populate(initial.occupied); err != nil {
		return Plan{}, err
	}
	if initial.occupied {
		return plan, nil
	}
	return execute(plan, initial)
}

func execute(plan Plan, initial *location) (result Plan, err error) {
	current, err := locate(plan.Destination)
	if err != nil {
		return plan, fmt.Errorf("revalidate destination: %w", err)
	}
	defer current.close()
	if err := sameEntry(current.parent, ".", initial.parent); err != nil {
		return plan, fmt.Errorf("destination parent changed: %w", err)
	}
	if current.occupied {
		plan.markConflict()
		return plan, nil
	}
	if (initial.dir == nil) != (current.dir == nil) {
		return plan, errors.New("destination changed after planning")
	}
	if initial.dir != nil {
		if err := sameEntry(current.dir, ".", initial.dir); err != nil {
			return plan, fmt.Errorf("destination changed after planning: %w", err)
		}
		return plan, errors.New("generation requires a nonexistent destination")
	}
	// The caller controls the stable parent. Keep unfinished work private.
	dest := plan.Destination
	stage := ".skelefoo-" + rand.Text()
	plan.Destination = path.Join(path.Dir(dest), stage)
	current.dir, err = createDirectory(current.parent, stage, ".", &plan)
	if err != nil {
		return plan, err
	}
	if err := sameEntry(current.parent, stage, current.dir); err != nil {
		return plan, fmt.Errorf("destination changed before writing: %w", err)
	}
	tree := newTree(current.dir)
	err = tree.write(&plan)
	if err == nil {
		err = tree.verify(plan)
	}
	if err = errors.Join(err, tree.close()); err != nil {
		return plan, err
	}
	latest, err := locate(dest)
	if err != nil {
		return plan, fmt.Errorf("verify destination: %w", err)
	}
	defer latest.close()
	if err := sameEntry(latest.parent, ".", current.parent); err != nil {
		return plan, fmt.Errorf("verify destination parent: %w", err)
	}
	if err := sameEntry(latest.parent, stage, current.dir); err != nil {
		return plan, fmt.Errorf("verify staging directory: %w", err)
	}
	if err := publish(latest.parent, stage, latest.name); err != nil {
		return plan, fmt.Errorf("publish to %q without replacement: %w", dest, err)
	}
	plan.Destination = dest
	if err := sameEntry(latest.parent, latest.name, current.dir); err != nil {
		return plan, fmt.Errorf("verify destination: %w", err)
	}
	return plan, nil
}

func createDirectory(parent *os.File, name, relative string, plan *Plan) (*os.File, error) {
	if err := unix.Mkdirat(int(parent.Fd()), name, 0o700); err != nil {
		return nil, fmt.Errorf("create directory %q: %w", relative, err)
	}
	plan.Created = append(plan.Created, relative)
	dir, err := openDirectory(int(parent.Fd()), name)
	if err != nil {
		return nil, err
	}
	if names, err := directoryNames(dir, 1); err != nil || len(names) != 0 {
		dir.Close()
		if err != nil {
			return nil, fmt.Errorf("check new directory %q: %w", relative, err)
		}
		return nil, fmt.Errorf("new directory is not empty: %q", relative)
	}
	return dir, nil
}

type openTree struct {
	dirs, files map[string]*os.File
}

func newTree(root *os.File) openTree {
	return openTree{dirs: map[string]*os.File{".": root}, files: make(map[string]*os.File)}
}

func (tree openTree) close() error {
	var err error
	for _, file := range tree.files {
		err = errors.Join(err, file.Close())
	}
	for name, dir := range tree.dirs {
		if name != "." {
			err = errors.Join(err, dir.Close())
		}
	}
	return err
}

func (tree openTree) directory(name string, plan *Plan) (*os.File, error) {
	if dir := tree.dirs[name]; dir != nil {
		return dir, nil
	}
	parent, err := tree.directory(path.Dir(name), plan)
	if err != nil {
		return nil, err
	}
	dir, err := createDirectory(parent, path.Base(name), name, plan)
	if err != nil {
		return nil, err
	}
	tree.dirs[name] = dir
	return dir, nil
}

func (tree openTree) write(plan *Plan) error {
	for _, file := range plan.Files {
		dir, err := tree.directory(path.Dir(file.Path), plan)
		if err != nil {
			return err
		}
		fd, err := unix.Openat(int(dir.Fd()), path.Base(file.Path), unix.O_RDWR|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0o644)
		if err != nil {
			return fmt.Errorf("create file %q: %w", file.Path, err)
		}
		plan.Created = append(plan.Created, file.Path)
		output := os.NewFile(uintptr(fd), file.Path)
		tree.files[file.Path] = output
		if _, err := output.Write(file.Content); err != nil {
			return fmt.Errorf("write file %q: %w", file.Path, err)
		}
	}
	return nil
}

func (tree openTree) verify(plan Plan) error {
	seen := 0
	for dirPath, dir := range tree.dirs {
		names, err := directoryNames(dir, -1)
		if err != nil {
			return fmt.Errorf("verify directory %q: %w", dirPath, err)
		}
		for _, name := range names {
			relative := path.Join(dirPath, name)
			file := tree.files[relative]
			if file == nil {
				file = tree.dirs[relative]
			}
			if file == nil {
				return fmt.Errorf("unexpected entry %q", relative)
			}
			if err := sameEntry(dir, name, file); err != nil {
				return fmt.Errorf("verify entry %q: %w", relative, err)
			}
			seen++
		}
	}
	if seen != len(plan.Files)+len(tree.dirs)-1 {
		return errors.New("generated inventory is incomplete")
	}
	for _, file := range plan.Files {
		// Read back from the original descriptor, never a path that may now
		// name a link or special file. Bound reads by the expected size.
		data, err := io.ReadAll(io.NewSectionReader(tree.files[file.Path], 0, int64(len(file.Content))+1))
		if err != nil {
			return fmt.Errorf("verify file %q: %w", file.Path, err)
		}
		if !bytes.Equal(data, file.Content) || fmt.Sprintf("%x", sha256.Sum256(data)) != file.SHA256 {
			return fmt.Errorf("generated contents differ: %q", file.Path)
		}
	}
	return nil
}
