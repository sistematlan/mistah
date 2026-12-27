// Package updater provides explicit, user-triggered update checking and
// self-updating for mistah.
//
// Zero-telemetry contract: this package NEVER runs in the background or on
// startup. Network calls happen strictly when the user invokes `mistah update`
// or presses [U] in the TUI.
package updater

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Method represents how the running mistah binary was installed.
type Method string

const (
	MethodHomebrew   Method = "homebrew"
	MethodScoop      Method = "scoop"
	MethodStandalone Method = "standalone"
)

var (
	defaultLatestURL = "https://api.github.com/repos/sistematlan/mistah/releases/latest"
	httpClient       = http.DefaultClient
)

const maxArchiveBytes = 64 * 1024 * 1024 // 64 MiB safety cap

// Release describes a published GitHub Release of mistah.
type Release struct {
	TagName string  `json:"tag_name"`
	HTMLURL string  `json:"html_url"`
	Assets  []Asset `json:"assets"`
}

// Asset is one downloadable file attached to a GitHub Release.
type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// CheckResult summarizes the comparison between the running binary and GitHub's latest release.
type CheckResult struct {
	CurrentVersion  string  `json:"current_version"`
	LatestVersion   string  `json:"latest_version"`
	UpdateAvailable bool    `json:"update_available"`
	IsDevBuild      bool    `json:"is_dev_build"`
	Method          Method  `json:"method"`
	ExecutablePath  string  `json:"executable_path"`
	ReleaseURL      string  `json:"release_url"`
	Release         Release `json:"-"`
}

// DetectExecutable resolves the active executable path (preserving symlinks
// for inspection while also checking the resolved target).
func DetectExecutable() (exePath string, method Method) {
	raw, err := os.Executable()
	if err != nil || raw == "" {
		return "", MethodStandalone
	}
	resolved, err := filepath.EvalSymlinks(raw)
	if err != nil || resolved == "" {
		resolved = raw
	}
	CleanupStaleOldBinary(resolved)
	return resolved, DetectMethod(raw, resolved)
}

// DetectMethod classifies an executable path into Homebrew, Scoop, or Standalone.
func DetectMethod(paths ...string) Method {
	for _, p := range paths {
		norm := strings.ToLower(strings.ReplaceAll(p, "\\", "/"))
		if strings.Contains(norm, "/caskroom/mistah/") ||
			strings.Contains(norm, "/cellar/mistah/") ||
			strings.Contains(norm, "/homebrew/") ||
			strings.Contains(norm, "/linuxbrew/") {
			return MethodHomebrew
		}
		if strings.Contains(norm, "/scoop/apps/mistah/") ||
			strings.Contains(norm, "/scoop/shims/") {
			return MethodScoop
		}
	}
	return MethodStandalone
}

// CleanupStaleOldBinary removes a leftover `<exe>.old` left by a previous Windows self-update.
func CleanupStaleOldBinary(exePath string) {
	if exePath == "" {
		return
	}
	_ = os.Remove(exePath + ".old")
}

// CheckLatest queries the GitHub Releases API (or a custom endpoint in tests)
// and determines whether a newer release is available.
func CheckLatest(ctx context.Context, currentVersion string) (CheckResult, error) {
	return CheckLatestFromURL(ctx, currentVersion, defaultLatestURL)
}

func CheckLatestFromURL(ctx context.Context, currentVersion, apiURL string) (CheckResult, error) {
	exePath, method := DetectExecutable()

	reqCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, apiURL, nil)
	if err != nil {
		return CheckResult{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "mistah-updater")

	resp, err := httpClient.Do(req)
	if err != nil {
		return CheckResult{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CheckResult{}, fmt.Errorf("github releases API returned HTTP %d", resp.StatusCode)
	}

	var rel Release
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2*1024*1024)).Decode(&rel); err != nil {
		return CheckResult{}, err
	}

	curClean := NormalizeVersion(currentVersion)
	latClean := NormalizeVersion(rel.TagName)
	isDev := curClean == "" || curClean == "dev" || curClean == "unknown"

	avail := false
	if latClean != "" {
		if isDev {
			avail = true
		} else {
			avail = CompareSemver(curClean, latClean) < 0
		}
	}

	return CheckResult{
		CurrentVersion:  displayVersion(currentVersion),
		LatestVersion:   displayVersion(rel.TagName),
		UpdateAvailable: avail,
		IsDevBuild:      isDev,
		Method:          method,
		ExecutablePath:  exePath,
		ReleaseURL:      rel.HTMLURL,
		Release:         rel,
	}, nil
}

func NormalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

func displayVersion(v string) string {
	n := NormalizeVersion(v)
	if n == "" || n == "dev" || n == "unknown" {
		return "dev"
	}
	return "v" + n
}

