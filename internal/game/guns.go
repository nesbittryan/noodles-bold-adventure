package game

import (
	"cmp"
	"math"
	"slices"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// keys is the perk that unlocks each weapon. Only the hairballs are there from the start.
var keys = [Guns]int{Spray: PerkSpray, Yarn: PerkYarn, Rifle: PerkRifle, Tennis: PerkTennis, Laser: PerkLaser}

// wider is the perk that opens the second path of each weapon.
var wider = [Guns]int{Hairball: PerkBigHair, Yarn: PerkTangle, Rifle: PerkKindling, Tennis: PerkServe, Spray: PerkWasher, Laser: PerkHotDot}

// Key and Wider are what to buy for a weapon, and for its second path.
func (w Gun) Key() int   { return keys[w] }
func (w Gun) Wider() int { return wider[w] }

// skewer is a chopstick: it is there at once, and goes through everybody in line.
func (g *Game) skewer(eye, way V, w gunFacts) {
	wall, face, stuck := g.Arena.Ray(eye, way, 90)
	n := g.lance(eye, way, wall, w, 0)
	if stuck && w.Has(Ricochet) {
		from := eye.Add(way.Mul(math.Max(0, wall-0.05)))
		way := way.Sub(face.Mul(2 * way.Dot(face))).Unit()
		far, _, _ := g.Arena.Ray(from, way, 90)
		g.say(Event{Kind: Rebound, At: from, To: way.Mul(far)})
		g.lance(from, way, far, w, n)
	}
	g.P.Vel = g.P.Vel.Sub(way.Flat().Mul(3))
}

// lance hits everybody along a line, the closest one first. N is how many it went through before, and it says how many it
// is by the end.
func (g *Game) lance(from, way V, far float64, w gunFacts, n int) int {
	type mark struct {
		f *Foe
		t float64
	}
	var all []mark
	for _, f := range g.Foes {
		if t := cross(from, way, f.Mid(), f.R+0.15); t >= 0 && t <= far && f.HP > 0 {
			all = append(all, mark{f, t})
		}
	}
	slices.SortFunc(all, func(a, b mark) int { return cmp.Compare(a.t, b.t) })
	for _, m := range all {
		hurt := w.Hurt
		if w.Has(Skewer) {
			hurt *= 1 + 0.25*float64(n)
		}
		g.hit(m.f, hurt, from.Add(way.Mul(m.t)), way.Flat().Mul(7))
		g.splinter(m.f, w)
		n++
	}
	return n
}

// splinter is what a chopstick does to those around somebody it has just shooed out, with the upgrade for that.
func (g *Game) splinter(f *Foe, w gunFacts) {
	if !w.Has(Splints) || f.HP > 0 {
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
	if p.Ammo[Rifle] < 1 { // it reloads
		p.Heat = 0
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
		at, wide := eye.Add(way.Mul(math.Max(0, t-0.15))), fireWide
		if w.Has(DryWood) {
			wide *= 1.5
		}
		g.blaze(at, w.Hurt*fireHurt, wide, w)
		if w.Has(Embers) {
			if floor := g.Arena.Height(at.X, at.Z); floor != nowhere && at.Y-floor < 4 {
				at.Y = floor
				g.Fires = append(g.Fires, &Fire{Pos: at, R: wide * 0.7, Life: 3, hurt: w.Hurt * 0.12})
			}
		}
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
	if s.Splits { // the other half goes wherever it likes
		s.Splits = false
		half := *s
		half.last, half.Pos, half.Age, half.Off = off, at, 0, V{}
		half.Vel = V{X: g.spread(1), Y: 0.2 + 0.3*g.chance(), Z: g.spread(1)}.Unit().Mul(Arms[Tennis].Speed)
		g.Shots = append(g.Shots, &half)
	}
	s.last, s.Pos, s.Age, s.Off = off, at, 0, V{}
	s.Vel = next.Mid().Add(next.Vel.Mul(near / Arms[Tennis].Speed)).Sub(at).Unit().Mul(Arms[Tennis].Speed)
	return true
}

// Fire is what a burning chopstick leaves on the floor.
type Fire struct {
	Pos          V
	R, Age, Life float64
	hurt, wait   float64
}

const (
	fuse     = 5   // how many can go off after one burning chopstick
	fuseHurt = 0.5 // how hard that is, compared with the chopstick
	fuseWide = 2.6
)

// blaze is a fire going off. With the upgrade for that, whoever it shoos out goes off as well, up to a limit.
func (g *Game) blaze(at V, hurt, wide float64, w gunFacts) {
	type bang struct {
		at         V
		hurt, wide float64
	}
	next := []bang{{at, hurt, wide}}
	for i := 0; i < len(next); i++ {
		out := map[*Foe]bool{}
		for _, f := range g.Foes {
			out[f] = f.HP <= 0
		}
		g.explode(next[i].at, next[i].hurt, next[i].wide, true)
		for _, f := range g.Foes {
			if w.Has(Fireworks) && f.HP <= 0 && !out[f] && len(next) <= fuse {
				next = append(next, bang{f.Mid(), w.Hurt * fuseHurt, fuseWide})
			}
		}
	}
}

// burnFires hurts whoever stands in what is left of a fire. The cat knows better.
func (g *Game) burnFires() {
	if len(g.Fires) == 0 {
		return
	}
	w := g.Arm(Rifle)
	for _, c := range g.Fires {
		c.Age += Tick
		if c.wait -= Tick; c.wait > 0 {
			continue
		}
		c.wait = 0.25
		for _, f := range g.Foes {
			if d := f.Pos.Sub(c.Pos); !f.there() || d.Flat().Len() > c.R+f.R || math.Abs(d.Y) > 1.2 {
				continue
			}
			g.hit(f, c.hurt, f.Mid(), V{Y: 0.01})
			if f.HP <= 0 && w.Has(Fireworks) {
				g.blaze(f.Mid(), w.Hurt*fuseHurt, fuseWide, w)
			}
		}
	}
	g.Fires = keep(g.Fires, func(c *Fire) bool { return c.Age < c.Life })
}

// burst is a big hairball coming apart. Off is who it hit, who does not get any more of it.
func (g *Game) burst(s *Shot, at V, off *Foe) {
	if s.Bursts <= 0 {
		return
	}
	n, hurt := 6, s.Hurt/8
	if s.Bits {
		n, hurt = 3, s.Hurt/2
	}
	g.say(Event{Kind: Burst, At: at, Alt: s.Bits})
	turn := g.chance() * 2 * math.Pi
	for i := range n {
		way := vec.Dir(turn+float64(i)*2*math.Pi/float64(n), 0.1+0.25*g.chance())
		g.Shots = append(g.Shots, &Shot{Gun: Hairball, Pos: at, Vel: way.Mul(26), Life: 0.4, R: 0.12, Hurt: hurt, Drop: 0.3,
			Bits: true, Bursts: s.Bursts - 1, Sticks: s.Sticks, last: off})
	}
}
