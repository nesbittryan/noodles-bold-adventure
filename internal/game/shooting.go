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
		if off < kind && off > 0 && d < 45 && f.there() && g.Arena.Sees(eye, f.Mid()) {
			kind, best = off, to.Unit()
		}
	}
	return best
}

// paw is where shots seem to come from: the right one for 1, and the left one for -1.
func (g *Game) paw(side float64) V {
	p := &g.P
	return vec.Dir(p.Yaw+math.Pi/2, 0).Mul(0.3 * side).Add(vec.Dir(p.Yaw, p.Pitch).Mul(0.8)).Up(-0.24)
}

func (g *Game) fire(in Input) {
	p := &g.P
	p.Wait -= Tick
	p.Wait2 -= Tick
	g.spin(in)
	if in.Swap == int(Held)+1 {
		g.remount()
	}
	if p.Power == Feral {
		in.Fire = in.Fire || in.Alt
		g.swipe(in)
		return
	}
	if in.Swap > 0 && Gun(in.Swap-1) < Held && p.Rank[in.Swap-1] > 0 && p.Gun != Gun(in.Swap-1) {
		p.Gun = Gun(in.Swap - 1)
		p.Wait = math.Max(p.Wait, 0.18)
	}
	if g.heat(in) {
		return
	}
	if in.Alt {
		g.alt(in)
	}
	if !in.Fire || p.Wait > 0 {
		return
	}
	w := g.Arm(p.Gun)
	if p.Gun != Hairball && p.Ammo[p.Gun] < 1 {
		g.say(Event{Kind: Dry})
		if p.Wait = 0.25; !p.Loaded(p.Gun) {
			p.Gun = g.nextGun()
		}
		return
	}
	eye, way := p.Pos.Up(Eye), g.Sight(in.Kind)
	p.Wait = w.Wait
	if p.Gun == Tennis {
		p.Wait += 0.1 * (1 - p.Spin)
	}
	if p.Gun != Hairball {
		p.Ammo[p.Gun]--
	}
	g.say(Event{Kind: Shoot, N: int(p.Gun), At: eye.Add(g.paw(1)), To: way})
	side := way.Cross(V{Y: 1}).Unit()
	switch p.Gun {
	case Hairball:
		g.shoot(eye, way, w)
	case Rifle:
		g.skewer(eye, way, w)
	case Tennis:
		k := 0.012 + 0.01*p.Spin
		s := g.shoot(eye, way.Add(side.Mul(g.spread(k))).Up(g.spread(k)).Unit(), w)
		s.Hops, s.Gain, s.Drop = 2, 0.8, 0.15
		if w.More {
			s.Hops, s.Gain = 5, 1.2
		}
	case Yarn:
		goal := g.Prey(eye, way, 0.45, nil)
		way = way.Up(0.05)
		if w.More {
			other := g.Prey(eye, way, 0.8, goal)
			if other == nil {
				other = goal
			}
			g.shoot(eye, way.Add(side.Mul(0.12)).Unit(), w).Goal = other
			way = way.Sub(side.Mul(0.12))
		}
		g.shoot(eye, way.Unit(), w).Goal = goal
	}
}

// HasAlt says whether the weapon in the paw has another way to fire. For most of them that has to be picked first.
func (g *Game) HasAlt() bool {
	w := g.Arm(g.P.Gun)
	switch g.P.Gun {
	case Hairball:
		return w.More
	case Yarn:
		return w.Toy
	case Rifle: // see heat
		return true
	}
	return false
}

// alt fires the other way: hairballs from the left paw, or a toy from the yarn launcher. It does not wait for the first way.
func (g *Game) alt(in Input) {
	p := &g.P
	if p.Wait2 > 0 || p.Gun == Rifle || !g.HasAlt() {
		return
	}
	w := g.Arm(p.Gun)
	eye, way := p.Pos.Up(Eye), g.Sight(in.Kind)
	if p.Gun == Hairball {
		p.Wait2 = w.Wait
		g.say(Event{Kind: Shoot, N: int(Hairball), At: eye.Add(g.paw(-1)), To: way, Alt: true})
		g.shoot(eye, way, w).Off = g.paw(-1)
		return
	}
	if p.Mice < 1 {
		p.Wait2 = 0.4
		g.say(Event{Kind: Dry})
		return
	}
	p.Mice--
	p.Wait2 = w.Wait
	g.say(Event{Kind: Shoot, N: int(Yarn), At: eye.Add(g.paw(1)), To: way})
	goal := g.Prey(eye, way, 0.45, nil)
	s := g.shoot(eye, way.Up(0.05).Unit(), w)
	s.Goal, s.Toy = goal, true
	s.Hurt *= 2.4
}

