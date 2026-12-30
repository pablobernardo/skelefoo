package main

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/pablobernardo/skeleupdate"
)

// The independently established Minisign Ed25519 public identity is pinned
// in source. Neither the distribution nor a runtime option can supply it.
const officialInstallPublicKey = "RWT6ffLHRwCKLsc7FhUmwbTHaP/wlhigmqMSATvp97hrsKoUX4bHDJ4R"

const pendingFirstInstallAdvice = "Wait for any active installation process to finish. If it is still pending, run recover from a trusted release build"

const (
	officialInstallCommand       = "install"
	yesFlag                      = "--yes"
	yesDescription               = "Authorize this operation; required for JSON or without a terminal."
	installAuthorizationRequired = "install.authorization-required"
	installUnsupported           = "install.unsupported"
	installTrustUnconfigured     = "install.trust-unconfigured"
	installBlocked               = "install.blocked"
	installFailed                = "install.failed"
)

var officialInstallInfo = commandInfo{
	Name: officialInstallCommand, Usage: "install [--yes]",
	Summary: "Enroll an authenticated release from local materials.",
	Options: []optionInfo{{yesFlag, yesDescription}},
}

type installResult struct {
	Status          string `json:"status"`
	Version         string `json:"version"`
	Home            string `json:"home"`
	Launcher        string `json:"launcher"`
	PreviousVersion string `json:"previous_version,omitempty"`
	attempted       bool
	observed        string
	engineCompleted bool
}

func (r installResult) text() string {
	action := map[string]string{
		"installed": "Installed", "updated": "Updated to",
		"reactivated": "Reactivated", "recovered": "Recovered",
	}[r.Status]
	text := fmt.Sprintf("%s SkeleFoo %s.\nLauncher: %q\nManaged home: %q\n", action, r.Version, r.Launcher, r.Home)
	if r.PreviousVersion != "" {
		text += "Previous version: " + r.PreviousVersion + "\n"
	}
	return text
}

func officialAssetName(tag, platform string) string {
	return "skelefoo_" + tag + "_" + platform + ".tar.gz"
}

func runOfficialInstall(yes, jsonMode bool) (installResult, *diagnostic, int) {
	if needsAuthorization(yes, jsonMode) {
		return installResult{}, &diagnostic{installAuthorizationRequired, "Installation requires --yes without an interactive terminal or with JSON output."}, conflictExit
	}
	if !validRequestedVersion(version) {
		return installResult{}, &diagnostic{installUnsupported, "Official installation requires an exact stable release build (vX.Y.Z)."}, conflictExit
	}
	if !supportedInstallUser() {
		return installResult{}, &diagnostic{installUnsupported, "Official installation requires macOS ARM64 with cgo and a non-elevated user."}, conflictExit
	}
	if !configuredInstallPin(officialInstallPublicKey) {
		return installResult{}, &diagnostic{installTrustUnconfigured, "This build has no valid pinned public identity for official installation."}, conflictExit
	}

	home, cfg, problem := officialInstallConfig(installBlocked)
	if problem != nil {
		return installResult{}, problem, conflictExit
	}
	info, err := inspectOfficialInstall(home, cfg.InspectConfig)
	if err != nil {
		return installResult{}, &diagnostic{installBlocked, fmt.Sprintf("Could not inspect safe installation paths under %q: %q.", home, err)}, conflictExit
	}
	if message := installLayoutBlocker(info); message != "" {
		return installResult{}, &diagnostic{installBlocked, message}, conflictExit
	}

	exe, err := os.Executable()
	var directory string
	if err == nil {
		directory, err = installMaterials(exe, version)
	}
	if err != nil {
		return installResult{}, &diagnostic{installBlocked, fmt.Sprintf("Could not use local release materials: %q.", err)}, conflictExit
	}
	if !yes {
		approved, err := confirmInstall(os.Stdin, os.Stderr, "Install SkeleFoo "+version, cfg.InspectConfig)
		if err != nil {
			return installResult{}, &diagnostic{installFailed, fmt.Sprintf("Could not obtain terminal confirmation: %q.", err)}, failureExit
		}
		if !approved {
			return installResult{}, &diagnostic{installAuthorizationRequired, "Installation was not authorized; no files were written."}, conflictExit
		}
		// The layout may have changed while waiting for the user's response.
		info, err := inspectOfficialInstall(home, cfg.InspectConfig)
		if err != nil {
			return installResult{}, &diagnostic{installBlocked, fmt.Sprintf("Could not recheck installation paths: %q.", err)}, conflictExit
		}
		if message := installLayoutBlocker(info); message != "" {
			return installResult{}, &diagnostic{installBlocked, message}, conflictExit
		}
	}

	// The engine is the only writer of Home, its record and the launcher.
	signal.Ignore(syscall.SIGPIPE)
	result := installResult{Home: cfg.Home, Launcher: cfg.Launcher, Status: "installed", attempted: true}
	if err = prepareInstallParents(home, true); err == nil {
		err = skeleupdate.EnrollLocal(context.Background(), cfg, version, directory)
	}
	info, inspectErr := inspectOfficialInstall(home, cfg.InspectConfig)
	if err == nil && inspectErr == nil && info.Status == skeleupdate.Managed && info.ActiveTag == version {
		result.Version = info.ActiveTag
		return result, nil, 0
	}
	if err == nil {
		err = errors.New("the expected confirmed installation could not be observed")
	}
	observed := observedInstallation(info, inspectErr)
	return result, &diagnostic{installFailed, fmt.Sprintf("Installation operation failed: %q. Observed state: %s. Inspect %q and %q before retrying.", err, observed, cfg.Home, cfg.Launcher)}, failureExit
}

