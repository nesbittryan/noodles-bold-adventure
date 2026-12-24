package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// The animals and things that live in only one world each, and what they do. Who lives where is in worlds.go. Those that
// were there first are in foes.go.

const (
	PopWide = 2.9 // how far popcorn goes when it pops
	ZapWide = 3.3 // and the sting of a jellyfish
	popHurt = 45.0
)

// critter decides what one of them does next. It says which way it looks, and how fast it turns.
func (g *Game) critter(f *Foe, to V, far, speed, face float64) (float64, float64) {
	flat := to.Flat()
	switch f.Kind {
	case Rat, Ant, Spider, Flea, Gingerbread:
		return g.scurry(f, flat, far, speed, face)
	case Wasp, Piranha:
		return g.buzz(f, to, far, speed, face)
	case Mole:
		return g.mole(f, far, speed, face)
	case Raccoon, Snowman, Chili, SpaceMouse, PillBottle:
		return g.thrower(f, flat, to, far, speed, face)
	case Toad:
		return g.toad(f, flat, far, face)
	case Beetle, Iron, Bauble:
		return g.charger(f, flat, to, far, speed, face)
	case Popcorn:
		return g.popcorn(f, far, speed, face)
	case DustBunny:
		g.stray(f, far, speed)
	case Syringe:
		return g.syringe(f, flat, to, far, speed, face)
	case Puffer, Jellyfish:
		return g.floater(f, flat, to, far, speed, face)
	}
	return face, 8
}

// ready says whether somebody may attack from afar. Nobody does from behind the cat's back, or all at once.
func (g *Game) ready(f *Foe, to V, reach float64) bool {
	ahead := to.Unit().Mul(-1).Dot(vec.Dir(g.P.Yaw, 0))
	if f.Wait > 0 || g.throw > 0 || ahead < 0.25 || to.Flat().Len() > reach || !g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) {
		return false
	}
	g.throw = 0.35 / g.Mood.Rate
	return true
}

func (g *Game) aim(f *Foe, long float64) {
	f.Mode, f.For = Aim, long/math.Sqrt(g.Mood.Rate)
	g.say(Event{Kind: Warn, At: f.Mid(), Foe: f.Kind})
}

// How the small ones get about: how far they leap, how long before that they crouch, and how high they hop on the way.
var hops = map[FoeKind]struct{ leap, crouch, hop, weave float64 }{
	Rat:         {4.2, 0.28, 0, 0.5},
	Ant:         {0, 0, 0, 0},
	Spider:      {8.5, 0.5, 0, 0.7},
	Flea:        {0, 0, 9.5, 0.3},
	Gingerbread: {3.5, 0.25, 0, 0.9},
}

// scurry is for the small ones that come running.
func (g *Game) scurry(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	k := hops[f.Kind]
	switch f.Mode {
	case Walk:
		way := g.path(f, g.walk, 1.3)
		if far > 3 && k.weave > 0 { // not in a straight line
			way = vec.Dir(vec.Yaw(way)+f.side*k.weave*math.Sin(f.Age*5), 0).Mul(way.Len())
		}
		if g.brink(f, way) {
			if way = g.path(f, g.walk, 1.3); g.brink(f, way) {
				way = V{}
			}
		}
		steer(f, way, speed, 8)
		if f.Ground && (f.Bumped || k.hop > 0) {
			f.Vel.Y = math.Max(7.4, k.hop*(0.75+0.35*g.chance()))
		}
		if k.leap > 0 && f.Wait <= 0 && far < k.leap && f.Ground && !g.gap(f, flat) && g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) {
			f.Mode, f.For = Aim, k.crouch/math.Sqrt(g.Mood.Rate)
		}
	case Aim:
		steer(f, V{}, 0, 12)
		if f.For <= 0 {
			f.Mode, f.For = Rush, 1.2
			v := flat.Unit().Mul(math.Min(far+1.5, k.leap+1) / 0.5)
			f.Vel = V{X: v.X, Y: 5.6, Z: v.Z}
			g.say(Event{Kind: Jump, At: f.Mid()})
		}
	case Rush:
		if f.Ground && f.For < 1 || f.For <= 0 {
			f.Mode, f.For = Rest, 0.55
		}
	case Rest:
		steer(f, V{}, 0, 8)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.8+g.chance()*0.8
		}
	}
	return face, 10
}

