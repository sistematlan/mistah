package projects

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sistematlan/mistah/internal/item"
)

func TestResolveDefaultRootFindsExistingWorkspace(t *testing.T) {
	home := t.TempDir()
	codeDir := filepath.Join(home, "Code")
	if err := os.MkdirAll(codeDir, 0o755); err != nil {
		t.Fatal(err)
	}

	got := ResolveDefaultRoot(home)
	if got != codeDir {
		t.Fatalf("ResolveDefaultRoot() = %q, want %q", got, codeDir)
	}
}

func TestScanStaleArtifactsFindsInactiveNodeModulesAndSkipsActive(t *testing.T) {
	prevMin := minStaleArtifactBytes
	minStaleArtifactBytes = 10
	t.Cleanup(func() { minStaleArtifactBytes = prevMin })

	root := t.TempDir()

	// 1. Stale project (modified 90 days ago) with package.json + node_modules
	staleProj := filepath.Join(root, "old-landing")
	staleNM := filepath.Join(staleProj, "node_modules")
	if err := os.MkdirAll(staleNM, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(staleProj, "package.json"), []byte(`{"name":"old"}`), 0o644)
	_ = os.WriteFile(filepath.Join(staleNM, "bundle.js"), []byte("0123456789abcdef0123456789"), 0o644)
	oldTime := time.Now().Add(-90 * 24 * time.Hour)
	_ = os.Chtimes(staleProj, oldTime, oldTime)

	// 2. Active project (modified today) with package.json + node_modules -> must be skipped
	activeProj := filepath.Join(root, "active-app")
	activeNM := filepath.Join(activeProj, "node_modules")
	if err := os.MkdirAll(activeNM, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(activeProj, "package.json"), []byte(`{"name":"active"}`), 0o644)
	_ = os.WriteFile(filepath.Join(activeNM, "bundle.js"), []byte("0123456789abcdef0123456789"), 0o644)

	items := ScanStaleArtifactsInRoots([]string{root}, 45)
	if len(items) != 1 {
		t.Fatalf("expected 1 stale artifact item, got %d: %+v", len(items), items)
	}
	if items[0].Name != "old-landing/node_modules" {
		t.Errorf("unexpected item name: %q", items[0].Name)
	}
	if items[0].Risk != item.RiskAskBefore {
		t.Errorf("expected RiskAskBefore, got %s", items[0].Risk)
	}
}
