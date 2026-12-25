package vision

import (
	"errors"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
)

// Part is something in the picture that Claude points at.
type Part struct {
	Kind string `json:"kind" jsonschema:"face (a drawn or painted person's face), eye (one eye, for animals and faces the face finder misses), hair (one lock or bundle), cloth (scarf, cape, ribbon, flag, skirt), animal (its body), body (a person lying, sitting or seen from behind, without a clear upright face: breathes only), head, ear, tail, limb, wing, nose, jaw, flyer (a dragon, bird, balloon, airship or boat that leaves its place), thing (anything else: outlined so an effect can use it by name)"`
	Name string `json:"name,omitempty" jsonschema:"a name for effects to use as their area, e.g. river"`
	// At is a point on it: the middle for a face, eye, head, nose, jaw or
	// body; the root for hair, cloth, ear, tail, limb and wing.
	At   []float64   `json:"at" jsonschema:"[x, y] in fractions of the picture. For face, eye, head, nose and jaw: its middle. For animal and body: the middle of the chest or flank that breathes. For hair, cloth, ear, tail, limb and wing: the root, where it is fixed. For flyer and thing: a point well inside it"`
	Tip  []float64   `json:"tip,omitempty" jsonschema:"[x, y] of the free end; required for hair, cloth, ear, tail, limb and wing"`
	Size float64     `json:"size,omitempty" jsonschema:"width as a fraction of the picture's width; required for face, eye, head, nose and jaw. For hair and cloth how wide the lock is"`
	Also [][]float64 `json:"also,omitempty" jsonschema:"more points on it, when it has parts of different color (a rider and the horse, a wing and the body)"`
	Not  [][]float64 `json:"not,omitempty" jsonschema:"points that do not belong to it, when the outline took too much; for a face, a point on an eye that must not blink (hidden by hair or a hat, already closed)"`
	// Style changes how it moves.
	Style string `json:"style,omitempty" jsonschema:"how it moves. face and head: idle (default), look (now and then turns), nod (to music), still. animal: standing (default), lying. hair and cloth: calm, breeze (default), wind"`
	// Rate is breaths per minute.
	// Lids says that a face is drawn, and how its shut eyes look.
	Rate float64 `json:"rate,omitempty" jsonschema:"breaths per minute of a face or animal: 12 a resting person, elk or horse, 15 a tiger, 22 a cat or dog"`
}

// Kinds of parts.
var Kinds = []string{"face", "eye", "hair", "cloth", "animal", "body", "head", "ear", "tail", "limb", "wing", "nose", "jaw", "flyer", "thing"}

// Study is what was found: effects ready for animate_image, areas by name,
// and the pictures they need.
type Study struct {
	Crop    []float64        `json:"crop,omitempty"`
	Effects []map[string]any `json:"effects"`
	Areas   map[string]Area  `json:"areas,omitempty"`
	Notes   []string         `json:"notes,omitempty"`

	Cutouts []*Mask     `json:"-"`
	Plate   image.Image `json:"-"`
	// Lids are the closed lids of the eyes in Eyes, LidFacts what the engine
	// has to know about them.
	Lids     []*Lid    `json:"-"`
	LidFacts []LidFact `json:"lids,omitempty"`
	// Maps are weight maps effects refer to by number, from 1.
	Maps []image.Image `json:"-"`
	// Closeups are places worth a second look (eyes), as boxes.
	Closeups []Box     `json:"-"`
	Eyes     [][]Point `json:"-"`
	// Faces are the boxes around the faces whose parts have names.
	Faces []Box `json:"-"`
	// CutLines are the outlines of Cutouts, for the map.
	CutLines [][][]Point `json:"-"`
}

// LidFact is a Lid without its picture.
type LidFact struct {
	Box   Box     `json:"box"`
	Lash  string  `json:"lash"`
	Thick float64 `json:"thick"`
	// Parts tells that the picture shows the eye apart from its lashes.
	Parts bool `json:"parts,omitempty"`
	// Steps is how many pictures of the closing eye there are, if a model
	// drew it.
	Steps int `json:"steps,omitempty"`
}

// Area is an outlined thing.
type Area struct {
	Area    [][]Point `json:"area"`
	Holes   [][]Point `json:"holes,omitempty"` // what stands in it
	Quality float64   `json:"quality"`
	Cover   float64   `json:"cover"`
	Part    bool      `json:"part,omitempty"` // found by itself, as a part of a face
}

// Check makes sure the parts make sense before the slow work starts.
func Check(parts []Part) error {
	if len(parts) == 0 {
		return fmt.Errorf("parts is empty: point at what is alive or should move")
	}
	if len(parts) > 24 {
		return fmt.Errorf("%d parts, at most 24", len(parts))
	}
	in := func(p []float64) bool {
		return len(p) == 2 && p[0] >= 0 && p[0] <= 1 && p[1] >= 0 && p[1] <= 1
	}
	names := map[string]bool{}
	for i, p := range parts {
		fail := func(format string, a ...any) error {
			return fmt.Errorf("parts[%d] (%s): %s", i, p.Kind, fmt.Sprintf(format, a...))
		}
		known := false
		for _, k := range Kinds {
			known = known || k == p.Kind
		}
		if !known {
			return fail("unknown kind; one of %s", strings.Join(Kinds, ", "))
		}
		if !in(p.At) {
			return fail("at must be [x, y] in fractions of the picture, 0 to 1")
		}
		if p.Size < 0 || p.Size > 1 {
			return fail("size is a fraction of the picture's width, 0 to 1")
		}
		for _, q := range append(append([][]float64{}, p.Also...), p.Not...) {
			if !in(q) {
				return fail("also and not are lists of [x, y] points, 0 to 1")
			}
		}
		switch p.Kind {
		case "hair", "cloth", "ear", "tail", "limb", "wing":
			if len(p.Tip) != 2 || p.Tip[0] < -0.5 || p.Tip[0] > 1.5 || p.Tip[1] < -0.5 || p.Tip[1] > 1.5 {
				return fail("tip is required: [x, y] of the free end")
			}
			if p.Tip[0] == p.At[0] && p.Tip[1] == p.At[1] {
				return fail("tip and at are the same point")
			}
		case "face", "eye", "head", "nose", "jaw":
			if p.Size == 0 {
				return fail("size is required: its width as a fraction of the picture's width")
			}
		case "thing":
			if p.Name == "" {
				return fail("name is required, so an effect can use it as its area")
			}
		}
		styles := map[string]string{"face": "idle look nod still", "head": "idle look nod still", "animal": "standing lying", "hair": "calm breeze wind", "cloth": "calm breeze wind"}
		if p.Style != "" && !strings.Contains(" "+styles[p.Kind]+" ", " "+p.Style+" ") {
			return fail("unknown style %q; one of: %s", p.Style, styles[p.Kind])
		}
		if p.Rate != 0 && (p.Rate < 4 || p.Rate > 40) {
			return fail("rate is breaths per minute, 4 to 40")
		}
		if p.Name != "" {
			if names[p.Name] {
				return fail("the name %q is used twice", p.Name)
			}
			names[p.Name] = true
		}
	}
	return nil
}

