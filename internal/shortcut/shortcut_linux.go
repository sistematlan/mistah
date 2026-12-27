//go:build linux

package shortcut

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// InstallInHome installs the freedesktop `.desktop` launcher and scalable SVG
// broom icon under `<home>/.local/share/{applications,icons}` on Linux.
func InstallInHome(home string, opts Options) (Result, error) {
	binPath := strings.TrimSpace(opts.ExecutablePath)
	if binPath == "" {
		var err error
		binPath, err = ResolveBinaryPath("")
		if err != nil {
			return Result{}, err
		}
	}

	iconDir := filepath.Join(home, ".local", "share", "icons", "hicolor", "scalable", "apps")
	appsDir := filepath.Join(home, ".local", "share", "applications")
	for _, dir := range []string{iconDir, appsDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return Result{}, fmt.Errorf("create launcher dir %s: %w", dir, err)
		}
	}

	iconPath := filepath.Join(iconDir, "mistah.svg")
	if err := os.WriteFile(iconPath, iconSVG, 0o644); err != nil {
		return Result{}, fmt.Errorf("write mistah.svg: %w", err)
	}

	desktopEntry := buildDesktopEntry(binPath, iconPath)
	desktopFilePath := filepath.Join(appsDir, "mistah.desktop")
	if err := os.WriteFile(desktopFilePath, []byte(desktopEntry), 0o755); err != nil {
		return Result{}, fmt.Errorf("write mistah.desktop: %w", err)
	}

	res := Result{
		Path:      desktopFilePath,
		TargetBin: binPath,
	}

	if opts.Desktop {
		userDesktopDir := filepath.Join(home, "Desktop")
		if st, err := os.Stat(userDesktopDir); err == nil && st.IsDir() {
			deskCopy := filepath.Join(userDesktopDir, "mistah.desktop")
			if err := os.WriteFile(deskCopy, []byte(desktopEntry), 0o755); err == nil {
				res.DesktopPath = deskCopy
			}
		}
	}

	if realHome, err := os.UserHomeDir(); err == nil && filepath.Clean(realHome) == filepath.Clean(home) {
		if udb, err := exec.LookPath("update-desktop-database"); err == nil {
			_ = exec.Command(udb, appsDir).Run()
		}
	}

	return res, nil
}

// RemoveFromHome deletes `mistah.desktop`, `mistah.svg`, and any `~/Desktop/mistah.desktop`.
func RemoveFromHome(home string) ([]string, error) {
	candidates := []string{
		filepath.Join(home, ".local", "share", "applications", "mistah.desktop"),
		filepath.Join(home, ".local", "share", "icons", "hicolor", "scalable", "apps", "mistah.svg"),
		filepath.Join(home, "Desktop", "mistah.desktop"),
	}
	var removed []string
	for _, p := range candidates {
		if _, err := os.Lstat(p); err == nil {
			if err := os.Remove(p); err != nil {
				return nil, fmt.Errorf("remove %s: %w", p, err)
			}
			removed = append(removed, p)
		}
	}
	if len(removed) == 0 {
		return nil, ErrNotFound
	}
	return removed, nil
}

func buildDesktopEntry(binPath, iconPath string) string {
	escapedBin := strings.ReplaceAll(binPath, `"`, `\"`)
	return fmt.Sprintf(`[Desktop Entry]
Version=1.0
Type=Application
Name=Mistah
Comment=Clean up your computer, the open-source way
Comment[es]=Limpia tu equipo al estilo open-source
Exec="%s"
Icon=%s
Terminal=true
Categories=System;Utility;Filesystem;
Keywords=clean;cache;disk;mistah;storage;
StartupNotify=false
`, escapedBin, iconPath)
}
