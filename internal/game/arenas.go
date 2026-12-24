package game

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// Arena is one place to fight in. Everything is measured in cat heights, more or less.
type Arena struct {
	Name    string
	Look    string  // what it is, see looks
	Light   int     // what time of day it is, see Looks in art/arenas.go
	Seed    int     // for small things that only matter to the eye
	Half    float64 // it reaches this far from the middle, both ways
	Top     float64 // nobody jumps higher than this: the ceiling, where there is one
	Void    bool    // there is nothing under the solids: falling costs a heart
	Gravity float64
	Start   V
	Yaw     float64
	Middle  V // a good place to be, somewhere in the middle
	Flap    V // the way to the next place
	Solids  []Solid
	Pads    []Pad
	Spawns  []V
	Zones   []Zone
	Movers  []Mover
	Treat   V // a fish lies there, unless it is zero
}

func box(kind string, x0, y0, z0, x1, y1, z1 float64) Solid {
	return Solid{Kind: kind, Min: V{X: x0, Y: y0, Z: z0}, Max: V{X: x1, Y: y1, Z: z1}}
}
func can(kind string, x, z, r, y0, y1 float64) Solid {
	return Solid{Kind: kind, Min: V{X: x - r, Y: y0, Z: z - r}, Max: V{X: x + r, Y: y1, Z: z + r}, Round: true}
}
func around(kind string, half, high float64) []Solid {
	const t = 2
	return []Solid{
		box(kind, -half-t, 0, -half-t, half+t, high, -half), box(kind, -half-t, 0, half, half+t, high, half+t),
		box(kind, -half-t, 0, -half, -half, high, half), box(kind, half, 0, -half, half+t, high, half),
	}
}
func at(x, y, z float64) V { return V{X: x, Y: y, Z: z} }

// Lights is how many times of day there are for every look.
const Lights = 3

var looks = []string{"garden", "roofs", "moon", "oak", "kitchen", "laundry", "vet", "aquarium", "christmas"}

var names = map[string][2][]string{
	"garden":    {{"Overgrown", "Forgotten", "Neighbour's", "Tangled", "Sleepy", "Muddy", "Secret"}, {"Garden", "Vegetable Patch", "Back Yard", "Allotment"}},
	"roofs":     {{"Crooked", "Windy", "Neon", "Sleepless", "Slippery", "Upper"}, {"Rooftops", "Chimneys", "Skyline", "Gutters"}},
	"moon":      {{"Quiet", "Dusty", "Far", "Hollow", "Cratered", "Silver"}, {"Moon", "Sea of Fluff", "Basin", "Landing Site"}},
	"oak":       {{"Old", "Whispering", "Crackling", "Golden", "Lost", "Squirrelly"}, {"Oak", "Woods", "Clearing", "Acorn Hollow"}},
	"kitchen":   {{"Greasy", "Sizzling", "Spotless", "Midnight", "Sticky", "Crumby"}, {"Kitchen", "Counter", "Hob", "Breakfast Bar"}},
	"laundry":   {{"Damp", "Rumbling", "Soapy", "Steamy", "Lint-Filled", "Spinning"}, {"Laundry Room", "Wash House", "Utility Room", "Drying Room"}},
	"vet":       {{"Dreaded", "Spotless", "Echoing", "Late-Night", "Waiting", "Squeaky"}, {"Vet", "Animal Clinic", "Surgery", "Waiting Room"}},
	"aquarium":  {{"Deep", "Murky", "Glittering", "Drifting", "Sunken", "Bubbling"}, {"Aquarium", "Fish Tank", "Lagoon", "Reef"}},
	"christmas": {{"Merry", "Snowed-In", "Twinkling", "Cosy", "Gingerbread", "Silent"}, {"Living Room", "Christmas Eve", "Toy Room", "Fireside"}},
}

// ceilings leaves out the places that have none. What they look like is in art/rooms.go.
var ceilings = map[string]float64{"vet": 16, "laundry": 31, "aquarium": 31}

