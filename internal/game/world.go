package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

type V = vec.V

// Solid is something to stand on, bump into and hide behind: a box, or an upright cylinder that fits in the box.
type Solid struct {
	Kind     string // what it looks like, see art/arenas.go
	Min, Max V
	Round    bool
	Moves    bool // it does not stay where it is, see zones.go
}

func (s Solid) Mid() V          { return s.Min.To(s.Max, 0.5) }
func (s Solid) Size() V         { return s.Max.Sub(s.Min) }
func (s Solid) radius() float64 { return (s.Max.X - s.Min.X) / 2 }

// Pad throws whoever steps on it into the air.
type Pad struct {
	Pos  V
	R    float64
	Push V
}

// apart says how far a circle at (x, z) is from the side of s, less than zero when they overlap, and the way out.
func (s *Solid) apart(x, z, r float64) (float64, V) {
	if s.Round {
		d := V{x - (s.Min.X+s.Max.X)/2, 0, z - (s.Min.Z+s.Max.Z)/2}
		l := d.Len()
		if l < 1e-6 {
			return -r - s.radius(), V{1, 0, 0}
		}
		return l - s.radius() - r, d.Mul(1 / l)
	}
	nx, nz := vec.Clamp(x, s.Min.X, s.Max.X), vec.Clamp(z, s.Min.Z, s.Max.Z)
	d := V{x - nx, 0, z - nz}
	if l := d.Len(); l > 1e-9 {
		return l - r, d.Mul(1 / l)
	}
	best, way := x-s.Min.X, V{-1, 0, 0} // the middle is inside: out by the nearest side
	if k := s.Max.X - x; k < best {
		best, way = k, V{1, 0, 0}
	}
	if k := z - s.Min.Z; k < best {
		best, way = k, V{0, 0, -1}
	}
	if k := s.Max.Z - z; k < best {
		best, way = k, V{0, 0, 1}
	}
	return -best - r, way
}

// Body is anything that walks or falls: an upright cylinder, with Pos at its feet.
type Body struct {
	Pos, Vel V
	R, H     float64
	Step     float64 // how high it can step up without jumping
	Ground   bool
	Bumped   bool // walked into something just now
}

// Move carries a body along for dt seconds, sliding along whatever it meets.
func (a *Arena) Move(b *Body, dt float64) {
	b.Bumped = false
	b.Pos.X += b.Vel.X * dt
	b.Pos.Z += b.Vel.Z * dt
	for i := range a.Solids {
		s := &a.Solids[i]
		if b.Pos.Y >= s.Max.Y-0.001 || b.Pos.Y+b.H <= s.Min.Y {
			continue
		}
		gap, way := s.apart(b.Pos.X, b.Pos.Z, b.R)
		if gap >= 0 {
			continue
		}
		if b.Ground && s.Max.Y-b.Pos.Y <= b.Step && !a.blocked(b.Pos.X, b.Pos.Z, s.Max.Y+0.01, b.R*0.7, b.H) {
			if gap < -b.R*0.3 { // far enough on to stand there
				b.Pos.Y = s.Max.Y
			}
			continue
		}
		b.Pos = b.Pos.Sub(way.Mul(gap))
		if into := b.Vel.Dot(way); into < 0 {
			b.Vel = b.Vel.Sub(way.Mul(into))
			b.Bumped = true
		}
	}
	for _, p := range []*float64{&b.Pos.X, &b.Pos.Z} { // the edge of the world
		if lim := a.Half - b.R; math.Abs(*p) > lim {
			*p = math.Copysign(lim, *p)
			b.Bumped = true
		}
	}
	was := b.Pos.Y
	b.Pos.Y += b.Vel.Y * dt
	b.Ground = false
	for i := range a.Solids {
		s := &a.Solids[i]
		if gap, _ := s.apart(b.Pos.X, b.Pos.Z, b.R*0.7); gap >= 0 {
			continue
		}
		if b.Vel.Y <= 0 && was >= s.Max.Y-0.02 && b.Pos.Y <= s.Max.Y+0.001 {
			b.Pos.Y, b.Vel.Y, b.Ground = s.Max.Y, 0, true
		} else if b.Vel.Y > 0 && was+b.H <= s.Min.Y+0.02 && b.Pos.Y+b.H > s.Min.Y {
			b.Pos.Y, b.Vel.Y = s.Min.Y-b.H, 0
		}
	}
	if !a.Void && b.Pos.Y <= 0 {
		b.Pos.Y, b.Vel.Y, b.Ground = 0, math.Max(0, b.Vel.Y), true
	}
}

func (a *Arena) blocked(x, z, y, r, h float64) bool {
	for i := range a.Solids {
		s := &a.Solids[i]
		if y >= s.Max.Y || y+h <= s.Min.Y {
			continue
		}
		if gap, _ := s.apart(x, z, r); gap < 0 {
			return true
		}
	}
	return false
}

const nowhere = -99 // the height of a hole

// overhead is what somebody can walk under.
const overhead = 2

// Height is the highest thing to stand on at a spot, or nowhere. It leaves out what moves, and what is up in the air.
func (a *Arena) Height(x, z float64) float64 {
	h := 0.0
	if a.Void {
		h = nowhere
	}
	for i := range a.Solids {
		s := &a.Solids[i]
		if s.Max.Y > h && !s.Moves && s.Min.Y <= overhead {
			if gap, _ := s.apart(x, z, 0); gap < 0 {
				h = s.Max.Y
			}
		}
	}
	return h
}

