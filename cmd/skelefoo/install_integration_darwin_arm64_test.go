//go:build cgo && !ios

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"aead.dev/minisign"
	"github.com/pablobernardo/skeleupdate"
	"golang.org/x/sys/unix"
)

const (
	integrationTag     = "v1.2.3"
	integrationNext    = "v1.2.4"
	integrationComment = "skeleupdate-v1 github.com/pablobernardo/skelefoo skelefoo "
	offlineSandbox     = "(version 1) (allow default) (deny network*)"
)

func TestOfficialInstallNative(t *testing.T) {
	root := nativeIntegrationRoot(t)
	public, private, err := minisign.GenerateEdDSAKey(rand.Reader)
	requireFixture(t, err)
	source, err := filepath.Abs("../..")
	requireFixture(t, err)
	overlay := installIntegrationOverlay(t, root, source, public.String(), nil)
	t.Logf("native fixture: physical APFS=%q uid=%d; synthetic public pin=%s; sandbox=%s", root, os.Geteuid(), public, offlineSandbox)
	first := buildInstallDistribution(t, root, source, overlay, integrationTag, public, private)
	next := buildInstallDistribution(t, root, source, overlay, integrationNext, public, private)

	t.Run("rejected inputs preserve destinations", func(t *testing.T) { rejectedIntegrationInstalls(t, first, next, private) })
	t.Run("interactive authorization and installed CLI", func(t *testing.T) { interactiveIntegrationInstall(t, first, next) })
	t.Run("competing releases", func(t *testing.T) { competingIntegrationInstalls(t, first, next) })
	t.Run("launcher publication failure and standalone recovery", func(t *testing.T) {
		for _, format := range []string{"json", "human"} {
			t.Run(format, func(t *testing.T) { interruptedIntegrationInstall(t, first, format) })
		}
	})
}

func nativeIntegrationRoot(t *testing.T) string {
	t.Helper()
	if testing.Short() || os.Geteuid() == 0 {
		t.Skip("requires a native subprocess and an unprivileged user on APFS")
	}
	root := physicalIntegrationDir(t)
	var fs unix.Statfs_t
	requireFixture(t, unix.Statfs(root, &fs))
	if unix.ByteSliceToString(fs.Fstypename[:]) != "apfs" || fs.Flags&unix.MNT_LOCAL == 0 || fs.Flags&(unix.MNT_IGNORE_OWNERSHIP|unix.MNT_RDONLY) != 0 {
		t.Skip("requires writable local APFS with ownership enabled")
	}
	return root
}

