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
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type handlerTransport struct {
	h http.Handler
}

func (ht handlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	ht.h.ServeHTTP(rec, req)
	return rec.Result(), nil
}

func withMockHTTP(t *testing.T, h http.Handler) {
	t.Helper()
	prev := httpClient
	httpClient = &http.Client{Transport: handlerTransport{h: h}}
	t.Cleanup(func() { httpClient = prev })
}

func TestDetectMethod(t *testing.T) {
	cases := []struct {
		paths []string
		want  Method
	}{
		{[]string{"/opt/homebrew/bin/mistah", "/opt/homebrew/Caskroom/mistah/0.7.0/mistah"}, MethodHomebrew},
		{[]string{"/usr/local/Cellar/mistah/0.7.0/bin/mistah"}, MethodHomebrew},
		{[]string{`C:\Users\chris\scoop\apps\mistah\current\mistah.exe`}, MethodScoop},
		{[]string{`C:\Users\chris\scoop\shims\mistah.exe`}, MethodScoop},
		{[]string{"/usr/local/bin/mistah"}, MethodStandalone},
		{[]string{`C:\Users\chris\Downloads\mistah.exe`}, MethodStandalone},
	}
	for _, tc := range cases {
		if got := DetectMethod(tc.paths...); got != tc.want {
			t.Errorf("DetectMethod(%v) = %q, want %q", tc.paths, got, tc.want)
		}
	}
}

func TestCompareSemver(t *testing.T) {
	if CompareSemver("v0.7.0", "v0.8.0") >= 0 {
		t.Error("expected 0.7.0 < 0.8.0")
	}
	if CompareSemver("0.8.0", "v0.8.0") != 0 {
		t.Error("expected 0.8.0 == v0.8.0")
	}
	if CompareSemver("v1.0.0", "v0.9.9") <= 0 {
		t.Error("expected 1.0.0 > 0.9.9")
	}
}

func makeTarGz(t *testing.T, name string, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{
		Name: name,
		Mode: 0o755,
		Size: int64(len(payload)),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(payload); err != nil {
		t.Fatal(err)
	}
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func makeZip(t *testing.T, name string, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}
	_ = zw.Close()
	return buf.Bytes()
}

func TestUpgradeStandalone_VerifiedTarGzAndTamperRejection(t *testing.T) {
	newPayload := []byte("#!/bin/sh\necho mistah-0.8.0\n")
	tarBytes := makeTarGz(t, "mistah", newPayload)
	sum := sha256.Sum256(tarBytes)
	hashHex := hex.EncodeToString(sum[:])

	archiveName := "mistah_0.8.0_linux_amd64.tar.gz"
	checksums := fmt.Sprintf("%s  %s\n", hashHex, archiveName)

	const baseURL = "https://mock.mistah.test"
	withMockHTTP(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(Release{
				TagName: "v0.8.0",
				HTMLURL: baseURL + "/tag/v0.8.0",
				Assets: []Asset{
					{Name: archiveName, BrowserDownloadURL: baseURL + "/dl/" + archiveName},
					{Name: "checksums.txt", BrowserDownloadURL: baseURL + "/dl/checksums.txt"},
				},
			})
		case "/dl/" + archiveName:
			_, _ = w.Write(tarBytes)
		case "/dl/checksums.txt":
			_, _ = w.Write([]byte(checksums))
		default:
			http.NotFound(w, r)
		}
	}))

	res, err := CheckLatestFromURL(context.Background(), "v0.7.0", baseURL+"/latest")
	if err != nil {
		t.Fatalf("CheckLatestFromURL error: %v", err)
	}
	if !res.UpdateAvailable || res.LatestVersion != "v0.8.0" {
		t.Fatalf("expected update available to v0.8.0, got %+v", res)
	}

	tmpDir := t.TempDir()
	targetExe := filepath.Join(tmpDir, "mistah")
	if err := os.WriteFile(targetExe, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := UpgradeStandalone(context.Background(), res.Release, targetExe, "linux", "amd64"); err != nil {
		t.Fatalf("UpgradeStandalone error: %v", err)
	}

	got, err := os.ReadFile(targetExe)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, newPayload) {
		t.Errorf("updated binary mismatch: got %q", string(got))
	}

	// Tamper checksum -> MUST reject without overwriting binary!
	checksums = strings.Repeat("0", 64) + "  " + archiveName + "\n"
	if err := os.WriteFile(targetExe, []byte("keep-safe"), 0o755); err != nil {
		t.Fatal(err)
	}
	err = UpgradeStandalone(context.Background(), res.Release, targetExe, "linux", "amd64")
	if err == nil || !strings.Contains(err.Error(), "SHA-256 mismatch") {
		t.Fatalf("expected SHA-256 mismatch error, got %v", err)
	}
	afterTamper, _ := os.ReadFile(targetExe)
	if string(afterTamper) != "keep-safe" {
		t.Errorf("tampered update modified existing binary!")
	}
}

func TestUpgradeStandalone_WindowsZipRenameSwap(t *testing.T) {
	newPayload := []byte("MZ-mistah-win-0.8.0")
	zipBytes := makeZip(t, "mistah.exe", newPayload)
	sum := sha256.Sum256(zipBytes)
	hashHex := hex.EncodeToString(sum[:])

	archiveName := "mistah_0.8.0_windows_amd64.zip"
	checksums := fmt.Sprintf("%s  %s\n", hashHex, archiveName)

	const baseURL = "https://mock.mistah.test"
	withMockHTTP(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/dl/" + archiveName:
			_, _ = w.Write(zipBytes)
		case "/dl/checksums.txt":
			_, _ = w.Write([]byte(checksums))
		}
	}))

	rel := Release{
		TagName: "v0.8.0",
		Assets: []Asset{
			{Name: archiveName, BrowserDownloadURL: baseURL + "/dl/" + archiveName},
			{Name: "checksums.txt", BrowserDownloadURL: baseURL + "/dl/checksums.txt"},
		},
	}

	tmpDir := t.TempDir()
	targetExe := filepath.Join(tmpDir, "mistah.exe")
	if err := os.WriteFile(targetExe, []byte("old-win-exe"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := UpgradeStandalone(context.Background(), rel, targetExe, "windows", "amd64"); err != nil {
		t.Fatalf("Windows UpgradeStandalone failed: %v", err)
	}

	got, _ := os.ReadFile(targetExe)
	if !bytes.Equal(got, newPayload) {
		t.Errorf("Windows updated binary mismatch: %q", string(got))
	}
	oldBackup, err := os.ReadFile(targetExe + ".old")
	if err != nil || string(oldBackup) != "old-win-exe" {
		t.Errorf("expected mistah.exe.old backup on Windows swap, err=%v", err)
	}

	CleanupStaleOldBinary(targetExe)
	if _, err := os.Stat(targetExe + ".old"); !os.IsNotExist(err) {
		t.Errorf("expected CleanupStaleOldBinary to remove .old file")
	}
}
