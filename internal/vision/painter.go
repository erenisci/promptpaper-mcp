package vision

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// The painter is an image editing model that changes a picture as it is told
// in words. It closes eyes in any style of drawing, which nothing else here
// can, but it is three times as large as all the other tools together. So it
// is a download of its own, and everything works without it.

// PainterTools lists what InstallPainter fetches.
var PainterTools = []Tool{
	{
		File: painterZip, URL: "https://github.com/leejet/stable-diffusion.cpp/releases/download/master-1300-43c763e/sd-master-43c763e-bin-win-vulkan-x64.zip",
		Bytes: 32961382, SHA256: "cf6b9b5a947d8f718fa1a1473ebadcc82658d300082cb5eceb071ca72f06d3a5",
		License: "MIT", Job: "runs the painter on the graphics card",
	},
	{
		File: "painter.gguf", URL: hf("unsloth/FLUX.2-klein-4B-GGUF", "a09d5bb51ac4000ccd9643d10e9db3ed14200508", "flux-2-klein-4b-Q4_K_M.gguf"),
		Bytes: 2604311104, SHA256: "0b25d143c8469b342bc5af3bce92b783bf6b0636d285f7b2f75e38af63af9a15",
		License: "Apache-2.0", Job: "repaints a part of a picture as told (FLUX.2 klein 4B)",
	},
	{
		File: "painter-pixels.safetensors", URL: hf("Comfy-Org/Flux-2-Klein-4B", "5b3abca5c0dc1ecd4eaf3340868d09063fc1c965", "split_files/vae/flux2-vae.safetensors"),
		Bytes: 336211292, SHA256: "868fe7b343cc8f3a19dbcfcafbc3d5f888802be3f89bd81b65b3621a066ce8f3",
		License: "Apache-2.0", Job: "turns what the painter made into pixels",
	},
}

const (
	painterZip  = "painter.zip"
	paintSide   = 768              // the square it paints
	paintBudget = 10 * time.Minute // half a minute alone, ten times that beside other programs that need the graphics memory
)

// PainterInstalled reports whether the painter can be used.
func PainterInstalled() bool {
	dir, err := Dir()
	if err != nil {
		return false
	}
	m, _ := missingOf(PainterTools, dir)
	return len(m) == 0
}

//go:embed words/lashes.gz words/plain.gz
var wordFiles embed.FS

//go:embed paint.dgl
var paintScript []byte

const wordRows, wordColumns = 512, 7680

// readWords unpacks a sentence as a language model read it (see
// words/README.md) into a NumPy file.
func readWords(name string) ([]byte, error) {
	f, err := wordFiles.Open("words/" + name + ".gz")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(z)
	if err != nil {
		return nil, err
	}
	if len(raw) != wordColumns*(8+wordRows-1) {
		return nil, fmt.Errorf("%s has %d bytes", name, len(raw))
	}
	scales, small := raw[4*wordColumns:8*wordColumns], raw[8*wordColumns:]
	head := fmt.Sprintf("{'descr': '<f4', 'fortran_order': False, 'shape': (%d, %d), }", wordRows, wordColumns)
	head += strings.Repeat(" ", 63-(10+len(head))%64) + "\n"
	out := make([]byte, 0, 10+len(head)+4*wordRows*wordColumns)
	out = append(out, "\x93NUMPY\x01\x00"...)
	out = binary.LittleEndian.AppendUint16(out, uint16(len(head)))
	out = append(append(out, head...), raw[:4*wordColumns]...)
	for i, v := range small {
		scale := math.Float32frombits(binary.LittleEndian.Uint32(scales[4*(i%wordColumns):]))
		out = binary.LittleEndian.AppendUint32(out, math.Float32bits(scale*float32(int8(v))))
	}
	return out, nil
}

// RemovePainter deletes the painter's files and returns how many bytes that
// freed. What it painted stays in the wallpapers.
func RemovePainter() (int64, error) {
	dir, err := Dir()
	if err != nil {
		return 0, err
	}
	installMu.Lock()
	defer installMu.Unlock()
	if installing != nil {
		return 0, errors.New("a download is running; try again when it is done")
	}
	var freed int64
	for _, t := range PainterTools {
		p := filepath.Join(dir, t.File)
		info, err := os.Stat(p)
		if err != nil {
			continue
		}
		if err := os.Remove(p); err != nil {
			return freed, err
		}
		freed += info.Size()
	}
	return freed, nil
}