// nextGun is what to go on with when the weapon in the paw is empty: the next one along that has something in it, and
// hairballs only when none of them do. One that has only just begun to fill up does not count, or it would go back and
// forth for a single shot. The tennis ball machine does, since it does not fill up before it is empty.
func (g *Game) nextGun() Gun {
	p := &g.P
	for i := Gun(1); i < Held; i++ {
		w := (p.Gun + i) % Held
		if k := g.Arm(w); w != Hairball && p.Rank[w] > 0 && p.Loaded(w) && (k.Once || p.Ammo[w] >= k.Full/4) {
			return w
		}
	}
	return Hairball
}

// Loaded says whether a weapon has anything left to fire.
func (p *Player) Loaded(w Gun) bool {
	return w == Hairball || p.Ammo[w] >= 1 || w == Yarn && p.Mice >= 1
}

// Refill fills a weapon to the top at once.
func (g *Game) Refill(w Gun) {
	k := g.Arm(w)
	g.P.Ammo[w], g.P.Load[w] = k.Full, 0
	if k.Toy {
		g.P.Mice = MostMice
	}
	if w == Spray {
		g.P.Dry = false
	}
}

// mount puts a weapon on the shoulder. The one that was there keeps what it has, and waits.
func (g *Game) mount(w Gun) {
	p := &g.P
	p.Mount, p.Zapping, p.zap, p.Marks = w, 0, 0, [2]*Foe{}
	g.say(Event{Kind: Mounted, N: int(w)})
}

// remount puts the other one on the shoulder, if there is another one.
func (g *Game) remount() {
	for w := Held; w < Guns; w++ {
		if w != g.P.Mount && g.P.Rank[w] > 0 {
			g.mount(w)
			return
		}
	}
}

// shoulder is whatever sits there. It fires by itself.
func (g *Game) shoulder() {
	switch g.P.Mount {
	case Spray:
		g.squirt()
	case Laser:
		g.laser()
	}
}

// laser burns whoever is closest in front of the cat, and then has to charge.
func (g *Game) laser() {
	p, w := &g.P, g.Arm(Laser)
	eye := p.Pos.Up(Eye)
	if p.Zapping <= 0 {
		p.Marks = [2]*Foe{}
		if p.Charge = math.Min(1, p.Charge+Tick/w.Wait); p.Charge < 1 || g.closest(eye, nil) == nil {
			return
		}
		p.Charge, p.Zapping, p.zap = 0, zapTime, 0
		g.say(Event{Kind: Shoot, N: int(Laser), At: eye})
	}
	p.Zapping -= Tick
	p.zap -= Tick
	for i := range p.Marks {
		if i == 1 && !w.More {
			break
		}
		if f := p.Marks[i]; f == nil || f.HP <= 0 || !g.facing(eye, f) { // on to the next one
			p.Marks[i] = g.closest(eye, p.Marks[1-i])
		}
		if f := p.Marks[i]; f != nil && p.zap <= 0 {
			g.hit(f, w.Hurt, f.Mid(), f.Mid().Sub(eye).Flat().Unit().Mul(0.5))
		}
	}
	if p.zap <= 0 {
		p.zap += zapEach
	}
}

func (g *Game) closest(eye V, not *Foe) *Foe {
	var best *Foe
	near := math.Inf(1)
	for _, f := range g.Foes {
		if d := f.Mid().Sub(eye).Len(); f != not && f.there() && d < near && g.facing(eye, f) {
			best, near = f, d
		}
	}
	return best
}

// facing says whether the shoulder laser can get at somebody: not too far away, and more or less where the cat looks.
func (g *Game) facing(eye V, f *Foe) bool {
	to := f.Mid().Sub(eye)
	return to.Len()-f.R < zapFar && to.Unit().Dot(vec.Dir(g.P.Yaw, g.P.Pitch)) > math.Cos(zapWide) && g.Arena.Sees(eye, f.Mid())
}

