package shortcut

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEmbeddedIconAssetsPresent(t *testing.T) {
	if len(iconICNS) < 1024 || string(iconICNS[:4]) != "icns" {
		t.Fatalf("expected valid embedded Apple ICNS asset, got %d bytes", len(iconICNS))
	}
	if len(iconSVG) < 200 || !strings.Contains(string(iconSVG), "<svg") {
		t.Fatalf("expected valid embedded SVG asset, got %d bytes", len(iconSVG))
	}
}

func TestStabilizeUpgradePath(t *testing.T) {
	tmp := t.TempDir()
	scoopCurrent := filepath.Join(tmp, "scoop", "apps", "mistah", "current")
	if err := os.MkdirAll(scoopCurrent, 0o755); err != nil {
		t.Fatal(err)
	}
	currentExe := filepath.Join(scoopCurrent, "mistah.exe")
	if err := os.WriteFile(currentExe, []byte("exe"), 0o755); err != nil {
		t.Fatal(err)
	}
	versionedExe := filepath.Join(tmp, "scoop", "apps", "mistah", "0.8.0", "mistah.exe")

	got := StabilizeUpgradePath(versionedExe, versionedExe)
	if got != currentExe {
		t.Fatalf("StabilizeUpgradePath() = %q, want %q", got, currentExe)
	}
}

func TestInstallAndRemoveInHome(t *testing.T) {
	if runtime.GOOS == "windows" {
		// Tested only when powershell.exe WScript.Shell is available.
	}

	home := t.TempDir()
	desktopDir := filepath.Join(home, "Desktop")
	if err := os.MkdirAll(desktopDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fakeBin := filepath.Join(home, "bin", "mistah")
	if runtime.GOOS == "windows" {
		fakeBin += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(fakeBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakeBin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := InstallInHome(home, Options{
		Desktop:        true,
		ExecutablePath: fakeBin,
		Version:        "v0.8.0",
	})
	if err != nil {
		t.Fatalf("InstallInHome() error = %v", err)
	}
	if res.Path == "" {
		t.Fatalf("expected non-empty shortcut Path")
	}
	if _, err := os.Stat(res.Path); err != nil {
		t.Fatalf("installed shortcut %s missing: %v", res.Path, err)
	}

	switch runtime.GOOS {
	case "darwin":
		icnsPath := filepath.Join(res.Path, "Contents", "Resources", "AppIcon.icns")
		data, err := os.ReadFile(icnsPath)
		if err != nil || len(data) != len(iconICNS) {
			t.Fatalf("expected AppIcon.icns (%d bytes), err=%v", len(iconICNS), err)
		}
		launcherPath := filepath.Join(res.Path, "Contents", "MacOS", "Mistah")
		st, err := os.Stat(launcherPath)
		if err != nil || st.Mode()&0o111 == 0 {
			t.Fatalf("expected executable launcher at %s, err=%v", launcherPath, err)
		}
		script, _ := os.ReadFile(launcherPath)
		if !strings.Contains(string(script), fakeBin) {
			t.Fatalf("launcher script missing target binary %s:\n%s", fakeBin, string(script))
		}
		if res.DesktopPath == "" {
			t.Fatalf("expected Desktop symlink to be created")
		}
	case "linux":
		data, err := os.ReadFile(res.Path)
		if err != nil || !strings.Contains(string(data), fakeBin) {
			t.Fatalf("expected .desktop entry referencing %s, err=%v", fakeBin, err)
		}
		svgPath := filepath.Join(home, ".local", "share", "icons", "hicolor", "scalable", "apps", "mistah.svg")
		if _, err := os.Stat(svgPath); err != nil {
			t.Fatalf("expected SVG icon at %s: %v", svgPath, err)
		}
	}

	removed, err := RemoveFromHome(home)
	if err != nil {
		t.Fatalf("RemoveFromHome() error = %v", err)
	}
	if len(removed) == 0 {
		t.Fatalf("expected at least 1 removed path")
	}
	if _, err := os.Lstat(res.Path); !os.IsNotExist(err) {
		t.Fatalf("expected %s to be deleted after RemoveFromHome", res.Path)
	}

	// Second remove should return ErrNotFound
	if _, err := RemoveFromHome(home); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second remove, got %v", err)
	}
}
