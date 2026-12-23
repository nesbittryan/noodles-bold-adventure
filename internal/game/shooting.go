package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// Sight is where a shot goes: straight ahead, or at whoever is very nearly straight ahead.
func (g *Game) Sight(kind float64) V {
	p := &g.P
	eye, ahead := p.Pos.Up(Eye), vec.Dir(p.Yaw, p.Pitch)
	best := ahead
	for _, f := range g.Foes {
		to := f.Mid().Sub(eye)
		d := to.Len()
		off := math.Acos(vec.Clamp(to.Unit().Dot(ahead), -1, 1)) - math.Atan2(f.R*0.8, d)
		if off < kind && off > 0 && d < 45 && g.Arena.Sees(eye, f.Mid()) {
			kind, best = off, to.Unit()
		}
	}
	return best
}

// paw is where shots seem to come from.
func (g *Game) paw() V {
	p := &g.P
	return vec.Dir(p.Yaw+math.Pi/2, 0).Mul(0.3).Add(vec.Dir(p.Yaw, p.Pitch).Mul(0.8)).Up(-0.24)
}

func (g *Game) fire(in Input) {
	p := &g.P
	p.Wait -= Tick
	p.Beam = 0
	if in.Swap > 0 && Gun(in.Swap-1) < Guns && p.Has[in.Swap-1] && p.Gun != Gun(in.Swap-1) {
		p.Gun = Gun(in.Swap - 1)
		p.Wait = math.Max(p.Wait, 0.18)
	}
	if !in.Fire {
		return
	}
	w := Arms[p.Gun]
	if p.Gun != Hairball && p.Ammo[p.Gun] <= 0 {
		if p.Wait <= 0 {
			g.say(Event{Kind: Dry})
			p.Gun, p.Wait = Hairball, 0.25
		}
		return
	}
	eye, way := p.Pos.Up(Eye), g.Sight(in.Kind)
	if p.Gun == Laser {
		p.Beam, _, _ = g.Arena.Ray(eye, way, 60)
		var at *Foe
		for _, f := range g.Foes {
			if t := cross(eye, way, f.Mid(), f.R+0.12); t >= 0 && t < p.Beam {
				p.Beam, at = t, f
			}
		}
		if p.Wait <= 0 && at != nil {
			g.hit(at, w.Hurt*g.strength(), eye.Add(way.Mul(p.Beam)), way.Mul(0.6))
		}
	}
	if p.Wait > 0 {
		return
	}
	p.Wait = w.Wait * math.Pow(0.82, float64(g.Has[UpQuick]))
	if p.Gun != Hairball {
		p.Ammo[p.Gun]--
	}
	g.say(Event{Kind: Shoot, N: int(p.Gun), At: eye.Add(g.paw())})
	switch p.Gun {
	case Hairball:
		g.shoot(eye, way, w)
	case Scatter:
		side := way.Cross(V{Y: 1}).Unit()
		up := side.Cross(way)
		g.shoot(eye, way, w)
		for i := range 8 {
			a, r := float64(i)*math.Pi/4+g.spread(0.3), 0.035+0.035*float64(i%2)
			g.shoot(eye, way.Add(side.Mul(math.Cos(a)*r)).Add(up.Mul(math.Sin(a)*r)).Unit(), w)
		}
		p.Vel = p.Vel.Sub(way.Mul(2.5))
	case Yarn:
		g.shoot(eye, way.Up(0.07).Unit(), w)
	}
}

func (g *Game) strength() float64 { return 1 + 0.25*float64(g.Has[UpGiant]) }

func (g *Game) shoot(eye, way V, w gunFacts) {
	s := &Shot{Gun: g.P.Gun, Pos: eye, Vel: way.Mul(w.Speed), Life: 1.6, R: w.R * (1 + 0.2*float64(g.Has[UpGiant])), Hurt: w.Hurt * g.strength(), Off: g.paw()}
	if s.Gun == Yarn {
		s.Life, s.Drop = 1.7, 0.6
	}
	if s.Gun == Scatter {
		s.Life = 0.55
	}
	g.Shots = append(g.Shots, s)
}