func rejectedIntegrationInstalls(t *testing.T, first, next integrationDistribution, private minisign.PrivateKey) {
	const auth = "Installation requires --yes without an interactive terminal or with JSON output."
	const occupied = "An official destination is occupied or inconsistent. Existing and historical installations are not adopted or replaced."
	for _, tc := range []struct {
		name, id, message string
		code              int
	}{
		{"no authorization", "install.authorization-required", auth, 2},
		{"missing archive", "install.blocked", "", 2},
		{"altered archive", "install.failed", "skeleupdate: checksum mismatch", 1},
		{"wrong signature", "install.failed", "skeleupdate: manifest authentication failed", 1},
		{"wrong identity", "install.failed", "skeleupdate: manifest authentication failed", 1},
		{"wrong version", "install.failed", "skeleupdate: manifest authentication failed", 1},
		{"occupied launcher", "install.blocked", occupied, 2},
		{"historical launcher", "install.blocked", occupied, 2},
		{"external package", "install.blocked", `Could not use local release materials: "use the external package manager for this executable".`, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := physicalIntegrationDir(t)
			cfg := integrationLayout(home)
			dir := physicalIntegrationDir(t)
			exe := filepath.Join(dir, "skelefoo")
			if tc.name == "external package" {
				keg := filepath.Join(dir, "Cellar", "skelefoo", integrationTag)
				exe = filepath.Join(keg, "bin", "skelefoo")
				requireFixture(t, os.MkdirAll(filepath.Dir(exe), 0700))
				requireFixture(t, os.WriteFile(filepath.Join(keg, "INSTALL_RECEIPT.json"), []byte("{}\n"), 0600))
			}
			copyIntegrationFile(t, first.exe, exe, 0755)
			args := []string{"install", "--yes", "--format", "json"}
			manifest := first.manifest
			signature := first.signature
			archive := first.archive
			message := tc.message
			switch tc.name {
			case "no authorization":
				args = []string{"install", "--format", "json"}
			case "missing archive":
				archive = nil
				// Another valid release in the directory must not be used.
				requireFixture(t, os.WriteFile(filepath.Join(dir, next.name), next.archive, 0600))
				message = fmt.Sprintf("Could not use local release materials: %q.", "lstat "+filepath.Join(dir, first.name)+": no such file or directory")
			case "altered archive":
				archive = append(bytes.Clone(archive), 0)
			case "wrong signature":
				_, anotherKey, err := minisign.GenerateEdDSAKey(rand.Reader)
				requireFixture(t, err)
				signature = signInstallManifest(t, anotherKey, manifest, integrationComment+integrationTag)
			case "wrong identity":
				signature = signInstallManifest(t, private, manifest, "skeleupdate-v1 github.com/example/skelefoo skelefoo "+integrationTag)
			case "wrong version":
				signature = signInstallManifest(t, private, manifest, integrationComment+integrationNext)
			case "occupied launcher":
				requireFixture(t, os.MkdirAll(filepath.Dir(cfg.Launcher), 0700))
				requireFixture(t, os.WriteFile(cfg.Launcher, []byte("unrelated executable\n"), 0755))
			case "historical launcher":
				legacy := filepath.Join(cfg.Home, "versions", integrationTag)
				requireFixture(t, os.MkdirAll(legacy, 0700))
				for _, name := range []string{"skelefoo", "LICENSE", "LICENSE-TEMPLATES", "THIRD_PARTY_NOTICES"} {
					copyIntegrationFile(t, filepath.Join(filepath.Dir(first.exe), name), filepath.Join(legacy, name), 0755)
				}
				requireFixture(t, os.MkdirAll(filepath.Dir(cfg.Launcher), 0700))
				requireFixture(t, os.Symlink(filepath.Join(legacy, "skelefoo"), cfg.Launcher))
			}
			if archive != nil {
				requireFixture(t, os.WriteFile(filepath.Join(filepath.Dir(exe), first.name), archive, 0600))
			}
			requireFixture(t, os.WriteFile(filepath.Join(filepath.Dir(exe), "SHA256SUMS"), manifest, 0600))
			requireFixture(t, os.WriteFile(filepath.Join(filepath.Dir(exe), "SHA256SUMS.minisig"), signature, 0600))
			beforeHome, beforeRelease := previewTree(t, home), previewTree(t, dir)
			if tc.code == 1 {
				message = fmt.Sprintf("Installation operation failed: %q. Observed state: absent. Inspect %q and %q before retrying.", message, cfg.Home, cfg.Launcher)
			}
			got := runIntegrationCommand(t, integrationCommand(t, home, filepath.Dir(exe), offlineSandbox, "./skelefoo", args...))
			wantIntegrationJSON(t, got, tc.code, tc.id, message, nil)
			if tc.code == 1 {
				requireIntegrationStatus(t, cfg, skeleupdate.Absent, "")
				// Only authorized preparation of these empty parents is permitted.
				for path := range previewTree(t, home) {
					rel, err := filepath.Rel(home, path)
					requireFixture(t, err)
					if rel != "." && rel != ".skele" && rel != ".local" && rel != ".local/bin" {
						t.Errorf("unexpected retained path after rejected enrollment: %s", path)
					}
				}
			} else {
				requireUnchangedIntegrationTree(t, home, beforeHome)
			}
			requireUnchangedIntegrationTree(t, dir, beforeRelease)
		})
	}
}

