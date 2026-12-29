//go:build ignore

// Build and publish one development executable without running existing files.
package main

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

const cli = "github.com/pablobernardo/skelefoo/cmd/skelefoo"

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("expected build or install")
	}
	if err := publish(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

func publish(action string) error {
	dir := "bin"
	switch action {
	case "install":
		home := os.Getenv("HOME")
		if !filepath.IsAbs(home) {
			return errors.New("install requires an absolute HOME")
		}
		// Resolve links before Join can collapse a following ".." lexically.
		home, err := filepath.EvalSymlinks(home)
		if err != nil {
			return fmt.Errorf("resolve HOME: %w", err)
		}
		local := filepath.Join(home, ".local")
		if err := ensureDir(local); err != nil {
			return err
		}
		dir = filepath.Join(local, "bin")
	case "build":
	default:
		return errors.New("expected build or install")
	}
	if err := ensureDir(dir); err != nil {
		return err
	}
	target := filepath.Join(dir, "skelefoo-dev")
	tag := "skelefoo_dev_" + action
	old, err := os.Lstat(target)
	if err == nil {
		if !recognized(target, old, tag) {
			return fmt.Errorf("refusing to replace %s: not a recognized make %s executable", target, action)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// Stage on the destination filesystem so publication never copies in place.
	stage, err := os.MkdirTemp(dir, ".skelefoo-dev-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	next := filepath.Join(stage, "skelefoo-dev")
	cmd := exec.Command("go", "build", "-tags="+tag, "-o", next, "./cmd/skelefoo")
	// Keep the configured module cache, not dry-run or release build flags.
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=readonly", "GOPROXY=off", "GOTOOLCHAIN=local",
		"GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}
	staged, err := os.Lstat(next)
	if err != nil || !recognized(next, staged, tag) {
		return errors.New("build did not produce a recognized development executable")
	}
	if action == "install" {
		// Probe only the new artifact, never the existing destination.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		probe := exec.CommandContext(ctx, next, "version")
		probe.WaitDelay = time.Second
		out, err := probe.Output()
		if ctx.Err() != nil {
			return errors.New("staged executable version check timed out")
		}
		if err != nil {
			return fmt.Errorf("staged executable version check failed: %w", err)
		}
		if string(out) != "dev\n" {
			return errors.New("staged executable did not report version dev")
		}
	}
	if old == nil {
		return os.Link(next, target) // Never overwrite a concurrent first install.
	}
	current, err := os.Lstat(target)
	if err != nil || !os.SameFile(old, current) || !recognized(target, current, tag) {
		return fmt.Errorf("refusing to replace %s: destination changed during build", target)
	}
	return os.Rename(next, target)
}

func ensureDir(path string) error {
	if err := os.Mkdir(path, 0755); !errors.Is(err, os.ErrExist) {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("refusing to use %s: expected a directory, not a link or file", path)
	}
	return nil
}

func recognized(path string, file os.FileInfo, tag string) bool {
	stat := file.Sys().(*syscall.Stat_t)
	if !file.Mode().IsRegular() || file.Mode()&0100 == 0 || stat.Nlink != 1 || int(stat.Uid) != os.Geteuid() {
		return false
	}
	info, err := buildinfo.ReadFile(path)
	if err != nil || info.Path != cli {
		return false
	}
	for _, setting := range info.Settings {
		if setting.Key == "-tags" && setting.Value == tag {
			return true
		}
	}
	return false
}