// cross is how far along a line a ball is, or -1.
func cross(o, d, c V, r float64) float64 {
	m := o.Sub(c)
	b, q := m.Dot(d), m.Dot(m)-r*r
	if q < 0 {
		return 0
	}
	if k := b*b - q; k >= 0 && b < 0 {
		return -b - math.Sqrt(k)
	}
	return -1
}

func (g *Game) moveShots() {
	p := &g.P
	for _, s := range g.Shots {
		s.Age += Tick
		if s.Age > s.Life {
			if s.dead = true; s.Gun == Yarn && !s.Foe {
				g.boom(s.Pos)
			}
			continue
		}
		if s.Ring { // jump over it
			s.R += 11 * Tick
			if d := p.Pos.Sub(s.Pos).Flat().Len(); math.Abs(d-s.R) < 0.5 && p.Pos.Y-s.Pos.Y < 0.55 {
				g.hurt(s.Pos)
			}
			continue
		}
		s.Vel.Y -= g.Arena.Gravity * s.Drop * Tick
		way, far := s.Vel.Unit(), s.Vel.Len()*Tick
		t, face, wall := g.Arena.Ray(s.Pos, way, far+s.R*0.5)
		if s.Foe {
			c := p.Pos.Up(0.65)
			if k := cross(s.Pos, way, c, 0.52+s.R); k >= 0 && k <= far && k < t+0.01 {
				s.dead = true
				g.hurt(s.Pos.Sub(way.Mul(4)))
				g.say(Event{Kind: Puff, At: s.Pos, N: -1})
				continue
			}
		} else if f, k := g.first(s.Pos, way, s.R, far); f != nil && (!wall || k <= t) {
			s.dead = true
			spot := s.Pos.Add(way.Mul(k))
			if s.Gun == Yarn {
				g.boom(spot)
			} else {
				g.hit(f, s.Hurt, spot, way.Mul(2.2))
			}
			continue
		}
		if wall {
			if s.Gun == Yarn && !s.Foe {
				s.Pos = s.Pos.Add(way.Mul(math.Max(0, t-s.R*0.5)))
				s.Vel = s.Vel.Sub(face.Mul(1.55 * s.Vel.Dot(face))).Mul(0.8)
				if s.Vel.Len() > 3 {
					g.say(Event{Kind: Land, At: s.Pos, N: 0})
				}
				continue
			}
			s.dead = true
			g.say(Event{Kind: Puff, At: s.Pos.Add(way.Mul(t)), N: puffOf(s)})
			continue
		}
		s.Pos = s.Pos.Add(way.Mul(far))
		if s.Pos.Y < -20 {
			s.dead = true
		}
	}
	g.Shots = keep(g.Shots, func(s *Shot) bool { return !s.dead })
}
func puffOf(s *Shot) int {
	if s.Foe {
		return -1
	}
	return int(s.Gun)
}

func (g *Game) first(o, d V, r, far float64) (*Foe, float64) {
	var best *Foe
	for _, f := range g.Foes {
		if k := cross(o, d, f.Mid(), f.R+r); k >= 0 && k <= far {
			best, far = f, k
		}
	}
	return best, far
}

// boom is a ball of yarn going off. It throws the cat as well, but does not hurt.
func (g *Game) boom(at V) {
	const wide = 3.8
	g.say(Event{Kind: Boom, At: at})
	for _, f := range g.Foes {
		to := f.Mid().Sub(at)
		if d := math.Max(0, to.Len()-f.R); d < wide && g.Arena.Sees(at.Up(0.1), f.Mid()) {
			g.hit(f, Arms[Yarn].Hurt*g.strength()*(1-0.6*d/wide), f.Mid(), to.Unit().Up(0.5).Mul(9*(1-d/wide)))
		}
	}
	p := &g.P
	to := p.Pos.Up(0.5).Sub(at)
	if d := to.Len(); d < wide {
		p.Vel = p.Vel.Add(to.Unit().Up(0.4).Mul(11 * (1 - 0.6*d/wide)))
		p.Ground, p.coyote = false, 0
	}
}
