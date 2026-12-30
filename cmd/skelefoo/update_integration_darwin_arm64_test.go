//go:build cgo && !ios

package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"aead.dev/minisign"
	"github.com/pablobernardo/skeleupdate"
)

const nativeReleaseAPI = "/repos/pablobernardo/skelefoo/releases"

func TestOfficialUpdateNative(t *testing.T) {
	root := nativeIntegrationRoot(t)
	public, private, err := minisign.GenerateEdDSAKey(rand.Reader)
	requireFixture(t, err)
	source, err := filepath.Abs("../..")
	requireFixture(t, err)
	remote := newNativeUpdateRemote(t)
	overlay := installIntegrationOverlay(t, root, source, public.String(), nativeUpdateTransportOverlay(t, root, source, remote))
	first := buildInstallDistribution(t, root, source, overlay, integrationTag, public, private)
	next := buildInstallDistribution(t, root, source, overlay, integrationNext, public, private)
	remote.serve(next, "")

	t.Run("consent, authenticated update, stale authorization and retained reactivation", func(t *testing.T) {
		home, cwd, cfg := enrollNativeUpdate(t, first)
		run := func(t *testing.T, profile string, args ...string) integrationOutput {
			return runIntegrationCommand(t, integrationCommand(t, home, cwd, profile, cfg.Launcher, append(args, "--format", "json")...))
		}
		unchanged := func(t *testing.T) {
			requireNativeInstallation(t, cfg, skeleupdate.Managed, first.tag, "")
			requireNativeVersionDirs(t, cfg, first.tag)
			requireNativeActive(t, home, cwd, first)
		}
		wantNativeMutationJSON(t, run(t, remote.profile(), "update"), "update", 2, "update.authorization-required", "Update requires --yes without an interactive terminal or with JSON output.", nil)
		remote.wantRequests(t)
		unchanged(t)

		prompt := fmt.Sprintf("Update SkeleFoo from %s to %s at %q and %q? [y/N] ", first.tag, next.tag, cfg.Launcher, cfg.Home)
		cmd := integrationCommand(t, home, cwd, remote.profile(), cfg.Launcher, "update")
		declined := runIntegrationPTY(t, cmd, prompt, "\n", func() { unchanged(t) })
		declined.want(t, 2, "", prompt+"Error: Update was not authorized; no files were written.\nNext: skelefoo help update\n")
		remote.wantRequests(t)
		unchanged(t)

		const missing = "v1.2.5"
		cause := "skeleupdate: release not found: github assets: release not found\ngithub assets: unexpected HTTP status 404"
		wantNativeMutationJSON(t, run(t, remote.profile(), "update", "--yes", "--to", missing), "update", 1, "update.failed", nativeUpdateFailure(cfg, cause, "managed (confirmed "+first.tag+")"), nil)
		remote.wantRequests(t, "/tags/"+missing)
		unchanged(t)

		for _, tc := range []struct{ change, cause string }{
			{"manifest", "skeleupdate: manifest authentication failed"},
			{"archive", "skeleupdate: checksum mismatch"},
		} {
			t.Run("altered "+tc.change, func(t *testing.T) {
				remote.serve(next, tc.change)
				wantNativeMutationJSON(t, run(t, remote.profile(), "update", "--yes", "--to", next.tag), "update", 1, "update.failed", nativeUpdateFailure(cfg, tc.cause, "managed (confirmed "+first.tag+")"), nil)
				requests := nativeUpdateRequests(next.tag)
				if tc.change == "manifest" {
					requests = requests[:3]
				}
				remote.wantRequests(t, requests...)
				unchanged(t)
			})
		}
		remote.serve(next, "")

		// Update holds the engine lock before its first download request. Gate
		// the older authorization at its terminal prompt instead, so the second
		// real CLI can change the active tag before the first acquires that lock.
		cmd = integrationCommand(t, home, cwd, remote.profile(), cfg.Launcher, "update", "--to", next.tag)
		stale := runIntegrationPTY(t, cmd, prompt, "y\n", func() {
			unchanged(t)
			remote.wantRequests(t)
			wantNativeMutationJSON(t, run(t, remote.profile(), "update", "--yes"), "update", 0, "", "", nativeUpdateResult("updated", next.tag, first.tag, cfg))
			remote.wantRequests(t, nativeUpdateRequests(next.tag)...)
		})
		stale.want(t, 2, "", prompt+fmt.Sprintf("Error: The active version changed after selection. Authorization is stale; select and authorize the update again. Observed state: managed (confirmed %s). Inspect %q and %q before retrying.\nNext: skelefoo help update\n", next.tag, cfg.Home, cfg.Launcher))
		remote.wantRequests(t)
		requireNativeInstallation(t, cfg, skeleupdate.Managed, next.tag, first.tag)
		requireNativeVersionDirs(t, cfg, first.tag, next.tag)
		requireNativeActive(t, home, cwd, next)
		requireNativePayload(t, cfg, first)

		// 003D.1 admits only a newer retained target. Arrange it with the
		// engine's authenticated public Rollback, not a CLI alias or a record edit.
		wantNativeMutationJSON(t, run(t, offlineSandbox, "update", "--yes", "--to", first.tag), "update", 2, "update.blocked", "--to must name a version newer than the running version.", nil)
		requireNativeInstallation(t, cfg, skeleupdate.Managed, next.tag, first.tag)
		requireFixture(t, skeleupdate.Rollback(t.Context(), skeleupdate.InstallConfig{
			InspectConfig: cfg, Owner: "pablobernardo", Repository: "skelefoo", PublicKey: public.String(),
			AssetName: officialAssetName, Notices: []string{"LICENSE", "LICENSE-TEMPLATES", "THIRD_PARTY_NOTICES"},
		}, next.tag, first.tag))
		requireNativeInstallation(t, cfg, skeleupdate.Managed, first.tag, next.tag)
		wantNativeMutationJSON(t, run(t, offlineSandbox, "update", "--yes", "--to", next.tag), "update", 0, "", "", nativeUpdateResult("reactivated", next.tag, first.tag, cfg))
		remote.wantRequests(t)
		requireNativeInstallation(t, cfg, skeleupdate.Managed, next.tag, first.tag)
		requireNativeVersionDirs(t, cfg, first.tag, next.tag)
		requireNativeActive(t, home, cwd, next)
		requireNativePayload(t, cfg, first)
	})

	t.Run("reporting failure after a confirmed update", func(t *testing.T) {
		home, cwd, cfg := enrollNativeUpdate(t, first)
		// Inherit a valid, read-only fd. The result write fails with EBADF
		// rather than terminating the subprocess with SIGPIPE.
		readOnly, err := os.Open(os.DevNull)
		requireFixture(t, err)
		t.Cleanup(func() { requireFixture(t, readOnly.Close()) })

		args := []string{"update", "--yes", "--to", next.tag, "--format", "json"}
		cmd := integrationCommand(t, home, cwd, remote.profile(), cfg.Launcher, args...)
		cmd.Stdout = readOnly
		got := runIntegrationCommand(t, cmd)
		got.want(t, 1, "", fmt.Sprintf("Could not report update result. Operation completed. Observed state: managed (confirmed %s). Inspect %q and %q before retrying.\n", next.tag, cfg.Home, cfg.Launcher))
		remote.wantRequests(t, nativeUpdateRequests(next.tag)...)
		requireNativeInstallation(t, cfg, skeleupdate.Managed, next.tag, first.tag)
		requireNativeActive(t, home, cwd, next)

		// The same request now runs from B and must not apply B again.
		retry := runIntegrationCommand(t, integrationCommand(t, home, cwd, remote.profile(), cfg.Launcher, args...))
		wantNativeMutationJSON(t, retry, "update", 2, "update.blocked", "--to must name a version newer than the running version.", nil)
		remote.wantRequests(t)
		requireNativeInstallation(t, cfg, skeleupdate.Managed, next.tag, first.tag)
		requireNativeVersionDirs(t, cfg, first.tag, next.tag)
		requireNativeActive(t, home, cwd, next)
		requireNativePayload(t, cfg, first)
	})

	t.Run("post-intent permission failure and offline recovery", func(t *testing.T) {
		home, cwd, cfg := enrollNativeUpdate(t, first)
		current := filepath.Join(cfg.Home, "current")
		// The exact destination is denied, not staging or intent publication.
		// This fault is an ordinary EPERM returned to the CLI, not a SIGKILL.
		profile := remote.profile() + fmt.Sprintf(" (deny file-write* (literal %q))", current)
		failed := runIntegrationCommand(t, integrationCommand(t, home, cwd, profile, cfg.Launcher, "update", "--to", next.tag, "--yes", "--format", "json"))
		wantNativeMutationJSON(t, failed, "update", 1, "update.failed", nativeUpdateFailure(cfg, "skeleupdate: replace current link: operation not permitted", "recovery required"), nil)
		remote.wantRequests(t, nativeUpdateRequests(next.tag)...)
		requireNativeInstallation(t, cfg, skeleupdate.RecoveryRequired, first.tag, "")
		requireNativeVersionDirs(t, cfg, first.tag, next.tag)
		requireNativeActive(t, home, cwd, first)
		requireNativePayload(t, cfg, next)

		// Copy only the verified executable, not its release materials. Recovery
		// takes no destination and does not rely on the current launcher's version.
		bootstrap := filepath.Join(cwd, "skelefoo")
		copyIntegrationFile(t, first.exe, bootstrap, 0755)
		prompt := fmt.Sprintf("Reconcile any pending SkeleFoo transition found when the recovery lock is acquired at %q and %q? [y/N] ", cfg.Launcher, cfg.Home)
		cmd := integrationCommand(t, home, cwd, offlineSandbox, bootstrap, "recover")
		declined := runIntegrationPTY(t, cmd, prompt, "\n", func() {
			requireNativeInstallation(t, cfg, skeleupdate.RecoveryRequired, first.tag, "")
		})
		declined.want(t, 2, "", prompt+"Error: Recovery was not authorized; no files were written.\nNext: skelefoo help recover\n")
		requireNativeInstallation(t, cfg, skeleupdate.RecoveryRequired, first.tag, "")
		requireNativeVersionDirs(t, cfg, first.tag, next.tag)
		requireNativeActive(t, home, cwd, first)
		requireNativePayload(t, cfg, next)
		got := runIntegrationCommand(t, integrationCommand(t, home, cwd, offlineSandbox, bootstrap, "recover", "--yes", "--format", "json"))
		wantNativeMutationJSON(t, got, "recover", 0, "", "", integrationResult("recovered", next.tag, cfg))
		remote.wantRequests(t)
		requireNativeInstallation(t, cfg, skeleupdate.Managed, next.tag, first.tag)
		requireNativeVersionDirs(t, cfg, first.tag, next.tag)
		requireNativeActive(t, home, cwd, next)
		requireNativePayload(t, cfg, first)
	})
}