// Limits the engine has for one wallpaper.
var most = map[string]int{"turn": 8, "strands": 8, "wings": 4, "glide": 4}

const (
	maxEyes = 6
	// a larger flyer is its surroundings, taken by mistake
	maxFlyer   = 0.25
	maxCutouts = 3
)

// studier collects the parts of one study.
type studier struct {
	e       *Engine
	img     *image.RGBA
	asp     float64 // width over height
	out     *Study
	parts   []Part
	person  *Mask   // the drawn characters, found once
	others  []*Mask // people it does not hold
	necks   []neck  // of all heads, animals too
	faces   []*Face
	heads   []*Features
	eyes    []any
	animals bool // whether eyes belong to an animal
	bodies  []any
	masks   []*Mask // of characters: people, animals
	people  []neck
	hairs   []hair
	rigs    []func() // work that waits for what is cut out in the end
	swell   float64
	rate    float64
	nose    []any
	jaw     []any
	count   map[string]int
}

// Study looks at every part and turns it into motion. The numbers are taken
// from hand-tuned pictures and grow with the size of the thing itself: a
// large head turns by the same angle as a small one, a long lock swings
// wider than a short one.
func (e *Engine) Study(picture image.Image, parts []Part) (*Study, error) {
	if err := Check(parts); err != nil {
		return nil, err
	}
	s := &studier{e: e, img: Flatten(picture), parts: parts, out: &Study{Areas: map[string]Area{}}, count: map[string]int{}}
	s.asp = float64(s.img.Rect.Dx()) / float64(s.img.Rect.Dy())
	// faces and bodies first: hair keeps off the face it hangs on
	for _, first := range []bool{true, false} {
		for i, p := range parts {
			if (p.Kind == "face" || p.Kind == "animal" || p.Kind == "body" || p.Kind == "flyer") != first {
				continue
			}
			if err := s.part(p); err != nil {
				return nil, fmt.Errorf("parts[%d] (%s): %w", i, p.Kind, err)
			}
		}
	}
	return s.out, s.finish()
}

func (s *studier) note(format string, a ...any) {
	s.out.Notes = append(s.out.Notes, fmt.Sprintf(format, a...))
}

func (s *studier) add(typ string, options map[string]any) {
	if n := most[typ]; n > 0 && s.count[typ] == n {
		s.note("more than %d %s: the rest stays still", n, typ)
	}
	s.count[typ]++
	if n := most[typ]; n > 0 && s.count[typ] > n {
		return
	}
	options["type"] = typ
	s.out.Effects = append(s.out.Effects, options)
}

func pt(p []float64) Point { return Point{p[0], p[1]} }

func pts(list ...[]float64) []Point {
	out := make([]Point, len(list))
	for i, p := range list {
		out[i] = pt(p)
	}
	return out
}

func (s *studier) part(p Part) error {
	at := pt(p.At)
	switch p.Kind {
	case "face":
		return s.face(p, at)
	case "eye":
		if s.eye(p, at) {
			s.animals = s.animals || len(s.faces) == 0
		}
	case "animal", "body":
		m, err := s.outline(p, "the "+p.Kind)
		if err != nil {
			return err
		}
		bb, ok := bounds(m, 0.5)
		if !ok {
			return fmt.Errorf("nothing found at %v", p.At)
		}
		s.masks = append(s.masks, m)
		half := p.Size / 2
		if half == 0 {
			half = 0.2 * (bb[2] - bb[0])
		}
		amount, usual := 0.7, 15.0
		if p.Kind == "body" {
			amount, usual = 0.5, 12
		}
		s.body(m, at, half, min(1.3*half*s.asp, 0.4*(bb[3]-bb[1])), amount, p.Rate, usual)
		if p.Kind == "animal" && p.Style != "lying" {
			// the weight goes from foot to foot
			s.add("turn", map[string]any{"style": "idle", "area": everywhere(), "pivot": points(Point{(bb[0] + bb[2]) / 2, bb[3]}), "angle": 0.45, "period": 8.5, "feather": 0.001})
		}
	case "head":
		if p.Style == "still" {
			return nil
		}
		pivot := Point{at[0], at[1] + 0.55*p.Size*s.asp}
		if b, ok := s.bodyOf(at, p.Size*s.asp); ok {
			// a horse's neck is above its nose, a cat's beside its cheek
			d := s.toward(at, b)
			pivot = Point{at[0] + 0.55*p.Size*d[0], at[1] + 0.55*p.Size*s.asp*d[1]}
		}
		if p.Tip != nil {
			pivot = pt(p.Tip)
		}
		angle := map[string]float64{"": 1.6, "idle": 1.6, "look": 3.2, "nod": 1.6}[p.Style]
		m := s.maskAt(at)
		if m == nil {
			s.head(ellipse(at, 0.62*p.Size, 0.66*p.Size*s.asp), pivot, p.Style, angle, p.Size)
			break
		}
		n := neck{size: p.Size * s.asp, down: s.toward(at, pivot), animal: true}
		n.joint = s.length(at, pivot)/n.size - 0.45
		n.chin = Point{at[0]*s.asp + 0.45*n.size*n.down[0], at[1] + 0.45*n.size*n.down[1]}
		s.turnHead(m, n, pivot, p.Style, angle)
	case "ear":
		n := s.length(at, pt(p.Tip))
		s.add("turn", map[string]any{"style": "flick", "area": s.capsule(at, pt(p.Tip), 0.42*n, 0.42*n, 0.15), "pivot": points(at), "angle": 10.0, "feather": feather(0.09 * n / s.asp)})
	case "tail":
		n := s.length(at, pt(p.Tip))
		s.add("turn", map[string]any{"style": "tail", "area": s.capsule(at, pt(p.Tip), 0.12*n, 0.3*n, 0.1), "pivot": points(at), "angle": 5.0, "feather": feather(0.1 * n / s.asp)})
	case "limb":
		n := s.length(at, pt(p.Tip))
		s.add("turn", map[string]any{"style": "idle", "area": s.capsule(at, pt(p.Tip), 0.3*n, 0.45*n, 0.12), "pivot": points(at), "angle": 3.5, "period": 4 + 0.3*float64(s.count["turn"]), "feather": feather(0.12 * n / s.asp)})
	case "hair", "cloth":
		s.strand(p, at, pt(p.Tip))
	case "wing":
		return s.wing(p, at, pt(p.Tip))
	case "nose":
		s.nose = append(s.nose, polygon(ellipse(at, 0.5*p.Size, 0.42*p.Size*s.asp)))
	case "jaw":
		s.jaw = append(s.jaw, polygon(ellipse(at, 0.5*p.Size, 0.36*p.Size*s.asp)))
	case "flyer":
		before := s.count["cut"]
		m, err := s.outline(p, "the flyer")
		if err != nil {
			return err
		}
		if s.count["cut"] > before {
			// the engine finds the cut-out by a point on it
			s.add("glide", map[string]any{"at": points(m.inside(at))})
		}
	case "thing":
		_, err := s.outline(p, "")
		return err
	}
	return nil
}

