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
		g.splinter(f, w)
	}
	g.P.Vel = g.P.Vel.Sub(way.Flat().Mul(3))
}

// splinter is what a chopstick does to those around somebody it has just shooed out, with the upgrade for that.
func (g *Game) splinter(f *Foe, w gunFacts) {
	if !w.More || f.HP > 0 {
		return
	}
	g.say(Event{Kind: Splinters, At: f.Mid()})
	for _, o := range g.Foes {
		if d := o.Mid().Sub(f.Mid()); o != f && o.HP > 0 && d.Len()-o.R < 4 {
			g.hit(o, w.Hurt*0.5, o.Mid(), d.Unit().Mul(4))
		}
	}
}

const (
	heatTime = 0.8  // how long it takes to set a chopstick on fire, compared with the time between shots
	fireWide = 3.0  // how far it reaches when it goes off
	fireHurt = 0.65 // and how hard that is, compared with being hit by it
)

// heat sets a chopstick on fire for as long as the button is held, and lets it go when that is done. Letting go too early
// puts it out again. It says whether the paw is busy with that.
func (g *Game) heat(in Input) bool {
	p := &g.P
	if p.Gun != Rifle {
		p.Heat = 0
		return false
	}
	if !in.Alt {
		done := p.Heat >= 1
		if p.Heat = 0; done {
			g.burn(in)
		}
		return done
	}
	if p.Ammo[Rifle] < 1 {
		if p.Wait2 <= 0 {
			p.Wait2 = 0.4
			g.say(Event{Kind: Dry})
		}
		return false
	}
	if p.Wait > 0 || p.Heat >= 1 {
		return true
	}
	if p.Heat == 0 {
		g.say(Event{Kind: Warm})
	}
	if p.Heat += Tick / (heatTime * g.Arm(Rifle).Wait); p.Heat >= 1 {
		p.Heat = 1
		g.say(Event{Kind: Hot})
	}
	return true
}

// burn shoots the burning chopstick. It gets stuck in the first thing it hits, and goes off there.
func (g *Game) burn(in Input) {
	p, w := &g.P, g.Arm(Rifle)
	p.Ammo[Rifle]--
	p.Wait = w.Wait
	eye, way := p.Pos.Up(Eye), g.Sight(in.Kind)
	const far = 90.0
	t, _, stuck := g.Arena.Ray(eye, way, far)
	if !stuck {
		t = far
	}
	f, k := g.first(eye, way, 0.15, t, nil)
	if f != nil {
		t, stuck = k, true
	}
	from := eye.Add(g.paw(1))
	spot := eye.Add(way.Mul(t))
	g.say(Event{Kind: Shoot, N: int(Rifle), At: from, To: spot.Sub(from), Alt: true})
	p.Vel = p.Vel.Sub(way.Flat().Mul(3))
	if f != nil {
		g.hit(f, w.Hurt, spot, way.Flat().Mul(7))
		g.splinter(f, w)
	}
	if stuck {
		g.explode(eye.Add(way.Mul(math.Max(0, t-0.15))), w.Hurt*fireHurt, fireWide, true)
	}
}

// soak empties the whole spray bottle in a circle around the cat. The more there was in it, the harder it is.
func (g *Game) soak() {
	p, w := &g.P, g.Arm(Spray)
	hurt := w.Hurt * (1 + p.Ammo[Spray]/w.Full)
	p.Ammo[Spray] = 0
	eye := p.Pos.Up(Eye)
	g.say(Event{Kind: Shoot, N: int(Spray), At: p.Pos.Up(0.7), To: V{X: w.Wide}, Alt: true})
	for _, f := range g.Foes {
		to := f.Mid().Sub(eye)
		d := math.Max(0, to.Len()-f.R)
		if d > w.Wide || !g.Arena.Sees(eye, f.Mid()) {
			continue
		}
		f.Wet = 3
		g.hit(f, hurt*(1-0.4*d/w.Wide), f.Mid(), to.Flat().Unit().Up(0.4).Mul(13))
	}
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