func enrollNativeUpdate(t *testing.T, release integrationDistribution) (home, cwd string, cfg skeleupdate.InspectConfig) {
	t.Helper()
	home, cwd = physicalIntegrationDir(t), physicalIntegrationDir(t)
	cfg = integrationLayout(home)
	got := runIntegrationCommand(t, integrationCommand(t, home, cwd, offlineSandbox, release.exe, "install", "--yes", "--format", "json"))
	wantIntegrationJSON(t, got, 0, "", "", integrationResult("installed", release.tag, cfg))
	requireNativeInstallation(t, cfg, skeleupdate.Managed, release.tag, "")
	requireNativeActive(t, home, cwd, release)
	return home, cwd, cfg
}

func requireNativeVersionDirs(t *testing.T, cfg skeleupdate.InspectConfig, tags ...string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(cfg.Home, "versions"))
	requireFixture(t, err)
	var got []string
	for _, entry := range entries {
		if !entry.IsDir() {
			t.Fatalf("unexpected non-directory version entry: %v", entry)
		}
		got = append(got, entry.Name())
	}
	slices.Sort(tags)
	if !slices.Equal(got, tags) {
		t.Fatalf("published version directories = %v; want %v", got, tags)
	}
}

func nativeUpdateResult(status, active, previous string, cfg skeleupdate.InspectConfig) any {
	return struct {
		Status   string `json:"status"`
		Version  string `json:"version"`
		Home     string `json:"home"`
		Launcher string `json:"launcher"`
		Previous string `json:"previous_version"`
	}{status, active, cfg.Home, cfg.Launcher, previous}
}