// buzz is for whoever hovers close by and darts at the cat.
func (g *Game) buzz(f *Foe, to V, far, speed, face float64) (float64, float64) {
	switch f.Mode {
	case Walk:
		g.hover(f, to.Flat(), far, 5+f.side, 1.7+0.8*math.Sin(f.Age*3), speed)
		if f.Wait <= 0 && far < 9 && g.throw <= 0 && g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) {
			g.throw = 0.25 / g.Mood.Rate
			g.aim(f, 0.4)
		}
	case Aim:
		g.stay(f)
		if f.Way = to.Unit(); f.For <= 0 {
			f.Mode, f.For = Rush, 0.65
		}
	case Rush:
		f.Vel = f.Vel.To(f.Way.Mul(17*g.Mood.Fast), math.Min(1, 10*Tick))
		if face = vec.Yaw(f.Way); f.For <= 0 || f.Bumped || f.Ground {
			f.Mode, f.Wait = Walk, 1.5+g.chance()*1.6
		}
	}
	return face, 9
}

// moleUp is how long the earth shakes before a mole comes up, and moleWide is how close that is too close.
const (
	moleUp   = 0.55
	moleWide = 1.7
)

func (g *Game) mole(f *Foe, far, speed, face float64) (float64, float64) {
	switch f.Mode {
	case Walk: // it looks around, and digs in
		steer(f, V{}, 0, 8)
		if f.Wait <= 0 && f.Ground {
			f.Mode, f.For, f.Plan = Under, 6, 0
			g.say(Event{Kind: Puff, At: f.Pos, N: -1})
		}
	case Under:
		if f.Plan == 0 {
			steer(f, g.path(f, g.walk, 1.3), speed*1.25, 7)
			if f.Bumped && f.Ground {
				f.Vel.Y = 7.4
			}
			if f.Ground && (far < 1.6 || f.For <= 0) {
				f.Plan, f.For = 1, moleUp/math.Sqrt(g.Mood.Rate)
				g.say(Event{Kind: Warn, At: f.Mid(), Foe: Mole})
			}
			break
		}
		steer(f, V{}, 0, 14)
		if f.For <= 0 {
			f.Mode, f.For, f.Vel.Y = Rush, 1, 6.5
			g.say(Event{Kind: Slam, At: f.Pos, N: 1})
			if d := g.P.Pos.Sub(f.Pos); d.Flat().Len() < moleWide && math.Abs(d.Y) < 1.2 {
				g.hurt(f.Mid())
				g.P.Vel = g.P.Vel.Add(d.Flat().Unit().Mul(6)).Up(4)
			}
		}
	case Rush:
		steer(f, V{}, 0, 5)
		if f.Ground && f.For < 0.8 {
			f.Mode, f.For = Rest, 1.7
		}
	case Rest: // it cannot see a thing up here
		steer(f, V{}, 0, 8)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.7
		}
	}
	return face, 6
}

// throws says how far off they stay, from where they throw, and how long they take to aim.
var throws = map[FoeKind]struct{ dist, reach, aim, wait float64 }{
	Raccoon:    {9, 22, 0.65, 2.6},
	Snowman:    {8, 24, 0.6, 2.4},
	Chili:      {7, 18, 0.55, 2.4},
	SpaceMouse: {9, 24, 0.5, 1.9},
	PillBottle: {7, 20, 0.5, 2.1},
}