// Make thinks up a new place. Whatever comes out was checked: see flaw.
func Make(look string, rnd *rand.Rand) *Arena {
	for {
		m := &maker{Arena: &Arena{Look: look, Light: rnd.IntN(Lights), Seed: rnd.IntN(1 << 20), Gravity: 24, Top: 38}, Rand: rnd}
		if t, ok := ceilings[look]; ok {
			m.Top = t
		}
		n := names[look]
		m.Name = fmt.Sprintf("The %s %s", n[0][rnd.IntN(len(n[0]))], n[1][rnd.IntN(len(n[1]))])
		switch look {
		case "garden":
			m.garden()
		case "roofs":
			m.roofs()
		case "moon":
			m.moon()
		case "kitchen":
			m.kitchen()
		case "laundry":
			m.laundry()
		case "vet":
			m.vet()
		case "aquarium":
			m.aquarium()
		case "christmas":
			m.christmas()
		default:
			m.oak()
		}
		if m.places() && m.flaw() == "" {
			m.finish()
			return m.Arena
		}
	}
}

// Porch is where the title is shown: a garden with a stump in the middle.
func Porch() *Arena {
	return &Arena{Look: "garden", Half: 22, Gravity: 24, Solids: append(around("hedge", 22, 4),
		can("stump", 0, 0, 2.6, 0, 1), box("bed", -14, 0, -13, -7, 0.9, -8), box("bed", -14, 0, -5, -7, 0.9, 0),
		box("shed", 13, 0, -20, 21, 3.4, -13), box("crate", 11, 0, -17, 13, 2.3, -15), box("crate", 11, 0, -15, 13, 1.15, -13),
		box("hedge", 7, 0, -6, 8.6, 1.9, 1), can("pot", -3, -11, 1.3, 0, 1.7), can("pot", 2.5, -14, 1.1, 0, 1.4))}
}

type maker struct {
	*Arena
	*rand.Rand
	keep  []Solid // where nothing may be put, although nothing is there
	lanes []Solid // and where nobody may begin
	late  []late
}

func (m *maker) from(a, b float64) float64 { return a + (b-a)*m.Float64() }

// half rounds to half a square.
func (m *maker) half(a, b float64) float64 { return math.Round(m.from(a, b)*2) / 2 }

const lane = 2.2 // this much room is left between things, so that everybody fits through

// put finds somewhere for a few solids that belong together, given around their own middle, and says whether it did.
func (m *maker) put(group ...Solid) bool {
	return m.putIn(-m.Half, -m.Half, m.Half, m.Half, 0, group...)
}

func (m *maker) putIn(x0, z0, x1, z1, y float64, group ...Solid) bool {
	lo, hi := V{X: math.Inf(1), Z: math.Inf(1)}, V{X: math.Inf(-1), Z: math.Inf(-1)}
	for _, s := range group {
		lo.X, lo.Z = math.Min(lo.X, s.Min.X), math.Min(lo.Z, s.Min.Z)
		hi.X, hi.Z = math.Max(hi.X, s.Max.X), math.Max(hi.Z, s.Max.Z)
	}
	ax, bx, az, bz := x0+lane-lo.X, x1-lane-hi.X, z0+lane-lo.Z, z1-lane-hi.Z
	if ax > bx || az > bz {
		return false
	}
	for range 30 {
		d := V{X: m.from(ax, bx), Y: y, Z: m.from(az, bz)}
		ok := true
		for _, s := range group {
			s.Min, s.Max = s.Min.Add(d), s.Max.Add(d)
			for _, list := range [2][]Solid{m.Solids, m.keep} {
				for _, o := range list {
					ok = ok && (o.Max.Y <= y+0.01 || between(s, o) >= lane)
				}
			}
		}
		if !ok {
			continue
		}
		for _, s := range group {
			s.Min, s.Max = s.Min.Add(d), s.Max.Add(d)
			m.Solids = append(m.Solids, s)
		}
		return true
	}
	return false
}

// between is how much room there is between two solids, seen from above.
func between(s, o Solid) float64 {
	switch {
	case s.Round && o.Round:
		return s.Mid().Sub(o.Mid()).Flat().Len() - s.radius() - o.radius()
	case s.Round:
		gap, _ := o.apart(s.Mid().X, s.Mid().Z, s.radius())
		return gap
	case o.Round:
		gap, _ := s.apart(o.Mid().X, o.Mid().Z, o.radius())
		return gap
	}
	dx, dz := math.Max(s.Min.X-o.Max.X, o.Min.X-s.Max.X), math.Max(s.Min.Z-o.Max.Z, o.Min.Z-s.Max.Z)
	return math.Hypot(math.Max(dx, 0), math.Max(dz, 0))
}

