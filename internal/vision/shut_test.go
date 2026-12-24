package vision

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestPlaceFace(t *testing.T) {
	// a level face and one lying on its side: eyes and mouth must land on
	// the same places of the model's square
	for _, f := range [][3][2]float64{
		{{400, 300}, {500, 300}, {450, 400}},
		{{300, 500}, {300, 400}, {400, 450}},
		{{500, 300}, {400, 300}, {450, 400}}, // named the other way round
	} {
		place, down := placeFace(f[0], f[1], f[2], shutSide, 2.9)
		if math.Abs(down-100) > 1e-6 {
			t.Fatalf("eyes to mouth %v, want 100", down)
		}
		back := place.inverse()
		x, y := back.at(f[2][0], f[2][1])
		ex, ey := back.at((f[0][0]+f[1][0])/2, (f[0][1]+f[1][1])/2)
		if math.Abs(x-256) > 1 || math.Abs(ex-256) > 1 || y <= ey || math.Abs((y-ey)*2.9/shutSide-1) > 0.01 {
			t.Errorf("%v: eyes at %.0f, %.0f, mouth at %.0f, %.0f", f, ex, ey, x, y)
		}
		if px, py := place.at(x, y); math.Abs(px-f[2][0])+math.Abs(py-f[2][1]) > 1e-6 {
			t.Errorf("there and back gives %v, %v", px, py)
		}
	}
}

func TestDegrees(t *testing.T) {
	bins := make([]float32, 66)
	bins[40] = 50
	if d := degrees(bins); math.Abs(d-22.5) > 0.01 {
		t.Errorf("got %v degrees, want 22.5", d)
	}
}

func TestTurned(t *testing.T) {
	r := turned(20, -35, 10)
	for i := range 3 {
		for j := range 3 {
			dot := 0.0
			for k := range 3 {
				dot += r[i][k] * r[j][k]
			}
			if want := map[bool]float64{true: 1}[i == j]; math.Abs(dot-want) > 1e-9 {
				t.Errorf("rows %d and %d: %v", i, j, dot)
			}
		}
	}
}

func TestAlike(t *testing.T) {
	a, b := &pose{}, &pose{}
	asked := make([]float32, shutPoints*3)
	for i := range asked {
		asked[i] = float32(i%5) - 2
		b.expression[i] = asked[i] / 2
	}
	if v := alike(a, b, asked); math.Abs(v-1) > 1e-6 {
		t.Errorf("the change asked for counts %v, want 1", v)
	}
	if v := alike(a, a, asked); v != 0 {
		t.Errorf("no change counts %v", v)
	}
}

func TestCutLid(t *testing.T) {
	flat := func(c color.RGBA) *image.RGBA {
		m := image.NewRGBA(image.Rect(0, 0, shutSide, shutSide))
		for i := range shutSide * shutSide {
			m.SetRGBA(i%shutSide, i/shutSide, c)
		}
		return m
	}
	open, shut := flat(color.RGBA{200, 160, 140, 255}), flat(color.RGBA{200, 160, 140, 255})
	for y := 190; y < 210; y++ {
		for x := 160; x < 220; x++ {
			open.SetRGBA(x, y, color.RGBA{20, 20, 30, 255})
		}
	}
	line := []Point{{160. / 512, 200. / 512}, {190. / 512, 190. / 512}, {220. / 512, 200. / 512}, {190. / 512, 210. / 512}}
	l := cutLid(line, open, []*image.RGBA{open, shut}, difference(open, shut), shutPlace{1, 0, 0, 0, 1, 0}, shutSide, shutSide)
	if v := l.Mask.At(0.5, 0.5); v < 0.95 {
		t.Errorf("the eye is covered by %v", v)
	}
	for _, p := range [][2]float64{{0.01, 0.01}, {0.99, 0.5}, {0.5, 0.99}, {0.5, 0.01}} {
		if v := l.Mask.At(p[0], p[1]); v > 0.02 {
			t.Errorf("the edge at %v is covered by %v", p, v)
		}
	}
	b := l.Image().Bounds()
	if b.Dx() != 3*l.Mask.W || b.Dy() != 2*l.Mask.H {
		t.Errorf("two steps and a mask make %v, one is %dx%d", b, l.Mask.W, l.Mask.H)
	}
}

func TestLeftOpen(t *testing.T) {
	open, shut := image.NewRGBA(image.Rect(0, 0, shutSide, shutSide)), image.NewRGBA(image.Rect(0, 0, shutSide, shutSide))
	for i := range open.Pix {
		open.Pix[i], shut.Pix[i] = 60, 200
	}
	line := []Point{{0.25, 0.25}, {0.75, 0.25}, {0.75, 0.75}, {0.25, 0.75}}
	back := shutPlace{1, 0, 0, 0, 1, 0}
	if v := leftOpen(open, shut, line, back, shutSide, shutSide); v != 0 {
		t.Errorf("a shut eye is %.2f open", v)
	}
	// the lid stops halfway
	for i := range shut.Pix[:len(shut.Pix)/2] {
		shut.Pix[len(shut.Pix)/2+i] = 60
	}
	if v := leftOpen(open, shut, line, back, shutSide, shutSide); v < 0.45 || v > 0.55 {
		t.Errorf("a half shut eye is %.2f open", v)
	}
}