// CompareSemver returns -1 if a < b, 0 if a == b, +1 if a > b.
func CompareSemver(a, b string) int {
	pa := parseSemverParts(a)
	pb := parseSemverParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func parseSemverParts(v string) [3]int {
	v = NormalizeVersion(v)
	if dash := strings.IndexByte(v, '-'); dash >= 0 {
		v = v[:dash]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}

// ExpectedArchiveName returns the GoReleaser archive filename for (version, goos, goarch).
func ExpectedArchiveName(tag, goos, goarch string) string {
	ver := NormalizeVersion(tag)
	ext := "tar.gz"
	if goos == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("mistah_%s_%s_%s.%s", ver, goos, goarch, ext)
}

// Upgrade performs the update using the detected installation method.
func Upgrade(ctx context.Context, res CheckResult, out io.Writer) error {
	switch res.Method {
	case MethodHomebrew:
		return runPackageManager(ctx, out, "brew", "upgrade", "--cask", "mistah")
	case MethodScoop:
		return runPackageManager(ctx, out, "scoop", "update", "mistah")
	default:
		if res.ExecutablePath == "" {
			return errors.New("could not determine executable path")
		}
		return UpgradeStandalone(ctx, res.Release, res.ExecutablePath, runtime.GOOS, runtime.GOARCH)
	}
}

func runPackageManager(ctx context.Context, out io.Writer, bin string, args ...string) error {
	if bin == "brew" {
		// Best-effort tap refresh first so brew sees the newest cask version immediately.
		upd := exec.CommandContext(ctx, "brew", "update")
		upd.Stdout = out
		upd.Stderr = out
		_ = upd.Run()
	}
	c := exec.CommandContext(ctx, bin, args...)
	c.Stdout = out
	c.Stderr = out
	return c.Run()
}

// ErrPermissionDenied indicates the standalone binary lives in a root-owned
// directory (e.g. /usr/local/bin) and needs elevated privileges to replace.
var ErrPermissionDenied = errors.New("permission denied writing executable directory")

// UpgradeStandalone downloads checksums.txt + the platform archive, verifies
// SHA-256 integrity, extracts the new binary in memory, and atomically swaps it.
func UpgradeStandalone(ctx context.Context, rel Release, targetExe, goos, goarch string) error {
	archiveName := ExpectedArchiveName(rel.TagName, goos, goarch)

	var archiveURL, checksumsURL string
	for _, a := range rel.Assets {
		switch a.Name {
		case archiveName:
			archiveURL = a.BrowserDownloadURL
		case "checksums.txt":
			checksumsURL = a.BrowserDownloadURL
		}
	}
	if archiveURL == "" {
		return fmt.Errorf("release %s does not include asset %s", rel.TagName, archiveName)
	}
	if checksumsURL == "" {
		return fmt.Errorf("release %s is missing checksums.txt; refusing unverified update", rel.TagName)
	}

	checksumBytes, err := fetchBytes(ctx, checksumsURL, 512*1024)
	if err != nil {
		return fmt.Errorf("download checksums.txt: %w", err)
	}
	expectedHash, ok := parseChecksumFor(string(checksumBytes), archiveName)
	if !ok {
		return fmt.Errorf("checksums.txt has no SHA-256 entry for %s", archiveName)
	}

	archiveBytes, err := fetchBytes(ctx, archiveURL, maxArchiveBytes)
	if err != nil {
		return fmt.Errorf("download %s: %w", archiveName, err)
	}

	sum := sha256.Sum256(archiveBytes)
	actualHash := hex.EncodeToString(sum[:])
	if !strings.EqualFold(actualHash, expectedHash) {
		return fmt.Errorf("SHA-256 mismatch for %s: expected %s, got %s", archiveName, expectedHash, actualHash)
	}

	wantBin := "mistah"
	if goos == "windows" {
		wantBin = "mistah.exe"
	}

	var newBin []byte
	if strings.HasSuffix(archiveName, ".zip") {
		newBin, err = extractFromZip(archiveBytes, wantBin)
	} else {
		newBin, err = extractFromTarGz(archiveBytes, wantBin)
	}
	if err != nil {
		return err
	}

	return replaceExecutable(targetExe, newBin, goos)
}

func fetchBytes(ctx context.Context, url string, limit int64) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mistah-updater")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d fetching %s", resp.StatusCode, url)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

func parseChecksumFor(content, filename string) (string, bool) {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 {
			name := strings.TrimPrefix(fields[1], "*")
			if name == filename && len(fields[0]) == 64 {
				return strings.ToLower(fields[0]), true
			}
		}
	}
	return "", false
}

func extractFromTarGz(data []byte, wantBin string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Typeflag == tar.TypeReg && filepath.Base(hdr.Name) == wantBin {
			return io.ReadAll(io.LimitReader(tr, maxArchiveBytes))
		}
	}
	return nil, fmt.Errorf("binary %s not found inside tar.gz archive", wantBin)
}

func extractFromZip(data []byte, wantBin string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if filepath.Base(f.Name) == wantBin {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			return io.ReadAll(io.LimitReader(rc, maxArchiveBytes))
		}
	}
	return nil, fmt.Errorf("binary %s not found inside zip archive", wantBin)
}

func replaceExecutable(targetExe string, newBin []byte, goos string) error {
	dir := filepath.Dir(targetExe)
	tmpFile, err := os.CreateTemp(dir, ".mistah-update-*")
	if err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, dir)
		}
		return err
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(newBin); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Chmod(0o755); err != nil && goos != "windows" {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}

	if goos == "darwin" {
		_ = exec.Command("/usr/bin/xattr", "-dr", "com.apple.quarantine", tmpPath).Run()
	}

	if goos == "windows" {
		// Windows locks running .exe files against deletion/overwrite, but allows renaming!
		oldPath := targetExe + ".old"
		_ = os.Remove(oldPath)
		if err := os.Rename(targetExe, oldPath); err != nil {
			if os.IsPermission(err) {
				return fmt.Errorf("%w: %s", ErrPermissionDenied, targetExe)
			}
			return err
		}
		if err := os.Rename(tmpPath, targetExe); err != nil {
			// Roll back if final rename failed
			_ = os.Rename(oldPath, targetExe)
			return err
		}
		cleanupTmp = false
		return nil
	}

	if err := os.Rename(tmpPath, targetExe); err != nil {
		if os.IsPermission(err) {
			return fmt.Errorf("%w: %s", ErrPermissionDenied, targetExe)
		}
		return err
	}
	cleanupTmp = false
	return nil
}