// wall is a hedge or a thicket: straight, round a corner, or round three sides.
func (m *maker) wall(kind string, high float64) []Solid {
	const t = 0.8
	l, w := m.half(3, 5.5), m.half(3, 4.5)
	long := box(kind, -l, 0, -t, l, high, t)
	k := 1.0
	if m.IntN(2) == 0 {
		k = -1
	}
	side := func(x float64) Solid {
		s := box(kind, x-t, 0, t, x+t, high, t+w)
		if k < 0 {
			s.Min.Z, s.Max.Z = -t-w, -t
		}
		return s
	}
	list := []Solid{long}
	switch m.IntN(4) {
	case 0:
		list = append(list, side(l-t))
	case 1:
		list = append(list, side(l-t), side(t-l))
	}
	if m.IntN(2) == 0 { // the other way round
		for i, s := range list {
			list[i].Min, list[i].Max = V{X: s.Min.Z, Y: s.Min.Y, Z: s.Min.X}, V{X: s.Max.Z, Y: s.Max.Y, Z: s.Max.X}
		}
	}
	return list
}

// stairs are round things of different heights that lean against each other.
func (m *maker) stairs(kind string, r, step float64, n int) []Solid {
	list := []Solid{can(kind, 0, 0, r, 0, step*float64(n))}
	way := m.from(0, 2*math.Pi)
	x, z := 0.0, 0.0
	for i := n - 1; i > 0; i-- {
		q := r * m.from(0.7, 0.85)
		d := (r + q) * 0.82
		way += m.from(-0.6, 0.6)
		x, z, r = x+math.Cos(way)*d, z+math.Sin(way)*d, q
		list = append(list, can(kind, x, z, r, 0, step*float64(i)))
	}
	return list
}

func (m *maker) crates(kind string, high float64) []Solid {
	list := []Solid{box(kind, -1, 0, -1, 1, high, 1)}
	if m.IntN(3) > 0 {
		list = append(list, box(kind, -1, 0, 1, 1, high*2, 3))
	}
	if m.IntN(3) == 0 {
		list = append(list, box(kind, 1, 0, 1, 3, high, 3))
	}
	return list
}

func (m *maker) times(a, b int, f func()) {
	for range a + m.IntN(b-a+1) {
		f()
	}
}

func (m *maker) garden() {
	m.Half = float64(24 + m.IntN(6))
	m.Solids = around("hedge", m.Half, 4)
	switch m.IntN(3) { // the biggest things first, while there is room
	case 0:
		m.putIn(-9, -9, 9, 9, 0, m.stairs("stump", 2.8, 1.05, 3)...)
	case 1:
		m.putIn(-9, -9, 9, 9, 0, can("stump", 0, 0, m.from(2.4, 3.2), 0, 1))
	default:
		m.wallsRound("hedge", 1.9, 6)
	}
	if m.IntN(3) > 0 {
		m.put(box("shed", 0, 0, 0, 8, 3.4, 7), box("crate", -2, 0, 3, 0, 2.3, 5), box("crate", -2, 0, 5, 0, 1.15, 7))
	}
	m.times(2, 4, func() {
		m.put(box("bed", -3.5, 0, -2.5, 3.5, 0.9, 2.5))
	})
	m.times(5, 9, func() { m.put(m.wall("hedge", 1.9)...) })
	m.times(2, 3, func() { m.put(m.stairs("stump", m.from(1.6, 2.2), 1, 2)...) })
	m.times(2, 4, func() { m.put(m.crates("crate", 1.15)...) })
	m.times(0, 1, func() { m.put(can("can", 0, 0, 1.5, 0, 2.2)) })
	m.times(0, 1, func() { m.put(box("basket", -2, 0, -1.5, 2, 1.8, 1.5)) })
	m.times(5, 9, func() { m.put(can("pot", 0, 0, m.from(1.1, 1.4), 0, m.from(1.4, 1.8))) })
}