// outline traces a thing, stores its area under its name and, with cut,
// cuts it out of the picture so it can move over what is behind it.
func (s *studier) outline(p Part, cut string) (*Mask, error) {
	m, q, err := s.e.Thing(s.img, pts(append([][]float64{p.At}, p.Also...)...), pts(p.Not...), nil)
	if err != nil {
		return nil, err
	}
	name := p.Name
	if name == "" {
		name = p.Kind
	}
	if q < 0.75 {
		s.note("%s: the outline is unsure (%.2f); check the map, and add points with also and not", name, q)
	}
	if p.Name != "" {
		if lines := Outlines(m, 6); len(lines) > 0 {
			s.out.Areas[p.Name] = Area{Area: lines, Holes: Holes(m, 6), Quality: math.Round(q*100) / 100, Cover: math.Round(m.Cover()*1000) / 1000}
		}
	}
	switch {
	case cut == "":
	case p.Kind == "flyer" && m.Cover() > maxFlyer:
		s.note("%s does not fly: its outline covers %.0f%% of the picture, so it took the surroundings. Put at in the middle of it, more points on it in also and points beside it in not", name, 100*m.Cover())
	default:
		s.cut(m, name, q)
	}
	return m, nil
}

func (s *studier) cut(m *Mask, name string, quality float64) {
	switch {
	case quality < 0.6:
		s.note("%s is not cut out: its outline is too unsure, so it moves together with its surroundings", name)
	case m.Cover() > 0.7:
		s.note("%s is not cut out: it fills the picture", name)
	case len(s.out.Cutouts) == maxCutouts:
		s.note("%s is not cut out: %d things already are", name, maxCutouts)
	default:
		s.out.Cutouts = append(s.out.Cutouts, m)
		s.out.CutLines = append(s.out.CutLines, Outlines(m, 4))
		s.count["cut"]++
	}
}

func (s *studier) face(p Part, at Point) error {
	f, err := s.e.Face(s.img, at, p.Size)
	known := err == nil
	if errors.Is(err, errNoFace) {
		s.note("the face at [%.2f, %.2f] is not drawn in a way whose eyes can be found, so it breathes and moves its head but does not blink; eyes that can close can be named one by one as kind eye", at[0], at[1])
		f, err = plainFace(at, p.Size, s.asp), nil
	}
	if err != nil {
		return err
	}
	var ft *Features
	if known {
		if ft, err = s.e.Features(s.img, f); err != nil {
			return err
		}
	}
	n := neck{chin: Point{f.Chin[0] * s.asp, f.Chin[1]}, down: s.toward(f.Brow, f.Chin)}
	// seen from the side a face is narrow
	n.size = max(f.Width*s.asp, 1.05*s.length(f.Brow, f.Chin))
	on := s.person
	if s.person == nil {
		if s.person, err = s.e.Character(s.img); err != nil {
			return err
		}
		if s.person.At(f.Nose[0], f.Nose[1]) < 0.5 {
			// not what the character model knows: outline it from points
			m, q, err := s.e.Thing(s.img, append([]Point{f.Nose, {f.Chin[0], min(0.98, f.Chin[1]+1.2*f.Width*s.asp)}}, pts(p.Also...)...), pts(p.Not...), nil)
			if err != nil {
				return err
			}
			s.person = m
			s.masks = append(s.masks, m)
			s.cut(m, "the person", q)
		} else {
			if s.person, err = s.alone(s.person, f, ft, n); err != nil {
				return err
			}
			s.masks = append(s.masks, s.person)
			s.cut(s.person, "the person", 1)
		}
		on = s.person
	} else if s.person.At(f.Nose[0], f.Nose[1]) < 0.5 {
		// the character model took the others only
		m, q, err := s.e.Thing(s.img, []Point{f.Nose, {f.Mouth[0], (f.Mouth[1] + f.Chin[1]) / 2}, {f.Chin[0], min(0.98, f.Chin[1]+0.9*f.Width*s.asp)}}, nil, nil)
		if err != nil {
			return err
		}
		if on = nil; q > 0.6 && m.At(f.Nose[0], f.Nose[1]) > 0.5 {
			on = m
			s.others = append(s.others, m)
			s.masks = append(s.masks, m)
			s.cut(m, "another person", q)
		}
	}
	s.faces = append(s.faces, f)
	s.heads = append(s.heads, ft)
	if ft != nil {
		if err := s.nameParts(f, ft); err != nil {
			return err
		}
	}
	if known {
		if err := s.blinks(p, f, ft); err != nil {
			return err
		}
	}
	is, all := s.hairOf(ft, on)
	s.hairs = append(s.hairs, hair{on, is, all, ft})
	n.hair = is
	if on == nil {
		s.note("the body of the person at [%.2f, %.2f] cannot be told from what is around it, so only the eyes move", f.Nose[0], f.Nose[1])
		return nil
	}
	s.people = append(s.people, n)
	if s.rate == 0 {
		s.rate = p.Rate
	}
	if p.Style == "still" {
		return nil
	}
	pivot := Point{(n.chin[0] + 0.35*n.size*n.down[0]) / s.asp, n.chin[1] + 0.35*n.size*n.down[1]}
	s.turnHead(on, n, pivot, p.Style, map[string]float64{"": 0.9, "idle": 0.9, "look": 1.6, "nod": 1.3}[p.Style])
	return nil
}