func interactiveIntegrationInstall(t *testing.T, first, next integrationDistribution) {
	home, elsewhere := physicalIntegrationDir(t), physicalIntegrationDir(t)
	cfg := integrationLayout(home)
	requireFixture(t, os.MkdirAll(filepath.Dir(cfg.Launcher), 0700))
	dev := cfg.Launcher + "-dev"
	requireFixture(t, os.WriteFile(dev, []byte("separate dev executable\n"), 0755))
	before := previewTree(t, home)
	portable := runIntegrationCommand(t, integrationCommand(t, home, elsewhere, offlineSandbox, first.exe, "version"))
	portable.want(t, 0, integrationTag+"\n", "")
	requireUnchangedIntegrationTree(t, home, before)
	prompt := fmt.Sprintf("Install SkeleFoo %s at %q and %q? [y/N] ", integrationTag, cfg.Launcher, cfg.Home)
	for _, approve := range []bool{false, true} {
		cmd := integrationCommand(t, home, filepath.Dir(first.exe), offlineSandbox, "./skelefoo", "install")
		answer := "\n"
		if approve {
			answer = "y\n"
		}
		got := runIntegrationPTY(t, cmd, prompt, answer, func() { requireUnchangedIntegrationTree(t, home, before) })
		if !approve {
			got.want(t, 2, "", prompt+"Error: Installation was not authorized; no files were written.\nNext: skelefoo help install\n")
			requireUnchangedIntegrationTree(t, home, before)
		} else {
			got.want(t, 0, fmt.Sprintf("Installed SkeleFoo %s.\nLauncher: %q\nManaged home: %q\n", integrationTag, cfg.Launcher, cfg.Home), prompt)
		}
	}
	assertIntegrationInstalled(t, home, elsewhere, first)
	requireUnchangedIntegrationTree(t, dev, map[string]string{dev: before[dev]})
	// A different trusted release must not replace the now-managed version.
	got := runIntegrationCommand(t, integrationCommand(t, home, elsewhere, offlineSandbox, next.exe, "install", "--yes", "--format", "json"))
	wantIntegrationJSON(t, got, 2, "install.blocked", "SkeleFoo v1.2.3 is already managed. First installation does not replace or update it.", nil)
	requireIntegrationStatus(t, cfg, skeleupdate.Managed, first.tag)
	requireNativeActive(t, home, elsewhere, first)
	requireNativeVersionDirs(t, cfg, first.tag)
}

func competingIntegrationInstalls(t *testing.T, first, next integrationDistribution) {
	home := physicalIntegrationDir(t)
	cfg := integrationLayout(home)
	a := integrationCommand(t, home, filepath.Dir(first.exe), offlineSandbox, "./skelefoo", "install", "--yes", "--format", "json")
	b := integrationCommand(t, home, filepath.Dir(next.exe), offlineSandbox, "./skelefoo", "install", "--yes", "--format", "json")
	finishA := startIntegrationCommand(t, a)
	finishB := startIntegrationCommand(t, b)
	ra, rb := finishA(), finishB()
	winner, loser, release := ra, rb, first
	if rb.code == 0 {
		winner, loser, release = rb, ra, next
	}
	wantIntegrationJSON(t, winner, 0, "", "", integrationResult("installed", release.tag, cfg))
	if loser.code == 2 {
		message := fmt.Sprintf("SkeleFoo %s is already managed. First installation does not replace or update it.", release.tag)
		// Inspection may see the winner's pending publication before it confirms.
		const pending = "First installation is pending. Wait for any active installation process to finish. If it is still pending, run recover from a trusted release build."
		if strings.Contains(loser.stdout, pending) {
			message = pending
		}
		wantIntegrationJSON(t, loser, 2, "install.blocked", message, nil)
	} else {
		// The loser may observe vacancy before the winner enters the engine.
		// The resulting message depends on when its post-failure inspect runs.
		wantIntegrationContenderFailure(t, loser, cfg, release.tag)
	}
	assertIntegrationInstalled(t, home, physicalIntegrationDir(t), release)
	requireNativeVersionDirs(t, cfg, release.tag)
}