func (g *Game) thrower(f *Foe, flat, to V, far, speed, face float64) (float64, float64) {
	k, p := throws[f.Kind], &g.P
	top := f.Pos.Up(f.H * 0.8)
	switch f.Mode {
	case Walk:
		g.chase(f, flat, far, k.dist, speed)
		if f.Bumped && f.Ground {
			f.Vel.Y = 7.4
		}
		if g.ready(f, to, k.reach) {
			g.aim(f, k.aim)
		}
	case Aim:
		steer(f, V{}, 0, 10)
		if f.For > 0 {
			break
		}
		f.Mode, f.For, f.tries, f.Threw = Rush, 0.5, 0, 0.3
		g.say(Event{Kind: Throw, At: f.Mid()})
		land := p.Pos.Add(p.Vel.Flat().Mul(0.55))
		switch f.Kind {
		case Raccoon:
			for i := range 3 {
				at := land
				if i > 0 {
					at = at.Add(V{X: g.spread(3), Z: g.spread(3)})
				}
				g.throwIt(f, Rubbish, top, g.lob(top, at.Up(0.3), 0.95+0.13*float64(i), 1), 0.3, 1)
			}
		case Chili:
			g.throwIt(f, Ember, top, g.lob(top, land.Up(0.1), 0.85, 1), 0.28, 1)
			g.throwIt(f, Ember, top, g.lob(top, land.Add(V{X: g.spread(2.5), Z: g.spread(2.5)}).Up(0.1), 1.0, 1), 0.28, 1)
		case PillBottle:
			g.fan(f, Pill, 1, 0.16, 19, 0.2, 0.02)
		}
	case Rush: // these come one after the other
		steer(f, V{}, 0, 10)
		n, gap := 0, 0.13
		switch f.Kind {
		case SpaceMouse:
			n = 3
		case Snowman:
			n, gap = 2, 0.3
		}
		if f.tries < n && f.For < 0.5-gap*float64(f.tries) {
			f.tries++
			f.Threw = 0.2
			if f.Kind == SpaceMouse {
				g.throwIt(f, Bolt, top, p.Pos.Up(0.6).Sub(top).Unit().Mul(25*g.Mood.Fast), 0.16, 0)
			} else {
				at := p.Pos.Up(0.5).Add(p.Vel.Flat().Mul(0.5 * far / 20))
				g.throwIt(f, Snowball, top, g.lob(top, at, math.Max(0.35, far/20), 0.5), 0.34, 0.5)
			}
			g.say(Event{Kind: Throw, At: f.Mid()})
		}
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, k.wait*(0.8+0.6*g.chance())
		}
	}
	return face, 7
}

// toad jumps to where the cat is. Where it comes down there is a small wave.
func (g *Game) toad(f *Foe, flat V, far, face float64) (float64, float64) {
	switch f.Mode {
	case Walk:
		steer(f, g.path(f, g.walk, 1.3), facts[Toad].Speed*g.Mood.Fast, 5)
		if f.Ground {
			f.Vel.Y = 5
		}
		if f.Wait <= 0 && f.Ground && far < 14 && !g.gap(f, flat) && g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) {
			g.aim(f, 0.5)
		}
	case Aim:
		if steer(f, V{}, 0, 10); f.For <= 0 {
			f.Mode, f.For = Leap, 3
			f.Vel = g.lob(f.Pos, g.P.Pos, 1.05, 1)
			g.say(Event{Kind: Jump, At: f.Mid()})
		}
	case Leap:
		if f.Ground && f.For < 2.8 || f.For <= 0 {
			f.Vel = V{}
			g.Shots = append(g.Shots, &Shot{Foe: true, Ring: true, Pos: f.Pos, R: 0.8, Life: 0.32})
			g.say(Event{Kind: Slam, At: f.Pos, N: 1})
			f.Mode, f.For = Rest, 1.1
		}
	case Rest:
		if steer(f, V{}, 0, 8); f.For <= 0 {
			f.Mode, f.Wait = Walk, 1.2+g.chance()
		}
	}
	return face, 6
}

