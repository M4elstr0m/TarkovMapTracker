package selfupdate

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/M4elstr0m/TarkovMapTracker/backend/version"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"golang.org/x/mod/semver"
)

const programName string = "TarkovMapTracker"

// standaloneProvider feeds the updater with the program found in the
// standalone zip, so that releases need no file made only for updating
type standaloneProvider struct{}

func (standaloneProvider) Name() string { return "standalone" }

func (standaloneProvider) Check(_ context.Context, req updater.CheckRequest) (*updater.Release, error) {
	latest, err := version.GetLatestRelease()
	if err != nil {
		return nil, err
	}
	if semver.Compare(latest.TagName, version.CurrentTag) <= 0 {
		return nil, nil
	}

	suffix := "-" + req.Platform + "-standalone.zip"
	for _, asset := range latest.Assets {
		if !strings.HasSuffix(asset.Name, suffix) {
			continue
		}

		program := programName
		if req.Platform == "windows" {
			program += ".exe"
		}

		return &updater.Release{
			Version:  strings.TrimPrefix(latest.TagName, "v"),
			Artifact: updater.Artifact{Filename: program},
			Metadata: map[string]any{"url": asset.URL, "digest": asset.Digest},
		}, nil
	}

	return nil, fmt.Errorf("%s has no standalone zip for %s", latest.TagName, req.Platform)
}

func (standaloneProvider) Download(ctx context.Context, release *updater.Release, dst io.Writer, _ func(written, total int64)) error {
	url, _ := release.Metadata["url"].(string)
	digest, _ := release.Metadata["digest"].(string)

	archive, err := os.CreateTemp("", programName+"-*.zip")
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()

	if err := fetch(ctx, url, digest, archive); err != nil {
		return err
	}

	return extract(archive.Name(), release.Artifact.Filename, dst)
}

// fetch downloads url into dst and checks it against the digest GitHub
// publishes for every release file
func fetch(ctx context.Context, url, digest string, dst io.Writer) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	client := http.Client{Timeout: 10 * time.Minute}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned %d", response.StatusCode)
	}

	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(dst, hash), response.Body); err != nil {
		return err
	}
	if "sha256:"+hex.EncodeToString(hash.Sum(nil)) != digest {
		return errors.New("the download does not match its checksum")
	}

	return nil
}

func extract(archive, name string, dst io.Writer) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()

	file, err := reader.Open(name)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(dst, file)

	return err
}