// squirt soaks everybody who is close, on all sides, one squirt right after the other until the bottle is empty. Then it
// has to fill up all the way. While nobody is near it fills up as well.
func (g *Game) squirt() {
	p, w := &g.P, g.Arm(Spray)
	eye := p.Pos.Up(Eye)
	var all []*Foe
	p.Marks[0] = nil
	near := math.Inf(1)
	for _, f := range g.Foes {
		d := f.Mid().Sub(eye).Len() - f.R
		if d > w.Wide || !f.there() || !g.Arena.Sees(eye, f.Mid()) {
			continue
		}
		if all = append(all, f); d < near {
			near, p.Marks[0] = d, f
		}
	}
	p.zap = math.Max(0, p.zap-Tick)
	if p.Ammo[Spray] < 1 {
		p.Dry = true
	}
	if p.Dry || len(all) == 0 {
		if p.Ammo[Spray] = math.Min(w.Full, p.Ammo[Spray]+w.Full/w.Fill*Tick); p.Ammo[Spray] >= w.Full {
			p.Dry = false
		}
		return
	}
	if p.zap > 0 {
		return
	}
	p.Ammo[Spray]--
	p.zap = w.Wait
	from := eye.Add(vec.Dir(p.Yaw, p.Pitch)).Sub(vec.Dir(p.Yaw+math.Pi/2, 0).Mul(0.7))
	g.say(Event{Kind: Shoot, N: int(Spray), At: from})
	for _, f := range all {
		to := f.Mid().Sub(eye)
		g.say(Event{Kind: Drench, At: from, To: f.Mid()})
		if w.More {
			f.Wet = 3
		}
		g.hit(f, w.Hurt*(1-0.4*math.Max(0, to.Len()-f.R)/w.Wide), f.Mid(), to.Flat().Unit().Up(0.2).Mul(3))
	}
}

const (
	toyStays = 2.6  // how long a toy sits there before it goes off
	toyCalls = 15.0 // how far away they notice it
	MostMice = 2    // how many toys the yarn launcher holds
	zapTime  = 0.42 // how long the shoulder laser fires
	zapEach  = 0.06 // between hits
	zapFar   = 14.0
	zapWide  = 0.55 // in radians, to each side
)

// Prey is who a ball of yarn that flies this way would go after: the one that is the least out of the way.
func (g *Game) Prey(from, way V, wide float64, not *Foe) *Foe {
	var best *Foe
	for _, f := range g.Foes {
		to := f.Mid().Sub(from)
		d := to.Len()
		off := math.Acos(vec.Clamp(to.Unit().Dot(way), -1, 1)) - math.Atan2(f.R, d)
		if off = math.Max(0, off) + d*0.004; f != not && f.there() && d < 45 && off < wide && g.Arena.Sees(from, f.Mid()) {
			best, wide = f, off
		}
	}
	return best
}

// Holds says whether the weapon in the paw goes after somebody by itself.
func (g *Game) Holds() bool { return g.P.Gun == Yarn && g.P.Ammo[Yarn] >= 1 }

// seek turns a ball of yarn towards whoever it is after.
func (g *Game) seek(s *Shot) {
	fast := Arms[Yarn].Speed
	if s.Goal == nil || s.Goal.HP <= 0 {
		s.Goal = g.Prey(s.Pos, s.Vel.Unit(), 1.5, nil)
	}
	if s.Goal == nil || !g.Arena.Sees(s.Pos, s.Goal.Mid()) {
		s.Vel.Y -= g.Arena.Gravity * s.Drop * Tick
		return
	}
	to := s.Goal.Mid().Sub(s.Pos)
	d := to.Len()
	to = to.Add(s.Goal.Vel.Mul(0.8 * d / fast))
	s.Vel = s.Vel.Unit().To(to.Unit(), math.Min(1, (7+50/math.Max(d, 0.5))*Tick)).Unit().Mul(fast)
}

// sit is where a toy comes down and starts to squeak.
func (g *Game) sit(s *Shot) {
	s.Sits, s.Age, s.Life, s.Vel = true, 0, toyStays, V{}
	g.say(Event{Kind: Squeak, At: s.Pos})
}

