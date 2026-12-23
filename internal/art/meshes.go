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

// Style is one way to draw the whole game. The places of things and the colours stay the same: only the shapes change.
type Style struct {
	ID, Name, About string
	Shapes          func(fine bool) [Meshes]Solid
	Flat            bool    // every side of a shape has one shade
	Ink             float64 // how thick the outlines are
	Sun             float64 // how strong the sun is, next to the light from the sky
}

var Styles = []Style{
	{"round", "Round", "Soft and smooth", smooth, false, 1, 1},
	{"facets", "Cut", "Flat sides, inked edges", facets, true, 0.8, 1.05},
	{"crisp", "Crisp", "Flat sides, no outlines", facets, true, 0, 1.25},
	{"blocks", "Blocks", "Square all over", blocks, true, 0.8, 1.05},
}

// prism stacks up rings of corners and closes both ends. Each ring has a height and how wide it is there.
func prism(foot []V, rings ...[2]float64) Solid {
	s, n := Solid{}, len(foot)
	for _, r := range rings {
		for i := range n {
			p := v(foot[i].X*r[1], r[0], foot[i].Z*r[1])
			out := v(foot[i].X*math.Max(r[1], 0.3), r[0], foot[i].Z*math.Max(r[1], 0.3))
			s.corner(p, out.Unit(), out)
		}
	}
	for j := range len(rings) - 1 {
		for i := range n {
			a, b := j*n+i, j*n+(i+1)%n
			s.quad(uint16(a+n), uint16(b+n), uint16(b), uint16(a))
		}
	}
	top := (len(rings) - 1) * n
	for i := 1; i < n-1; i++ {
		s.Faces = append(s.Faces, 0, uint16(i), uint16(i+1), uint16(top), uint16(top+i+1), uint16(top+i))
	}
	return s
}

// ngon is the foot of a prism with so many sides.
func ngon(n int, r float64) []V {
	list := make([]V, n)
	for i := range list {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		list[i] = v(math.Cos(a)*r, 0, math.Sin(a)*r)
	}
	return list
}

// gem is a ball cut into 80 flat sides.
func gem() Solid {
	s := Solid{}
	const t = 1.618034
	at := map[[2]uint16]uint16{}
	for _, c := range [12][3]float64{{-1, t, 0}, {1, t, 0}, {-1, -t, 0}, {1, -t, 0}, {0, -1, t}, {0, 1, t}, {0, -1, -t}, {0, 1, -t}, {t, 0, -1}, {t, 0, 1}, {-t, 0, -1}, {-t, 0, 1}} {
		p := v(c[0], c[1], c[2]).Unit()
		s.corner(p, p, V{})
	}
	get := func(i uint16) V {
		return v(float64(s.Corners[int(i)*9]), float64(s.Corners[int(i)*9+1]), float64(s.Corners[int(i)*9+2]))
	}
	half := func(a, b uint16) uint16 {
		k := [2]uint16{min(a, b), max(a, b)}
		if _, ok := at[k]; !ok {
			p := get(a).Add(get(b)).Unit()
			at[k] = s.corner(p, p, V{})
		}
		return at[k]
	}
	for _, f := range [20][3]uint16{{0, 11, 5}, {0, 5, 1}, {0, 1, 7}, {0, 7, 10}, {0, 10, 11}, {1, 5, 9}, {5, 11, 4}, {11, 10, 2}, {10, 7, 6}, {7, 1, 8}, {3, 9, 4}, {3, 4, 2}, {3, 2, 6}, {3, 6, 8}, {3, 8, 9}, {4, 9, 5}, {2, 4, 11}, {6, 2, 10}, {8, 6, 7}, {9, 8, 1}} {
		a, b, c := half(f[0], f[1]), half(f[1], f[2]), half(f[2], f[0])
		s.Faces = append(s.Faces, f[0], a, c, f[1], b, a, f[2], c, b, a, b, c)
	}
	return s
}

// chamfer is a box with its edges cut off.
func chamfer(cut float64) Solid {
	k := 1 - cut
	return prism([]V{v(1, 0, k), v(k, 0, 1), v(-k, 0, 1), v(-1, 0, k), v(-1, 0, -k), v(-k, 0, -1), v(k, 0, -1), v(1, 0, -k)},
		[2]float64{-1, k}, [2]float64{-k, 1}, [2]float64{k, 1}, [2]float64{1, k})
}

func facets(fine bool) [Meshes]Solid {
	all := smooth(fine)
	all[Ball], all[Soft] = gem(), chamfer(0.42)
	sides := 12 // what you can bump into should not look much wider or narrower than it is
	if fine {
		sides = 6
	}
	all[Can] = prism(ngon(sides, 1.03), [2]float64{-1, 1}, [2]float64{1, 1})
	all[Cone] = prism(ngon(5, 1.05), [2]float64{-1, 1}, [2]float64{1, 0})
	all[Ring] = ring(14, 4)
	return all
}

func blocks(fine bool) [Meshes]Solid {
	all := smooth(fine)
	all[Ball] = prism(ngon(4, 0.87*math.Sqrt2), [2]float64{-0.87, 1}, [2]float64{0.87, 1})
	all[Soft] = chamfer(0.3)
	all[Can] = prism(ngon(8, 1.05), [2]float64{-1, 1}, [2]float64{1, 1})
	if fine {
		all[Soft] = prism(ngon(4, 0.97*math.Sqrt2), [2]float64{-0.97, 1}, [2]float64{0.97, 1})
		all[Can] = prism(ngon(4, 0.88*math.Sqrt2), [2]float64{-1, 1}, [2]float64{1, 1})
	}
	all[Cone] = prism(ngon(4, 0.9*math.Sqrt2), [2]float64{-1, 1}, [2]float64{1, 0})
	all[Ring] = ring(8, 4)
	return all
}

// ring is one across, with a thin tube: how thick it looks is up to its height.
func ring(n, m int) Solid {
	return sheet(n, m, func(a, b float64) (V, V) {
		q := b * 2 * math.Pi
		k := v(math.Cos(a)*math.Cos(q), math.Sin(q), math.Sin(a)*math.Cos(q))
		return v(math.Cos(a), 0, math.Sin(a)).Add(k.Mul(0.055)), k
	})
}

// smooth makes all of them round. Fine ones have twice as many corners, for what is seen from close by.
func smooth(fine bool) [Meshes]Solid {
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
	all[Ring] = ring(n*2, 8)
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
