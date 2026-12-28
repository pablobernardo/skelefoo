package main

import (
	"context"
	"errors"
	"fmt"
	"runtime"

	"github.com/pablobernardo/skeleupdate"
)

const (
	updateCommand = "update"
	checkFlag     = "--check"
	updateFailed  = "update.check-failed"
	owner         = "pablobernardo"
	repository    = "skelefoo"
)

var updateInfo = commandInfo{
	Name:    updateCommand,
	Summary: "Check stable releases on GitHub or preview an update.",
	Usage:   "update (--check | --dry-run)",
	Options: []optionInfo{
		{checkFlag, "Check only; never download or install."},
		{dryRunFlag, "Preview applicability and planned actions; never write files."},
	},
}

type updateResult struct {
	Status         string `json:"status"`
	CurrentVersion string `json:"current_version"`
	Channel        string `json:"channel"`
	LatestVersion  string `json:"latest_version,omitempty"`
	ReleaseURL     string `json:"release_url,omitempty"`
	AssetName      string `json:"asset_name,omitempty"`
}

type releaseCheck func(context.Context, skeleupdate.Config) (skeleupdate.Result, error)

func checkUpdate(check releaseCheck) (updateResult, *diagnostic) {
	result := updateResult{CurrentVersion: version, Channel: "stable"}
	if version == "dev" {
		result.Status = "not_comparable"
		return result, nil
	}
	release, err := check(context.Background(), skeleupdate.Config{
		Owner: owner, Repository: repository, CurrentVersion: version,
		AssetName: func(tag string) string {
			return fmt.Sprintf("skelefoo_%s_%s_%s.tar.gz", tag, runtime.GOOS, runtime.GOARCH)
		},
	})
	if err != nil {
		message := "Could not check stable releases on GitHub."
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			message = "GitHub release check timed out."
		case errors.Is(err, skeleupdate.ErrRateLimited):
			message = "GitHub rate limit reached. Try again later."
		case errors.Is(err, skeleupdate.ErrAssetNotFound):
			message = "No uploaded archive for this platform on the latest stable release."
		case errors.Is(err, skeleupdate.ErrNoStableRelease):
			message = "No stable release found on GitHub."
		}
		return updateResult{}, &diagnostic{updateFailed, message}
	}
	switch release.Status {
	case skeleupdate.UpToDate:
		result.Status = "up_to_date"
	case skeleupdate.UpdateAvailable:
		result.Status = "update_available"
	case skeleupdate.Ahead:
		result.Status = "ahead"
	default:
		return updateResult{}, &diagnostic{updateFailed, "Unexpected release check result."}
	}
	result.LatestVersion = release.LatestVersion
	result.AssetName = release.AssetName
	result.ReleaseURL = "https://github.com/" + owner + "/" + repository + "/releases/tag/" + release.LatestVersion
	return result, nil
}

func (r updateResult) text(versionLabel string) string {
	headline := map[string]string{
		"not_comparable":   "Development builds cannot be compared with releases.",
		"up_to_date":       "SkeleFoo is up to date.",
		"update_available": "A new version of SkeleFoo is available.",
		"ahead":            "SkeleFoo is ahead of the latest stable release.",
	}[r.Status]
	text := fmt.Sprintf("%s\n%s: %s\nChannel: %s\n", headline, versionLabel, r.CurrentVersion, r.Channel)
	if r.ReleaseURL != "" {
		text += fmt.Sprintf("Latest: %s\nRelease: %s\n", r.LatestVersion, r.ReleaseURL)
	}
	return text
}