func needsAuthorization(yes, jsonMode bool) bool {
	return !yes && (jsonMode || !installTerminal())
}

func supportedInstallUser() bool {
	return supportsActivation && os.Geteuid() > 0 && os.Geteuid() == os.Getuid() && os.Getegid() == os.Getgid()
}

func officialInstallConfig(blockedID string) (string, skeleupdate.InstallConfig, *diagnostic) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) || filepath.Clean(home) != home || home == "/" {
		return "", skeleupdate.InstallConfig{}, &diagnostic{blockedID, "HOME must be a clean absolute path to a private, physical directory."}
	}
	return home, skeleupdate.InstallConfig{
		InspectConfig: skeleupdate.InspectConfig{
			Product: repository, Executable: repository,
			Home: filepath.Join(home, ".skele", "foo"), Launcher: filepath.Join(home, ".local", "bin", repository),
		},
		Owner: owner, Repository: repository, PublicKey: officialInstallPublicKey,
		AssetName: officialAssetName, Notices: []string{"LICENSE", "LICENSE-TEMPLATES", "THIRD_PARTY_NOTICES"},
	}, nil
}

func observedInstallation(info skeleupdate.InstallationInfo, err error) string {
	if err == nil {
		switch info.Status {
		case skeleupdate.Absent:
			return "absent"
		case skeleupdate.Managed:
			return "managed (confirmed " + info.ActiveTag + ")"
		case skeleupdate.Inconsistent:
			return "occupied or inconsistent"
		case skeleupdate.RecoveryRequired:
			if info.ActiveTag == "" {
				return "first installation pending. " + pendingFirstInstallAdvice
			}
			return "recovery required"
		}
	}
	return "unknown"
}

// Check the compile-time configuration before creating parents. SkeleUpdate
// alone authenticates release material against the pinned Minisign public key.
func configuredInstallPin(key string) bool {
	decoded, err := base64.StdEncoding.DecodeString(key)
	return err == nil && len(decoded) == 42 && string(decoded[:2]) == "Ed" && base64.StdEncoding.EncodeToString(decoded) == key
}

func inspectOfficialInstall(home string, cfg skeleupdate.InspectConfig) (skeleupdate.InstallationInfo, error) {
	if err := prepareInstallParents(home, false); err != nil {
		return skeleupdate.InstallationInfo{}, err
	}
	return skeleupdate.InspectInstallation(cfg)
}

func installLayoutBlocker(info skeleupdate.InstallationInfo) string {
	switch info.Status {
	case skeleupdate.RecoveryRequired:
		if info.ActiveTag == "" {
			return "First installation is pending. " + pendingFirstInstallAdvice + "."
		}
		return "A transition is pending. Run recover from a trusted release build after any active installation process finishes."
	case skeleupdate.Managed:
		return fmt.Sprintf("SkeleFoo %s is already managed. First installation does not replace or update it.", info.ActiveTag)
	case skeleupdate.Absent:
		return ""
	default:
		return "An official destination is occupied or inconsistent. Existing and historical installations are not adopted or replaced."
	}
}

func installMaterials(exe, tag string) (string, error) {
	if !filepath.IsAbs(exe) {
		return "", errors.New("bootstrap path is not absolute")
	}
	resolved, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return "", err
	}
	if externalInstallBootstrap(resolved) {
		return "", errors.New("use the external package manager for this executable")
	}
	directory := filepath.Dir(resolved)
	for _, name := range []string{officialAssetName(tag, "darwin_arm64"), "SHA256SUMS", "SHA256SUMS.minisig"} {
		path := filepath.Join(directory, name)
		info, err := os.Lstat(path)
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("%q is not a regular distribution file", path)
		}
	}
	return directory, nil
}

func confirmInstall(in io.Reader, out io.Writer, action string, cfg skeleupdate.InspectConfig) (bool, error) {
	if _, err := fmt.Fprintf(out, "%s at %q and %q? [y/N] ", action, cfg.Launcher, cfg.Home); err != nil {
		return false, err
	}
	answer, err := bufio.NewReaderSize(in, 32).ReadSlice('\n')
	if errors.Is(err, io.EOF) || errors.Is(err, bufio.ErrBufferFull) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	reply := strings.TrimSpace(string(answer))
	return strings.EqualFold(reply, "y") || strings.EqualFold(reply, "yes"), nil
}