func (g *Game) shoot(eye, way V, w gunFacts) *Shot {
	s := &Shot{Gun: g.P.Gun, Pos: eye, Vel: way.Mul(w.Speed), Life: 1.6, R: w.R, Hurt: w.Hurt, Off: g.paw(1)}
	if s.Gun == Yarn {
		s.Life, s.Drop = 2.2, 0.6
	}
	g.Shots = append(g.Shots, s)
	return s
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
			if s.Toy && !s.Sits {
				g.sit(s)
				continue
			}
			if s.dead = true; s.Gun == Yarn && !s.Foe {
				g.boom(s.Pos, s.Hurt, g.Arm(Yarn).Wide)
			}
			continue
		}
		if s.Sits {
			s.Vel.Y -= g.Arena.Gravity * Tick
			fall := -s.Vel.Y * Tick
			if t, _, floor := g.Arena.Ray(s.Pos, V{Y: -1}, fall+0.2); floor {
				s.Pos.Y += 0.2 - t
				s.Vel.Y = 0
			} else if s.Pos.Y -= fall; s.Pos.Y < -20 {
				s.dead = true
			}
			continue
		}
		if s.Foe && g.special(s) {
			continue
		}
		if s.Ring { // jump over it
			s.R += 13 * Tick
			if d := p.Pos.Sub(s.Pos).Flat().Len(); math.Abs(d-s.R) < 0.5 && p.Pos.Y-s.Pos.Y < 0.55 {
				g.hurt(s.Pos)
			}
			continue
		}
		if s.Gun == Yarn && !s.Foe {
			g.seek(s)
		} else {
			s.Vel.Y -= g.Arena.Gravity * s.Drop * Tick
		}
		way, far := s.Vel.Unit(), s.Vel.Len()*Tick
		t, face, wall := g.Arena.Ray(s.Pos, way, far+s.R*0.5)
		if s.Foe {
			c := p.Pos.Up(0.65)
			if k := cross(s.Pos, way, c, 0.52+s.R); k >= 0 && k <= far && k < t+0.01 {
				s.dead = true
				if s.What == Ink {
					g.Dark = math.Max(g.Dark, 0.85)
				}
				g.hurt(s.Pos.Sub(way.Mul(4)))
				g.say(Event{Kind: Puff, At: s.Pos, N: -1, Missile: s.What})
				continue
			}
		} else if f, k := g.first(s.Pos, way, s.R, far, s.last); f != nil && (!wall || k <= t) {
			spot := s.Pos.Add(way.Mul(k))
			if s.Toy && !(f.Kind == Mothership && f.Mode == Rush) {
				s.Pos = spot
				g.sit(s)
				continue
			}
			if s.Gun != Yarn && f.shields(way) {
				g.back(s, spot)
				continue
			}
			s.dead = true
			switch s.Gun {
			case Yarn:
				g.swallow(f)
				g.boom(spot, s.Hurt, g.Arm(Yarn).Wide)
			default:
				g.hit(f, s.Hurt, spot, way.Mul(2.2))
				s.dead = !g.bounce(s, f, spot)
			}
			continue
		}
		if wall {
			if s.Gun == Yarn && !s.Foe {
				s.Pos = s.Pos.Add(way.Mul(math.Max(0, t-s.R*0.5)))
				if s.Toy && face.Y > 0.5 {
					g.sit(s)
					continue
				}
				s.Vel = s.Vel.Sub(face.Mul(1.55 * s.Vel.Dot(face))).Mul(0.8)
				if s.Vel.Len() > 3 {
					g.say(Event{Kind: Land, At: s.Pos, N: 0})
				}
				continue
			}
			if s.Gun == Tennis && !s.Foe && s.Hops > 0 {
				s.Hops--
				s.Pos = s.Pos.Add(way.Mul(math.Max(0, t-s.R*0.5)))
				s.Vel = s.Vel.Sub(face.Mul(1.8 * s.Vel.Dot(face)))
				continue
			}
			if s.Foe && s.What != Acorn {
				s.Pos = s.Pos.Add(way.Mul(math.Max(0, t-0.05)))
				if g.strikes(s, face) {
					continue
				}
			}
			s.dead = true
			g.say(Event{Kind: Puff, At: s.Pos.Add(way.Mul(t)), N: puffOf(s), Missile: s.What})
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

func (g *Game) first(o, d V, r, far float64, not *Foe) (*Foe, float64) {
	var best *Foe
	for _, f := range g.Foes {
		if f == not || !f.there() {
			continue
		}
		for _, high := range [3]float64{f.H * 0.5, f.R, f.H - f.R*0.7} { // the big ones are taller than they are wide
			mid := f.Mid()
			if f.Kind.Boss() {
				mid = f.Pos.Up(high)
			}
			if k := cross(o, d, mid, f.R+r); k >= 0 && k <= far {
				best, far = f, k
			}
			if !f.Kind.Boss() {
				break
			}
		}
	}
	return best, far
}

// boom is a ball of yarn going off, or somebody landing. It throws the cat as well, but does not hurt.
func (g *Game) boom(at V, hurt, wide float64) { g.explode(at, hurt, wide, false) }

func (g *Game) explode(at V, hurt, wide float64, fire bool) {
	g.say(Event{Kind: Boom, At: at, N: int(wide * 10), Alt: fire})
	for _, f := range g.Foes {
		to := f.Mid().Sub(at)
		if d := math.Max(0, to.Len()-f.R); d < wide && g.Arena.Sees(at.Up(0.1), f.Mid()) {
			if fire {
				g.dazzle(f)
			}
			g.hit(f, hurt*(1-0.6*d/wide), f.Mid(), to.Unit().Up(0.5).Mul(9*(1-d/wide)))
		}
	}
	p := &g.P
	to := p.Pos.Up(0.5).Sub(at)
	if d := to.Len(); d < wide {
		p.Vel = p.Vel.Add(to.Unit().Up(0.4).Mul(11 * (1 - 0.6*d/wide)))
		p.Ground, p.coyote = false, 0
	}
}
