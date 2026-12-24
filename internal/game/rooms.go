package game

import "math"

// The places inside the house, and at the vet. Those in arenas.go are outside.

// ghost finds room for something without putting anything there, and keeps it free.
func (m *maker) ghost(group ...Solid) (V, bool) {
	n := len(m.Solids)
	if !m.put(group...) {
		return V{}, false
	}
	at := m.Solids[n].Mid().Sub(group[0].Mid())
	m.free(m.Solids[n:]...)
	m.Solids = m.Solids[:n]
	return at, true
}

// free keeps everything away from there.
func (m *maker) free(all ...Solid) {
	for _, s := range all {
		s.Max.Y = 90
		m.keep, m.lanes = append(m.keep, s), append(m.lanes, s)
	}
}

// moving is a solid that moves. It is only there when everything else is finished, since it is in nobody's way for long.
func (m *maker) moving(s Solid, v Mover) { m.late = append(m.late, late{s, v}) }

type late struct {
	Solid
	Mover
}

func (m *maker) finish() {
	for _, l := range m.late {
		l.Moves = true
		l.Mover.I = len(m.Solids)
		if l.Door == (V{}) {
			at, way := l.spot()
			l.shift(at)
			l.Mover.Way = way
		} else {
			l.home = l.Mid()
			l.home.Y = l.Min.Y
		}
		m.Solids, m.Movers = append(m.Solids, l.Solid), append(m.Movers, l.Mover)
	}
}

// rolling is something that goes to and fro on a lane of its own.
func (m *maker) rolling(kind string, x, z, high, long, fast float64, round bool) {
	d := V{X: long}
	if m.IntN(2) == 0 {
		x, z, d = z, x, V{Z: long}
	}
	at, ok := m.ghost(box(kind, -x-d.X, 0, -z-d.Z, x+d.X, high, z+d.Z))
	if !ok {
		return
	}
	s := box(kind, -x, 0, -z, x, high, z)
	s.Round = round
	m.moving(s, Mover{Path: []V{at.Sub(d), at.Add(d)}, Fast: fast, On: m.from(0, long*4)})
}

// The kitchen is on top of the counter. There is nothing under the sink.
func (m *maker) kitchen() {
	m.Half, m.Void = float64(25+m.IntN(5)), true
	h := m.Half
	w, d := float64(4+m.IntN(2)), float64(3+m.IntN(2))
	x, z := float64(m.IntN(13)-6), float64(m.IntN(13)-6)
	hole := box("", x-w, 0, z-d, x+w, 0, z+d)
	const deep = -20
	m.Solids = append([]Solid{box("counter", -h, deep, -h, hole.Min.X, 0, h), box("counter", hole.Max.X, deep, -h, h, 0, h),
		box("counter", hole.Min.X, deep, -h, hole.Max.X, 0, hole.Min.Z), box("counter", hole.Min.X, deep, hole.Max.Z, hole.Max.X, 0, h)}, around("tiles", h, 5)...)
	m.free(hole)
	m.Solids = append(m.Solids, can("tap", x, z-d-1.4, 0.9, 0, 3.2))
	m.times(1, 2, func() { // four rings each
		n := len(m.Solids)
		if !m.put(box("hob", -5, 0, -5, 5, 0.12, 5)) {
			return
		}
		at := m.Solids[n].Mid()
		m.free(m.Solids[n])
		for i := range 4 {
			m.Zones = append(m.Zones, Zone{Kind: Stove, Pos: V{X: at.X + float64(i%2)*4.8 - 2.4, Y: 0.12, Z: at.Z + float64(i/2)*4.8 - 2.4}, R: 1.9, Off: float64(i)*1.75 + m.from(0, 1)})
		}
	})
	m.times(2, 3, func() {
		r := m.from(2, 2.8)
		if at, ok := m.ghost(can("", 0, 0, r, 0, 1)); ok {
			m.Zones = append(m.Zones, Zone{Kind: Butter, Pos: at, R: r})
		}
	})
	m.times(1, 2, func() {
		m.put(box("breadbox", -2.6, 0, -1.6, 2.6, 2.4, 1.6), box("sugar", 2.6, 0, -0.9, 4.4, 1.2, 0.9))
	})
	m.times(2, 3, func() { m.put(box("board", -3, 0, -2, 3, 0.4, 2)) })
	m.times(2, 4, func() { m.put(can("jar", 0, 0, m.from(1.2, 1.7), 0, m.from(2.2, 3.2))) })
	m.times(3, 5, func() { m.put(m.crates("sugar", 1.15)...) })
	m.times(2, 4, func() { m.put(m.stairs("plates", m.from(1.7, 2.2), 1, 2)...) })
	m.times(1, 3, func() { m.put(m.wall("cereal", 3)[0]) })
	m.times(4, 7, func() { m.put(can("mug", 0, 0, m.from(1, 1.3), 0, m.from(1.3, 1.6))) })
}