// hair is the hair of one head.
type hair struct {
	on    *Mask              // the person it grows on
	is    func(p Point) bool // hair or hat; nil if the head has no map
	known bool               // whether all of it was outlined, down to the tips
	ft    *Features
}

// hairOf tells where the hair and hat of a head are, and whether all of it
// was outlined.
func (s *studier) hairOf(ft *Features, on *Mask) (is func(p Point) bool, known bool) {
	if ft == nil {
		return nil, false
	}
	all, sure := followHair(s.img, on, ft, nil)
	return func(p Point) bool {
		return ft.At(partHat, p) > 0.4 || all != nil && all.At(p[0], p[1]) > 0.5
	}, sure
}

// maskAt is the character that a point lies on.
func (s *studier) maskAt(p Point) *Mask {
	for _, m := range s.masks {
		if m.At(p[0], p[1]) > 0.5 {
			return m
		}
	}
	return nil
}

// bodyOf finds the middle of the animal a head belongs to.
func (s *studier) bodyOf(at Point, size float64) (Point, bool) {
	best, ok := Point{}, false
	on := s.maskAt(at)
	for _, p := range s.parts {
		if p.Kind != "animal" || on == nil || s.maskAt(pt(p.At)) != on {
			continue
		}
		if d := s.length(at, pt(p.At)); d > 0.6*size && (!ok || d < s.length(at, best)) {
			best, ok = pt(p.At), true
		}
	}
	return best, ok
}

// alone takes a parasol, a table or a boat off a person: the character model
// likes to keep what they touch. Hair stays, however far it flies; without a
// map of the head nothing can be told, and the mask stays as it is.
func (s *studier) alone(m *Mask, f *Face, ft *Features, n neck) (*Mask, error) {
	living := 0
	for _, p := range s.parts {
		if p.Kind == "face" || p.Kind == "animal" || p.Kind == "body" {
			living++
		}
	}
	const roomy = 20 // heads squared; a dancer with flying hair has 15
	if m.Cover()*s.asp < roomy*n.size*n.size*float64(living) {
		return m, nil
	}
	hair, sure := followHair(s.img, m, ft, nil)
	if !sure {
		return m, nil
	}
	chest := Point{f.Chin[0], min(0.98, f.Chin[1]+0.9*n.size)}
	body, q, err := s.e.Thing(s.img, []Point{f.Nose, chest}, nil, nil)
	if err != nil || q < 0.75 || body.At(f.Nose[0], f.Nose[1]) < 0.5 || body.Cover()*s.asp < 1.2*n.size*n.size {
		return m, err
	}
	out := &Mask{W: m.W, H: m.H, A: make([]float32, len(m.A))}
	for i := range out.A {
		p := Point{(float64(i%m.W) + 0.5) / float64(m.W), (float64(i/m.W) + 0.5) / float64(m.H)}
		out.A[i] = min(m.A[i], max(body.At(p[0], p[1]), hair.At(p[0], p[1]), ft.At(partHat, p)))
	}
	return out, nil
}

// both is what lies on either of two masks.
func both(a, b *Mask) *Mask {
	out := &Mask{W: a.W, H: a.H, A: append([]float32(nil), a.A...)}
	for i := range out.A {
		out.A[i] = max(out.A[i], b.At((float64(i%a.W)+0.5)/float64(a.W), (float64(i/a.W)+0.5)/float64(a.H)))
	}
	return out
}

func (s *studier) isCut(m *Mask) bool {
	for _, c := range s.out.Cutouts {
		if c == m {
			return true
		}
	}
	return false
}

// toward is the direction from a to b in true lengths.
func (s *studier) toward(a, b Point) Point {
	n := max(s.length(a, b), 1e-6)
	return Point{(b[0] - a[0]) * s.asp / n, (b[1] - a[1]) / n}
}

// keep adds a weight map and returns its number.
func (s *studier) keep(a, b *Mask) int {
	s.out.Maps = append(s.out.Maps, weights(a, b))
	return len(s.out.Maps)
}

// turnHead turns a head with everything on it round its neck.
func (s *studier) turnHead(on *Mask, n neck, pivot Point, style string, angle float64) {
	at := len(s.necks)
	s.necks = append(s.necks, n)
	s.head(ellipse(pivot, 0.1, 0.1), pivot, style, angle, 0.1)
	if s.count["turn"] > most["turn"] {
		return
	}
	turn := s.out.Effects[len(s.out.Effects)-1]
	s.rigs = append(s.rigs, func() {
		for i, o := range s.necks {
			if i != at {
				n.others = append(n.others, o)
			}
		}
		r := newRig(on, s.asp, s.isCut(on))
		m := r.head(n)
		if v := r.strain(m, r.true(pivot)) * angle * math.Pi / 180; v > maxStrain {
			turn["angle"] = math.Round(max(0.2, angle*maxStrain/v)*100) / 100
		}
		if line := Outlines(m, 1); len(line) > 0 {
			turn["area"] = polygon(line[0])
		}
		turn["map"] = s.keep(m, nil)
	})
}

// breath lifts the shoulders and heads of all people.
func (s *studier) breath() map[string]any {
	if len(s.people) == 0 {
		return nil
	}
	var up []neck
	for _, n := range s.people {
		// a head bends more than the body it sits on
		if n.down[1] > 0.64 {
			n.down = Point{0, 1}
		}
		up = append(up, n)
	}
	on, cut := s.person, s.isCut(s.person)
	for _, m := range s.others {
		on, cut = both(on, m), cut && s.isCut(m)
	}
	r := newRig(on, s.asp, cut)
	a, b, lift := r.lift(up)
	return map[string]any{"map": s.keep(a, b), "lift": round(lift)}
}