// wallsRound leaves an open square in the middle, with a gap in every side.
func (m *maker) wallsRound(kind string, high, r float64) {
	const t = 0.8
	for _, x := range []float64{-1, 1} {
		for _, z := range []float64{-1, 1} {
			l := m.half(2, r-1.5)
			a, b := box(kind, r-l, 0, r-t, r+t, high, r+t), box(kind, r-t, 0, r-l, r+t, high, r-t)
			for _, s := range []Solid{a, b} {
				x0, x1, z0, z1 := s.Min.X*x, s.Max.X*x, s.Min.Z*z, s.Max.Z*z
				m.Solids = append(m.Solids, box(kind, math.Min(x0, x1), 0, math.Min(z0, z1), math.Max(x0, x1), high, math.Max(z0, z1)))
			}
		}
	}
}

func (m *maker) moon() {
	m.Half, m.Gravity = float64(26+m.IntN(6)), 9.5
	m.Solids = around("cliff", m.Half, 7)
	for i := range 2 + m.IntN(2) {
		r := m.from(4.2, 5.6) - float64(i)
		m.put(can("mesa", 0, 0, r, 0, 1.2), can("mesa", 0, 0, r*m.from(0.5, 0.62), 1.2, 2.4))
	}
	if m.IntN(3) > 0 {
		m.put(box("lander", -3, 0, -3, 3, 3, 3), box("crate", -5, 0, -1, -3, 1.4, 1))
	}
	m.times(1, 3, func() { r := m.from(2.8, 3.6); m.put(can("dome", 0, 0, r, 0, r)) })
	m.times(1, 2, func() {
		if m.IntN(2) == 0 {
			m.put(box("solar", -1, 0, -3, 1, 1.6, 3))
		} else {
			m.put(box("solar", -3, 0, -1, 3, 1.6, 1))
		}
	})
	m.times(8, 13, func() {
		r := m.from(1.4, 2.7)
		if m.IntN(3) == 0 {
			m.put(can("rock", 0, 0, r, 0, r*1.1), can("rock", r*1.3, r*0.5, r*0.65, 0, r*0.62))
		} else {
			m.put(can("rock", 0, 0, r, 0, r*m.from(1, 1.2)))
		}
	})
	m.times(2, 4, func() { m.put(m.crates("crate", 1.4)...) })
}

func (m *maker) oak() {
	m.Half = float64(25 + m.IntN(6))
	m.Solids = around("thicket", m.Half, 5)
	m.putIn(-13, -13, 13, 13, 0, can("trunk", 0, 0, 3.4, 0, 16))
	m.times(3, 6, func() { m.put(m.stairs("stump", m.from(1.7, 2.3), 1.05, 1+m.IntN(2))...) })
	m.times(5, 9, func() { l := m.half(2.5, 4.5); m.put(box("log", -l, 0, -0.75, l, 1.5, 0.75)) })
	m.times(2, 6, func() { m.put(m.wall("thicket", 2)...) })
	m.times(5, 9, func() { r := m.from(1.4, 2.2); m.put(can("rock", 0, 0, r, 0, r*1.1)) })
}