// charger runs straight at the cat. The beetle has its horns in front, the iron leaves a hot trail, and the bauble comes
// back off the walls.
func (g *Game) charger(f *Foe, flat, to V, far, speed, face float64) (float64, float64) {
	turnBy := 6.0
	if f.Kind == Beetle {
		turnBy = 2.2
	}
	switch f.Mode {
	case Walk:
		steer(f, g.path(f, g.walk, 1.3), speed, 6)
		if f.Bumped && f.Ground {
			f.Vel.Y = 7.4
		}
		if f.Wait <= 0 && far < 14 && f.Ground && math.Abs(to.Y) < 2.2 && !g.gap(f, flat) && g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) {
			g.aim(f, 0.65)
		}
	case Aim:
		steer(f, V{}, 0, 10)
		if f.Way = flat.Unit(); f.For <= 0 {
			f.Mode, f.For, f.tries, f.Next = Rush, 1.3, 0, 0
			if f.Kind == Bauble {
				f.For = 3.2
			}
			g.say(Event{Kind: Roll, At: f.Mid()})
		}
	case Rush:
		steer(f, f.Way, 16.5*g.Mood.Fast, 9)
		face = vec.Yaw(f.Way)
		if f.Next -= Tick; f.Kind == Iron && f.Next <= 0 && f.Ground {
			f.Next = 0.12
			g.Shots = append(g.Shots, &Shot{Foe: true, What: Flame, Pos: f.Pos.Sub(f.Way.Mul(1.2)), Life: 1.5})
		}
		edge := g.brink(f, f.Way)
		if f.Bumped && !edge && f.Kind == Bauble && f.tries < 3 {
			f.tries++
			f.Way = vec.Dir(vec.Yaw(flat)+g.spread(0.3), 0)
			f.Vel = f.Way.Mul(9).Up(3)
			g.say(Event{Kind: Land, At: f.Pos})
		} else if f.Bumped || edge || f.For <= 0 {
			f.Mode, f.For = Rest, 1.0
			if f.Bumped && !edge {
				f.For = 1.7
				g.say(Event{Kind: Stun, At: f.Mid()})
			}
		}
	case Rest:
		if steer(f, V{}, 0, 8); f.For <= 0 {
			f.Mode, f.Wait = Walk, 1.8+g.chance()*1.4
		}
	}
	return face, turnBy
}

// popcorn runs up to the cat and pops. It also pops when it is hit, and that hurts whoever is next to it.
func (g *Game) popcorn(f *Foe, far, speed, face float64) (float64, float64) {
	if f.Mode == Aim {
		steer(f, V{}, 0, 6)
		if f.For <= 0 {
			if g.P.Pos.Up(0.6).Sub(f.Mid()).Len() < PopWide*f.Size() {
				g.hurt(f.Mid())
			}
			f.HP = 0
		}
		return face, 4
	}
	way := g.path(f, g.walk, 1.3)
	if g.brink(f, way) {
		way = V{}
	}
	steer(f, way, speed, 7)
	if f.Ground {
		f.Vel.Y = 3
		if f.Bumped {
			f.Vel.Y = 7.4
		}
	}
	if far < 2.4*f.Size() && math.Abs(g.P.Pos.Y-f.Pos.Y) < 2.5 {
		g.aim(f, 0.7)
	}
	return face, 8
}

