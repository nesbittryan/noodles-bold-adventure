package art

import "math"

// Solid is a shape as triangles. Every corner has a place, a normal, and the way its outline grows, which are nine
// numbers. Everything is drawn with flat sides, so the normals are only used to grow outlines.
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

func (s *Solid) at(i uint16) V {
	k := s.Corners[int(i)*9:]
	return v(float64(k[0]), float64(k[1]), float64(k[2]))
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

// chamfer is a box with its edges cut off.
func chamfer(cut float64) Solid {
	k := 1 - cut
	return prism([]V{v(1, 0, k), v(k, 0, 1), v(-k, 0, 1), v(-1, 0, k), v(-1, 0, -k), v(-k, 0, -1), v(k, 0, -1), v(1, 0, -k)},
		[2]float64{-1, k}, [2]float64{-k, 1}, [2]float64{k, 1}, [2]float64{1, k})
}

// ring is one across, with a thin tube: how thick it looks is up to its height.
func ring(n, m int) Solid {
	s := Solid{}
	for j := range m {
		for i := range n {
			a, q := float64(i)/float64(n)*2*math.Pi, float64(j)/float64(m)*2*math.Pi
			k := v(math.Cos(a)*math.Cos(q), math.Sin(q), math.Sin(a)*math.Cos(q))
			s.corner(v(math.Cos(a), 0, math.Sin(a)).Add(k.Mul(0.055)), k, V{})
		}
	}
	for j := range m {
		for i := range n {
			a, b, c, d := j*n+i, j*n+(i+1)%n, (j+1)%m*n+(i+1)%n, (j+1)%m*n+i
			s.quad(uint16(d), uint16(c), uint16(b), uint16(a))
		}
	}
	return s
}

// hull wraps corners up as tightly as it can, in triangles.
func hull(corners ...V) Solid {
	s, mid := Solid{}, V{}
	list := make([]V, len(corners))
	for i, p := range corners {
		mid = mid.Add(p.Mul(1 / float64(len(corners))))
		// Four corners in one plane would make a side twice, so nudge them where nobody can see it.
		list[i] = p.Add(v(hash(i*3)-0.5, hash(i*3+1)-0.5, hash(i*3+2)-0.5).Mul(1e-4))
	}
	for _, p := range corners {
		s.corner(p, p.Sub(mid).Unit(), V{})
	}
	for a := range list {
		for b := a + 1; b < len(list); b++ {
			for c := b + 1; c < len(list); c++ {
				n, over, under := list[b].Sub(list[a]).Cross(list[c].Sub(list[a])), false, false
				for i, p := range list {
					if i == a || i == b || i == c {
						continue
					}
					if n.Dot(p.Sub(list[a])) > 0 {
						over = true
					} else {
						under = true
					}
				}
				if !over {
					s.Faces = append(s.Faces, uint16(a), uint16(b), uint16(c))
				} else if !under {
					s.Faces = append(s.Faces, uint16(a), uint16(c), uint16(b))
				}
			}
		}
	}
	return s
}

// both adds every corner again on the other side.
func both(corners ...V) []V {
	list := corners
	for _, p := range corners {
		if p.X != 0 {
			list = append(list, v(-p.X, p.Y, p.Z))
		}
	}
	return list
}

// patch is the part of the front of a shape behind some outlines, as if it was painted on. An outline is a list of x
// and y, and bulges outwards everywhere.
func patch(on Solid, outlines ...[][2]float64) Solid {
	s := Solid{}
	for _, line := range outlines {
		area := 0.0
		for i, a := range line {
			b := line[(i+1)%len(line)]
			area += a[0]*b[1] - b[0]*a[1]
		}
		for f := 0; f < len(on.Faces); f += 3 {
			part := []V{on.at(on.Faces[f]), on.at(on.Faces[f+1]), on.at(on.Faces[f+2])}
			n := part[1].Sub(part[0]).Cross(part[2].Sub(part[0])).Unit()
			if n.Z > -0.05 {
				continue
			}
			for i, a := range line { // cut off what is outside, one edge at a time
				b := line[(i+1)%len(line)]
				in := func(p V) float64 {
					return math.Copysign(1, area) * ((b[0]-a[0])*(p.Y-a[1]) - (b[1]-a[1])*(p.X-a[0]))
				}
				var left []V
				for j, p := range part {
					q := part[(j+1)%len(part)]
					k, l := in(p), in(q)
					if k >= 0 {
						left = append(left, p)
					}
					if (k >= 0) != (l >= 0) {
						left = append(left, p.To(q, k/(k-l)))
					}
				}
				part = left
			}
			first := uint16(len(s.Corners) / 9)
			for j, p := range part {
				s.corner(p, n, V{})
				if j > 1 {
					s.Faces = append(s.Faces, first, first+uint16(j)-1, first+uint16(j))
				}
			}
		}
	}
	return s
}

// mirrored gives an outline and the same one on the other side.
func mirrored(line ...[2]float64) [][][2]float64 {
	other := make([][2]float64, len(line))
	for i, p := range line {
		other[i] = [2]float64{-p[0], p[1]}
	}
	return [][][2]float64{line, other}
}

// gem is a ball cut into 20 flat sides.
func gem() Solid {
	const t = 1.618034
	s := Solid{}
	for _, c := range [12][3]float64{{-1, t, 0}, {1, t, 0}, {-1, -t, 0}, {1, -t, 0}, {0, -1, t}, {0, 1, t}, {0, -1, -t}, {0, 1, -t}, {t, 0, -1}, {t, 0, 1}, {-t, 0, -1}, {-t, 0, 1}} {
		p := v(c[0], c[1], c[2]).Unit()
		s.corner(p.Mul(1.04), p, V{})
	}
	for _, f := range [20][3]uint16{{0, 11, 5}, {0, 5, 1}, {0, 1, 7}, {0, 7, 10}, {0, 10, 11}, {1, 5, 9}, {5, 11, 4}, {11, 10, 2}, {10, 7, 6}, {7, 1, 8}, {3, 9, 4}, {3, 4, 2}, {3, 2, 6}, {3, 6, 8}, {3, 8, 9}, {4, 9, 5}, {2, 4, 11}, {6, 2, 10}, {8, 6, 7}, {9, 8, 1}} {
		s.Faces = append(s.Faces, f[:]...)
	}
	return s
}

// Shapes makes all of them. Fine ones are for what moves, and the others for the arenas.
func Shapes(fine bool) [Meshes]Solid {
	var all [Meshes]Solid
	all[Ball], all[Soft], all[Box] = gem(), chamfer(0.42), prism(ngon(4, math.Sqrt2), [2]float64{-1, 1}, [2]float64{1, 1})
	sides := 9 // what you can bump into should not look much wider or narrower than it is
	if fine {
		sides = 6
	}
	all[Can] = prism(ngon(sides, 1.04), [2]float64{-1, 1}, [2]float64{1, 1})
	all[Cone] = prism(ngon(4, 1.1), [2]float64{-1, 1}, [2]float64{1, 0})
	all[Ring] = ring(12, 4)
	all[Blade].Faces = []uint16{0, 1, 3, 0, 3, 2, 2, 3, 4}
	for _, c := range [5][3]float64{{-1, 0, 0}, {1, 0, 0}, {-0.7, 0.55, 0.3}, {0.7, 0.55, 0.3}, {0, 1, 1}} {
		all[Blade].corner(v(c[0], c[1], c[2]), v(0, 1, 0), V{})
	}
	for _, c := range [4][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		all[Glow].corner(v(c[0], c[1], 0), v(0, 0, 1), V{})
	}
	all[Glow].quad(0, 1, 2, 3)
	if fine {
		noodle(&all)
	}
	return all
}

// noodle cuts out the parts of the cat. They are as big as they are drawn, and it looks along -Z.
func noodle(all *[Meshes]Solid) {
	head := hull(both(
		v(0, 0.29, -0.17), v(0, 0.15, -0.315), v(0, -0.03, -0.385), v(0, -0.27, -0.25), // down the middle of the face
		v(0.15, 0.29, -0.03), v(0.16, 0.15, -0.28), v(0.31, 0.16, -0.12), v(0.29, 0.0, -0.235), // brow and temples
		v(0.385, -0.09, -0.04), v(0.15, -0.14, -0.33), v(0.2, -0.25, -0.12), // cheekbones and jaw
		v(0, 0.31, 0.08), v(0.24, 0.14, 0.2), v(0.23, -0.14, 0.2), v(0, 0.1, 0.3), v(0, -0.2, 0.22),
	)...)
	all[Head] = head
	all[Blaze] = patch(head, [][2]float64{{0, 0.25}, {0.052, 0.04}, {0.17, -0.12}, {0.19, -0.2}, {0, -0.3}, {-0.19, -0.2}, {-0.17, -0.12}, {-0.052, 0.04}}[:])
	all[Iris] = patch(head, mirrored([2]float64{0.075, -0.005}, [2]float64{0.105, 0.075}, [2]float64{0.2, 0.125}, [2]float64{0.265, 0.09}, [2]float64{0.25, 0}, [2]float64{0.165, -0.05})...)
	all[Slit] = patch(head, mirrored([2]float64{0.165, 0.105}, [2]float64{0.205, 0.04}, [2]float64{0.165, -0.035}, [2]float64{0.13, 0.03})...)
	all[Glint] = patch(head, mirrored([2]float64{0.17, 0.1}, [2]float64{0.215, 0.09}, [2]float64{0.18, 0.05})...)
	all[Chest] = hull(both(
		v(0.1, 0.94, -0.1), v(0.1, 0.92, 0.08), v(0, 0.95, -0.13), // the neck
		v(0, 0.7, -0.235), v(0.165, 0.7, -0.12), v(0.15, 0.66, 0.12), v(0, 0.44, -0.215), v(0.135, 0.42, -0.15), // chest
		v(0, 0.6, 0.21), v(0.17, 0.3, 0.26), v(0, 0.34, 0.36), v(0.17, 0.06, 0.34), v(0, 0.06, 0.4), v(0.15, 0.06, -0.06), // back and hips
	)...)
	all[Bib] = patch(all[Chest], [][2]float64{{0, 0.9}, {0.085, 0.76}, {0.1, 0.64}, {0, 0.4}, {-0.1, 0.64}, {-0.085, 0.76}})
	all[Haunch] = hull(both(v(0.06, 0.04, 0.27), v(0.05, 0.36, 0.18), v(0.055, 0.04, -0.12), v(0.08, 0.2, 0), v(0.085, 0.2, 0.2), v(0.085, 0.05, 0.08), v(0.05, 0.28, -0.06))...)
	all[Foot] = hull(both(v(1, -1, 1), v(0.8, -1, -0.8), v(0.35, -1, -1.05), v(0.95, 0, 0.9), v(0.8, -0.15, -0.72), v(0.6, 1, 0.75), v(0.5, 0.85, -0.05), v(0.3, 0.1, -1))...)
}
