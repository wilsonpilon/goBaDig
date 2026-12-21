package msx

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// bas2romReleaseAPI is MSXBAS2ROM's official release feed (the
// project's GitHub repository, https://github.com/amaurycarvalho/msxbas2rom).
const bas2romReleaseAPI = "https://api.github.com/repos/amaurycarvalho/msxbas2rom/releases/latest"

// maxBas2RomDownload bounds the release zip read into memory (the real
// ones are about 1.5-2.5 MB).
const maxBas2RomDownload = 64 << 20

type githubRelease struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

// bas2romAssetSuffix is the ending of the official release zip for a
// platform ("msxbas2rom-v1.8.1-windows-x64-bin.zip").
func bas2romAssetSuffix(goos, goarch string) (string, error) {
	switch {
	case goos == "windows" && goarch == "amd64":
		return "windows-x64-bin.zip", nil
	case goos == "windows" && goarch == "386":
		return "windows-x32-bin.zip", nil
	case goos == "linux" && goarch == "amd64":
		return "linux-x64-bin.zip", nil
	case goos == "darwin":
		return "mac-x86_64-bin.zip", nil
	}
	return "", fmt.Errorf("no official msxbas2rom build for %s/%s - install it manually and set BAS2ROM_PATH", goos, goarch)
}

// InstallBas2Rom downloads the latest official MSXBAS2ROM release for
// this OS and extracts its executable to bin/ next to goBaDig (ver
// Bas2RomBinDir), replacing any previous copy. Returns the executable's
// path and the release tag.
func InstallBas2Rom() (exePath, version string, err error) {
	binDir, err := Bas2RomBinDir()
	if err != nil {
		return "", "", err
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	return installBas2Rom(client, bas2romReleaseAPI, binDir, runtime.GOOS, runtime.GOARCH)
}

func installBas2Rom(client *http.Client, apiURL, binDir, goos, goarch string) (string, string, error) {
	suffix, err := bas2romAssetSuffix(goos, goarch)
	if err != nil {
		return "", "", err
	}

	var release githubRelease
	if err := getJSON(client, apiURL, &release); err != nil {
		return "", "", fmt.Errorf("query msxbas2rom releases: %w", err)
	}
	downloadURL := ""
	for _, asset := range release.Assets {
		if strings.HasSuffix(asset.Name, suffix) {
			downloadURL = asset.URL
			break
		}
	}
	if downloadURL == "" {
		return "", "", fmt.Errorf("release %s has no asset ending in %s", release.TagName, suffix)
	}

	data, err := download(client, downloadURL)
	if err != nil {
		return "", "", fmt.Errorf("download %s: %w", downloadURL, err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", "", fmt.Errorf("open msxbas2rom zip: %w", err)
	}

	exeName := bas2romExeBase
	if goos == "windows" {
		exeName += ".exe"
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || path.Base(f.Name) != exeName {
			continue
		}
		exePath, err := extractTo(f, filepath.Join(binDir, exeName))
		if err != nil {
			return "", "", err
		}
		return exePath, release.TagName, nil
	}
	return "", "", fmt.Errorf("release %s zip does not contain %s", release.TagName, exeName)
}

func getJSON(client *http.Client, url string, into any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: HTTP %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(into)
}

func download(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBas2RomDownload+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBas2RomDownload {
		return nil, fmt.Errorf("download larger than %d bytes", maxBas2RomDownload)
	}
	return data, nil
}

// extractTo writes one zip entry to dest through a temporary file, so a
// failed extraction never leaves a half-written executable behind.
func extractTo(f *zip.File, dest string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return "", fmt.Errorf("create %s: %w", filepath.Dir(dest), err)
	}
	src, err := f.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dest), ".msxbas2rom-*")
	if err != nil {
		return "", fmt.Errorf("write to %s: %w", filepath.Dir(dest), err)
	}
	if _, err := io.Copy(tmp, src); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	if err := os.Rename(tmp.Name(), dest); err != nil {
		os.Remove(tmp.Name())
		return "", fmt.Errorf("replace %s: %w", dest, err)
	}
	return dest, nil
}