func interruptedIntegrationInstall(t *testing.T, first integrationDistribution, format string) {
	home, elsewhere := physicalIntegrationDir(t), physicalIntegrationDir(t)
	cfg := integrationLayout(home)
	// Deny launcher creation after the engine publishes Home. This leaves an
	// actual pending first enrollment without racing the subprocess exit.
	profile := offlineSandbox + fmt.Sprintf(" (deny file-write-create (literal %q))", cfg.Launcher)
	got := runIntegrationCommand(t, integrationCommand(t, home, filepath.Dir(first.exe), profile, "./skelefoo", "install", "--yes", "--format", "json"))
	cause := &os.LinkError{Op: "create installation launcher", Old: filepath.Join(cfg.Home, "current", "skelefoo"), New: cfg.Launcher, Err: syscall.EPERM}
	message := fmt.Sprintf("Installation operation failed: %q. Observed state: first installation pending. Wait for any active installation process to finish. If it is still pending, run recover from a trusted release build. Inspect %q and %q before retrying.", cause, cfg.Home, cfg.Launcher)
	wantIntegrationJSON(t, got, 1, "install.failed", message, nil)
	requireIntegrationStatus(t, cfg, skeleupdate.RecoveryRequired, "")
	if _, err := os.Lstat(cfg.Launcher); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("pending launcher must be absent: %v", err)
	}
	bootstrap := filepath.Join(elsewhere, "skelefoo")
	copyIntegrationFile(t, first.exe, bootstrap, 0755)
	run := func(home string, args ...string) integrationOutput {
		return runIntegrationCommand(t, integrationCommand(t, home, elsewhere, offlineSandbox, bootstrap, append(args, "--format", "json")...))
	}
	absent := physicalIntegrationDir(t)
	empty := previewTree(t, absent)
	wantNativeMutationJSON(t, run(absent, "recover", "--yes"), "recover", 2, "recover.blocked", "No managed installation or pending transition was found. Recovery does not install a release.", nil)
	requireUnchangedIntegrationTree(t, absent, empty)
	pending := previewTree(t, home)
	wantIntegrationJSON(t, run(home, "install", "--yes"), 2, "install.blocked", "First installation is pending. Wait for any active installation process to finish. If it is still pending, run recover from a trusted release build.", nil)
	wantNativeMutationJSON(t, run(home, "install", "--recover", "--yes"), "install", 3, "usage.invalid-argument", `Invalid argument: "--recover".`, nil)
	wantNativeMutationJSON(t, run(home, "recover"), "recover", 2, "recover.authorization-required", "Recovery requires --yes without an interactive terminal or with JSON output.", nil)
	requireUnchangedIntegrationTree(t, home, pending)
	requireIntegrationStatus(t, cfg, skeleupdate.RecoveryRequired, "")
	requireNativeVersionDirs(t, cfg, first.tag)
	if _, err := os.Lstat(cfg.Launcher); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unauthorized recovery changed launcher: %v", err)
	}
	wantHuman := fmt.Sprintf("Recovered SkeleFoo %s.\nLauncher: %q\nManaged home: %q\n", first.tag, cfg.Launcher, cfg.Home)
	recoverHuman := func(t *testing.T) integrationOutput {
		return runIntegrationCommand(t, integrationCommand(t, home, elsewhere, offlineSandbox, bootstrap, "recover", "--yes"))
	}
	if format == "json" {
		wantNativeMutationJSON(t, run(home, "recover", "--yes"), "recover", 0, "", "", integrationResult("recovered", integrationTag, cfg))
	} else {
		t.Run("pending recovery", func(t *testing.T) { recoverHuman(t).want(t, 0, wantHuman, "") })
	}
	assertIntegrationInstalled(t, home, elsewhere, first)
	if format == "human" {
		t.Run("verified no-op", func(t *testing.T) {
			before := previewTree(t, home)
			got := recoverHuman(t)
			requireUnchangedIntegrationTree(t, home, before)
			requireIntegrationStatus(t, cfg, skeleupdate.Managed, first.tag)
			got.want(t, 0, wantHuman, "")
		})
	}
}

func integrationLayout(home string) skeleupdate.InspectConfig {
	return skeleupdate.InspectConfig{Product: "skelefoo", Executable: "skelefoo", Home: filepath.Join(home, ".skele", "foo"), Launcher: filepath.Join(home, ".local", "bin", "skelefoo")}
}

func physicalIntegrationDir(t *testing.T) string {
	t.Helper()
	path, err := filepath.EvalSymlinks(t.TempDir())
	requireFixture(t, err)
	return path
}

func copyIntegrationFile(t *testing.T, src, dst string, mode os.FileMode) {
	t.Helper()
	data, err := os.ReadFile(src)
	requireFixture(t, err)
	requireFixture(t, os.WriteFile(dst, data, mode))
}

func installIntegrationOverlay(t *testing.T, root, source, public string, extra map[string]string) string {
	t.Helper()
	original := filepath.Join(source, "cmd", "skelefoo", "install.go")
	data, err := os.ReadFile(original)
	requireFixture(t, err)
	if public == officialInstallPublicKey {
		t.Fatal("synthetic overlay requires an identity distinct from the official pin")
	}
	const declaration = "const officialInstallPublicKey = %q"
	pinned := []byte(fmt.Sprintf(declaration, officialInstallPublicKey))
	if bytes.Count(data, pinned) != 1 {
		t.Fatal("synthetic overlay requires exactly one official compile-time pin")
	}
	replacement := filepath.Join(root, "install.go")
	synthetic := []byte(fmt.Sprintf(declaration, public))
	requireFixture(t, os.WriteFile(replacement, bytes.Replace(data, pinned, synthetic, 1), 0600))
	overlay := filepath.Join(root, "overlay.json")
	replacements := map[string]string{original: replacement}
	for path, fixture := range extra {
		replacements[path] = fixture
	}
	mapping, err := json.Marshal(map[string]any{"Replace": replacements})
	requireFixture(t, err)
	requireFixture(t, os.WriteFile(overlay, mapping, 0600))
	t.Logf("install.go candidate SHA256=%x; overlay replaces only the official public pin in install.go", sha256.Sum256(data))
	return overlay
}

