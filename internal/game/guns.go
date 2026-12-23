package game

import "math"

// keys is the perk that unlocks each weapon. Only the hairballs are there from the start.
var keys = [Guns]int{Spray: PerkSpray, Yarn: PerkYarn, Rifle: PerkRifle, Tennis: PerkTennis, Shoulder: PerkLaser}

// Locked says whether a weapon still has to be unlocked with golden treats before it can be picked.
func (g *Game) Locked(w Gun) bool {
	if w == Spray && g.Perks[PerkToy] > 0 { // it is in the paw already
		return false
	}
	return w != Hairball && g.Perks[keys[w]] == 0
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
		p.Spin = math.Min(1, p.Spin+Tick/0.5)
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