// blinks closes the eyes of a face that can be seen well enough.
func (s *studier) blinks(p Part, f *Face, ft *Features) error {
	if done, err := s.shuts(p, f, ft); done || err != nil {
		return err
	}
	type side struct {
		n    int // 0 the left eye, 1 the right one
		ring []Point
	}
	var sides []side // the eyes that close
	failed := false
	for i := range f.Eyes {
		if why := s.stays(p, f, ft, i); why != "" {
			s.note("%s", why)
			continue
		}
		eye, err := f.Eye(s.e, s.img, ft, i)
		switch {
		case !s.open(eye, err, f.Eyes[i], eyeNames[i], len(sides)):
			failed = failed || eye == nil || !eye.Closed
		case !s.free(eye, eyeNames[i], f.Keep(s.img, ft, i), f.skinned(s.img)):
			failed = true
		default:
			sides = append(sides, side{i, eye.Outline})
		}
	}
	if failed {
		if len(sides) > 0 {
			// one eye closing beside one that stays wide open is a wink, every time
			s.note("the other eye of this face stays open too, or it would wink all the time")
		}
		return nil
	}
	var hair func(p Point) float32
	if ft != nil {
		hair = func(p Point) float32 { return ft.At(append(partHair[:1:1], partHat...), p) }
	}
	var eyes []*inked
	for _, v := range sides {
		eyes = append(eyes, s.e.inked(s.img, v.ring, s.tilt(f), v.n == 1, f.Keep(s.img, ft, v.n), hair))
	}
	s.draws(eyes)
	return nil
}

// tilt is the angle of a face in the picture.
func (s *studier) tilt(f *Face) float64 {
	return math.Atan2(f.Eyes[1][1]-f.Eyes[0][1], (f.Eyes[1][0]-f.Eyes[0][0])*s.asp)
}

// draws adds the drawn blinks of the eyes of one face.
func (s *studier) draws(eyes []*inked) {
	runs := 0
	for _, d := range eyes {
		runs += d.runs
	}
	for _, d := range eyes {
		s.closes(d.lid(runs >= 2*len(eyes), float64(s.img.Rect.Dx()), float64(s.img.Rect.Dy())))
	}
}

var eyeNames = [2]string{"the left eye", "the right eye"}

// stays tells why an eye of a face does not blink, or "" if it may.
func (s *studier) stays(p Part, f *Face, ft *Features, i int) string {
	name := eyeNames[i]
	if f.EyeHalf[i] < 0.3*f.EyeHalf[1-i] {
		return "one eye is hidden or seen from the side, so it does not blink"
	}
	if f.leftOut(i, p.Not) {
		return name + " does not blink, as asked"
	}
	if f.Shut(s.img, i) {
		return name + " is closed, so it does not blink"
	}
	if f.Unclear(ft, i) {
		return name + " cannot be made out (closed, or partly covered), so it does not blink; if it is open, point at it as kind eye"
	}
	if by := f.Covered(ft, i); by != "" {
		return name + " is behind " + by + ", so it does not blink; if it can be seen clearly, point at it as kind eye"
	}
	return ""
}

func (s *studier) head(area []Point, pivot Point, style string, angle, width float64) {
	period := 6.0
	if style == "" {
		style = "idle"
	} else if style == "nod" {
		period = 1.7
	}
	s.add("turn", map[string]any{"style": style, "area": polygon(area), "pivot": points(pivot), "angle": angle, "period": period, "feather": feather(0.22 * width)})
}

// eye closes an eye that was pointed at.
func (s *studier) eye(p Part, at Point) bool {
	eye, err := s.e.eye(s.img, at, p.Size/2, hint{at: pts(p.Also...), not: pts(p.Not...)})
	if !s.open(eye, err, at, "the eye", 0) {
		return false
	}
	for _, f := range s.faces {
		if s.length(at, f.Nose) < 0.6*f.Width*s.asp { // on the face of a person, not beside it
			if !s.free(eye, "the eye", nil, nil) {
				return false
			}
			right := s.length(at, f.Eyes[1]) < s.length(at, f.Eyes[0])
			s.draws([]*inked{s.e.inked(s.img, eye.Outline, s.tilt(f), right, nil, nil)})
			return true
		}
	}
	lid, err := s.e.Lid(s.img, eye.Outline)
	if err != nil {
		s.note("the eye does not blink: %v", err)
		return false
	}
	s.closes(lid)
	return true
}

// nameParts lets effects use the parts of a face by name: "hair", "lips",
// of a second face "hair 2".
func (s *studier) nameParts(f *Face, ft *Features) error {
	areas := ft.Areas()
	hair, ok, err := s.e.Hair(s.img, f, ft)
	if err != nil {
		return err
	}
	if ok {
		areas["hair"] = hair
	} else {
		s.note("the hair could not be outlined for sure; to use it as an area, point at it as kind thing with the name hair")
	}
	s.out.Faces = append(s.out.Faces, ft.box())
	for name, a := range areas {
		if len(s.faces) > 1 {
			name = fmt.Sprintf("%s %d", name, len(s.faces))
		}
		if _, taken := s.out.Areas[name]; !taken {
			s.out.Areas[name] = a
		}
	}
	return nil
}

// open tells whether an eye was found, is open and clear enough to close, or
// says why not. more counts eyes that will close but were not added yet.
func (s *studier) open(eye *Eye, err error, c Point, name string, more int) bool {
	switch {
	case err != nil:
		s.note("%s does not blink: %v", name, err)
	case eye.Closed:
		s.note("%s is closed or nearly so, so it does not blink", name)
	case eye.Quality < 0.6:
		s.note("%s does not blink: no clear outline at [%.3f, %.3f]. If it is open, point at it as kind eye", name, c[0], c[1])
	case len(s.eyes)+more == maxEyes:
		s.note("only %d eyes blink", maxEyes)
	default:
		return true
	}
	return false
}

// free tells whether nothing hangs before the eye of a person, or says so.
func (s *studier) free(eye *Eye, name string, keep func(p Point) bool, skinned func(c [3]float64) bool) bool {
	err := closable(s.img, eye.Outline, eye.Sure, keep, skinned)
	if err != nil {
		s.note("%s does not blink: %v", name, err)
	}
	return err == nil
}