type integrationDistribution struct {
	exe, name, tag, source       string
	archive, manifest, signature []byte
}

func buildInstallDistribution(t *testing.T, root, source, overlay, tag string, public minisign.PublicKey, private minisign.PrivateKey) integrationDistribution {
	t.Helper()
	goTool, err := exec.LookPath("go")
	requireFixture(t, err)
	out := filepath.Join(root, "build-"+tag)
	download := filepath.Join(root, "download-"+tag)
	requireFixture(t, os.Mkdir(out, 0700))
	requireFixture(t, os.Mkdir(download, 0700))
	built := filepath.Join(out, "skelefoo")
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, goTool, "build", "-mod=readonly", "-trimpath", "-buildvcs=false", "-overlay", overlay, "-ldflags", "-s -w -X main.version="+tag, "-o", built, "./cmd/skelefoo")
	build.Dir = source
	// Resolve the caller's module cache before HOME changes the default GOPATH.
	modCache, err := exec.CommandContext(ctx, goTool, "env", "GOMODCACHE").Output()
	requireFixture(t, err)
	// The sub-build uses a fresh cache, shared only by the two experimental tags.
	build.Env = append(build.Environ(), "HOME="+root, "TMPDIR="+root, "GOTMPDIR=", "GOCACHE="+filepath.Join(root, "native-cache"),
		"GOMODCACHE="+strings.TrimSuffix(string(modCache), "\n"),
		"GOENV=off", "GOWORK=off", "GOTOOLCHAIN=local", "GOTELEMETRY=off", "GOPROXY=off", "GOFLAGS=", "SDKROOT=", "CC=clang",
		"GOOS=darwin", "GOARCH=arm64", "CGO_ENABLED=1", "MACOSX_DEPLOYMENT_TARGET=13.0")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", build.Args, err, output)
	}
	if tag == integrationTag {
		for _, option := range []string{"-l", "-L"} {
			output, err := exec.CommandContext(ctx, "/usr/bin/otool", option, built).CombinedOutput()
			if err != nil {
				t.Fatalf("otool %s: %v\n%s", option, err, output)
			}
			if option == "-l" {
				_, version, ok := strings.Cut(string(output), "cmd LC_BUILD_VERSION\n")
				if !ok || !strings.Contains(strings.SplitN(version, "Load command", 2)[0], "minos 13.0\n") {
					t.Fatalf("unexpected Mach-O build version: %.240s", version)
				}
				output = []byte(strings.SplitN(version, "Load command", 2)[0])
			}
			t.Logf("otool %s %s:\n%s", option, built, output)
		}
	}
	var packed bytes.Buffer
	gz := gzip.NewWriter(&packed)
	tarball := tar.NewWriter(gz)
	for _, name := range []string{"skelefoo", "LICENSE", "LICENSE-TEMPLATES", "THIRD_PARTY_NOTICES"} {
		path, mode := filepath.Join(source, name), int64(0644)
		if name == "skelefoo" {
			path, mode = built, 0755
		}
		data, err := os.ReadFile(path)
		requireFixture(t, err)
		requireFixture(t, tarball.WriteHeader(&tar.Header{Name: name, Mode: mode, Size: int64(len(data)), Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}))
		_, err = tarball.Write(data)
		requireFixture(t, err)
		if name == "skelefoo" {
			t.Logf("built %s: bytes=%d sha256=%x", path, len(data), sha256.Sum256(data))
		}
	}
	requireFixture(t, tarball.Close())
	requireFixture(t, gz.Close())
	name := "skelefoo_" + tag + "_darwin_arm64.tar.gz"
	manifest := fmt.Appendf(nil, "%x  %s\n", sha256.Sum256(packed.Bytes()), name)
	signature := signInstallManifest(t, private, manifest, integrationComment+tag)
	for _, material := range []struct {
		name string
		data []byte
	}{{name, packed.Bytes()}, {"SHA256SUMS", manifest}, {"SHA256SUMS.minisig", signature}} {
		path := filepath.Join(download, material.name)
		requireFixture(t, os.WriteFile(path, material.data, 0600))
		t.Logf("material %s: bytes=%d sha256=%x", path, len(material.data), sha256.Sum256(material.data))
	}
	// Verify the obtained materials before executing any extracted bootstrap.
	obtained := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(download, name))
		requireFixture(t, err)
		return data
	}
	var proof minisign.Signature
	requireFixture(t, proof.UnmarshalText(obtained("SHA256SUMS.minisig")))
	if proof.Algorithm != minisign.HashEdDSA || proof.TrustedComment != integrationComment+tag ||
		!minisign.Verify(public, obtained("SHA256SUMS"), obtained("SHA256SUMS.minisig")) ||
		string(obtained("SHA256SUMS")) != fmt.Sprintf("%x  %s\n", sha256.Sum256(obtained(name)), name) {
		t.Fatal("experimental download verification failed")
	}
	t.Logf("verified signed digest and trusted comment %q before extraction", proof.TrustedComment)
	tarCommand := integrationCommand(t, root, download, offlineSandbox, "/usr/bin/tar", "-xzf", name)
	runIntegrationCommand(t, tarCommand).want(t, 0, "", "")
	return integrationDistribution{filepath.Join(download, "skelefoo"), name, tag, source, packed.Bytes(), manifest, signature}
}

