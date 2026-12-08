package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// MaxDownloadBytes caps a download; large enough for a 4K video loop.
const MaxDownloadBytes = 1 << 30

// IsURL reports whether s is an http or https URL.
func IsURL(s string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// FileNameFromURL picks a file name for a download: the last path segment,
// or "download" plus an extension guessed from the content type.
func FileNameFromURL(raw, contentType string) string {
	name := ""
	if u, err := url.Parse(raw); err == nil {
		name = path.Base(u.Path)
	}
	if name == "" || name == "." || name == "/" {
		name = "download"
	}
	name = sanitize(name)
	if filepath.Ext(name) == "" && contentType != "" {
		mt, _, _ := mime.ParseMediaType(contentType)
		if exts, _ := mime.ExtensionsByType(mt); len(exts) > 0 {
			name += preferredExt(mt, exts)
		}
	}
	return name
}

func preferredExt(mt string, exts []string) string {
	switch mt {
	case "image/jpeg":
		return ".jpg"
	case "video/mp4":
		return ".mp4"
	}
	return exts[0]
}

// sanitize keeps a name safe as a single Windows file name.
func sanitize(name string) string {
	name, _ = url.PathUnescape(name)
	return strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
}

var httpClient = &http.Client{Timeout: 10 * time.Minute}

// Download fetches url into a new temporary file inside dir and returns its
// path and the file name the URL suggests. The caller moves or removes it.
func Download(ctx context.Context, raw, dir string) (tmpPath, name string, err error) {
	raw = strings.TrimSpace(raw)
	if !IsURL(raw) {
		return "", "", fmt.Errorf("not an http(s) URL: %q", raw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "promptpaper")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("download failed: %s", resp.Status)
	}
	if resp.ContentLength > MaxDownloadBytes {
		return "", "", fmt.Errorf("file is too large (%d MB, limit %d MB)", resp.ContentLength>>20, MaxDownloadBytes>>20)
	}
	ct := resp.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "text/html") {
		return "", "", errors.New("the URL returned a web page, not a file; use a direct link to the image or video")
	}

	f, err := os.CreateTemp(dir, "promptpaper-download-*")
	if err != nil {
		return "", "", err
	}
	n, err := io.Copy(f, io.LimitReader(resp.Body, MaxDownloadBytes+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > MaxDownloadBytes {
		err = fmt.Errorf("file is larger than %d MB", MaxDownloadBytes>>20)
	}
	if err != nil {
		os.Remove(f.Name())
		return "", "", err
	}
	return f.Name(), FileNameFromURL(raw, ct), nil
}