func nativeUpdateFailure(cfg skeleupdate.InspectConfig, cause, state string) string {
	return fmt.Sprintf("Update operation failed: %q. Observed state: %s. Inspect %q and %q before retrying.", cause, state, cfg.Home, cfg.Launcher)
}

type nativeUpdateRemote struct {
	address, certificate string
	mu                   sync.Mutex
	release              integrationDistribution
	alter                string
	requests             []string
}

func newNativeUpdateRemote(t *testing.T) *nativeUpdateRemote {
	t.Helper()
	public, key, err := ed25519.GenerateKey(rand.Reader)
	requireFixture(t, err)
	now := time.Now()
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Minute), NotAfter: now.Add(15 * time.Minute), IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, public, key)
	requireFixture(t, err)
	remote := &nativeUpdateRemote{certificate: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))}
	server := httptest.NewUnstartedServer(http.HandlerFunc(remote.handle))
	t.Cleanup(server.Close)
	remote.address = server.Listener.Addr().String()
	host, _, err := net.SplitHostPort(remote.address)
	requireFixture(t, err)
	if host != "127.0.0.1" {
		t.Fatalf("expected IPv4 loopback listener, got %s", remote.address)
	}
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	server.StartTLS()
	return remote
}

func (r *nativeUpdateRemote) profile() string {
	// Seatbelt requires the token "localhost", not a numeric loopback
	// address. The TLS dialer still uses the already-validated numeric IP.
	return offlineSandbox + fmt.Sprintf(" (allow network-outbound (remote tcp %q))", strings.Replace(r.address, "127.0.0.1:", "localhost:", 1))
}

func (r *nativeUpdateRemote) serve(release integrationDistribution, alter string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.release, r.alter = release, alter
}

