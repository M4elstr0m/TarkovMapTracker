package version

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const CurrentTag string = "v3.5.0"
const RepoOwner string = "M4elstr0m"
const RepoName string = "TarkovMapTracker"
const RepoLink string = "https://github.com/M4elstr0m/TarkovMapTracker"

// Type used to parse version json
type githubRelease struct {
	TagName string `json:"tag_name"`
	Body    string `json:"body"`
	Assets  []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

/*Returns the latest release tag from Github (eg. v2.0.1)*/
func GetLatestRelease() (*githubRelease, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", RepoOwner, RepoName)

	var client http.Client = http.Client{Timeout: 5 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var release *githubRelease
	err = json.NewDecoder(resp.Body).Decode(&release)
	if err != nil {
		return nil, err
	}

	return release, nil
}

/*Returns whether current version is the latest available*/
func IsLatestVersion(latestRelease *githubRelease) bool {
	return CurrentTag == latestRelease.TagName
}