// syringe takes aim from above and flies in a straight line. When it misses, it is stuck.
func (g *Game) syringe(f *Foe, flat, to V, far, speed, face float64) (float64, float64) {
	switch f.Mode {
	case Walk:
		g.hover(f, flat, far, 10, 2.2, speed)
		if g.ready(f, to, 20) {
			g.aim(f, 0.8)
		}
	case Aim:
		g.stay(f)
		if f.For > 0.22 { // at the very end it no longer follows the cat
			f.Way = to.Unit()
		}
		if f.For <= 0 {
			f.Mode, f.For = Rush, 1.2
			g.say(Event{Kind: Roll, At: f.Mid()})
		}
	case Rush:
		f.Vel = f.Way.Mul(28 * g.Mood.Fast)
		if face = vec.Yaw(f.Way); f.Bumped || f.Ground {
			f.Mode, f.For, f.Vel = Rest, 2, V{}
			g.say(Event{Kind: Stun, At: f.Mid()})
		} else if f.For <= 0 {
			f.Mode, f.Wait = Walk, 1.8
		}
	case Rest:
		if steer(f, V{}, 0, 9); f.For <= 0 {
			f.Mode, f.Wait, f.Vel.Y = Walk, 1.4+g.chance(), 5
		}
		return face, 0
	}
	return face, 12
}

// floater is for the two that drift. The puffer sends out spikes on all sides, and the jellyfish stings whoever is close.
func (g *Game) floater(f *Foe, flat, to V, far, speed, face float64) (float64, float64) {
	switch f.Mode {
	case Walk:
		if f.Kind == Puffer {
			if g.hover(f, flat, far, 7, 0.9, speed); g.ready(f, to, 16) {
				g.aim(f, 0.8)
			}
			break
		}
		g.hover(f, flat, far, 1.2, 0.6+0.4*math.Sin(f.Age*2), speed)
		if f.Wait <= 0 && far < ZapWide*f.Size() {
			g.aim(f, 0.85)
		}
	case Aim:
		g.stay(f)
		if f.For > 0 {
			break
		}
		f.Mode, f.For = Rest, 1.1
		if f.Kind == Puffer {
			up := vec.Clamp(to.Y/math.Max(2, far), -0.5, 0.5)
			for i := range 10 {
				way := vec.Dir(f.Yaw+float64(i)*math.Pi/5, 0).Up(up).Unit()
				g.throwIt(f, Spike, f.Mid(), way.Mul(15*g.Mood.Fast), 0.2, 0)
			}
			g.say(Event{Kind: Throw, At: f.Mid(), N: 1})
			break
		}
		for i := range 6 {
			g.say(Event{Kind: Zap, At: f.Mid(), To: f.Mid().Add(vec.Dir(float64(i)*math.Pi/3+f.Age, 0).Mul(ZapWide * f.Size()))})
		}
		if to.Len() < ZapWide*f.Size() {
			g.hurt(f.Mid())
		}
	case Rest:
		if g.stay(f); f.For <= 0 {
			f.Mode, f.Wait = Walk, 1.4+g.chance()*1.2
		}
	}
	return face, 5
}

// falls is what happens when somebody has had enough: some of them do not go quietly.
func (g *Game) falls(f *Foe) {
	switch {
	case f.Kind == Popcorn:
		g.say(Event{Kind: Pop, At: f.Mid(), N: int(PopWide * f.Size() * 10)})
		for _, o := range g.Foes {
			if o != f && o.HP > 0 && o.there() && o.Mid().Sub(f.Mid()).Len() < PopWide*f.Size()+o.R {
				g.damage(o, popHurt*g.tough(), o.Mid(), o.Pos.Sub(f.Pos).Flat().Unit().Mul(6))
			}
		}
	case f.Kind == DustBunny && !f.Bit && f.Pos.Y > -5:
		for i := range 3 {
			o := g.addFoe(DustBunny, f.Pos.Up(0.4))
			o.Bit, o.HP = true, f.Full*0.2
			if f.Big {
				o.HP = f.Full * 0.06
			}
			o.Full, o.R, o.H = o.HP, o.R*o.Size(), o.H*o.Size()
			o.Vel = vec.Dir(float64(i)*2.1+f.Age, 0).Mul(6).Up(6)
		}
	}
}
