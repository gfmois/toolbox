package command

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"toolbox-cli/internal/cli"
	"toolbox-cli/internal/ui"
)

const (
	githubRepo    = "gfmois/toolbox"
	githubAPIBase = "https://api.github.com/repos/" + githubRepo
	assetBaseURL  = "https://github.com/" + githubRepo + "/releases/download"
)

func runSelf(version string, args []string) int {
	if len(args) == 0 {
		cli.PrintSelfHelp(version)
		return exitOK
	}

	switch args[0] {
	case cli.CommandHelp:
		cli.PrintSelfHelp(version)
		return exitOK
	case cli.CommandSelfUpdate:
		return runSelfUpdate(version, args[1:])
	default:
		cli.PrintSelfHelp(version)
		return exitError
	}
}

func runSelfUpdate(currentVersion string, args []string) int {
	targetVersion := parseSelfUpdateFlag(args)

	ui.PrintMessage("Current version: %s", currentVersion)

	release, err := fetchGitHubRelease(targetVersion)
	if err != nil {
		return fail(err)
	}

	latestVersion := strings.TrimPrefix(release.TagName, "v")

	if targetVersion == "" && !isNewer(currentVersion, latestVersion) {
		ui.PrintMessage("Toolbox is already up to date (v%s).", currentVersion)
		return exitOK
	}

	if targetVersion != "" {
		if latestVersion == currentVersion {
			ui.PrintMessage("Toolbox is already at v%s.", currentVersion)
			return exitOK
		}
		ui.PrintMessage("Updating to v%s...", latestVersion)
	} else {
		ui.PrintMessage("New version available: %s (currently %s).", latestVersion, currentVersion)
		ui.PrintMessage("Updating to v%s...", latestVersion)
	}

	binaryPath, err := os.Executable()
	if err != nil {
		return failf("could not determine executable path: %v", err)
	}

	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}

	assetName := fmt.Sprintf("toolbox_v%s_%s_%s%s.tar.gz", latestVersion, runtime.GOOS, runtime.GOARCH, ext)
	if runtime.GOOS == "windows" {
		assetName = fmt.Sprintf("toolbox_v%s_%s_%s.zip", latestVersion, runtime.GOOS, runtime.GOARCH)
	}

	var assetURL string
	for _, asset := range release.Assets {
		if asset.Name == assetName {
			assetURL = asset.BrowserDownloadURL
			break
		}
	}
	if assetURL == "" {
		return failf("no release asset found for %s %s (expected %s)", runtime.GOOS, runtime.GOARCH, assetName)
	}

	ui.PrintMessage("Downloading %s...", assetName)

	tmpDir, err := os.MkdirTemp("", "toolbox-selfupdate-*")
	if err != nil {
		return failf("failed to create temp directory: %v", err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	archivePath := filepath.Join(tmpDir, assetName)
	if err := downloadFile(assetURL, archivePath); err != nil {
		return failf("download failed: %v", err)
	}

	checksumsURL := fmt.Sprintf("%s/download/v%s/SHA256SUMS.txt", assetBaseURL, latestVersion)
	checksumsPath := filepath.Join(tmpDir, "SHA256SUMS.txt")
	if err := downloadFile(checksumsURL, checksumsPath); err != nil {
		return failf("failed to download checksums: %v", err)
	}

	if err := verifyChecksum(archivePath, checksumsPath, assetName); err != nil {
		return failf("checksum verification failed: %v", err)
	}

	ui.PrintMessage("Checksum verified.")

	extractDir := filepath.Join(tmpDir, "extracted")
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return failf("failed to create extract directory: %v", err)
	}

	if err := extractArchive(archivePath, extractDir); err != nil {
		return failf("failed to extract archive: %v", err)
	}

	newBin := filepath.Join(extractDir, "bin", "toolbox"+ext)
	if _, err := os.Stat(newBin); err != nil {
		return failf("extracted binary not found: %v", err)
	}

	if err := replaceBinary(binaryPath, newBin); err != nil {
		return fail(err)
	}

	ui.PrintMessage("Toolbox updated to v%s!", latestVersion)
	return exitOK
}

