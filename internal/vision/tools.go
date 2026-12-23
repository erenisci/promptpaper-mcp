// Package vision finds things in a picture: faces and the exact outline of
// eyes, any object from a point on it, the character in the foreground, the
// depth of a scene, and what a place would look like without the thing in
// front of it. animate_image uses it to place living motion precisely.
//
// It runs small open models on the processor through ONNX Runtime, called
// directly from Go (no cgo, no Python, no Node.js). The models are optional
// and are not part of the binary: Install downloads them once, from their
// authors' pages, and every file must match a pinned SHA-256 before it is
// used. Nothing about the user's pictures leaves the computer.
package vision

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Tool is one downloaded file.
type Tool struct {
	File    string // name in the tools folder
	URL     string
	Inside  string // the file to take when URL is a zip
	Bytes   int64
	SHA256  string
	License string
	Job     string // what it is for, in plain words
}

// Tools lists everything Install fetches. Revisions are pinned in the URLs.
var Tools = []Tool{
	{
		File: "onnxruntime.dll", Inside: "onnxruntime-win-x64-1.32.0/lib/onnxruntime.dll",
		URL:   "https://github.com/microsoft/onnxruntime/releases/download/v1.32.0/onnxruntime-win-x64-1.32.0.zip",
		Bytes: 20602168, SHA256: "348c3d29d6995eee37e3451825eaddb7ea7400be3afda6ca2286b12bc775f042",
		License: "MIT", Job: "runs the models",
	},
	{
		File: "segment-encoder.onnx", URL: hf("t9749/mobilesam-onnx", "5c378f4561c10ef3af2c798cac4447b9adc62e63", "mobile_sam_image_encoder.onnx"),
		Bytes: 28157093, SHA256: "580f5fb648ea1062c0aabc26217aed56921985f03f0cbbd852bba81d760cc749",
		License: "Apache-2.0", Job: "outlines any thing from a point on it",
	},
	{
		File: "segment-decoder.onnx", URL: hf("t9749/mobilesam-onnx", "5c378f4561c10ef3af2c798cac4447b9adc62e63", "sam_mask_decoder_single.onnx"),
		Bytes: 16501323, SHA256: "93915fc7c993ab9d59ab8c9ccd3bce37f7509c81ab4150a74abd4d2abbd8570d",
		License: "Apache-2.0", Job: "outlines any thing from a point on it",
	},
	{
		File: "face.onnx", URL: hf("RoBorg/anime-face-hrnetv2-onnx", "ea96bf499bcf3a56e8a2531d83debd3cc7be68b0", "anime-face_hrnetv2.onnx"),
		Bytes: 38601913, SHA256: "bfee98eefbff86838e58b753849766498e77a0abf47cb6a6619620e2ed4137fb",
		License: "MIT", Job: "finds eyes, brows, nose, mouth and chin of a drawn face",
	},
	{
		File: "features.onnx", URL: "https://github.com/yakhyo/face-parsing/releases/download/weights/resnet18_v2.onnx",
		Bytes: 53374205, SHA256: "e2be78c67f667d59d2ab4a21071b00954824c4c3b329dd92593afd319dd70a16",
		License: "MIT; trained on CelebAMask-HQ, which is for non-commercial research", Job: "tells brows, eyes, glasses, ears, nose, lips, skin and hair apart",
	},
	{
		File: "character.onnx", URL: hf("skytnt/anime-seg", "493cb60893f47441b26ec4fb9a306bce9e342982", "isnetis.onnx"),
		Bytes: 176069933, SHA256: "f15622d853e8260172812b657053460e20806f04b9e05147d49af7bed31a6e99",
		License: "Apache-2.0", Job: "cuts out a drawn character, hair and all",
	},
	{
		File: "fill.onnx", URL: hf("Carve/LaMa-ONNX", "c3c0c9e468934d62e79c329e35d82dd09ff8c444", "lama_fp32.onnx"),
		Bytes: 208044816, SHA256: "1faef5301d78db7dda502fe59966957ec4b79dd64e16f03ed96913c7a4eb68d6",
		License: "Apache-2.0", Job: "paints the background behind a cut-out",
	},
	{
		File: "depth.onnx", URL: hf("onnx-community/depth-anything-v2-small", "4472b7362082ad9968fee890ca0f1e5aca36b93d", "onnx/model.onnx"),
		Bytes: 99060839, SHA256: "afb6a5c28f3b6bf1618c6e43f02073ef9dfdc70e937502d51603e57b0a1df10c",
		License: "Apache-2.0", Job: "measures how far away everything is",
	},
}

func hf(repo, revision, file string) string {
	return "https://huggingface.co/" + repo + "/resolve/" + revision + "/" + file
}

// ErrNotInstalled is returned when a model is needed but not downloaded yet.
var ErrNotInstalled = errors.New("the picture tools are not installed")

// Dir is where the tools live: PROMPTPAPER_TOOLS, or a folder in the user's
// cache.
func Dir() (string, error) {
	if d := os.Getenv("PROMPTPAPER_TOOLS"); d != "" {
		return d, nil
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "promptpaper", "picture-tools"), nil
}