func (m *maker) laundry() {
	m.Half = float64(24 + m.IntN(6))
	m.Solids = around("lockers", m.Half, 5)
	m.times(2, 3, func() { // dryers, which blow
		way := []V{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}}[m.IntN(4)]
		const long = 9.0
		a, b := way.Mul(2), way.Mul(2+long)
		side := V{X: 1.5 * math.Abs(way.Z), Z: 1.5 * math.Abs(way.X)}
		strip := Solid{Min: V{X: math.Min(a.X, b.X), Z: math.Min(a.Z, b.Z)}.Sub(side), Max: V{X: math.Max(a.X, b.X), Y: 3, Z: math.Max(a.Z, b.Z)}.Add(side)}
		n := len(m.Solids)
		if !m.put(box("dryer", -2, 0, -2, 2, 4, 2), strip) {
			return
		}
		m.free(m.Solids[n+1])
		m.Solids = m.Solids[:n+1]
		mid := m.Solids[n].Mid()
		m.Zones = append(m.Zones, Zone{Kind: Wind, Pos: V{X: mid.X + a.X, Z: mid.Z + a.Z}, R: 1.6, Way: way, Long: long, Off: m.from(0, 5)})
	})
	m.times(1, 2, func() {
		m.put(box("washer", -2, 0, -2, 2, 4, 2), box("soapbox", 2, 0, -1, 4, 2.4, 1), box("soapbox", 2, 0, 1, 4, 1.2, 2))
	})
	m.times(2, 3, func() {
		if at, ok := m.ghost(can("", 0, 0, 1.7, 0, 1)); ok {
			m.Zones = append(m.Zones, Zone{Kind: Lift, Pos: at, R: 1.7, Long: m.from(6, 8)})
		}
	})
	m.times(3, 5, func() { // heaps of socks
		n, r := len(m.Solids), m.from(1.7, 2.4)
		if m.put(can("socks", 0, 0, r, 0, 0.9)) {
			at := m.Solids[n].Mid()
			m.Zones = append(m.Zones, Zone{Kind: Soft, Pos: V{X: at.X, Y: 0.9, Z: at.Z}, R: r})
		}
	})
	m.times(3, 5, func() { m.put(m.wall("sheet", 2.4)...) })
	m.times(2, 3, func() { m.put(box("basket", -2, 0, -1.5, 2, 1.8, 1.5)) })
	m.times(2, 3, func() { m.put(box("towels", -2.6, 0, -1.8, 2.6, 0.9, 1.8)) })
	m.times(2, 4, func() { m.put(m.crates("soapbox", 1.2)...) })
	m.times(3, 5, func() { m.put(can("bottle", 0, 0, m.from(1, 1.3), 0, m.from(2.2, 2.8))) })
}

// The vet has nine rooms, with a door from each to the next.
func (m *maker) vet() {
	m.Half = float64(27 + m.IntN(4))
	const high, t, door = 3.4, 0.4, 2.0
	m.Solids = around("panel", m.Half, 5)
	c := math.Round(m.Half / 3)
	edges := []float64{-m.Half, -c, c, m.Half}
	for turn := range 2 { // first the walls along x, then those along z
		put := func(kind string, a, b, at float64) Solid {
			if turn == 0 {
				return box(kind, a, 0, at-t, b, high, at+t)
			}
			return box(kind, at-t, 0, a, at+t, high, b)
		}
		for _, at := range []float64{-c, c} {
			for i := range 3 {
				a, b := edges[i], edges[i+1]
				if m.IntN(6) == 0 { // one big room
					continue
				}
				d := m.half(a+3.5+door, b-3.5-door)
				wall1, wall2 := put("panel", a, d-door, at), put("panel", d+door, b, at)
				m.Solids = append(m.Solids, wall1, wall2)
				slide := 2*door - 0.2
				if d-door-a > b-d-door {
					slide = -slide
				}
				s := put("door", d-door, d+door, at)
				thin := V{X: 0, Z: 0.12}
				way := V{X: slide}
				if turn == 1 {
					thin, way = V{X: 0.12}, V{Z: slide}
				}
				s.Min, s.Max = s.Min.Add(thin), s.Max.Sub(thin)
				m.moving(s, Mover{Door: way})
				keep := put("", d-door, d+door, at)
				keep.Min, keep.Max = keep.Min.Sub(thin.Mul(20)), keep.Max.Add(thin.Mul(20))
				m.free(keep)
			}
		}
	}
	m.times(3, 4, func() { m.rolling("trolley", 1.6, 0.85, 1.3, 3.5, m.from(3, 4.5), false) })
	m.times(4, 6, func() { m.put(box("cabinet", -1.6, 0, -0.9, 1.6, 2.6, 0.9)) })
	m.times(5, 7, func() { m.put(m.crates("kennel", 1.2)...) })
	m.times(4, 7, func() { m.put(can("stool", 0, 0, 0.8, 0, 1)) })
	m.times(2, 4, func() { m.put(box("scales", -1.5, 0, -1, 1.5, 0.35, 1)) })
	m.times(2, 4, func() { m.put(can("bin", 0, 0, 0.9, 0, 1.6)) })
}