// closes adds an eye with its lid.
func (s *studier) closes(l *Lid) {
	s.out.Lids = append(s.out.Lids, l)
	s.out.LidFacts = append(s.out.LidFacts, LidFact{l.Box, l.Lash, l.Thick, len(l.Steps) == 0, len(l.Steps)})
	s.eyes = append(s.eyes, polygon(l.Outline))
	s.out.Eyes = append(s.out.Eyes, l.Outline)
	x0, y0, x1, y1 := span(l.Outline)
	w := x1 - x0
	s.out.Closeups = append(s.out.Closeups, Box{max(0, x0-0.6*w), max(0, (y0+y1)/2-0.8*w*s.asp), min(1, x1+0.6*w), min(1, (y0+y1)/2+0.8*w*s.asp)})
}

// shuts lets a model close the eyes of a face, if it can do faces like this
// one. Hair before an eye does not matter to it.
func (s *studier) shuts(p Part, f *Face, ft *Features) (bool, error) {
	if len(s.eyes)+2 > maxEyes {
		return false, nil
	}
	var lines [][]Point
	for i := range f.Eyes {
		if s.stays(p, f, ft, i) != "" {
			return false, nil
		}
		eye, err := f.Eye(s.e, s.img, ft, i)
		if err != nil || eye.Closed || eye.Quality < 0.6 {
			return false, nil
		}
		lines = append(lines, eye.Outline)
	}
	lids, err := s.e.Shut(s.img, f, lines)
	if err != nil {
		if errors.Is(err, errDrawn) {
			err = nil
		}
		return false, err
	}
	for _, l := range lids {
		s.closes(l)
	}
	return true, nil
}

// body adds a chest or flank that swells with every breath.
func (s *studier) body(m *Mask, at Point, rx, ry, amount, rate, usual float64) {
	if len(s.bodies) == 4 {
		s.note("only four bodies breathe")
		return
	}
	line := s.shape(func(x, y float64) bool {
		return math.Pow((x-at[0])/rx, 2)+math.Pow((y-at[1])/ry, 2) < 1 && m.At(x, y) > 0.5
	})
	if line == nil {
		line = ellipse(at, rx, ry)
	}
	s.bodies = append(s.bodies, polygon(line))
	s.swell = max(s.swell, amount)
	if rate == 0 {
		rate = usual
	}
	if s.rate == 0 {
		s.rate = rate
	}
}

// strand is a lock or a cloth: the longer it is, the wider and slower it
// swings. What it lies on stays still.
func (s *studier) strand(p Part, root, tip Point) {
	n := s.length(root, tip)
	wide := p.Size * s.asp / 2
	if wide == 0 {
		wide = 0.24 * n
	}
	// room widens the strip for a strand whose outline is known: locks and
	// ribbons do not run straight
	room := 1.0
	where := func(x, y float64) bool {
		if !s.near(x, y, root, tip, 0.65*wide*room, wide*room, 0.08*room) {
			return false
		}
		for _, f := range s.faces {
			// hair may lie over the face, but the face must not bend with it
			mid := Point{(f.Left[0] + f.Right[0]) / 2, (f.Brow[1] + f.Chin[1]) / 2}
			if math.Pow((x-mid[0])/(0.46*f.Width), 2)+math.Pow((y-mid[1])/(0.6*(f.Chin[1]-f.Brow[1])), 2) < 1 {
				return false
			}
		}
		for i, h := range s.heads {
			if h.Rigid(Point{x, y}, 0.03*s.faces[i].Width) {
				return false
			}
		}
		return true
	}
	line := s.shape(where)
	if line == nil {
		s.note("the %s at [%.2f, %.2f] lies on a face, so it stays still", p.Kind, root[0], root[1])
		return
	}
	wind := map[string]float64{"": 1, "breeze": 1, "calm": 0.55, "wind": 1.6}[p.Style]
	size, period := min(max(0.057*n, 0.005), 0.024)*wind, 2.6+0.9*n
	if p.Kind == "cloth" {
		period *= 1.12
	}
	period *= 1 + 0.07*float64(s.count["strands"]%3-1) // never in step
	s.add("strands", map[string]any{"area": polygon(line), "line": points(root, tip), "size": round(min(size, 0.08)), "period": math.Round(period*100) / 100, "feather": feather(0.3 * wide / s.asp)})
	if s.count["strands"] > most["strands"] {
		return
	}
	lock := s.out.Effects[len(s.out.Effects)-1]
	is := s.lock(p, root, tip, where)
	switch {
	case is != nil:
		room = 2
	case p.Kind == "hair" && len(s.people) > 0:
		// what is not clearly hair could be a shoulder
		s.note("the hair at [%.2f, %.2f] cannot be told from what it lies on, so it stays still; give more points on this lock in also, and points beside it in not", root[0], root[1])
		s.drop()
		return
	default:
		is = func(Point) bool { return true }
	}
	mid := Point{(root[0] + tip[0]) / 2, (root[1] + tip[1]) / 2}
	s.rigs = append(s.rigs, func() {
		on := s.maskAt(mid)
		if on == nil {
			on = s.maskAt(root)
		}
		if on == nil {
			on = &Mask{W: 1, H: 1, A: []float32{0}}
		}
		m, free := newRig(on, s.asp, s.isCut(on)).strand(func(q Point) bool { return where(q[0], q[1]) && is(q) }, min(size, 0.08))
		if free < 0.12 {
			s.note("the %s at [%.2f, %.2f] lies on the body all along, so it stays still", p.Kind, root[0], root[1])
			lock["type"] = "" // finish leaves it out
			return
		}
		lock["map"] = s.keep(m, nil)
	})
}

// drop takes the last effect back.
func (s *studier) drop() {
	last := len(s.out.Effects) - 1
	s.count[s.out.Effects[last]["type"].(string)]--
	s.out.Effects = s.out.Effects[:last]
}

