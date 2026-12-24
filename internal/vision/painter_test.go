package vision

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func TestBestDevice(t *testing.T) {
	for listed, want := range map[string]string{
		"load_backend: loaded Vulkan\nVulkan0\tIntel(R) UHD Graphics\nVulkan1\tNVIDIA GeForce RTX 3050 Ti Laptop GPU\r\nCPU\t11th Gen": "vulkan1",
		"Vulkan0\tIntel(R) UHD Graphics\nCPU\tIntel": "vulkan0",
		"CPU\tAMD Ryzen": "cpu",
	} {
		if got := bestDevice(listed); got != want {
			t.Errorf("%q: %s, want %s", listed, got, want)
		}
	}
}

// eyePair draws skin with an eye of a white and a dark iris, and the same
// skin with a lash line where the lids meet.
func eyePair() (open, shut *image.RGBA, line []Point) {
	skin := color.RGBA{220, 170, 150, 255}
	open, shut = image.NewRGBA(image.Rect(0, 0, 300, 300)), image.NewRGBA(image.Rect(0, 0, 300, 300))
	for y := range 300 {
		for x := range 300 {
			dx, dy := (float64(x)-150)/60, float64(y)-150
			half := 30 * math.Sqrt(max(0, 1-dx*dx))
			c, d := skin, skin
			if math.Abs(dy) < half {
				c = color.RGBA{245, 245, 245, 255}
				if math.Hypot(dx*60, dy) < 18 {
					c = color.RGBA{30, 60, 120, 255}
				}
			}
			if math.Abs(dx) < 1 && math.Abs(dy-20*(1-dx*dx)) < 3 {
				d = color.RGBA{25, 20, 20, 255}
			}
			open.SetRGBA(x, y, c)
			shut.SetRGBA(x, y, d)
		}
	}
	for i := range 40 {
		a := float64(i) / 40 * 2 * math.Pi
		line = append(line, Point{150 + 60*math.Cos(a), 150 + 30*math.Sin(a)})
	}
	return open, shut, line
}

func TestClosing(t *testing.T) {
	open, shut, line := eyePair()
	steps, mask := closing(open, shut, line, func(x, y float64) bool { return y < 90 })
	if len(steps) != len(closingSteps) {
		t.Fatalf("%d steps", len(steps))
	}
	// the iris disappears from above and never comes back
	last := 1000
	for i, s := range steps {
		blue := 0
		for y := range 300 {
			if c := s.RGBAAt(150, y); int(c.B) > int(c.R)+40 {
				blue++
			}
		}
		if blue > last {
			t.Errorf("step %d still shows %d rows of the iris, the one before %d", i, blue, last)
		}
		last = blue
	}
	if last != 0 {
		t.Errorf("the shut eye shows %d rows of the iris", last)
	}
	// the upper lid comes down onto the lower one, although the shut picture
	// has them meet higher up, and moves by about as much in every step
	was := 120.0
	for i, s := range steps {
		dark, at := 1000, 0
		for y := 110; y < 200; y++ {
			// the first dark row from above is the lash line, not the iris
			if v := int(s.RGBAAt(150, y).B); v < 60 && v < dark {
				dark, at = v, y
				break
			}
		}
		if d := float64(at) - was; d < 0 || d > 12 {
			t.Errorf("step %d: the lid went from %.0f to %d", i, was, at)
		}
		was = float64(at)
	}
	if was < 166 || was > 178 {
		t.Errorf("the shut lid ends at %.0f, the lower one is at 180", was)
	}
	// the lower lid keeps still until the upper one arrives
	for y := 160; y < 190; y++ {
		if got, want := steps[4].RGBAAt(150, y), open.RGBAAt(150, y); got != want && y > 172 {
			t.Errorf("half shut, row %d of the lower lid changed from %v to %v", y, want, got)
			break
		}
	}
	if v := mask.At(0.5, 0.5); v < 0.99 {
		t.Errorf("the eye is covered by %v", v)
	}
	for _, p := range [][2]float64{{0.02, 0.5}, {0.98, 0.5}, {0.5, 0.25}, {0.5, 0.95}} {
		if v := mask.At(p[0], p[1]); v > 0.02 {
			t.Errorf("%v is covered by %v", p, v)
		}
	}
	if !closedAll(open, shut, [][]Point{line}) || closedAll(open, open, [][]Point{line}) {
		t.Error("open and shut are not told apart")
	}
}

func TestLashLine(t *testing.T) {
	_, shut, line := eyePair()
	xs, top, _ := edges(line, 65)
	high := 1e9
	for _, v := range top {
		high = min(high, v)
	}
	at := lashLine(shut, xs, high, 60)
	for _, u := range []float64{-0.7, 0, 0.7} {
		if want := 150 + 20*(1-u*u); math.Abs(at(u)-want) > 2.5 {
			t.Errorf("at %v the lids meet at %.1f, want %.1f", u, at(u), want)
		}
	}
}

func TestSameColors(t *testing.T) {
	open, shut, line := eyePair()
	for i := range shut.Pix {
		if i%4 == 0 {
			shut.Pix[i] -= 12
		}
	}
	x0, y0, x1, y1 := span(line)
	sameColors(open, shut, func(x, y float64) bool { return x > x0-5 && x < x1+5 && y > y0-5 && y < y1+5 })
	if c := shut.RGBAAt(40, 40); c.R < 217 || c.R > 223 {
		t.Errorf("the skin has %d red, want 220", c.R)
	}
}