func (m *maker) roofs() {
	const pitch = 20.0
	m.Half, m.Void = 31, true
	type roof struct {
		Solid
		there, seen bool
	}
	var all [3][3]roof
	for i := range all {
		for j := range all[i] {
			x, z := float64(i-1)*pitch+m.half(-0.5, 0.5), float64(j-1)*pitch+m.half(-0.5, 0.5)
			w, d := m.half(6, 8.7), m.half(6, 8.7)
			k := math.Round // on whole numbers, like the squares that the animals find their way with
			all[i][j] = roof{Solid: box("roof", k(x-w), -20, k(z-d), k(x+w), float64(m.IntN(2)), k(z+d)), there: true}
		}
	}
	for range m.IntN(3) { // some are missing, but never the one in the middle
		if i, j := m.IntN(3), m.IntN(3); i != 1 || j != 1 {
			all[i][j].there = false
		}
	}
	// planks from one to the next: enough to get everywhere, and some more
	var visit func(i, j int)
	visit = func(i, j int) {
		a := &all[i][j]
		a.seen = true
		for _, k := range m.Perm(4) {
			x, z := i+[]int{1, -1, 0, 0}[k], j+[]int{0, 0, 1, -1}[k]
			if x < 0 || z < 0 || x > 2 || z > 2 || !all[x][z].there {
				continue
			}
			b := &all[x][z]
			if b.seen && (m.IntN(3) > 0 || x < i || z < j) {
				continue
			}
			top := math.Min(a.Max.Y, b.Max.Y)
			p := Solid{Kind: "plank"}
			if x != i {
				l, r := a, b
				if x < i {
					l, r = b, a
				}
				c := m.half(math.Max(l.Min.Z, r.Min.Z)+3, math.Min(l.Max.Z, r.Max.Z)-3)
				p.Min, p.Max = at(l.Max.X, top-0.3, c-2), at(r.Min.X, top, c+2)
			} else {
				l, r := a, b
				if z < j {
					l, r = b, a
				}
				c := m.half(math.Max(l.Min.X, r.Min.X)+3, math.Min(l.Max.X, r.Max.X)-3)
				p.Min, p.Max = at(c-2, top-0.3, l.Max.Z), at(c+2, top, r.Min.Z)
			}
			taken := false
			for _, o := range m.keep {
				taken = taken || between(p, o) < 0.01 && o.Kind == "plank"
			}
			if !taken {
				m.Solids = append(m.Solids, p)
				for _, e := range []float64{-3, 3} { // and room to get on and off
					q := p
					q.Max.Y = 90
					if x != i {
						q.Min.X, q.Max.X = q.Min.X+e, q.Max.X+e
					} else {
						q.Min.Z, q.Max.Z = q.Min.Z+e, q.Max.Z+e
					}
					m.keep = append(m.keep, q)
				}
			}
			if !b.seen {
				visit(x, z)
			}
		}
	}
	visit(1, 1)
	for i := range all {
		for j := range all[i] {
			r := all[i][j]
			if !r.seen {
				continue
			}
			m.Solids = append(m.Solids, r.Solid)
			y := r.Max.Y
			in := func(group ...Solid) { m.putIn(r.Min.X-1, r.Min.Z-1, r.Max.X+1, r.Max.Z+1, y, group...) }
			switch m.IntN(5) {
			case 0:
				in(box("shack", -2.5, 0, -3, 2.5, 3, 3))
			case 1:
				q := m.from(1.7, 2.6)
				in(can("tank", 0, 0, q, 0, q*1.9))
			}
			m.times(2, 4, func() {
				w, d := m.half(1, 1.75), m.half(1, 1.75)
				if m.IntN(3) == 0 {
					in(box("chimney", -1, 0, -1, 1, 3, 1))
				} else {
					in(box("vent", -w, 0, -d, w, m.from(1.1, 1.6), d))
				}
			})
		}
	}
}

// spot finds open ground at least so far from every wall and edge.
func (m *maker) spot(r float64, ok func(V) bool) (V, bool) {
	for range 400 {
		p := V{X: m.from(-m.Half+r+0.5, m.Half-r-0.5), Z: m.from(-m.Half+r+0.5, m.Half-r-0.5)}
		if p.Y = m.Height(p.X, p.Z); p.Y == nowhere || p.Y > 1.01 || !m.clear(p, r) || !ok(p) {
			continue
		}
		return p, true
	}
	return V{}, false
}

// clear says whether the ground is flat for r around p, and nothing is standing on it.
func (m *maker) clear(p V, r float64) bool {
	for i := range 12 {
		a := float64(i) / 12 * 2 * math.Pi
		for _, k := range [2]float64{0.5, 1} {
			if m.Height(p.X+math.Cos(a)*r*k, p.Z+math.Sin(a)*r*k) != p.Y {
				return false
			}
		}
	}
	for _, s := range m.lanes {
		if gap, _ := s.apart(p.X, p.Z, r); gap < 0 {
			return false
		}
	}
	for _, d := range m.Pads {
		if d.Pos.Sub(p).Flat().Len() < d.R+r {
			return false
		}
	}
	return true
}