// lock tells what in the strip where a strand was pointed at is the strand
// itself, nil if neither the head's map nor the outline finder knows.
func (s *studier) lock(p Part, root, tip Point, where func(x, y float64) bool) func(q Point) bool {
	along := func(t float64) Point { return Point{root[0] + t*(tip[0]-root[0]), root[1] + t*(tip[1]-root[1])} }
	share := func(is func(q Point) bool) float64 {
		all, n := 0.0, 0.0
		for y := 0.0; y < 1; y += 0.01 {
			for x := 0.0; x < 1; x += 0.01 {
				if where(x, y) && (s.maskAt(Point{x, y}) != nil || len(s.masks) == 0) {
					if all++; is(Point{x, y}) {
						n++
					}
				}
			}
		}
		return n / max(all, 1)
	}
	if p.Kind == "hair" {
		for _, h := range s.hairs {
			if h.is == nil {
				continue
			}
			if v := share(h.is); v > 0.3 || h.known && v > 0.02 {
				return h.is
			}
		}
	}
	var on []Point
	for _, t := range []float64{0.3, 0.6} {
		if q := along(t); q[0] > 0 && q[0] < 1 && q[1] > 0 && q[1] < 1 {
			on = append(on, q)
		}
	}
	if len(on) > 0 && s.e != nil {
		m, q, err := s.e.Thing(s.img, append(on, pts(p.Also...)...), pts(p.Not...), nil)
		if err == nil && q > 0.6 {
			is := func(q Point) bool {
				if m.At(q[0], q[1]) < 0.5 {
					return false
				}
				for _, h := range s.hairs {
					// where a head's map sees skin, clothes or an ear, that holds
					if p.Kind == "hair" && h.ft.At(notHair, q) > 0.5 {
						return false
					}
				}
				return true
			}
			// all of the strip is the body, not something on it
			if v := share(is); v > 0.25 && v < 0.9 {
				return is
			}
		}
	}
	if p.Kind == "hair" {
		// neither knows this hair: the lock that was pointed at shows what
		// it looks like
		wide := max(p.Size*s.asp/2, 0.1*s.length(root, tip))
		core := func(q Point) bool { return s.near(q[0], q[1], root, tip, 0.35*wide, 0.35*wide, -0.1) }
		for _, h := range s.hairs {
			all, sure := followHair(s.img, h.on, h.ft, core)
			if !sure {
				continue
			}
			is := func(q Point) bool { return all.At(q[0], q[1]) > 0.5 }
			// if nearly all of the strip looks alike, it says nothing
			if v := share(is); v > 0.1 && v < 0.95 {
				return is
			}
		}
	}
	return nil
}

func (s *studier) wing(p Part, root, tip Point) error {
	n := s.length(root, tip)
	mid := Point{(root[0] + tip[0]) / 2, (root[1] + tip[1]) / 2}
	m, q, err := s.e.Thing(s.img, append([]Point{mid}, pts(p.Also...)...), pts(p.Not...), nil)
	if err != nil {
		return err
	}
	line := s.shape(func(x, y float64) bool {
		return s.near(x, y, root, tip, 0.35*n, 0.75*n, 0.25) && (q < 0.6 || m.At(x, y) > 0.3)
	})
	if line == nil {
		return fmt.Errorf("nothing found at %v", mid)
	}
	size := map[bool]float64{true: 1.9, false: 0.9}[n > 0.2] // seconds: a large wing beats slowly
	s.add("wings", map[string]any{"area": polygon(line), "line": points(root, tip), "size": 0.8, "period": size})
	return nil
}

func (s *studier) finish() error {
	st := s.out
	// An ear or a tail before another cut-out swings far: on that one it would
	// stay behind as a double. Everything else moves by a few pixels, where
	// the double is what closes the gap.
	for i, back := range st.Cutouts {
		for _, front := range st.Cutouts[i+1:] {
			back = back.without(front, s.swings)
		}
		st.Cutouts[i] = back
	}
	// what lies behind everything that is cut out
	all := &Mask{W: 1280, H: max(1, int(math.Round(1280/s.asp)))}
	all.A = make([]float32, all.W*all.H)
	for y := 0; y < all.H; y++ {
		for x := 0; x < all.W; x++ {
			for _, m := range st.Cutouts {
				all.A[y*all.W+x] = max(all.A[y*all.W+x], m.At((float64(x)+0.5)/float64(all.W), (float64(y)+0.5)/float64(all.H)))
			}
		}
	}
	if all.Cover() > 0.75 {
		s.note("nothing is cut out: together the things fill the picture")
		st.Cutouts = nil
	}
	var living []map[string]any
	if b := s.breath(); len(s.bodies) > 0 || b != nil {
		if b == nil {
			b = map[string]any{}
		}
		rate := s.rate
		if rate == 0 {
			rate = 13
		}
		b["type"], b["area"], b["rate"], b["amount"], b["feather"] = "breathe", s.bodies, rate, s.swell, 0.05
		if len(s.people) > 0 {
			b["amount"] = 1.0
		}
		if s.bodies == nil {
			b["area"] = []any{}
		}
		living = append(living, b)
	}
	for _, work := range s.rigs {
		work()
	}
	kept := st.Effects[:0]
	for _, e := range st.Effects {
		if e["type"] != "" {
			kept = append(kept, e)
		}
	}
	st.Effects = kept
	if len(s.eyes) > 0 {
		style := "person"
		if s.animals {
			style = "animal"
		}
		living = append(living, map[string]any{"type": "blink", "eyes": s.eyes, "style": style})
	}
	if len(s.nose)+len(s.jaw) > 0 {
		m := map[string]any{"type": "muzzle", "amount": 1.5}
		if len(s.nose) > 0 {
			m["nose"] = s.nose
		}
		if len(s.jaw) > 0 {
			m["jaw"] = s.jaw
		}
		living = append(living, m)
	}
	st.Effects = append(living, st.Effects...)
	if len(st.Cutouts) == 0 {
		return nil
	}
	plate, err := s.e.Fill(s.img, all)
	st.Plate = plate
	hard := append([]*Mask(nil), st.Cutouts...)
	for i, m := range hard {
		if !s.flies(m) {
			st.Cutouts[i] = m.furry(slices.Concat(hard[:i], hard[i+1:]))
		}
	}
	return err
}

// flies reports whether a cut-out leaves its place.
func (s *studier) flies(m *Mask) bool {
	for _, p := range s.parts {
		if p.Kind == "flyer" && m.At(p.At[0], p.At[1]) > 0.5 {
			return true
		}
	}
	return false
}