// paint changes a square picture as one of the stored sentences says. Results are kept, so an
// analysis that is made again does not wait for them.
func paint(img *image.RGBA, words string, seed int) (*image.RGBA, error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	kept := ""
	if base, err := studiesDir(); err == nil {
		h := sha256.New()
		fmt.Fprintf(h, "%s|%s|%d|%v|", PainterTools[1].SHA256, words, seed, img.Rect)
		h.Write(img.Pix)
		kept = filepath.Join(filepath.Dir(base), "painted", hex.EncodeToString(h.Sum(nil))[:20]+".png")
		if old, err := readPNG(kept); err == nil && old.Rect.Dx() == img.Rect.Dx() {
			return old, nil
		}
	}
	sweep(os.TempDir(), time.Now().Add(-time.Hour))
	work, err := os.MkdirTemp("", workPrefix+"*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	if err := unpackPainter(filepath.Join(dir, painterZip), work); err != nil {
		return nil, err
	}
	in, out := filepath.Join(work, "in.png"), filepath.Join(work, "out.png")
	if err := WritePNG(in, img); err != nil {
		return nil, err
	}
	script, told := filepath.Join(work, "paint.dgl"), filepath.Join(work, "words.npy")
	if err := os.WriteFile(script, paintScript, 0o600); err != nil {
		return nil, err
	}
	numbers, err := readWords(words)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(told, numbers, 0o600); err != nil {
		return nil, err
	}
	// a client that stops waiting finds the result when it asks again
	ctx, cancel := context.WithTimeout(context.Background(), paintBudget)
	defer cancel()
	run := func(args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, filepath.Join(work, "sd-cli.exe"), args...)
		cmd.Dir = work
		quiet(cmd)
		return cmd.CombinedOutput()
	}
	listed, err := run("--list-devices")
	if err != nil {
		return nil, fmt.Errorf("the painter does not start: %w", err)
	}
	log, err := run("-M", "dgl", "--script", script,
		"--dgl-arg", "model_path="+filepath.Join(dir, PainterTools[1].File), "--dgl-arg", "vae_path="+filepath.Join(dir, PainterTools[2].File),
		"--dgl-arg", "words_path="+told, "--dgl-arg", "reference_path="+in, "--dgl-arg", "output_path="+out, "--dgl-arg", fmt.Sprint("seed=", seed),
		"--backend", bestDevice(string(listed)), "--diffusion-fa")
	if ctx.Err() != nil {
		return nil, errors.New("the painter took too long on this computer")
	}
	if err != nil {
		return nil, fmt.Errorf("the painter failed: %w: %s", err, lastLine(log))
	}
	res, err := readPNG(out)
	if err != nil {
		return nil, fmt.Errorf("the painter made nothing: %s", lastLine(log))
	}
	if res.Rect != img.Rect {
		return nil, fmt.Errorf("the painter made a picture of %v", res.Rect.Size())
	}
	if kept != "" && os.MkdirAll(filepath.Dir(kept), 0o755) == nil {
		_ = WritePNG(kept, res) // only saves time
	}
	return res, nil
}

const workPrefix = "promptpaper-painter-"

// sweep removes what a painter left behind that was ended by force before
// the given time.
func sweep(dir string, before time.Time) {
	left, _ := filepath.Glob(filepath.Join(dir, workPrefix+"*"))
	for _, d := range left {
		if info, err := os.Lstat(d); err == nil && info.IsDir() && info.ModTime().Before(before) {
			_ = os.RemoveAll(d)
		}
	}
}

// unpackPainter checks the archive and unpacks it. That is done every time:
// nothing that lay around unpacked, where it could have been changed, runs.
func unpackPainter(file, to string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return ErrNotInstalled
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != PainterTools[0].SHA256 {
		return fmt.Errorf("%s was changed since it was downloaded; remove the painter and install it again", file)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range z.File {
		if strings.ContainsAny(f.Name, `/\:`) || !f.Mode().IsRegular() {
			continue
		}
		if err := unpackOne(f, filepath.Join(to, f.Name)); err != nil {
			return err
		}
	}
	return nil
}

func unpackOne(f *zip.File, to string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(w, io.LimitReader(r, 1<<30))
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	return err
}

var deviceLine = regexp.MustCompile(`(?m)^(Vulkan\d+)\s+(.+?)\s*$`)

// bestDevice picks a graphics card with memory of its own, else any, else
// the processor.
func bestDevice(listed string) string {
	first := "cpu"
	for _, m := range deviceLine.FindAllStringSubmatch(listed, -1) {
		id, name := strings.ToLower(m[1]), strings.ToLower(m[2])
		for _, own := range []string{"nvidia", "geforce", "radeon rx", "radeon pro", "arc"} {
			if strings.Contains(name, own) {
				return id
			}
		}
		if first == "cpu" {
			first = id
		}
	}
	return first
}

func lastLine(log []byte) string {
	lines := strings.Split(strings.TrimSpace(string(log)), "\n")
	l := strings.TrimSpace(lines[len(lines)-1])
	return l[max(0, len(l)-200):]
}

func readPNG(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	out := image.NewRGBA(image.Rect(0, 0, img.Bounds().Dx(), img.Bounds().Dy()))
	draw.Draw(out, out.Rect, img, img.Bounds().Min, draw.Src)
	return out, nil
}
