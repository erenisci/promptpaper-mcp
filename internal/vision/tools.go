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
	"sync"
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

// livePortrait is the revision of the LivePortrait files. They come without
// the InsightFace models of that project, which are not free for every use.
const livePortrait = "4f87a3fe97fb373993ba769cacefd7ec37e29b5a"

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
	{
		File: drawingModel, URL: hf("baker76/upscale-models", "51fff71c86057282534d1221074bbd06116ceb8f", "RealESRGAN_anime_x4.onnx"),
		Bytes: 18688425, SHA256: "0aa233a2a6089db996ceabcfe217d728fdc14e021253f9480390893b28d493bc",
		License: "BSD-3-Clause", Job: "draws a soft or small drawing again with clean lines (Real-ESRGAN)",
	},
	{
		File: "eyes-look.onnx", URL: hf("irhamtri/liveportrait-onnx", livePortrait, "appearance-feature-extractor.onnx"),
		Bytes: 3355896, SHA256: "d070afccca7f528ffb0ef5052b21588b42225a996661833f7bdede562d1ab921",
		License: "MIT", Job: "closes the eyes of a face (LivePortrait)",
	},
	{
		File: "eyes-motion.onnx", URL: hf("irhamtri/liveportrait-onnx", livePortrait, "motion-extractor-fp16.onnx"),
		Bytes: 56475764, SHA256: "d7bbf8e35a5f783c92d0dedf2ba230e7b49b057c6ec0fdcf14f808b370527588",
		License: "MIT", Job: "closes the eyes of a face (LivePortrait)",
	},
	{
		File: "eyes-close.onnx", URL: hf("irhamtri/liveportrait-onnx", livePortrait, "stitching-eye.onnx"),
		Bytes: 580926, SHA256: "b9a2086c4d757c9be71b9b290d020678406da6a33c6247252c4bb0aeeff48afc",
		License: "MIT", Job: "closes the eyes of a face (LivePortrait)",
	},
	{
		File: "eyes-stitch.onnx", URL: hf("irhamtri/liveportrait-onnx", livePortrait, "stitching.onnx"),
		Bytes: 182363, SHA256: "8e33658425e3f1014dc35b28f60ca7459189e8f78f20540262a2fe5ac1dc6ec7",
		License: "MIT", Job: "closes the eyes of a face (LivePortrait)",
	},
	{
		File: "eyes-paint.onnx", URL: hf("irhamtri/liveportrait-onnx", livePortrait, "warping-spade-4d-mixed.onnx"),
		Bytes: 219513806, SHA256: "a957bc30be939063e0cb65560a6f7e2a24e61696918e9c5100eb778440c0ccfb",
		License: "MIT", Job: "closes the eyes of a face (LivePortrait)",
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
func Missing(dir string) (missing []Tool, bytes int64) { return missingOf(Tools, dir) }

func missingOf(tools []Tool, dir string) (missing []Tool, bytes int64) {
	for _, t := range tools {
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

// How often a file is tried, and the first pause before the next try.
var (
	tries = 3
	pause = time.Second
)

// Install downloads the tools that are missing. A file is written under a
// temporary name and gets its real one only when its checksum matches, so an
// interrupted or altered download is never used.
func Install(ctx context.Context) error { return install(ctx, Tools) }

func install(ctx context.Context, tools []Tool) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// what a server that was closed in the middle left behind
	old, _ := filepath.Glob(filepath.Join(dir, "download-*"))
	for _, f := range old {
		if info, err := os.Stat(f); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
			os.Remove(f)
		}
	}
	missing, _ := missingOf(tools, dir)
	for _, t := range missing {
		// connections break now and then; that is no reason to stop
		for try := 1; ; try++ {
			bytesLoaded.Store(0)
			err := fetch(ctx, t, dir)
			if err == nil {
				break
			}
			if try == tries || ctx.Err() != nil {
				return fmt.Errorf("%s: %w", t.File, err)
			}
			time.Sleep(time.Duration(try) * pause)
		}
	}
	return nil
}

func fetch(ctx context.Context, t Tool, dir string) error {
	if t.Bytes > manyParts {
		return fetchInParts(ctx, t, dir)
	}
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

// Files above manyParts are fetched in several parts at once: a single
// connection to the model servers slowed to a crawl in the middle of one.
// Finished parts are noted in a list beside the file, so a download that was
// cut off goes on where it stopped.
var (
	manyParts  int64 = 300 << 20
	partBytes  int64 = 32 << 20
	partsAtOne       = 6
)

func fetchInParts(ctx context.Context, t Tool, dir string) error {
	name := filepath.Join(dir, "unfinished-"+t.SHA256[:16])
	tmp, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	defer tmp.Close()
	list, err := os.OpenFile(name+".parts", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer list.Close()
	have, err := finishedParts(list, tmp)
	if err != nil {
		return err
	}
	throwAway := func() {
		tmp.Close()
		list.Close()
		os.Remove(name)
		os.Remove(name + ".parts")
	}
	var noting sync.Mutex
	note := func(at int64) error {
		noting.Lock()
		defer noting.Unlock()
		_, err := fmt.Fprintln(list, at)
		return err
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	starts := make(chan int64)
	var wg sync.WaitGroup
	for range partsAtOne {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for at := range starts {
				var err error
				for try := range 5 {
					if err = fetchPart(ctx, t.URL, tmp, at, min(partBytes, t.Bytes-at)); err == nil {
						err = note(at)
						break
					} else if ctx.Err() != nil {
						break
					}
					time.Sleep(time.Duration(try+1) * time.Second)
				}
				if err != nil {
					cancel(err)
				}
			}
		}()
	}
	for at := int64(0); at < t.Bytes && ctx.Err() == nil; at += partBytes {
		if have[at] {
			bytesLoaded.Add(min(partBytes, t.Bytes-at))
			continue
		}
		select {
		case starts <- at:
		case <-ctx.Done():
		}
	}
	close(starts)
	wg.Wait()
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	sum := sha256.New()
	if _, err := io.Copy(sum, tmp); err != nil {
		return err
	}
	if hex.EncodeToString(sum.Sum(nil)) != t.SHA256 {
		throwAway()
		return errors.New("the download does not match its checksum, so it was thrown away; try again later")
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(name, filepath.Join(dir, t.File)); err != nil {
		return err
	}
	throwAway()
	return nil
}

// finishedParts reads which parts of a file an earlier download finished.
func finishedParts(list, data *os.File) (map[int64]bool, error) {
	info, err := data.Stat()
	if err != nil {
		return nil, err
	}
	text, err := io.ReadAll(list)
	if err != nil {
		return nil, err
	}
	have := map[int64]bool{}
	for _, line := range strings.Split(string(text), "\n") {
		// a line cut off in the middle has no part of its own, or one the
		// checksum catches
		if at, err := strconv.ParseInt(strings.TrimSpace(line), 10, 64); err == nil && at%partBytes == 0 && at < info.Size() {
			have[at] = true
		}
	}
	return have, nil
}

func fetchPart(ctx context.Context, url string, to io.WriterAt, at, size int64) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	resp, err := get(ctx, url, fmt.Sprintf("%d-%d", at, at+size-1))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("download failed: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, size+1))
	if err != nil {
		return err
	}
	if int64(len(data)) != size {
		return errors.New("download failed: a part has the wrong size")
	}
	if _, err := to.WriteAt(data, at); err != nil {
		return err
	}
	bytesLoaded.Add(size)
	return nil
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