func signInstallManifest(t *testing.T, private minisign.PrivateKey, manifest []byte, comment string) []byte {
	t.Helper()
	reader := minisign.NewReader(bytes.NewReader(manifest))
	_, err := io.Copy(io.Discard, reader)
	requireFixture(t, err)
	return reader.SignWithComments(private, comment, "synthetic SkeleFoo integration signature")
}

func integrationCommand(t *testing.T, home, dir, profile, exe string, args ...string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, "/usr/bin/sandbox-exec", append([]string{"-p", profile, exe}, args...)...)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + home, "TMPDIR=" + home, "PATH=/usr/bin:/bin", "LC_ALL=C"}
	return cmd
}

type integrationOutput struct {
	code           int
	stdout, stderr string
}

func startIntegrationCommand(t *testing.T, cmd *exec.Cmd) func() integrationOutput {
	t.Helper()
	var out, stderr bytes.Buffer
	if cmd.Stdout == nil {
		cmd.Stdout = &out
	}
	cmd.Stderr = &stderr
	requireFixture(t, cmd.Start())
	return syncIntegrationWait(t, cmd, func() string { return out.String() }, func() string { return stderr.String() })
}

func syncIntegrationWait(t *testing.T, cmd *exec.Cmd, stdout, stderr func() string) func() integrationOutput {
	t.Helper()
	waited := false
	t.Cleanup(func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	return func() integrationOutput {
		err := cmd.Wait()
		waited = true
		var status *exec.ExitError
		if err != nil && !errors.As(err, &status) {
			t.Fatal(err)
		}
		got := integrationOutput{cmd.ProcessState.ExitCode(), stdout(), stderr()}
		t.Logf("cwd=%q %v: exit=%d stdout=%q stderr=%q", cmd.Dir, cmd.Args[3:], got.code, got.stdout, got.stderr)
		return got
	}
}

func runIntegrationCommand(t *testing.T, cmd *exec.Cmd) integrationOutput {
	t.Helper()
	return startIntegrationCommand(t, cmd)()
}

func runIntegrationPTY(t *testing.T, cmd *exec.Cmd, prompt, input string, beforeAnswer func()) integrationOutput {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	requireFixture(t, err)
	defer master.Close()
	fd := int(master.Fd())
	requireFixture(t, unix.IoctlSetInt(fd, unix.TIOCPTYGRANT, 0))
	requireFixture(t, unix.IoctlSetInt(fd, unix.TIOCPTYUNLK, 0))
	var name [128]byte // Darwin's TIOCPTYGNAME encodes a 128-byte output buffer.
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0])))
	if errno != 0 {
		t.Fatal(errno)
	}
	slave, err := os.OpenFile(unix.ByteSliceToString(name[:]), os.O_RDWR|unix.O_NOCTTY, 0)
	requireFixture(t, err)
	defer slave.Close()
	term, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TIOCGETA)
	requireFixture(t, err)
	term.Lflag &^= unix.ECHO | unix.ECHONL
	term.Oflag &^= unix.ONLCR
	requireFixture(t, unix.IoctlSetTermios(int(slave.Fd()), unix.TIOCSETA, term))
	var stdout bytes.Buffer
	cmd.Stdin, cmd.Stderr, cmd.Stdout = slave, slave, &stdout
	requireFixture(t, cmd.Start())
	var stderr strings.Builder
	finish := syncIntegrationWait(t, cmd, stdout.String, func() string {
		// The child has exited. Drain queued stderr before closing the last
		// slave descriptor (which can discard unread terminal output on macOS).
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		var chunk [1024]byte
		for {
			n, err := unix.Poll(fds, 0)
			if errors.Is(err, syscall.EINTR) {
				continue
			}
			requireFixture(t, err)
			if n == 0 || fds[0].Revents&unix.POLLIN == 0 {
				return stderr.String()
			}
			n, err = master.Read(chunk[:])
			requireFixture(t, err)
			stderr.Write(chunk[:n])
		}
	})
	read := make(chan string, 1)
	go func() {
		data := make([]byte, len(prompt))
		n, _ := io.ReadFull(master, data)
		read <- string(data[:n])
	}()
	select {
	case observed := <-read:
		if observed != prompt {
			t.Fatalf("PTY prompt = %q; want %q", observed, prompt)
		}
		stderr.WriteString(observed)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for interactive prompt")
	}
	beforeAnswer()
	_, err = io.WriteString(master, input)
	requireFixture(t, err)
	return finish()
}

