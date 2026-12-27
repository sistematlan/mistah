//go:build windows

package shortcut

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func startMenuShortcutPath(home string) string {
	appData := os.Getenv("APPDATA")
	if realHome, err := os.UserHomeDir(); err != nil || filepath.Clean(realHome) != filepath.Clean(home) || appData == "" {
		appData = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Mistah.lnk")
}

// InstallInHome creates a Start Menu shortcut (`Mistah.lnk`) pointing to
// `mistah.exe` (which carries the embedded broom icon resource at index 0).
func InstallInHome(home string, opts Options) (Result, error) {
	binPath := strings.TrimSpace(opts.ExecutablePath)
	if binPath == "" {
		var err error
		binPath, err = ResolveBinaryPath("")
		if err != nil {
			return Result{}, err
		}
	}

	lnkPath := startMenuShortcutPath(home)
	if err := os.MkdirAll(filepath.Dir(lnkPath), 0o755); err != nil {
		return Result{}, fmt.Errorf("create Start Menu folder: %w", err)
	}

	if err := createWindowsLnk(lnkPath, binPath, home); err != nil {
		return Result{}, err
	}

	res := Result{
		Path:      lnkPath,
		TargetBin: binPath,
	}

	if opts.Desktop {
		deskDir := filepath.Join(home, "Desktop")
		if st, err := os.Stat(deskDir); err == nil && st.IsDir() {
			deskLnk := filepath.Join(deskDir, "Mistah.lnk")
			if err := createWindowsLnk(deskLnk, binPath, home); err == nil {
				res.DesktopPath = deskLnk
			}
		}
	}

	return res, nil
}

// RemoveFromHome removes `Mistah.lnk` from the Start Menu and Desktop.
func RemoveFromHome(home string) ([]string, error) {
	candidates := []string{
		startMenuShortcutPath(home),
		filepath.Join(home, "Desktop", "Mistah.lnk"),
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

func createWindowsLnk(lnkPath, binPath, workDir string) error {
	psScript := `$wsh = New-Object -ComObject WScript.Shell; ` +
		`$s = $wsh.CreateShortcut($env:MISTAH_LNK_PATH); ` +
		`$s.TargetPath = $env:MISTAH_BIN_PATH; ` +
		`$s.WorkingDirectory = $env:MISTAH_WORK_DIR; ` +
		`$s.IconLocation = "$($env:MISTAH_BIN_PATH),0"; ` +
		`$s.Description = "Mistah - Open-source disk cleaner"; ` +
		`$s.Save()`

	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", psScript)
	cmd.Env = append(os.Environ(),
		"MISTAH_LNK_PATH="+lnkPath,
		"MISTAH_BIN_PATH="+binPath,
		"MISTAH_WORK_DIR="+workDir,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("create Windows shortcut %s: %w (%s)", lnkPath, err, strings.TrimSpace(string(out)))
	}
	return nil
}
