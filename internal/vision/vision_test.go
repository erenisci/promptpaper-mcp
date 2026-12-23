package vision

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func disc(w, h int, cx, cy, rx, ry float64) *Mask {
	m := &Mask{W: w, H: h, A: make([]float32, w*h)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if math.Pow((float64(x)+0.5-cx)/rx, 2)+math.Pow((float64(y)+0.5-cy)/ry, 2) < 1 {
				m.A[y*w+x] = 1
			}
		}
	}
	return m
}

func area(line []Point) float64 {
	s := 0.0
	for i, p := range line {
		q := line[(i+1)%len(line)]
		s += p[0]*q[1] - q[0]*p[1]
	}
	return math.Abs(s) / 2
}

// The traced polygon must cover what the mask covers, with few points.
func TestOutlinesFollowTheMask(t *testing.T) {
	m := disc(200, 100, 60, 50, 40, 30)
	for i, v := range disc(200, 100, 160, 50, 15, 15).A {
		m.A[i] = max(m.A[i], v)
	}
	m.A[0] = 1 // a speck is not a part
	lines := Outlines(m, 5)
	if len(lines) != 2 {
		t.Fatalf("got %d outlines, want the two discs", len(lines))
	}
	for i, want := range []float64{math.Pi * 40 * 30 / 20000, math.Pi * 15 * 15 / 20000} {
		if got := area(lines[i]); math.Abs(got-want) > 0.05*want {
			t.Errorf("outline %d covers %.4f, want %.4f", i, got, want)
		}
		if len(lines[i]) > 60 {
			t.Errorf("outline %d has %d points", i, len(lines[i]))
		}
	}
	if got := Outlines(m, 1); len(got) != 1 {
		t.Errorf("max 1 gave %d", len(got))
	}
	if got := Outlines(&Mask{W: 4, H: 4, A: make([]float32, 16)}, 3); got != nil {
		t.Errorf("an empty mask gave %v", got)
	}
}

func TestHullDropsNotches(t *testing.T) {
	m := disc(100, 100, 50, 50, 40, 20)
	for y := 30; y < 45; y++ { // a notch from above
		for x := 48; x < 52; x++ {
			m.A[y*100+x] = 0
		}
	}
	if got, want := area(hull(m)), math.Pi*40*20/10000; math.Abs(got-want) > 0.05*want {
		t.Errorf("hull covers %.4f, want %.4f", got, want)
	}
}

func TestMaskAtAndGrow(t *testing.T) {
	m := &Mask{W: 4, H: 1, A: []float32{0, 0, 1, 1}}
	if v := m.At(0.5, 0.5); v != 0.5 {
		t.Errorf("halfway is %v", v)
	}
	if m.At(-1, 0.5) != 0 || m.At(2, 0.5) != 1 {
		t.Error("outside must read the nearest edge")
	}
	m.grow(1)
	if m.A[1] != 1 || m.A[0] != 0 {
		t.Errorf("grown: %v", m.A)
	}
	m.shrink(1)
	if m.A[1] != 0 || m.A[2] != 1 {
		t.Errorf("shrunk again: %v", m.A)
	}
}

func serve(t *testing.T, data []byte) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "f", time.Time{}, bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func sum(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// A download is used only when it is exactly the pinned file.
func TestFetchChecksTheFile(t *testing.T) {
	data := bytes.Repeat([]byte("model"), 1000)
	url := serve(t, data)
	dir := t.TempDir()
	good := Tool{File: "a.onnx", URL: url, Bytes: int64(len(data)), SHA256: sum(data)}
	if err := fetch(context.Background(), good, dir); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "a.onnx")); !bytes.Equal(got, data) {
		t.Error("the file differs")
	}
	bad := good
	bad.File, bad.SHA256 = "b.onnx", sum([]byte("something else"))
	long := good
	long.File, long.Bytes = "c.onnx", good.Bytes-1
	for _, tool := range []Tool{bad, long} {
		if err := fetch(context.Background(), tool, dir); err == nil || !strings.Contains(err.Error(), "checksum") {
			t.Errorf("%s: %v", tool.File, err)
		}
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Errorf("left behind: %v", files)
	}
}

// One file is taken out of a zip on a server without fetching all of it.
func TestFetchFromZip(t *testing.T) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	want := bytes.Repeat([]byte("library "), 5000)
	for name, body := range map[string][]byte{"x/lib.dll": want, "x/other.txt": []byte("no")} {
		w, _ := z.Create(name)
		w.Write(body)
	}
	z.Close()
	url, dir := serve(t, buf.Bytes()), t.TempDir()
	tool := Tool{File: "lib.dll", URL: url, Inside: "x/lib.dll", Bytes: int64(len(want)), SHA256: sum(want)}
	if err := fetch(context.Background(), tool, dir); err != nil {
		t.Fatal(err)
	}
	tool.Inside = "x/missing.dll"
	if err := fetch(context.Background(), tool, dir); err == nil {
		t.Error("a missing file must fail")
	}
}

func TestMissing(t *testing.T) {
	dir := t.TempDir()
	m, n := Missing(dir)
	if len(m) != len(Tools) || n < 100<<20 {
		t.Errorf("%d tools, %d bytes", len(m), n)
	}
	names := map[string]bool{}
	for _, tool := range Tools {
		if len(tool.SHA256) != 64 || tool.Bytes == 0 || tool.License == "" || !strings.HasPrefix(tool.URL, "https://") || names[tool.File] {
			t.Errorf("%s is not pinned properly", tool.File)
		}
		names[tool.File] = true
	}
}

// A swimmer in the sea is a hole; the coast and specks of foam are not.
func TestHoles(t *testing.T) {
	m := &Mask{W: 200, H: 100, A: make([]float32, 200*100)}
	for y := 30; y < 100; y++ {
		for x := 0; x < 160; x++ {
			swimmer := x >= 60 && x < 70 && y >= 50 && y < 70
			speck := x == 100 && y == 80
			if !swimmer && !speck {
				m.A[y*200+x] = 1
			}
		}
	}
	h := Holes(m, 5)
	if len(h) != 1 {
		t.Fatalf("%d holes: %v", len(h), h)
	}
	if x0, y0, x1, y1 := span(h[0]); math.Abs(x0-0.3) > 0.01 || math.Abs(x1-0.35) > 0.01 || math.Abs(y0-0.5) > 0.02 || math.Abs(y1-0.7) > 0.02 {
		t.Errorf("the swimmer is at %.2f-%.2f, %.2f-%.2f", x0, x1, y0, y1)
	}
}