func nativeUpdateRequests(tag string) []string {
	return []string{"/tags/" + tag, "/assets/3", "/assets/2", "/assets/1"}
}

func (r *nativeUpdateRemote) wantRequests(t *testing.T, want ...string) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if !slices.Equal(r.requests, want) {
		t.Fatalf("loopback requests = %v; want %v", r.requests, want)
	}
	r.requests = nil
}

func (r *nativeUpdateRemote) handle(w http.ResponseWriter, req *http.Request) {
	path := strings.TrimPrefix(req.URL.RequestURI(), nativeReleaseAPI)
	r.mu.Lock()
	r.requests = append(r.requests, path)
	release, alter := r.release, r.alter
	r.mu.Unlock()
	if req.Method != http.MethodGet || req.Host != "api.github.com" || req.Header.Get("Authorization") != "" {
		http.Error(w, "unexpected fixture request", http.StatusBadRequest)
		return
	}
	switch path {
	case "/tags/" + release.tag:
		_, _ = fmt.Fprintf(w, `{"id":1,"tag_name":%q,"draft":false,"prerelease":false,"assets":[{"id":1,"name":%q,"state":"uploaded","size":%d},{"id":2,"name":"SHA256SUMS","state":"uploaded","size":%d},{"id":3,"name":"SHA256SUMS.minisig","state":"uploaded","size":%d}]}`,
			release.tag, release.name, len(release.archive), len(release.manifest), len(release.signature))
	case "/assets/1", "/assets/2", "/assets/3":
		data := release.signature
		if path == "/assets/1" {
			data = release.archive
		} else if path == "/assets/2" {
			data = release.manifest
		}
		if path == "/assets/1" && alter == "archive" || path == "/assets/2" && alter == "manifest" {
			data = bytes.Clone(data)
			data[0] ^= 1 // Keep the advertised size unchanged; real verification must reject the bytes.
		}
		w.Header().Set("Content-Length", fmt.Sprint(len(data)))
		_, _ = w.Write(data)
	default:
		http.NotFound(w, req)
	}
}

func nativeUpdateTransportOverlay(t *testing.T, root, source string, remote *nativeUpdateRemote) map[string]string {
	t.Helper()
	pkg := filepath.Join(source, "cmd", "skelefoo")
	mainPath, mainFixture := filepath.Join(pkg, "main.go"), filepath.Join(root, "main.go")
	data, err := os.ReadFile(mainPath)
	requireFixture(t, err)
	// FindUpdate constructs its own transport; supply the fixture's discovery
	// result only at the CLI's pre-existing finder boundary. The native run
	// doesn't prove GitHub discovery. Exact release metadata, download,
	// authentication, publication and reconciliation still run in SkeleUpdate.
	const finder = "skeleupdate.Check, skeleupdate.FindUpdate)"
	if bytes.Count(data, []byte(finder)) != 1 {
		t.Fatalf("%s: expected exactly one dispatcher finder binding", mainPath)
	}
	requireFixture(t, os.WriteFile(mainFixture, bytes.ReplaceAll(data, []byte(finder), []byte("skeleupdate.Check, nativeFixtureFindUpdate)")), 0600))
	transport := filepath.Join(root, "native_update_transport.go")
	requireFixture(t, os.WriteFile(transport, fmt.Appendf(nil, `package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"os"
	"slices"

	"github.com/pablobernardo/skeleupdate"
)

func init() {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = nil
	tr.DialContext = func(context.Context, string, string) (net.Conn, error) {
		return nil, fmt.Errorf("fixture permits only TLS to its loopback listener")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM([]byte(%q)) {
		panic("invalid fixture certificate")
	}
	tr.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network != "tcp" || addr != "api.github.com:443" {
			return nil, fmt.Errorf("unexpected fixture destination: %%s %%s", network, addr)
		}
		dialer := tls.Dialer{Config: &tls.Config{RootCAs: pool, ServerName: "127.0.0.1", NextProtos: []string{"http/1.1"}}}
		return dialer.DialContext(ctx, "tcp4", %q)
	}
	http.DefaultTransport = tr
}

func nativeFixtureFindUpdate(ctx context.Context, cfg skeleupdate.Config) (string, error) {
	if slices.Contains(os.Args[1:], "--to") || cfg.Owner != "pablobernardo" || cfg.Repository != "skelefoo" || cfg.CurrentVersion != %q || cfg.AssetName(%q) != %q {
		return "", fmt.Errorf("unexpected fixture discovery query")
	}
	return %q, ctx.Err()
}
`, remote.certificate, remote.address, integrationTag, integrationNext, "skelefoo_"+integrationNext+"_darwin_arm64.tar.gz", integrationNext), 0600))
	return map[string]string{mainPath: mainFixture, filepath.Join(pkg, "native_update_transport.go"): transport}
}