// Missing lists the tools not in dir yet, and how much there is to download.
func Missing(dir string) (missing []Tool, bytes int64) {
	for _, t := range Tools {
		if info, err := os.Stat(filepath.Join(dir, t.File)); err != nil || info.Size() != t.Bytes {
			missing = append(missing, t)
			bytes += t.Bytes
		}
	}
	return missing, bytes
}

// Installed reports whether every tool is in place.
func Installed() bool {
	dir, err := Dir()
	if err != nil {
		return false
	}
	m, _ := Missing(dir)
	return len(m) == 0
}

var client = &http.Client{Timeout: 30 * time.Minute}

// Install downloads the tools that are missing. A file is written under a
// temporary name and gets its real one only when its checksum matches, so an
// interrupted or altered download is never used.
func Install(ctx context.Context) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	missing, _ := Missing(dir)
	for _, t := range missing {
		bytesLoaded.Store(0)
		if err := fetch(ctx, t, dir); err != nil {
			return fmt.Errorf("%s: %w", t.File, err)
		}
	}
	return nil
}

func fetch(ctx context.Context, t Tool, dir string) error {
	var src io.ReadCloser
	if t.Inside != "" {
		r, err := openInZip(ctx, t.URL, t.Inside)
		if err != nil {
			return err
		}
		src = r
	} else {
		resp, err := get(ctx, t.URL, "")
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return fmt.Errorf("download failed: %s", resp.Status)
		}
		src = resp.Body
	}
	defer src.Close()

	tmp, err := os.CreateTemp(dir, "download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, sum, counter{}), io.LimitReader(src, t.Bytes+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if n != t.Bytes || hex.EncodeToString(sum.Sum(nil)) != t.SHA256 {
		return errors.New("the download does not match its checksum, so it was thrown away; try again later")
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, t.File))
}

// counter counts the bytes of the file being downloaded.
type counter struct{}

func (counter) Write(p []byte) (int, error) {
	bytesLoaded.Add(int64(len(p)))
	return len(p), nil
}

func get(ctx context.Context, url, span string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "promptpaper")
	if span != "" {
		req.Header.Set("Range", "bytes="+span)
	}
	return client.Do(req)
}

// openInZip reads one file of a zip on a server without downloading the
// rest: the runtime is 20 MB inside a 90 MB archive.
func openInZip(ctx context.Context, url, name string) (io.ReadCloser, error) {
	r := &remote{ctx: ctx, url: url}
	resp, err := get(ctx, url, "0-0")
	if err != nil {
		return nil, err
	}
	resp.Body.Close()
	_, total, _ := strings.Cut(resp.Header.Get("Content-Range"), "/")
	size, err := strconv.ParseInt(total, 10, 64)
	if resp.StatusCode != http.StatusPartialContent || err != nil {
		return nil, fmt.Errorf("download failed: %s", resp.Status)
	}
	r.size = size
	z, err := zip.NewReader(r, size)
	if err != nil {
		return nil, err
	}
	for _, f := range z.File {
		if f.Name == name {
			return f.Open()
		}
	}
	return nil, fmt.Errorf("%s is not in %s", name, path.Base(url))
}

// remote is a file on a server, read in blocks.
type remote struct {
	ctx   context.Context
	url   string
	size  int64
	start int64
	block []byte
}

const blockBytes = 4 << 20

func (r *remote) ReadAt(p []byte, off int64) (int, error) {
	n := 0
	for n < len(p) {
		at := off + int64(n)
		if at >= r.size {
			return n, io.EOF
		}
		if r.block == nil || at < r.start || at >= r.start+int64(len(r.block)) {
			end := min(at+blockBytes, r.size)
			resp, err := get(r.ctx, r.url, fmt.Sprintf("%d-%d", at, end-1))
			if err != nil {
				return n, err
			}
			data, err := io.ReadAll(io.LimitReader(resp.Body, blockBytes+1))
			resp.Body.Close()
			if err != nil {
				return n, err
			}
			if resp.StatusCode != http.StatusPartialContent || int64(len(data)) != end-at {
				return n, fmt.Errorf("download failed: %s", resp.Status)
			}
			r.start, r.block = at, data
		}
		n += copy(p[n:], r.block[at-r.start:])
	}
	return n, nil
}

// verify checks a tool's contents again before it is loaded as code.
func verify(dir, file string) error {
	for _, t := range Tools {
		if t.File != file {
			continue
		}
		f, err := os.Open(filepath.Join(dir, file))
		if err != nil {
			return ErrNotInstalled
		}
		defer f.Close()
		sum := sha256.New()
		if _, err := io.Copy(sum, f); err != nil {
			return err
		}
		if hex.EncodeToString(sum.Sum(nil)) != t.SHA256 {
			return fmt.Errorf("%s was changed since it was downloaded; delete %s and install the picture tools again", file, dir)
		}
		return nil
	}
	return fmt.Errorf("unknown tool %s", file)
}