func parseSelfUpdateFlag(args []string) string {
	for i, arg := range args {
		if arg == "--version" && i+1 < len(args) {
			v := args[i+1]
			if !strings.HasPrefix(v, "v") {
				v = "v" + v
			}
			return v
		}
	}
	return ""
}

type githubRelease struct {
	TagName string        `json:"tag_name"`
	Assets  []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func fetchGitHubRelease(tag string) (*githubRelease, error) {
	var url string
	if tag == "" {
		url = githubAPIBase + "/releases/latest"
	} else {
		url = githubAPIBase + "/releases/tags/" + tag
	}

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch release info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("GitHub API returned %d: %s", resp.StatusCode, string(body))
	}

	var release githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("failed to parse release info: %w", err)
	}

	if release.TagName == "" {
		return nil, fmt.Errorf("release tag name is empty")
	}

	return &release, nil
}

func isNewer(current, available string) bool {
	cParts := parseSemVer(current)
	aParts := parseSemVer(available)

	if aParts[0] != cParts[0] {
		return aParts[0] > cParts[0]
	}
	if aParts[1] != cParts[1] {
		return aParts[1] > cParts[1]
	}
	return aParts[2] > cParts[2]
}

func parseSemVer(v string) [3]int64 {
	v = strings.TrimPrefix(v, "v")
	parts := strings.SplitN(v, ".", 3)
	var result [3]int64
	for i, p := range parts {
		if i >= 3 {
			break
		}
		n := int64(0)
		fmt.Sscanf(p, "%d", &n)
		result[i] = n
	}
	return result
}

func downloadFile(url, dest string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}

	_, err = io.Copy(out, resp.Body)
	if closeErr := out.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	return err
}

func verifyChecksum(archivePath, checksumsPath, assetName string) error {
	data, err := os.ReadFile(checksumsPath)
	if err != nil {
		return fmt.Errorf("failed to read checksums file: %w", err)
	}

	var expectedChecksum string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == assetName {
			expectedChecksum = fields[0]
			break
		}
	}
	if expectedChecksum == "" {
		return fmt.Errorf("checksum not found for %s in SHA256SUMS.txt", assetName)
	}

	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}

	actual := hex.EncodeToString(h.Sum(nil))
	if actual != expectedChecksum {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedChecksum, actual)
	}

	return nil
}

func extractArchive(archivePath, destDir string) error {
	lower := strings.ToLower(archivePath)
	switch {
	case strings.HasSuffix(lower, ".zip"):
		return extractSelfupdateZip(archivePath, destDir)
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return extractSelfupdateTarGz(archivePath, destDir)
	default:
		return fmt.Errorf("unsupported archive: %s", archivePath)
	}
}

func extractSelfupdateZip(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		targetPath := filepath.Join(destDir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode().Perm())
		if err != nil {
			src.Close()
			return err
		}
		if _, err := io.Copy(dst, src); err != nil {
			dst.Close()
			src.Close()
			return err
		}
		dst.Close()
		src.Close()
	}
	return nil
}

func extractSelfupdateTarGz(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		targetPath := filepath.Join(destDir, filepath.FromSlash(header.Name))
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		dst, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(header.Mode).Perm())
		if err != nil {
			return err
		}
		if _, err := io.Copy(dst, tr); err != nil {
			dst.Close()
			return err
		}
		dst.Close()
	}
	return nil
}

func replaceBinary(oldPath, newPath string) error {
	dir := filepath.Dir(oldPath)

	tmpPath := filepath.Join(dir, "toolbox-new-"+fmt.Sprint(os.Getpid()))
	if err := copyFile(newPath, tmpPath); err != nil {
		return fmt.Errorf("failed to copy new binary: %w", err)
	}

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	if err := os.Rename(tmpPath, oldPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to replace binary: %w", err)
	}

	return nil
}