func (m *maker) aquarium() {
	m.Half, m.Gravity = float64(26+m.IntN(6)), 11
	m.Solids = around("glass", m.Half, 9)
	if m.IntN(4) > 0 {
		m.putIn(-12, -12, 12, 12, 0, box("castle", -2.6, 0, -2.6, 2.6, 2.3, 2.6), can("tower", -2.6, -2.6, 1.2, 0, 4.6), can("tower", 2.6, -2.6, 1.2, 0, 3.8),
			can("tower", 2.6, 2.6, 1.2, 0, 4.6), can("tower", -2.6, 2.6, 1.2, 0, 3.8))
	}
	m.times(1, 3, func() { // glass tunnels to walk through
		l := m.half(5, 8)
		group := []Solid{box("tube", -l, 0, -2.7, l, 3, -2.3), box("tube", -l, 0, 2.3, l, 3, 2.7), box("tubetop", -l, 3, -2.7, l, 3.4, 2.7)}
		if m.IntN(2) == 0 {
			for i, s := range group {
				group[i].Min, group[i].Max = V{X: s.Min.Z, Y: s.Min.Y, Z: s.Min.X}, V{X: s.Max.Z, Y: s.Max.Y, Z: s.Max.X}
			}
		}
		m.put(group...)
	})
	m.times(1, 2, func() { m.put(box("chest", -1.6, 0, -1.1, 1.6, 1.5, 1.1)) })
	m.times(6, 10, func() { m.put(can("coral", 0, 0, m.from(1, 1.9), 0, m.from(1.4, 2.8))) })
	m.times(4, 7, func() { r := m.from(1.4, 2.4); m.put(can("rock", 0, 0, r, 0, r*m.from(0.9, 1.1))) })
	m.times(3, 5, func() { m.put(can("amphora", 0, 0, m.from(1, 1.3), 0, m.from(1.6, 2))) })
	m.times(2, 3, func() { m.put(m.stairs("sponge", m.from(1.6, 2.1), 1.1, 2)...) })
}

func (m *maker) christmas() {
	m.Half = float64(26 + m.IntN(5))
	m.Solids = around("paper", m.Half, 6)
	const in = 3.6 // where the train goes, from the wall
	q := m.Half - in
	track := []V{{X: -q, Z: -q}, {X: q, Z: -q}, {X: q, Z: q}, {X: -q, Z: q}}
	if m.IntN(2) == 0 {
		track[1], track[3] = track[3], track[1]
	}
	for i, a := range track {
		b := track[(i+1)%4]
		m.free(box("", math.Min(a.X, b.X)-1, 0, math.Min(a.Z, b.Z)-1, math.Max(a.X, b.X)+1, 1, math.Max(a.Z, b.Z)+1))
	}
	on := m.from(30, 100)
	for i := range 4 {
		kind, high := "wagon", 1.2
		if i == 0 {
			kind, high = "engine", 1.7
		}
		m.moving(box(kind, -0.85, 0, -0.85, 0.85, high, 0.85), Mover{Path: track, Fast: 8.5, On: on - float64(i)*2.1, Runs: i == 0})
	}
	// the tree, with a way up
	n := len(m.Solids)
	if m.putIn(-13, -13, 13, 13, 0, can("tree", 0, 0, 5, 0, 1)) {
		at := m.Solids[n].Mid()
		m.free(m.Solids[n])
		m.Solids = append(m.Solids[:n], can("fir", at.X, at.Z, 1.1, 0, 15))
		turn, k := m.from(0, 2*math.Pi), 1.0
		if m.IntN(2) == 0 {
			k = -1
		}
		spot := func(i int, far float64) (float64, float64) {
			s, c := math.Sincos(turn + k*float64(i)*0.92)
			return at.X + c*far, at.Z + s*far
		}
		x, z := spot(0, 4.2)
		m.Solids = append(m.Solids, box("present", x-1.1, 0, z-1.1, x+1.1, 1.15, z+1.1))
		for i := 1; i <= 8; i++ {
			far := 3.3 - 0.1*float64(i)
			x, z = spot(i, far)
			y := 1.15 + 1.25*float64(i)
			m.Solids = append(m.Solids, can("branch", x, z, 1.65-0.05*float64(i), y-0.3, y))
		}
		m.Treat = V{X: x, Y: 1.15 + 1.25*8, Z: z}
	}
	m.times(1, 2, func() { m.rolling("bauble", 1.2, 1.2, 2.3, 4, m.from(4, 6), true) })
	m.times(1, 1, func() { m.put(box("sofa", -4, 0, -1.6, 4, 1.2, 1.2), box("sofaback", -4, 0, 1.2, 4, 2.6, 2.2)) })
	m.times(5, 8, func() { m.put(m.crates("present", 1.15)...) })
	m.times(3, 5, func() { m.put(m.crates("block", 1.2)...) })
	m.times(2, 3, func() { m.put(box("book", -2, 0, -1.4, 2, 0.8, 1.4)) })
	m.times(3, 5, func() { m.put(can("walnut", 0, 0, m.from(1, 1.4), 0, m.from(1.2, 1.5))) })
	m.times(1, 3, func() { r := m.from(1.4, 2.2); m.put(can("bauble", 0, 0, r, 0, r*1.95)) })
}
