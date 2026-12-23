package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// These have to be unlocked with golden treats before they can be picked.

// Locked says whether a weapon is not among the choices yet.
func (g *Game) Locked(w Gun) bool {
	switch w {
	case Rifle:
		return g.Perks[PerkRifle] == 0
	case Tennis:
		return g.Perks[PerkTennis] == 0
	case Cannon:
		return g.Perks[PerkCannon] == 0
	}
	return false
}

// skewer is a chopstick: it is there at once, and goes through everybody in line.
func (g *Game) skewer(eye, way V, w gunFacts) {
	wall, _, _ := g.Arena.Ray(eye, way, 90)
	for _, f := range g.Foes {
		t := cross(eye, way, f.Mid(), f.R+0.15)
		if t < 0 || t > wall || f.HP <= 0 {
			continue
		}
		at := eye.Add(way.Mul(t))
		g.hit(f, w.Hurt, at, way.Flat().Mul(7))
		if !w.More || f.HP > 0 {
			continue
		}
		g.say(Event{Kind: Splinters, At: f.Mid()})
		for _, o := range g.Foes {
			if d := o.Mid().Sub(f.Mid()); o != f && o.HP > 0 && d.Len()-o.R < 4 {
				g.hit(o, w.Hurt*0.5, o.Mid(), d.Unit().Mul(4))
			}
		}
	}
	g.P.Vel = g.P.Vel.Sub(way.Flat().Mul(3))
}

// spin is how fast the tennis machine goes round, from 0 to 1.
func (g *Game) spin(in Input) {
	p := &g.P
	if p.Gun == Tennis && in.Fire && p.Ammo[Tennis] >= 1 && p.Power != Feral {
		p.Spin = math.Min(1, p.Spin+Tick/0.8)
	} else {
		p.Spin = math.Max(0, p.Spin-Tick/0.6)
	}
}

// bounce sends a tennis ball on to the next one, and says whether it still can.
func (g *Game) bounce(s *Shot, off *Foe, at V) bool {
	if s.Gun != Tennis || s.Hops <= 0 || s.Foe {
		return false
	}
	var next *Foe
	near := 11.0
	for _, f := range g.Foes {
		if d := f.Mid().Sub(at).Len(); f != off && f.HP > 0 && d < near && g.Arena.Sees(at, f.Mid()) {
			next, near = f, d
		}
	}
	if next == nil {
		return false
	}
	s.Hops--
	s.Hurt *= s.Gain
	s.last, s.Pos, s.Age, s.Off = off, at, 0, V{}
	s.Vel = next.Mid().Add(next.Vel.Mul(near / Arms[Tennis].Speed)).Sub(at).Unit().Mul(Arms[Tennis].Speed)
	return true
}

func small(k FoeKind) bool { return k == Squirrel || k == Pigeon || k == Hedgehog }

// Bag is how many fit in the bag of the vacuum cannon.
func (g *Game) Bag() int {
	if g.Arm(Cannon).More {
		return 6
	}
	return 3
}

// vacuum pulls the small ones in for as long as the button is held, and fires them when it is let go.
func (g *Game) vacuum(in Input) {
	p := &g.P
	w := g.Arm(Cannon)
	eye, way := p.Pos.Up(Eye), g.Sight(in.Kind)
	p.Sucks = false
	if !in.Fire {
		if len(p.Belly) == 0 || p.Wait > 0 {
			return
		}
		side := way.Cross(V{Y: 1}).Unit()
		g.say(Event{Kind: Shoot, N: int(Cannon), At: eye.Add(g.paw()), To: way})
		for i, kind := range p.Belly {
			a := (float64(i) - float64(len(p.Belly)-1)/2) * 0.09
			s := g.shoot(eye, way.Add(side.Mul(a)).Up(0.03).Unit(), w)
			s.Body, s.Drop = kind, 0.35
		}
		p.Belly, p.Wait = nil, w.Wait
		p.Vel = p.Vel.Sub(way.Flat().Mul(5))
		return
	}
	if len(p.Belly) >= g.Bag() {
		return
	}
	if p.Ammo[Cannon] < 1 {
		if len(p.Belly) == 0 && p.Wait <= 0 {
			g.say(Event{Kind: Dry})
			p.Gun, p.Wait = Hairball, 0.25
		}
		return
	}
	p.Sucks = true
	mouth := eye.Add(way.Mul(0.9)).Up(-0.2)
	for _, f := range g.Foes {
		if !small(f.Kind) || f.HP <= 0 {
			continue
		}
		to := f.Mid().Sub(eye)
		off := math.Acos(vec.Clamp(to.Unit().Dot(way), -1, 1)) - math.Atan2(f.R, to.Len())
		if to.Len() > w.Wide || off > 0.45 || !g.Arena.Sees(eye, f.Mid()) {
			continue
		}
		f.Caught = 0.12
		f.Vel = f.Vel.To(mouth.Sub(f.Mid()).Unit().Mul(19), math.Min(1, 9*Tick))
		if to.Len() < 2 && p.Ammo[Cannon] >= 1 && len(p.Belly) < g.Bag() {
			p.Ammo[Cannon]--
			p.Belly = append(p.Belly, f.Kind)
			f.HP, f.Eaten = 0, true
			g.say(Event{Kind: Gulp, At: f.Mid()})
		}
	}
}