func (got integrationOutput) want(t *testing.T, code int, stdout, stderr string) {
	t.Helper()
	if got != (integrationOutput{code, stdout, stderr}) {
		t.Fatalf("exit/stdout/stderr = %d / %q / %q; want %d / %q / %q", got.code, got.stdout, got.stderr, code, stdout, stderr)
	}
}

func integrationResult(status, tag string, cfg skeleupdate.InspectConfig) any {
	return struct {
		Status   string `json:"status"`
		Version  string `json:"version"`
		Home     string `json:"home"`
		Launcher string `json:"launcher"`
	}{status, tag, cfg.Home, cfg.Launcher}
}

func wantIntegrationJSON(t *testing.T, got integrationOutput, code int, id, message string, result any) {
	t.Helper()
	wantNativeMutationJSON(t, got, "install", code, id, message, result)
}

func wantNativeMutationJSON(t *testing.T, got integrationOutput, command string, code int, id, message string, result any) {
	t.Helper()
	want := envelope{APIVersion: "v1", Command: command, OK: code == 0, Result: result}
	if id != "" {
		want.Error = &diagnostic{id, message}
	}
	var out strings.Builder
	requireFixture(t, json.NewEncoder(&out).Encode(want))
	got.want(t, code, out.String(), "")
}

func wantIntegrationContenderFailure(t *testing.T, got integrationOutput, cfg skeleupdate.InspectConfig, winner string) {
	t.Helper()
	causes := []string{
		fmt.Sprintf("skeleupdate: lock installation directory %q: %v", filepath.Dir(cfg.Home), syscall.EWOULDBLOCK),
		fmt.Sprintf("skeleupdate: local enrollment requires an absent home: %v", os.ErrExist),
	}
	states := []string{"absent", "first installation pending. Wait for any active installation process to finish. If it is still pending, run recover from a trusted release build", "managed (confirmed " + winner + ")"}
	var result envelope
	requireFixture(t, json.Unmarshal([]byte(got.stdout), &result))
	for _, cause := range causes {
		for _, state := range states {
			message := fmt.Sprintf("Installation operation failed: %q. Observed state: %s. Inspect %q and %q before retrying.", cause, state, cfg.Home, cfg.Launcher)
			if result.Error != nil && result.Error.Message == message {
				wantIntegrationJSON(t, got, 1, "install.failed", message, nil)
				return
			}
		}
	}
	t.Fatalf("contender did not report a lock or vacancy conflict: %+v", got)
}

func requireUnchangedIntegrationTree(t *testing.T, root string, before map[string]string) {
	t.Helper()
	if after := previewTree(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("fixture changed at %q:\nbefore=%v\nafter=%v", root, before, after)
	}
}

func requireIntegrationStatus(t *testing.T, cfg skeleupdate.InspectConfig, status skeleupdate.InstallationStatus, tag string) {
	t.Helper()
	requireNativeInstallation(t, cfg, status, tag, "")
}

