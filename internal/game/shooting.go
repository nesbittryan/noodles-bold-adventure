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
	if p.cool -= Tick; p.cool <= 0 {
		p.Warm = math.Max(0, p.Warm-0.7*Tick)
	}
	if p.Power == Feral {
		in.Fire = in.Fire || in.Alt
		g.swipe(in)
		return
	}
	if in.Swap > 0 && in.Swap <= len(p.Paws) && p.Gun != p.Paws[in.Swap-1] {
		p.Gun = p.Paws[in.Swap-1]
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
	if p.Gun != Hairball && p.Ammo[p.Gun] < 1 { // it reloads, see recharge
		return
	}
	eye, way := p.Pos.Up(Eye), g.Sight(in.Kind)
	p.Wait = w.Wait / g.warm(w)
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
		if in.Alt && w.Has(HairStorm) {
			s := g.shoot(eye, way, w)
			s.Through, s.Off = true, g.paw(0)
		}
	case Rifle:
		g.skewer(eye, way, w)
	case Tennis:
		k := 0.012 + 0.01*p.Spin
		s := g.shoot(eye, way.Add(side.Mul(g.spread(k))).Up(g.spread(k)).Unit(), w)
		s.Hops, s.Gain, s.Drop = 2, 0.8, 0.15
		p.balls++
		s.Splits = w.Has(MultiBall) && p.balls%10 == 0
		switch {
		case w.Has(MatchPoint):
			s.Hops, s.Gain = 5, 1.25
		case w.Has(MoreHops):
			s.Hops = 4
		case w.Has(Straight):
			s.Hops, s.Drop, s.Vel = 0, 0, way.Mul(w.Speed)
		}
	case Yarn:
		goal := g.Prey(eye, way, 0.45, nil)
		way = way.Up(0.05)
		if w.Has(TwoBalls) {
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
		return w.Has(TwoPaws)
	case Yarn:
		return w.Has(Toys)
	case Tennis:
		return w.Has(Ace)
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
		p.Wait2 = w.Wait / g.warm(w)
		g.say(Event{Kind: Shoot, N: int(Hairball), At: eye.Add(g.paw(-1)), To: way, Alt: true})
		g.shoot(eye, way, w).Off = g.paw(-1)
		return
	}
	if p.Gun == Tennis {
		g.ace(eye, way, w)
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

// aceCosts is how many tennis balls go into one huge serve.
const aceCosts = 40

func (g *Game) ace(eye, way V, w gunFacts) {
	p := &g.P
	if p.Ammo[Tennis] < aceCosts {
		if p.Wait2 = 0.4; p.Ammo[Tennis] >= 1 {
			g.say(Event{Kind: Dry})
		}
		return
	}
	p.Ammo[Tennis] -= aceCosts
	p.Wait2 = 1
	g.say(Event{Kind: Shoot, N: int(Tennis), At: eye.Add(g.paw(1)), To: way, Alt: true})
	s := g.shoot(eye, way, w)
	s.Ace, s.Through, s.R = true, true, 0.55
	s.Hurt *= aceCosts * 0.9
	p.Vel = p.Vel.Sub(way.Flat().Mul(4))
}

// warm is how much faster the hairballs come after hitting for a while.
func (g *Game) warm(w gunFacts) float64 {
	if g.P.Gun != Hairball || !w.Has(WarmedUp) {
		return 1
	}
	return 1 + 0.5*g.P.Warm
}

// Loaded says whether a weapon has anything left to fire.
func (p *Player) Loaded(w Gun) bool {
	return w == Hairball || p.Ammo[w] >= 1 || w == Yarn && p.Mice >= 1
}

// Refill fills a weapon to the top at once.
func (g *Game) Refill(w Gun) {
	k := g.Arm(w)
	g.P.Ammo[w], g.P.Load[w] = k.Full, 0
	if k.Has(Toys) {
		g.P.Mice = MostMice
	}
	if w == Spray {
		g.P.Dry = false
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
		if f := p.burnt; w.Has(HotDot) && f != nil && f.there() && g.facing(eye, f) { // on with the same one
			p.Marks[0] = f
		}
		p.Charge, p.Zapping, p.zap = 0, zapTime, 0
		g.say(Event{Kind: Shoot, N: int(Laser), At: eye})
	}
	p.Zapping -= Tick
	p.zap -= Tick
	for i := range p.Marks {
		if i == 1 && !w.Has(TwoDots) {
			break
		}
		if f := p.Marks[i]; f == nil || f.HP <= 0 || !g.facing(eye, f) { // on to the next one
			p.Marks[i] = g.closest(eye, p.Marks[1-i])
		}
		if f := p.Marks[i]; f != nil && p.zap <= 0 {
			hurt := w.Hurt
			if w.Has(HotDot) {
				if f != p.burnt && !w.Has(BurnThrough) {
					p.hot = 0
				}
				p.burnt = f
				hurt *= 1 + 2*p.hot
				p.hot = math.Min(1, p.hot+0.09)
			}
			g.hit(f, hurt, f.Mid(), f.Mid().Sub(eye).Flat().Unit().Mul(0.5))
			if w.Has(ChaseDot) && !f.Kind.Boss() {
				f.Chase = 2
			}
			if w.Has(BurnThrough) && f.HP <= 0 {
				p.Zapping = math.Min(zapTime, p.Zapping+0.18)
			}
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
	last := w.Has(LastDrop) && p.Ammo[Spray] < 1
	if last {
		g.say(Event{Kind: Wave, At: p.Pos.Up(0.5), N: int(w.Wide * 10)})
	}
	from := eye.Add(vec.Dir(p.Yaw, p.Pitch)).Sub(vec.Dir(p.Yaw+math.Pi/2, 0).Mul(0.7))
	g.say(Event{Kind: Shoot, N: int(Spray), At: from})
	for _, f := range all {
		to := f.Mid().Sub(eye)
		g.say(Event{Kind: Drench, At: from, To: f.Mid()})
		if w.Has(Soaking) {
			f.Wet = 3
		}
		if w.Has(ColdSnap) {
			g.chill(f)
		}
		far := math.Max(0, to.Len()-f.R)
		hurt, push := w.Hurt*(1-0.4*far/w.Wide), 3.0
		if w.Has(Nozzle) && far < 3 {
			hurt, push = hurt*2, 11
		}
		if last {
			hurt, push = hurt*3, math.Max(push, 8)
		}
		g.hit(f, hurt, f.Mid(), to.Flat().Unit().Up(0.2).Mul(push))
	}
}

const (
	toyStays  = 2.6  // how long a toy sits there before it goes off
	toyDrives = 1.3  // how long it goes on first, with the upgrade for that
	toyCalls  = 15.0 // how far away they notice it
	MostMice  = 2    // how many toys the yarn launcher holds
	zapTime   = 0.42 // how long the shoulder laser fires
	zapEach   = 0.06 // between hits
	zapFar    = 14.0
	zapWide   = 0.55 // in radians, to each side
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
	if g.Arm(Yarn).Has(WindUp) {
		s.Drives = toyDrives
		return
	}
	g.say(Event{Kind: Squeak, At: s.Pos})
}

func (g *Game) shoot(eye, way V, w gunFacts) *Shot {
	s := &Shot{Gun: g.P.Gun, Pos: eye, Vel: way.Mul(w.Speed), Life: 1.6, R: w.R, Hurt: w.Hurt, Off: g.paw(1)}
	switch {
	case s.Gun == Yarn:
		s.Life, s.Drop = 2.2, 0.6
	case s.Gun == Hairball:
		s.Paw, s.Sticks = true, w.Has(Sticky)
		if w.Has(BigHair) {
			s.R, s.Bursts = 0.36, 1
		}
		if w.Has(ChainHair) {
			s.Bursts = 2
		}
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
		if s.Drives > 0 {
			g.drive(s)
		}
		s.Age += Tick
		if s.Age > s.Life {
			if s.Toy && !s.Sits {
				g.sit(s)
				continue
			}
			if s.dead = true; s.Gun == Yarn && !s.Foe {
				g.unravel(s, s.Pos)
			} else if !s.Foe {
				g.burst(s, s.Pos, nil)
			}
			continue
		}
		if s.Sits && !s.Foe {
			if s.Life-s.Age < 0.5 && s.Drives <= 0 && g.Arm(Yarn).Has(MouseTrap) {
				g.gather(s.Pos)
			}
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
				g.back(s, f, spot)
				continue
			}
			s.dead = !s.Through
			switch s.Gun {
			case Yarn:
				g.swallow(f)
				g.unravel(s, spot)
			default:
				g.strike(s, f, spot, way)
				g.burst(s, spot, f)
				if s.Through {
					s.Pos, s.last = spot, f
				} else {
					s.dead = !g.bounce(s, f, spot)
				}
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
			if !s.Foe {
				g.burst(s, s.Pos.Add(way.Mul(math.Max(0, t-0.1))), nil)
			}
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

// strike is a hairball or a tennis ball hitting somebody.
func (g *Game) strike(s *Shot, f *Foe, at, way V) {
	p, hurt := &g.P, s.Hurt
	if s.Paw {
		p.Warm, p.cool = math.Min(1, p.Warm+0.05), 1
	}
	if s.Gun == Tennis && g.Arm(Tennis).Has(Topspin) {
		if f != p.topped {
			p.topped, p.topspin = f, 0
		}
		hurt *= 1 + p.topspin
		p.topspin = math.Min(1, p.topspin+0.025)
	}
	g.hit(f, hurt, at, way.Mul(2.2))
	if s.Sticks && s.Bits {
		f.Wet = math.Max(f.Wet, 2.5)
	}
	if s.Ace {
		g.say(Event{Kind: Stun, At: at, Foe: f.Kind})
		g.hold(f, 1.5)
	}
}

// hold keeps somebody where they are for a while. Bosses only slow down.
func (g *Game) hold(f *Foe, long float64) {
	if f.Kind.Boss() {
		f.Wet = math.Max(f.Wet, long)
	} else {
		f.Held = math.Max(f.Held, long)
	}
}

// chill freezes whoever got three squirts in a row, and then not again for a few.
func (g *Game) chill(f *Foe) {
	if f.Dries = 1.5; f.Kind.Boss() || f.Held > 0 {
		return
	}
	if f.Cold++; f.Cold >= 3 {
		f.Cold, f.Icy = -4, 1.4
		g.hold(f, f.Icy)
		g.say(Event{Kind: Freeze, At: f.Mid()})
	}
}

// unravel is a ball of yarn, or a mouse, going off. With the upgrade for that, whoever is near gets tangled up.
func (g *Game) unravel(s *Shot, at V) {
	w := g.Arm(Yarn)
	if w.Has(Tangles) {
		for _, f := range g.Foes {
			if f.there() && f.Mid().Sub(at).Len()-f.R < w.Wide && g.Arena.Sees(at.Up(0.1), f.Mid()) {
				g.hold(f, 2)
				f.Tied = 2
			}
		}
	}
	g.boom(at, s.Hurt, w.Wide)
}

// drive takes a wind-up mouse to where most of them are, and then it squeaks.
func (g *Game) drive(s *Shot) {
	s.Drives -= Tick
	s.Age = 0
	var goal *Foe
	best := 0.0
	for _, f := range g.Foes {
		d := f.Pos.Sub(s.Pos)
		if f.Kind.Boss() || !f.there() || d.Len() > 14 || !g.Arena.Sees(s.Pos.Up(0.3), f.Mid()) {
			continue
		}
		n := 1 - d.Len()*0.05
		for _, o := range g.Foes {
			if o != f && o.Pos.Sub(f.Pos).Len() < 5 {
				n++
			}
		}
		if n > best {
			goal, best = f, n
		}
	}
	if goal != nil {
		to := goal.Pos.Sub(s.Pos).Flat()
		step := to.Unit().Mul(9 * Tick)
		next := s.Pos.Add(step)
		_, _, wall := g.Arena.Ray(s.Pos.Up(0.25), to.Unit(), 0.4)
		floor := g.Arena.Height(next.X, next.Z)
		if to.Len() < 0.8 {
			s.Drives = 0
		} else if !wall && floor != nowhere && math.Abs(floor-s.Pos.Y) < 0.8 {
			s.Pos = next
		}
	} else {
		s.Drives = 0
	}
	if s.Drives <= 0 {
		s.Drives = 0
		g.say(Event{Kind: Squeak, At: s.Pos})
	}
}

// gather pulls everybody near a mouse towards it.
func (g *Game) gather(at V) {
	for _, f := range g.Foes {
		to := at.Sub(f.Pos)
		if d := to.Len(); !f.Kind.Boss() && f.there() && d < 8 && d > 0.8 && g.Arena.Sees(at.Up(0.3), f.Mid()) {
			way := to.Unit().Mul(13)
			f.Vel.X, f.Vel.Z = way.X, way.Z
			if f.flies() {
				f.Vel.Y = way.Y
			}
		}
	}
}
