// Package update replaces the running wthr binary with the latest GitHub release.
// It downloads the same archives and checksums.txt that install.sh uses.
package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/mod/semver"
)

// Repo is the GitHub repository releases come from.
const Repo = "tolaniverse/wthr"

// maxDownload bounds archive and checksum downloads.
const maxDownload = 64 << 20

// Client talks to GitHub Releases.
type Client struct {
	BaseURL   string // https://github.com
	HTTP      *http.Client
	UserAgent string
}

// New returns a Client for github.com.
func New(userAgent string) *Client {
	return &Client{BaseURL: "https://github.com", HTTP: &http.Client{}, UserAgent: userAgent}
}

// Latest returns the newest release tag, e.g. "v0.2.0". It reads the redirect
// from /releases/latest, which isn't subject to API rate limits.
func (c *Client) Latest(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, c.BaseURL+"/"+Repo+"/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	hc := *c.HTTP
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("check latest release: %w", err)
	}
	resp.Body.Close()

	loc := resp.Header.Get("Location")
	tag := loc[strings.LastIndex(loc, "/")+1:]
	if resp.StatusCode/100 != 3 || !semver.IsValid(tag) {
		return "", fmt.Errorf("check latest release: unexpected response %s (location %q)", resp.Status, loc)
	}
	return tag, nil
}

// Newer reports whether latest is a newer version than current.
// Development builds ("dev", or anything not semver) are never updated.
func Newer(current, latest string) bool {
	current = "v" + strings.TrimPrefix(current, "v")
	return semver.IsValid(current) && semver.IsValid(latest) && semver.Compare(latest, current) > 0
}

// AssetName is the archive goreleaser publishes for a platform.
func AssetName(tag, goos, goarch string) string {
	ext := "tar.gz"
	if goos == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("wthr_%s_%s_%s.%s", strings.TrimPrefix(tag, "v"), goos, goarch, ext)
}

// ManagedBy names the package manager that owns exe, or "" if wthr was
// installed by hand (install.sh, install.ps1, go install, a downloaded archive).
// Updating a managed install ourselves would fight the package manager.
func ManagedBy(exe string) (manager, command string) {
	p := strings.ReplaceAll(strings.ToLower(exe), `\`, "/") // Windows paths too, on any OS
	switch {
	case strings.Contains(p, "/cellar/") || strings.Contains(p, "/caskroom/") || strings.Contains(p, "/homebrew/"):
		return "Homebrew", "brew upgrade wthr"
	case strings.HasPrefix(p, "/nix/store/"):
		return "Nix", "update your Nix profile or flake inputs"
	case strings.Contains(p, "/scoop/"):
		return "Scoop", "scoop update wthr"
	case strings.Contains(p, "/winget/"):
		return "winget", "winget upgrade tolaniverse.wthr"
	case p == "/usr/bin/wthr":
		return "your system package manager", "use apt, dnf, apk or your AUR helper to upgrade wthr"
	}
	return "", ""
}

// Checksum finds the SHA-256 for name in a goreleaser checksums.txt.
func Checksum(sums []byte, name string) (string, error) {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[1] == name {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", fmt.Errorf("%s is not listed in checksums.txt", name)
}

// Extract returns the wthr binary from a release archive.
func Extract(archive []byte, name string) ([]byte, error) {
	bin := "wthr"
	if strings.HasSuffix(name, ".zip") {
		bin = "wthr.exe"
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", name, err)
		}
		for _, f := range zr.File {
			if f.Name == bin {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, maxDownload))
			}
		}
		return nil, fmt.Errorf("%s has no %s", name, bin)
	}

	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", name, err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s has no %s", name, bin)
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		if h.Name == bin && h.Typeflag == tar.TypeReg {
			return io.ReadAll(io.LimitReader(tr, maxDownload))
		}
	}
}

// Download fetches the release binary for this platform and verifies its checksum.
func (c *Client) Download(ctx context.Context, tag string) ([]byte, error) {
	name := AssetName(tag, runtime.GOOS, runtime.GOARCH)
	base := c.BaseURL + "/" + Repo + "/releases/download/" + tag + "/"

	sums, err := c.get(ctx, base+"checksums.txt")
	if err != nil {
		return nil, err
	}
	want, err := Checksum(sums, name)
	if err != nil {
		return nil, err
	}
	archive, err := c.get(ctx, base+name)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(archive)
	if got := hex.EncodeToString(sum[:]); got != want {
		return nil, fmt.Errorf("checksum mismatch for %s: want %s, got %s", name, want, got)
	}
	return Extract(archive, name)
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxDownload))
}

// Replace swaps the binary at exe for bin. The new file is written beside the
// old one and renamed over it. Windows can't overwrite a running .exe, so
// there the old one is first moved aside to exe+".old".
func Replace(exe string, bin []byte) error {
	dir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(dir, ".wthr-update-*")
	if err != nil {
		return fmt.Errorf("can't write to %s (try again with permission to change it): %w", dir, err)
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename
	if _, err := tmp.Write(bin); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		old := exe + ".old"
		_ = os.Remove(old)
		if err := os.Rename(exe, old); err != nil {
			return fmt.Errorf("move old binary aside: %w", err)
		}
	}
	if err := os.Rename(tmp.Name(), exe); err != nil {
		return fmt.Errorf("install new binary: %w", err)
	}
	return nil
}