// furry lets a cut-out take a soft strip of what surrounds it along. No
// outline follows single hairs, and Fill clears a strip around it, so fur
// and loose hair ended as if cut with scissors. A living thing moves by a
// few pixels, which the strip hides. Where one of the others lies next to
// it, the outline stays: that one brings its own pixels.
func (m *Mask) furry(others []*Mask) *Mask {
	w := 1280
	soft := m.resized(w, max(1, w*m.H/m.W))
	if soft == m {
		soft = &Mask{W: m.W, H: m.H, A: slices.Clone(m.A)}
	}
	soft.grow(fringe * w / fillSide)
	soft.blur(fringe * w / fillSide / 4)
	soft.blur(fringe * w / fillSide / 4)
	out := &Mask{W: m.W, H: m.H, A: slices.Clone(m.A)}
	if out.W < w {
		out = m.resized(w, soft.H)
	}
	for i, v := range out.A {
		x, y := (float64(i%out.W)+0.5)/float64(out.W), (float64(i/out.W)+0.5)/float64(out.H)
		a := soft.At(x, y)
		for _, o := range others {
			a = min(a, 1-o.At(x, y))
		}
		out.A[i] = max(v, a)
	}
	return out
}

// ---- shapes, in fractions of the picture

// length is a distance in fractions of the picture's height.
func (s *studier) length(a, b Point) float64 { return math.Hypot((b[0]-a[0])*s.asp, b[1]-a[1]) }

// near reports whether a point lies within a tapered capsule from root to
// tip; the widths are half widths in fractions of the height.
func (s *studier) near(x, y float64, root, tip Point, w0, w1, beyond float64) bool {
	dx, dy := (tip[0]-root[0])*s.asp, tip[1]-root[1]
	px, py := (x-root[0])*s.asp, y-root[1]
	n := dx*dx + dy*dy
	t := (px*dx + py*dy) / n
	c := min(max(t, 0), 1+beyond)
	return math.Hypot(px-c*dx, py-c*dy) < w0+(w1-w0)*min(c, 1)
}

func (s *studier) capsule(root, tip Point, w0, w1, beyond float64) []any {
	line := s.shape(func(x, y float64) bool { return s.near(x, y, root, tip, w0, w1, beyond) })
	if line == nil {
		line = ellipse(Point{(root[0] + tip[0]) / 2, (root[1] + tip[1]) / 2}, w1/s.asp, w1)
	}
	return polygon(line)
}

// shape traces the largest part of everything for which in is true. It
// looks a little beyond the picture, so a shape at the edge keeps its soft
// edge outside.
func (s *studier) shape(in func(x, y float64) bool) []Point {
	const over = 0.1
	m := &Mask{W: 768, H: max(8, int(768/s.asp))}
	m.A = make([]float32, m.W*m.H)
	k := 1 + 2*over
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			if in((float64(x)+0.5)/float64(m.W)*k-over, (float64(y)+0.5)/float64(m.H)*k-over) {
				m.A[y*m.W+x] = 1
			}
		}
	}
	lines := Outlines(m, 1)
	if len(lines) == 0 {
		return nil
	}
	for i, p := range lines[0] {
		lines[0][i] = Point{round(p[0]*k - over), round(p[1]*k - over)}
	}
	return lines[0]
}

// middle is the middle of the mask in the row y, near x.
func (s *studier) middle(m *Mask, y, x, reach float64) (float64, bool) {
	if y > 1 || m == nil {
		return 0, false
	}
	sum, n := 0.0, 0.0
	for i := 0; i <= 60; i++ {
		px := x + reach*(float64(i)/30-1)
		if px >= 0 && px <= 1 && m.At(px, y) > 0.5 {
			sum, n = sum+px, n+1
		}
	}
	return sum / max(n, 1), n > 0
}

func ellipse(c Point, rx, ry float64) []Point {
	out := make([]Point, 20)
	for i := range out {
		a := 2 * math.Pi * float64(i) / float64(len(out))
		out[i] = Point{limit(c[0] + rx*math.Cos(a)), limit(c[1] + ry*math.Sin(a))}
	}
	return out
}

// rounded is a rectangle without corners.
func rounded(x0, y0, x1, y1 float64) []Point {
	a, b := 0.2*(x1-x0), 0.2*(y1-y0)
	line := []Point{{x0 + a, y0}, {x1 - a, y0}, {x1, y0 + b}, {x1, y1 - b}, {x1 - a, y1}, {x0 + a, y1}, {x0, y1 - b}, {x0, y0 + b}}
	for i, p := range line {
		line[i] = Point{limit(p[0]), limit(p[1])}
	}
	return line
}

// limit keeps a coordinate where animate_image accepts it.
func limit(v float64) float64 { return round(min(max(v, -0.4), 1.4)) }

func feather(v float64) float64 { return round(min(max(v, 0.004), 0.06)) }

func everywhere() []any {
	return polygon([]Point{{-0.1, -0.1}, {1.1, -0.1}, {1.1, 1.1}, {-0.1, 1.1}})
}

// polygon and points give areas the types decoded JSON has.
func polygon(line []Point) []any {
	out := make([]any, len(line))
	for i, p := range line {
		out[i] = []any{p[0], p[1]}
	}
	return out
}

func points(list ...Point) []any { return polygon(list) }

// swings tells whether a place is on an ear, a tail, a limb or a wing.
func (s *studier) swings(p Point) bool {
	for _, q := range s.parts {
		if q.Kind != "ear" && q.Kind != "tail" && q.Kind != "limb" && q.Kind != "wing" {
			continue
		}
		root, tip := pt(q.At), pt(q.Tip)
		if n := s.length(root, tip); s.near(p[0], p[1], root, tip, 0.42*n, 0.42*n, 0.15) {
			return true
		}
	}
	return false
}

// without is the mask less another one where the given places are, if most of
// that one lies on it. It goes on under the soft edge of the other: two half
// covers would let what is behind both shine through.
func (m *Mask) without(front *Mask, where func(p Point) bool) *Mask {
	var on, all float64
	out := &Mask{W: m.W, H: m.H, A: append([]float32(nil), m.A...)}
	for i, v := range m.A {
		p := Point{(float64(i%m.W) + 0.5) / float64(m.W), (float64(i/m.W) + 0.5) / float64(m.H)}
		f := front.At(p[0], p[1])
		on, all = on+float64(min(v, f)), all+float64(f)
		if f > 0.6 && where(p) {
			out.A[i] = min(v, max(0, (0.95-f)/0.35))
		}
	}
	if all == 0 || on < 0.6*all {
		return m
	}
	return out
}