func TestFit(t *testing.T) {
	var x, y, w []float64
	for i := range 9 {
		v := float64(i)/4 - 1
		x, y, w = append(x, v), append(y, 3-2*v+v*v), append(w, 1)
	}
	for i, want := range []float64{3, -2, 1} {
		if c := fit(x, y, w, 2); math.Abs(c[i]-want) > 1e-9 {
			t.Errorf("c[%d] = %v, want %v", i, c[i], want)
		}
	}
}

func TestSoftenKeepsTheSum(t *testing.T) {
	m := &Mask{W: 61, H: 61, A: make([]float32, 61*61)}
	m.A[30*61+30] = 1
	m.soften(4, 4)
	sum, spread := 0.0, 0.0
	for i, v := range m.A {
		sum += float64(v)
		spread += float64(v) * math.Pow(float64(i%61-30), 2)
	}
	if math.Abs(sum-1) > 1e-3 || math.Abs(math.Sqrt(spread)-4) > 0.5 {
		t.Errorf("sum %v, width %v", sum, math.Sqrt(spread))
	}
}

// A large file comes in parts; a part that fails is asked for again, and a
// file that is not the pinned one is thrown away.
func TestFetchInParts(t *testing.T) {
	data := make([]byte, partBytes+12345)
	for i := range data {
		data[i] = byte(i * 7)
	}
	failed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Range"), "bytes=0-") && !failed {
			failed = true
			http.Error(w, "busy", http.StatusServiceUnavailable)
			return
		}
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader(string(data)))
	}))
	defer srv.Close()
	sum := sha256.Sum256(data)
	tool := Tool{File: "big", URL: srv.URL, Bytes: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	dir := t.TempDir()
	if err := fetchInParts(t.Context(), tool, dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "big"))
	if err != nil || string(got) != string(data) {
		t.Fatalf("got %d bytes, %v", len(got), err)
	}
	tool.File, tool.SHA256 = "other", strings.Repeat("0", 64)
	if err := fetchInParts(t.Context(), tool, dir); err == nil {
		t.Error("a file that does not match must be refused")
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("%d files are left", len(left))
	}
}

func TestRemovePainter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PROMPTPAPER_TOOLS", dir)
	for _, n := range []string{PainterTools[1].File, "face.onnx"} {
		if err := os.WriteFile(filepath.Join(dir, n), make([]byte, 1000), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if freed, err := RemovePainter(); err != nil || freed != 1000 {
		t.Errorf("freed %d, %v", freed, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "face.onnx")); err != nil {
		t.Error("the other tools must stay")
	}
	for _, tool := range PainterTools {
		if len(tool.SHA256) != 64 || tool.Bytes == 0 || tool.License == "" || !strings.HasPrefix(tool.URL, "https://") {
			t.Errorf("%s is not pinned properly", tool.File)
		}
	}
}

// The stored sentences unpack to what the painter reads.
func TestReadWords(t *testing.T) {
	for _, name := range []string{"lashes", "plain"} {
		b, err := readWords(name)
		if err != nil {
			t.Fatal(err)
		}
		head := 10 + int(b[8]) + int(b[9])<<8
		if string(b[1:6]) != "NUMPY" || head%64 != 0 || len(b) != head+4*wordRows*wordColumns {
			t.Errorf("%s: header of %d bytes, %d in all", name, head, len(b))
		}
		// the first row is far larger than the others
		row := func(n int) (sum float64) {
			for i := range wordColumns {
				v := float64(math.Float32frombits(binary.LittleEndian.Uint32(b[head+4*(n*wordColumns+i):])))
				sum += v * v
			}
			return math.Sqrt(sum)
		}
		if a, z := row(0), row(1); a < 10000 || z < 100 || z > 300 {
			t.Errorf("%s: rows of length %.0f and %.0f", name, a, z)
		}
	}
	if _, err := readWords("other"); err == nil {
		t.Error("an unknown sentence must be refused")
	}
}

func TestLidsAreForFaces(t *testing.T) {
	at := []float64{0.5, 0.5}
	if err := Check([]Part{{Kind: "face", At: at, Size: 0.1, Lids: "plain"}}); err != nil {
		t.Error(err)
	}
	for _, p := range []Part{{Kind: "eye", At: at, Size: 0.1, Lids: "plain"}, {Kind: "face", At: at, Size: 0.1, Lids: "big"}} {
		if Check([]Part{p}) == nil {
			t.Errorf("%+v must be refused", p)
		}
	}
}

func TestSweep(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	for name, age := range map[string]time.Duration{workPrefix + "1": 2 * time.Hour, workPrefix + "2": 0, "other": 2 * time.Hour} {
		p := filepath.Join(dir, name)
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	sweep(dir, now.Add(-time.Hour))
	left, _ := os.ReadDir(dir)
	if len(left) != 2 || left[0].Name() != "other" || left[1].Name() != workPrefix+"2" {
		t.Errorf("left: %v", left)
	}
}
