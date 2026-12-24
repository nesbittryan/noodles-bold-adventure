package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// ZoneKind is what a part of the floor does to the cat.
type ZoneKind int

const (
	Stove  ZoneKind = iota // it gets hot from time to time
	Butter                 // slippery
	Lift                   // soap bubbles, which carry it up
	Wind                   // from a dryer, from time to time
	Soft                   // a heap of socks, which throws it back up
)

// Zone is a round part of the floor, or for the wind a strip that begins at Pos.
type Zone struct {
	Kind ZoneKind
	Pos  V
	R    float64
	Way  V       // where the wind goes
	Long float64 // how far, or how high the bubbles go
	Off  float64 // so that they do not all go on at the same time
}

// Power says how far on it is at a time, from 0 to 1. A stove only hurts at 1.
func (z *Zone) Power(t float64) float64 {
	t += z.Off
	switch z.Kind {
	case Stove: // cold, getting red, hot
		t = math.Mod(t, 7)
		if t > 6.7 {
			return 0
		}
		return vec.Clamp((t-3)/1.3, 0, 1)
	case Wind:
		return vec.Clamp(math.Sin(t*2*math.Pi/5.5)*3, 0, 1)
	}
	return 1
}

// over says whether somebody at p is in it.
func (z *Zone) over(p V) bool {
	d := p.Sub(z.Pos)
	if z.Kind == Wind {
		along := d.Dot(z.Way)
		return along > 0 && along < z.Long && math.Abs(d.Dot(V{X: -z.Way.Z, Z: z.Way.X})) < z.R && d.Y > -0.5 && d.Y < 3
	}
	high := 0.3
	if z.Kind == Lift {
		high = z.Long
	}
	return d.Flat().Len() < z.R && d.Y > -0.5 && d.Y < high
}

// zones does to the cat whatever it is standing in.
func (g *Game) zones() {
	p := &g.P
	p.slick = false
	for i := range g.Arena.Zones {
		z := &g.Arena.Zones[i]
		if !z.over(p.Pos) {
			continue
		}
		on := z.Power(g.Here)
		switch z.Kind {
		case Stove:
			if on >= 1 && p.Daze <= 0 && p.Dash <= 0 {
				g.hurt(z.Pos)
				p.Vel.Y, p.Ground = 7, false // ouch
			}
		case Butter:
			p.slick = p.Ground
		case Lift:
			if p.Vel.Y < 6.5 {
				p.Vel.Y = math.Min(6.5, p.Vel.Y+(g.Arena.Gravity+26)*Tick)
			}
			p.Jumps = 1 + g.Has[UpHop]
		case Wind:
			if p.Dash <= 0 {
				p.Vel = p.Vel.Add(z.Way.Mul(8 * on * p.grip() * (1 - 0.5*p.Pos.Sub(z.Pos).Dot(z.Way)/z.Long) * Tick))
			}
		}
	}
}

// grip is how soon the cat gets to the speed it wants. Whatever pushes it has to reckon with that, see movePlayer.
func (p *Player) grip() float64 {
	switch {
	case !p.Ground:
		return 3.2
	case p.slick:
		return 1.5
	}
	return 16
}

// soft says whether this is a heap of socks.
func (g *Game) soft(at V) bool {
	for i := range g.Arena.Zones {
		if z := &g.Arena.Zones[i]; z.Kind == Soft && z.over(at) {
			return true
		}
	}
	return false
}

// Mover makes a solid go round and round, or to and fro, or, for a door, out of the way when somebody comes.
type Mover struct {
	I    int // which solid
	Path []V // it goes from one to the next, and then back to the first
	Fast float64
	On   float64 // how far along it is
	Way  V
	Runs bool // it is the front of the train, which runs you over
	Door V    // which way it opens, and how far
	Open float64
	home V // the middle of a door when it is shut
}

func (m *Mover) spot() (V, V) {
	left := m.On
	for {
		for i, a := range m.Path {
			b := m.Path[(i+1)%len(m.Path)]
			d := b.Sub(a)
			if l := d.Len(); left < l {
				return a.Add(d.Mul(left / l)), d.Unit()
			} else {
				left -= l
			}
		}
		m.On = left
	}
}

// shift puts a solid somewhere else, with the middle of its bottom there.
func (s *Solid) shift(to V) V {
	was := s.Mid()
	was.Y = s.Min.Y
	d := to.Sub(was)
	s.Min, s.Max = s.Min.Add(d), s.Max.Add(d)
	return d
}

// movers moves the furniture.
func (g *Game) movers() {
	p := &g.P
	for i := range g.Arena.Movers {
		m := &g.Arena.Movers[i]
		s := &g.Arena.Solids[m.I]
		if m.Door != (V{}) {
			near := p.Pos.Sub(m.home).Flat().Len() < 4.2
			for _, f := range g.Foes {
				near = near || f.Pos.Sub(m.home).Flat().Len() < 3.2+f.R
			}
			if near {
				m.Open = math.Min(1, m.Open+4*Tick)
			} else {
				m.Open = math.Max(0, m.Open-2*Tick)
			}
			s.shift(m.home.Add(m.Door.Mul(m.Open)))
			continue
		}
		on := p.Ground && math.Abs(p.Pos.Y-s.Max.Y) < 0.05
		if gap, _ := s.apart(p.Pos.X, p.Pos.Z, p.R*0.7); gap >= 0 {
			on = false
		}
		m.On += m.Fast * Tick
		to, way := m.spot()
		m.Way = way
		d := s.shift(to)
		if on { // it takes the cat along
			p.Pos = p.Pos.Add(d)
		} else if gap, out := s.apart(p.Pos.X, p.Pos.Z, p.R); gap < 0.05 && p.Pos.Y < s.Max.Y-0.1 && p.Pos.Y+p.H > s.Min.Y && out.Dot(way) > 0.3 {
			if m.Runs {
				g.hurt(s.Mid())
			}
			p.Vel = p.Vel.Add(way.Mul(math.Max(0, m.Fast*1.5-p.Vel.Dot(way))))
		}
		for _, f := range g.Foes { // nobody is safe from the train
			if gap, out := s.apart(f.Pos.X, f.Pos.Z, f.R); m.Runs && f.Bumps <= 0 && f.there() && gap < 0.05 && f.Pos.Y < s.Max.Y-0.1 && out.Dot(way) > 0.3 {
				f.Bumps = 0.8
				g.hit(f, 40*g.tough(), f.Mid(), way.Up(0.6).Mul(12))
			}
		}
	}
}
