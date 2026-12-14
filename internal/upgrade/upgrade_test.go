package upgrade

import (
	"archive/tar"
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

func TestIsGHExtension(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		{"/home/u/.local/share/gh/extensions/gh-recap/gh-recap", true},
		{"C:\\Users\\u\\AppData\\Local\\GitHub CLI\\gh\\extensions\\gh-recap\\gh-recap.exe", true},
		{"/usr/local/bin/gh-recap", false},
		{"/home/u/.local/bin/gh-recap", false},
	}
	for _, tc := range cases {
		if got := IsGHExtension(tc.path); got != tc.want {
			t.Errorf("IsGHExtension(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestRunUpToDate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(githubRelease{TagName: "v2.0.0"})
	}))
	defer srv.Close()

	res, err := Run(context.Background(), Options{
		CurrentVersion: "v2.0.0",
		GOOS:           "linux",
		GOARCH:         "amd64",
		ExecutablePath: filepath.Join(t.TempDir(), "gh-recap"),
		APIBase:        srv.URL,
		HTTPClient:     srv.Client(),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Upgraded {
		t.Fatalf("expected Upgraded=false when already at latest")
	}
	if res.ToVersion != "v2.0.0" {
		t.Fatalf("ToVersion = %q, want v2.0.0", res.ToVersion)
	}
}

func TestRunUpgradesAndVerifiesChecksum(t *testing.T) {
	wantBin := []byte("#!/bin/sh\necho new-binary\n")
	archiveBytes := makeTarGz(t, "gh-recap", wantBin)
	sum := sha256.Sum256(archiveBytes)
	assetName := "gh-recap_linux_amd64.tar.gz"
	checksums := fmt.Sprintf("%s  %s\n", hex.EncodeToString(sum[:]), assetName)

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/yuler/gh-recap/releases/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v2.1.0",
				Assets: []githubAsset{
					{Name: assetName, BrowserDownloadURL: srv.URL + "/download/" + assetName},
					{Name: "checksums.txt", BrowserDownloadURL: srv.URL + "/download/checksums.txt"},
				},
			})
		case "/download/" + assetName:
			_, _ = w.Write(archiveBytes)
		case "/download/checksums.txt":
			_, _ = w.Write([]byte(checksums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	exePath := filepath.Join(t.TempDir(), "gh-recap")
	if err := os.WriteFile(exePath, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := Run(context.Background(), Options{
		CurrentVersion: "v2.0.0",
		GOOS:           "linux",
		GOARCH:         "amd64",
		ExecutablePath: exePath,
		APIBase:        srv.URL,
		HTTPClient:     srv.Client(),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if !res.Upgraded || res.ToVersion != "v2.1.0" {
		t.Fatalf("unexpected result: %+v", res)
	}
	gotBin, err := os.ReadFile(exePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotBin, wantBin) {
		t.Fatalf("replaced binary = %q, want %q", gotBin, wantBin)
	}
}

func TestRunRejectsBadChecksum(t *testing.T) {
	archiveBytes := makeTarGz(t, "gh-recap", []byte("new-binary"))
	assetName := "gh-recap_linux_amd64.tar.gz"

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/yuler/gh-recap/releases/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v2.1.0",
				Assets: []githubAsset{
					{Name: assetName, BrowserDownloadURL: srv.URL + "/download/" + assetName},
					{Name: "checksums.txt", BrowserDownloadURL: srv.URL + "/download/checksums.txt"},
				},
			})
		case "/download/" + assetName:
			_, _ = w.Write(archiveBytes)
		case "/download/checksums.txt":
			_, _ = w.Write([]byte("0000000000000000000000000000000000000000000000000000000000000000  " + assetName + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	exePath := filepath.Join(t.TempDir(), "gh-recap")
	if err := os.WriteFile(exePath, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := Run(context.Background(), Options{
		CurrentVersion: "v2.0.0",
		GOOS:           "linux",
		GOARCH:         "amd64",
		ExecutablePath: exePath,
		APIBase:        srv.URL,
		HTTPClient:     srv.Client(),
	})
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("err = %v, want checksum mismatch", err)
	}
	got, _ := os.ReadFile(exePath)
	if string(got) != "old-binary" {
		t.Fatalf("existing binary should remain untouched, got %q", got)
	}
}

func TestRunCheckOnlyAndCompareURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(githubRelease{
			TagName: "v2.1.0",
			HTMLURL: "https://github.com/yuler/gh-recap/releases/tag/v2.1.0",
		})
	}))
	defer srv.Close()

	var resolved Result
	res, err := Run(context.Background(), Options{
		CurrentVersion: "v2.0.0",
		CheckOnly:      true,
		GOOS:           "linux",
		GOARCH:         "amd64",
		ExecutablePath: filepath.Join(t.TempDir(), "gh-recap"),
		APIBase:        srv.URL,
		HTTPClient:     srv.Client(),
		OnResolved:     func(r Result) { resolved = r },
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Upgraded {
		t.Fatalf("expected Upgraded=false in CheckOnly mode")
	}
	if !res.HasUpdate || !resolved.HasUpdate {
		t.Fatalf("expected HasUpdate=true, got %+v", res)
	}
	wantCompare := "https://github.com/yuler/gh-recap/compare/v2.0.0...v2.1.0"
	if res.CompareURL != wantCompare {
		t.Fatalf("CompareURL = %q, want %q", res.CompareURL, wantCompare)
	}
}

func TestReporterReportsSteps(t *testing.T) {
	var buf bytes.Buffer
	rep := NewReporter(&buf, false)
	rep.Step("Downloading asset")
	rep.Progress(512, 1024)
	rep.ProgressDone()
	rep.Step("Verifying SHA256 checksum")

	want := "==> Downloading asset\n==> Verifying SHA256 checksum\n"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func makeTarGz(t *testing.T, name string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&tar.Header{
		Name: name,
		Mode: 0o755,
		Size: int64(len(content)),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
