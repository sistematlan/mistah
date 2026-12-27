// Package shortcut installs and removes an opt-in native launcher icon for
// mistah (~/Applications/Mistah.app on macOS, Start Menu .lnk on Windows,
// ~/.local/share/applications/mistah.desktop on Linux).
//
// Zero-surprise contract: mistah NEVER creates shortcuts automatically on
// startup. Shortcuts are strictly created when the user runs `mistah shortcut`
// or presses [I] in the TUI.
package shortcut

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed assets/mistah.icns
var iconICNS []byte

//go:embed assets/mistah.svg
var iconSVG []byte

// ErrNotFound is returned by Remove when no installed shortcut exists.
var ErrNotFound = errors.New("shortcut not installed")

// Options configures launcher shortcut installation.
type Options struct {
	Desktop        bool
	ExecutablePath string
	Version        string
}

// Result describes the files created by Install.
type Result struct {
	Path        string `json:"path"`
	DesktopPath string `json:"desktop_path,omitempty"`
	TargetBin   string `json:"target_binary"`
}

// Install creates the OS-native launcher shortcut in the current user's profile.
func Install(opts Options) (Result, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return Result{}, fmt.Errorf("cannot resolve user home directory: %w", err)
	}
	binPath, err := ResolveBinaryPath(opts.ExecutablePath)
	if err != nil {
		return Result{}, err
	}
	opts.ExecutablePath = binPath
	if strings.TrimSpace(opts.Version) == "" {
		opts.Version = "0.8.0"
	}
	return InstallInHome(home, opts)
}

// Remove deletes the OS-native launcher shortcut (and optional Desktop shortcut)
// from the current user's profile.
func Remove() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return nil, fmt.Errorf("cannot resolve user home directory: %w", err)
	}
	return RemoveFromHome(home)
}

// ResolveBinaryPath determines a stable path to the mistah executable suitable
// for a persistent launcher shortcut across upgrades.
func ResolveBinaryPath(override string) (string, error) {
	if strings.TrimSpace(override) != "" {
		return filepath.Clean(override), nil
	}
	raw, err := os.Executable()
	if err != nil || raw == "" {
		return "", fmt.Errorf("cannot determine mistah executable path: %w", err)
	}
	absRaw, err := filepath.Abs(raw)
	if err == nil && absRaw != "" {
		raw = absRaw
	}
	resolved, err := filepath.EvalSymlinks(raw)
	if err != nil || resolved == "" {
		resolved = raw
	}
	return StabilizeUpgradePath(raw, resolved), nil
}

// StabilizeUpgradePath prefers version-agnostic symlink/junction paths for
// Homebrew (/opt/homebrew/bin/mistah, /usr/local/bin/mistah) and Scoop
// (scoop/apps/mistah/current/mistah.exe) when present on disk, so the shortcut
// keeps working after `brew upgrade` or `scoop update`.
func StabilizeUpgradePath(rawPath, resolvedPath string) string {
	for _, p := range []string{rawPath, resolvedPath} {
		norm := strings.ToLower(strings.ReplaceAll(p, "\\", "/"))

		// Scoop: `<root>/scoop/apps/mistah/<ver>/mistah.exe` -> `<root>/scoop/apps/mistah/current/mistah.exe`
		if idx := strings.Index(norm, "/scoop/apps/mistah/"); idx >= 0 {
			prefix := p[:idx]
			sep := string(filepath.Separator)
			if strings.Contains(p, "\\") {
				sep = "\\"
			}
			currentExe := strings.Join([]string{prefix, "scoop", "apps", "mistah", "current", "mistah.exe"}, sep)
			if info, err := os.Stat(currentExe); err == nil && !info.IsDir() {
				return currentExe
			}
		}

		// Homebrew: if invoked via stable `/opt/homebrew/bin/mistah` or `/usr/local/bin/mistah`,
		// preserve the stable symlink rather than the versioned Caskroom/Cellar folder.
		if norm == "/opt/homebrew/bin/mistah" || norm == "/usr/local/bin/mistah" {
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
		if strings.Contains(norm, "/caskroom/mistah/") || strings.Contains(norm, "/cellar/mistah/") {
			for _, candidate := range []string{"/opt/homebrew/bin/mistah", "/usr/local/bin/mistah"} {
				if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
					return candidate
				}
			}
		}
	}

	if resolvedPath != "" {
		return resolvedPath
	}
	return rawPath
}
