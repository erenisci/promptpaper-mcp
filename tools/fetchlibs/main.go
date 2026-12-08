// Command fetchlibs downloads the JavaScript libraries listed in
// internal/libs/libs.json from the npm registry, checks each tarball against
// the registry's sha512 integrity value and extracts the listed files into
// internal/libs/dist/<name>/, where they are embedded into the server.
//
//	go run ./tools/fetchlibs
//
// To update a library, change its version in libs.json and run this again.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const (
	manifestPath = "internal/libs/libs.json"
	distDir      = "internal/libs/dist"
	registry     = "https://registry.npmjs.org"
)

type library struct {
	Name    string            `json:"name"`
	Package string            `json:"package"`
	Version string            `json:"version"`
	Files   map[string]string `json:"files"` // path in package -> file name in dist/<name>
}

var client = &http.Client{Timeout: 2 * time.Minute}

func main() {
	log.SetFlags(0)
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		log.Fatalf("run this from the repository root: %v", err)
	}
	var libs []library
	if err := json.Unmarshal(data, &libs); err != nil {
		log.Fatal(err)
	}
	for _, lib := range libs {
		if err := fetch(lib); err != nil {
			log.Fatalf("%s: %v", lib.Name, err)
		}
	}
}

func fetch(lib library) error {
	var meta struct {
		Dist struct {
			Tarball   string `json:"tarball"`
			Integrity string `json:"integrity"`
		} `json:"dist"`
	}
	if err := getJSON(fmt.Sprintf("%s/%s/%s", registry, lib.Package, lib.Version), &meta); err != nil {
		return err
	}
	tgz, err := get(meta.Dist.Tarball)
	if err != nil {
		return err
	}
	if err := verify(tgz, meta.Dist.Integrity); err != nil {
		return err
	}

	out := filepath.Join(distDir, lib.Name)
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}

	gz, err := gzip.NewReader(bytes.NewReader(tgz))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	found := map[string]bool{}
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		// npm tarballs put everything under "package/"
		inPkg := strings.TrimPrefix(path.Clean(hdr.Name), "package/")
		dest, ok := lib.Files[inPkg]
		if !ok || hdr.Typeflag != tar.TypeReg {
			continue
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, dest), body, 0o644); err != nil {
			return err
		}
		found[inPkg] = true
		log.Printf("%s@%s %s -> %s (%d KB)", lib.Package, lib.Version, inPkg, dest, len(body)/1024)
	}
	for src := range lib.Files {
		if !found[src] {
			return fmt.Errorf("%s not found in the package", src)
		}
	}
	return nil
}

// verify checks a "sha512-<base64>" subresource integrity string.
func verify(data []byte, integrity string) error {
	want, ok := strings.CutPrefix(integrity, "sha512-")
	if !ok {
		return fmt.Errorf("unsupported integrity %q", integrity)
	}
	sum := sha512.Sum512(data)
	if got := base64.StdEncoding.EncodeToString(sum[:]); got != want {
		return errors.New("integrity check failed: tarball does not match the registry hash")
	}
	return nil
}

func get(url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func getJSON(url string, v any) error {
	data, err := get(url)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