// places picks where everything begins.
func (m *maker) places() bool {
	any := func(V) bool { return true }
	var ok bool
	if m.Start, ok = m.spot(2.5, func(p V) bool { return p.Flat().Len() > m.Half*0.55 }); !ok {
		return false
	}
	m.Yaw = math.Atan2(-m.Start.X, m.Start.Z)
	best, ahead := 0.0, m.Yaw
	for i := range 16 { // begin with something to look at: far, and rather towards the middle
		yaw := ahead + float64(i)*math.Pi/8
		see := 0.0
		for _, k := range []float64{-0.35, 0, 0.35} {
			t, _, _ := m.Ray(m.Start.Up(Eye), vec.Dir(yaw+k, 0), 30)
			see += t
		}
		if see *= 1.6 + math.Cos(yaw-ahead); see > best {
			best, m.Yaw = see, yaw
		}
	}
	far := func(p V, d float64) bool { return p.Sub(m.Start).Flat().Len() > d }
	if m.Flap, ok = m.spot(2.2, func(p V) bool { return far(p, m.Half*1.1) }); !ok {
		return false
	}
	m.Pads = append(m.Pads, Pad{Pos: m.Flap, R: 1.5}, Pad{Pos: m.Start, R: 1.5}) // only to keep others away
	for range 3 + m.IntN(3) {
		p, ok := m.spot(1.8, any)
		if !ok {
			continue
		}
		up := 14.5
		if m.Gravity < 20 {
			up = 11.5
		}
		push := V{Y: up}
		if hop := m.Look == "roofs"; m.Look != "kitchen" && (m.IntN(2) == 0 || hop) { // towards the middle, or the next roof
			to := p.Flat().Mul(-1).Unit()
			if hop {
				to = V{X: 1}
				if m.IntN(2) == 0 {
					to = V{Z: 1}
				}
				if p.Dot(to) > 0 {
					to = to.Mul(-1)
				}
				push = to.Mul(pitchOf(up)).Up(up)
			} else {
				push = to.Mul(m.from(2, 6)).Up(up)
			}
		}
		m.Pads = append(m.Pads, Pad{Pos: p, R: 1.3, Push: push})
	}
	m.Pads = m.Pads[2:]
	for range 12 {
		if p, ok := m.spot(1.1, func(p V) bool {
			for _, s := range m.Spawns {
				if s.Sub(p).Flat().Len() < 7 {
					return false
				}
			}
			return far(p, 11)
		}); ok {
			m.Spawns = append(m.Spawns, p)
		}
	}
	m.Middle, ok = m.spot(1, func(p V) bool { return p.Flat().Len() < m.Half*0.5 })
	return ok && len(m.Spawns) >= 5
}

// pitchOf is how fast to fly sideways to come down on the next roof, 20 further on.
func pitchOf(up float64) float64 { return 18 / (2 * up / 24) }

// flaw says what is wrong with a place, or nothing.
func (a *Arena) flaw() string {
	g, roll := newGrid(a), newGrid(a)
	g.aim(a, a.Start, 1.3)
	all := append([]V{a.Start, a.Flap, a.Middle}, a.Spawns...)
	for _, d := range a.Pads {
		all = append(all, d.Pos)
	}
	for _, p := range all {
		if h := a.Height(p.X, p.Z); h != p.Y {
			return fmt.Sprintf("%v is not on the ground, at %v", p, h)
		}
		if g.steps[g.cell(a, p)] == unreached {
			return fmt.Sprintf("no way from %v to the start", p)
		}
		roll.aim(a, p, 1.3)
		if roll.steps[roll.cell(a, a.Start)] == unreached {
			return fmt.Sprintf("no way from the start to %v", p)
		}
	}
	for i, s := range a.Solids { // a gap that is only just too narrow would be a trap
		for _, o := range a.Solids[i+1:] {
			if s.Moves || o.Moves || s.Min.Y > overhead || o.Min.Y > overhead || s.Max.Y <= o.Min.Y || o.Max.Y <= s.Min.Y || s.Kind == "roof" || o.Kind == "roof" {
				continue
			}
			if gap := between(s, o); gap > 0.01 && gap < 1.2 {
				return fmt.Sprintf("only %.2f between a %s at %v and a %s at %v", gap, s.Kind, s.Mid(), o.Kind, o.Mid())
			}
		}
	}
	return ""
}