func requireNativeInstallation(t *testing.T, cfg skeleupdate.InspectConfig, status skeleupdate.InstallationStatus, active, previous string) {
	t.Helper()
	got, err := skeleupdate.InspectInstallation(cfg)
	if err != nil || got.Status != status || got.ActiveTag != active || got.PreviousTag != previous {
		t.Fatalf("inspection = %+v, %v; want status %v, active %q, previous %q", got, err, status, active, previous)
	}
	t.Logf("public inspection: %+v", got)
}

func assertIntegrationInstalled(t *testing.T, home, elsewhere string, release integrationDistribution) {
	t.Helper()
	cfg := integrationLayout(home)
	requireIntegrationStatus(t, cfg, skeleupdate.Managed, release.tag)
	requireNativeActive(t, home, elsewhere, release)
	profile := offlineSandbox + fmt.Sprintf(" (deny file-read* (subpath %q) (subpath %q))", filepath.Dir(release.exe), release.source)
	run := func(args ...string) integrationOutput {
		return runIntegrationCommand(t, integrationCommand(t, home, elsewhere, profile, cfg.Launcher, args...))
	}
	for _, check := range []struct {
		args          []string
		command, part string
	}{
		{[]string{"guides", "list"}, "guides.list", `"knowledge_version":"0.5.0"`},
		{[]string{"audit", "."}, "audit", `"result":`},
		{[]string{"init", "./demo", "--profile", "go-cli", "--name", "Example", "--id", "example", "--module", "example.com/example", "--dry-run"}, "init", `"result":`},
	} {
		got := run(append(check.args, "--format", "json")...)
		var parsed envelope
		requireFixture(t, json.Unmarshal([]byte(got.stdout), &parsed))
		if got.code != 0 || got.stderr != "" || !parsed.OK || parsed.APIVersion != "v1" || parsed.Command != check.command || !strings.Contains(got.stdout, check.part) {
			t.Fatalf("installed command %q did not operate offline: %+v", check.command, got)
		}
	}
	if _, err := os.Lstat(filepath.Join(elsewhere, "demo")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("init dry-run changed its destination: %v", err)
	}
}

func requireNativeActive(t *testing.T, home, elsewhere string, release integrationDistribution) {
	t.Helper()
	cfg := integrationLayout(home)
	for path, target := range map[string]string{
		cfg.Launcher:                       filepath.Join(cfg.Home, "current", "skelefoo"),
		filepath.Join(cfg.Home, "current"): filepath.Join("versions", release.tag),
	} {
		link, err := os.Readlink(path)
		if err != nil || link != target {
			t.Fatalf("link %s = %q, %v; want %q", path, link, err, target)
		}
		t.Logf("link: %s -> %s", path, link)
	}
	requireNativePayload(t, cfg, release)
	// The launcher must run without access to the build or the distribution.
	profile := offlineSandbox + fmt.Sprintf(" (deny file-read* (subpath %q) (subpath %q))", filepath.Dir(release.exe), release.source)
	runIntegrationCommand(t, integrationCommand(t, home, elsewhere, profile, cfg.Launcher, "version")).want(t, 0, release.tag+"\n", "")
}

func requireNativePayload(t *testing.T, cfg skeleupdate.InspectConfig, release integrationDistribution) {
	t.Helper()
	versionDir := filepath.Join(cfg.Home, "versions", release.tag)
	for _, name := range []string{"skelefoo", "LICENSE", "LICENSE-TEMPLATES", "THIRD_PARTY_NOTICES"} {
		path := filepath.Join(versionDir, name)
		info, err := os.Lstat(path)
		requireFixture(t, err)
		mode := os.FileMode(0600)
		if name == "skelefoo" {
			mode = 0700
		}
		if !info.Mode().IsRegular() || info.Mode().Perm() != mode || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
			t.Fatalf("unexpected installed permissions/ownership: %s mode=%v uid=%d", path, info.Mode(), info.Sys().(*syscall.Stat_t).Uid)
		}
		got, err := os.ReadFile(path)
		requireFixture(t, err)
		want, err := os.ReadFile(filepath.Join(filepath.Dir(release.exe), name))
		requireFixture(t, err)
		if !bytes.Equal(got, want) {
			t.Fatalf("%s differs from verified release", path)
		}
		t.Logf("installed %s: mode=%04o uid=%d bytes=%d sha256=%x", path, mode, os.Geteuid(), len(got), sha256.Sum256(got))
	}
}
