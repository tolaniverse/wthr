package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	tests := []struct {
		current, latest string
		want            bool
	}{
		{"0.1.0", "v0.2.0", true},
		{"v0.1.0", "v0.1.1", true},
		{"0.2.0", "v0.2.0", false},
		{"0.3.0", "v0.2.0", false},
		{"dev", "v9.9.9", false},
		{"0.1.0", "garbage", false},
	}
	for _, tt := range tests {
		if got := Newer(tt.current, tt.latest); got != tt.want {
			t.Errorf("Newer(%q, %q) = %v", tt.current, tt.latest, got)
		}
	}
}

func TestAssetName(t *testing.T) {
	if got := AssetName("v0.2.0", "linux", "arm64"); got != "wthr_0.2.0_linux_arm64.tar.gz" {
		t.Error(got)
	}
	if got := AssetName("v0.2.0", "windows", "amd64"); got != "wthr_0.2.0_windows_amd64.zip" {
		t.Error(got)
	}
}

func TestManagedBy(t *testing.T) {
	tests := map[string]string{
		"/opt/homebrew/Caskroom/wthr/0.1.0/wthr":             "Homebrew",
		"/nix/store/abc-wthr-0.1.0/bin/wthr":                 "Nix",
		`C:\Users\a\scoop\apps\wthr\current\wthr.exe`:        "Scoop",
		`C:\Users\a\AppData\Local\Microsoft\WinGet\wthr.exe`: "winget",
		"/usr/bin/wthr":           "your system package manager",
		"/home/a/.local/bin/wthr": "",
		`C:\Users\a\AppData\Local\Programs\wthr\wthr.exe`: "",
	}
	for exe, want := range tests {
		if got, _ := ManagedBy(exe); got != want {
			t.Errorf("ManagedBy(%q) = %q, want %q", exe, got, want)
		}
	}
}

func targz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		_, _ = tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func zipped(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(body))
	}
	zw.Close()
	return buf.Bytes()
}

func TestExtract(t *testing.T) {
	got, err := Extract(targz(t, map[string]string{"README.md": "hi", "wthr": "BIN"}), "x.tar.gz")
	if err != nil || string(got) != "BIN" {
		t.Errorf("tar.gz: %q, %v", got, err)
	}
	got, err = Extract(zipped(t, map[string]string{"LICENSE": "mit", "wthr.exe": "EXE"}), "x.zip")
	if err != nil || string(got) != "EXE" {
		t.Errorf("zip: %q, %v", got, err)
	}
	if _, err := Extract(targz(t, map[string]string{"README.md": "hi"}), "x.tar.gz"); err == nil {
		t.Error("archive without the binary should fail")
	}
}

// fakeGitHub serves a release with one archive for this platform.
func fakeGitHub(t *testing.T, tag string, archive []byte, sum string) *Client {
	t.Helper()
	name := AssetName(tag, runtime.GOOS, runtime.GOARCH)
	mux := http.NewServeMux()
	mux.HandleFunc("/"+Repo+"/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/"+Repo+"/releases/tag/"+tag, http.StatusFound)
	})
	mux.HandleFunc("/"+Repo+"/releases/download/"+tag+"/checksums.txt", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  other.tar.gz\n%s  %s\n", strings.Repeat("0", 64), sum, name)
	})
	mux.HandleFunc("/"+Repo+"/releases/download/"+tag+"/"+name, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(archive)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, HTTP: srv.Client(), UserAgent: "wthr-test"}
}

func archiveFor(t *testing.T, body string) []byte {
	if runtime.GOOS == "windows" {
		return zipped(t, map[string]string{"wthr.exe": body})
	}
	return targz(t, map[string]string{"wthr": body})
}

func TestLatestAndDownload(t *testing.T) {
	archive := archiveFor(t, "NEW BINARY")
	sum := sha256.Sum256(archive)
	c := fakeGitHub(t, "v0.2.0", archive, hex.EncodeToString(sum[:]))

	tag, err := c.Latest(context.Background())
	if err != nil || tag != "v0.2.0" {
		t.Fatalf("Latest = %q, %v", tag, err)
	}
	bin, err := c.Download(context.Background(), tag)
	if err != nil || string(bin) != "NEW BINARY" {
		t.Fatalf("Download = %q, %v", bin, err)
	}
}

func TestDownloadRejectsBadChecksum(t *testing.T) {
	c := fakeGitHub(t, "v0.2.0", archiveFor(t, "TAMPERED"), strings.Repeat("a", 64))
	if _, err := c.Download(context.Background(), "v0.2.0"); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Errorf("err = %v, want a checksum mismatch", err)
	}
}

func TestReplace(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "wthr")
	if err := os.WriteFile(exe, []byte("OLD"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Replace(exe, []byte("NEW")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(exe)
	if string(got) != "NEW" {
		t.Errorf("binary = %q, want NEW", got)
	}
	entries, _ := os.ReadDir(filepath.Dir(exe))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".wthr-update-") {
			t.Errorf("temp file left behind: %s", e.Name())
		}
	}
}