// Ray goes from o along d, which is one long, and says how far it gets and which way what it hit is facing.
func (a *Arena) Ray(o, d V, far float64) (float64, V, bool) {
	best, face, hit := far, V{}, false
	take := func(t float64, n V) {
		if t >= 0 && t < best {
			best, face, hit = t, n, true
		}
	}
	if !a.Void && d.Y < -1e-9 {
		take(-o.Y/d.Y, V{0, 1, 0})
	}
	for i := range a.Solids {
		s := &a.Solids[i]
		if s.Round {
			c, r := s.Mid(), s.radius()
			ox, oz := o.X-c.X, o.Z-c.Z
			if qa := d.X*d.X + d.Z*d.Z; qa > 1e-12 {
				qb, qc := ox*d.X+oz*d.Z, ox*ox+oz*oz-r*r
				if q := qb*qb - qa*qc; q > 0 {
					t := (-qb - math.Sqrt(q)) / qa
					if y := o.Y + d.Y*t; y > s.Min.Y && y < s.Max.Y {
						take(t, V{(ox + d.X*t) / r, 0, (oz + d.Z*t) / r})
					}
				}
			}
			if math.Abs(d.Y) > 1e-9 {
				y, n := s.Max.Y, V{0, 1, 0}
				if d.Y > 0 {
					y, n = s.Min.Y, V{0, -1, 0}
				}
				t := (y - o.Y) / d.Y
				if x, z := ox+d.X*t, oz+d.Z*t; x*x+z*z < r*r {
					take(t, n)
				}
			}
			continue
		}
		in, out, n := math.Inf(-1), math.Inf(1), V{}
		axis := func(o, d, lo, hi float64, side V) {
			if math.Abs(d) < 1e-12 {
				if o < lo || o > hi {
					in = math.Inf(1)
				}
				return
			}
			t1, t2, way := (lo-o)/d, (hi-o)/d, -1.0
			if t1 > t2 {
				t1, t2, way = t2, t1, 1
			}
			if t1 > in {
				in, n = t1, side.Mul(way)
			}
			out = math.Min(out, t2)
		}
		axis(o.X, d.X, s.Min.X, s.Max.X, V{1, 0, 0})
		axis(o.Y, d.Y, s.Min.Y, s.Max.Y, V{0, 1, 0})
		axis(o.Z, d.Z, s.Min.Z, s.Max.Z, V{0, 0, 1})
		if in <= out {
			take(in, n)
		}
	}
	return best, face, hit
}

// Sees says whether nothing solid is between two points.
func (a *Arena) Sees(from, to V) bool {
	d := to.Sub(from)
	far := d.Len()
	_, _, hit := a.Ray(from, d.Unit(), far)
	return !hit
}

// The ground cut into squares one across, so that the animals can find their way round things.
type grid struct {
	n     int
	h     []float64
	steps []int32
	todo  []int32
}

func newGrid(a *Arena) *grid {
	n := int(a.Half) * 2
	g := &grid{n: n, h: make([]float64, n*n), steps: make([]int32, n*n)}
	for i := range g.h {
		x, z := float64(i%n)+0.5-a.Half, float64(i/n)+0.5-a.Half
		top, hole := nowhere+0.0, false
		for _, o := range [5][2]float64{{0, 0}, {0.42, 0.42}, {-0.42, 0.42}, {0.42, -0.42}, {-0.42, -0.42}} {
			h := a.Height(x+o[0], z+o[1])
			top = math.Max(top, h)
			hole = hole || h == nowhere
		}
		if hole {
			top = nowhere
		}
		g.h[i] = top
	}
	return g
}
func (g *grid) cell(a *Arena, p V) int {
	x := int(vec.Clamp(math.Floor(p.X+a.Half), 0, float64(g.n-1)))
	z := int(vec.Clamp(math.Floor(p.Z+a.Half), 0, float64(g.n-1)))
	return z*g.n + x
}

const unreached = 1 << 30

// aim works out how many squares everywhere is from a spot, for somebody who can hop up this high.
func (g *grid) aim(a *Arena, to V, hop float64) {
	for i := range g.steps {
		g.steps[i] = unreached
	}
	from := g.cell(a, to)
	g.steps[from] = 0
	g.todo = append(g.todo[:0], int32(from))
	for i := 0; i < len(g.todo); i++ {
		c := int(g.todo[i])
		for k, o := range [4]int{1, -1, g.n, -g.n} {
			n := c + o
			if n < 0 || n >= len(g.h) || (k == 0 && n%g.n == 0) || (k == 1 && c%g.n == 0) {
				continue
			}
			if g.steps[n] == unreached && g.h[n] > nowhere && g.h[c]-g.h[n] <= hop {
				g.steps[n] = g.steps[c] + 1
				g.todo = append(g.todo, int32(n))
			}
		}
	}
}

// next is the way to go from p, and false when there is no way.
func (g *grid) next(a *Arena, p V, hop float64) (V, bool) {
	c := g.cell(a, p)
	best, at := g.steps[c], -1
	cx, cz := c%g.n, c/g.n
	free := func(x, z int) bool {
		return x >= 0 && z >= 0 && x < g.n && z < g.n && g.h[z*g.n+x] > nowhere && g.h[z*g.n+x]-math.Max(g.h[c], p.Y) <= hop
	}
	for dz := -1; dz <= 1; dz++ {
		for dx := -1; dx <= 1; dx++ {
			if (dx == 0 && dz == 0) || !free(cx+dx, cz+dz) || (dx != 0 && dz != 0 && (!free(cx+dx, cz) || !free(cx, cz+dz))) {
				continue
			}
			if n := (cz+dz)*g.n + cx + dx; g.steps[n] < best {
				best, at = g.steps[n], n
			}
		}
	}
	if at < 0 {
		return V{}, false
	}
	to := V{float64(at%g.n) + 0.5 - a.Half, 0, float64(at/g.n) + 0.5 - a.Half}
	return to.Sub(p.Flat()).Unit(), true
}
