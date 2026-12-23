package art

import "math"

// Solid is a shape as triangles. Every corner has a place, a normal, and the way its outline grows, which are nine
// numbers.
type Solid struct {
	Corners []float32
	Faces   []uint16
}

func (s *Solid) corner(p, n, out V) uint16 {
	for _, k := range []V{p, n, out} {
		s.Corners = append(s.Corners, float32(k.X), float32(k.Y), float32(k.Z))
	}
	return uint16(len(s.Corners)/9 - 1)
}
func (s *Solid) quad(a, b, c, d uint16) { s.Faces = append(s.Faces, a, b, c, a, c, d) }

// sheet bends a grid of n by m squares into a shape.
func sheet(n, m int, at func(a, b float64) (p, normal V)) Solid {
	s := Solid{}
	for j := range m + 1 {
		for i := range n + 1 {
			p, k := at(float64(i)/float64(n)*2*math.Pi, float64(j)/float64(m))
			s.corner(p, k, V{})
		}
	}
	for j := range m {
		for i := range n {
			a := uint16(j*(n+1) + i)
			s.quad(a+uint16(n)+1, a+uint16(n)+2, a+1, a)
		}
	}
	return s
}

// Shapes makes all of them. Fine ones have twice as many corners, for what is seen from close by.
func Shapes(fine bool) [Meshes]Solid {
	n, m := 14, 8
	if fine {
		n, m = 26, 16
	}
	var all [Meshes]Solid
	all[Ball] = sheet(n, m, func(a, b float64) (V, V) {
		r, y := math.Sin(b*math.Pi), -math.Cos(b*math.Pi)
		p := v(math.Cos(a)*r, y, math.Sin(a)*r)
		return p, p
	})
	pow := func(x, e float64) float64 { return math.Copysign(math.Pow(math.Abs(x), e), x) }
	all[Soft] = sheet(n+n%4+2, m+2, func(a, b float64) (V, V) {
		const e = 0.5
		r, y := math.Sin(b*math.Pi), -math.Cos(b*math.Pi)
		p := v(pow(math.Cos(a), e)*pow(r, e), pow(y, e), pow(math.Sin(a), e)*pow(r, e))
		return p, v(pow(p.X, 3), pow(p.Y, 3), pow(p.Z, 3)).Unit()
	})
	turns := 28
	round := func(top float64) Solid { // a can, or a cone when the top has no width
		s := Solid{}
		slope := (1 - top) / 2
		for i := range turns + 1 {
			a := float64(i) / float64(turns) * 2 * math.Pi
			c, z := math.Cos(a), math.Sin(a)
			k := v(c, slope, z).Unit()
			s.corner(v(c, -1, z), k, v(c, -1, z))
			s.corner(v(c*top, 1, z*top), k, v(c*math.Max(top, 0.3), 1, z*math.Max(top, 0.3)))
		}
		for i := range turns {
			a := uint16(i * 2)
			s.quad(a+1, a+3, a+2, a)
		}
		for _, y := range []float64{-1, 1} {
			r := 1.0
			if y > 0 {
				r = top
			}
			mid := s.corner(v(0, y, 0), v(0, y, 0), v(0, y, 0))
			for i := range turns + 1 {
				a := float64(i) / float64(turns) * 2 * math.Pi
				s.corner(v(math.Cos(a)*r, y, math.Sin(a)*r), v(0, y, 0), v(math.Cos(a), y, math.Sin(a)))
			}
			for i := range uint16(turns) {
				if y > 0 {
					s.Faces = append(s.Faces, mid, mid+2+i, mid+1+i)
				} else {
					s.Faces = append(s.Faces, mid, mid+1+i, mid+2+i)
				}
			}
		}
		return s
	}
	all[Can], all[Cone] = round(1), round(0)
	box := Solid{}
	for _, f := range [6][3]V{
		{v(1, 0, 0), v(0, 1, 0), v(0, 0, 1)}, {v(-1, 0, 0), v(0, 0, 1), v(0, 1, 0)}, {v(0, 1, 0), v(0, 0, 1), v(1, 0, 0)},
		{v(0, -1, 0), v(1, 0, 0), v(0, 0, 1)}, {v(0, 0, 1), v(1, 0, 0), v(0, 1, 0)}, {v(0, 0, -1), v(0, 1, 0), v(1, 0, 0)},
	} {
		var c [4]uint16
		for i, k := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
			p := f[0].Add(f[1].Mul(k[0])).Add(f[2].Mul(k[1]))
			c[i] = box.corner(p, f[0], p)
		}
		box.quad(c[0], c[1], c[2], c[3])
	}
	all[Box] = box
	// the ring is one across, with a tube a quarter as wide: how thick it looks is up to its height
	all[Ring] = sheet(n*2, 8, func(a, b float64) (V, V) {
		q := b * 2 * math.Pi
		k := v(math.Cos(a)*math.Cos(q), math.Sin(q), math.Sin(a)*math.Cos(q))
		return v(math.Cos(a), 0, math.Sin(a)).Add(k.Mul(0.055)), k
	})
	blade := Solid{}
	for _, c := range [5][3]float64{{-1, 0, 0}, {1, 0, 0}, {-0.7, 0.55, 0.3}, {0.7, 0.55, 0.3}, {0, 1, 1}} {
		blade.corner(v(c[0], c[1], c[2]), v(0, 1, 0), V{})
	}
	blade.Faces = []uint16{0, 1, 3, 0, 3, 2, 2, 3, 4}
	all[Blade] = blade
	glow := Solid{}
	for _, c := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		glow.corner(v(c[0], c[1], 0), v(0, 0, 1), V{})
	}
	glow.quad(0, 1, 2, 3)
	all[Glow] = glow
	return all
}
