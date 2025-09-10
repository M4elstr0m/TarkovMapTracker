package version

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Not secure but enough for now

const CurrentTag string = "v2.0.1"
const RepoOwner string = "M4elstr0m"
const RepoName string = "TarkovMapTracker"
const RepoLink string = "https://github.com/M4elstr0m/TarkovMapTracker"

// Type used to parse version json
type githubRelease struct {
	TagName string `json:"tag_name"`
}

/*Returns the latest release tag from Github (eg. v2.0.1)*/
func getLatestReleaseTag() (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", RepoOwner, RepoName)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", err
	}

	return release.TagName, nil
}

/*Returns whether current version is the latest available*/
func IsLatestVersion() bool {
	latestTag, err := getLatestReleaseTag()
	if err != nil {
		return false
	}
	return CurrentTag == latestTag
}
