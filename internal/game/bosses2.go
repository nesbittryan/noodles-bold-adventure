package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// The bosses that live indoors, and what they can do. The rest of them are in bosses.go.
const (
	Toasts = iota // the toaster: burning slices, which go on burning where they come down
	Lever         // and a jump with a wave along the counter
)
const (
	Tumble = iota // the sock monster: rolls about, from wall to wall
	Socks
)
const (
	Bark  = iota // the dog in the cone
	Fetch        // it runs at the cat
)
const (
	Slap = iota // the octopus, with its arms
	Squirt
)
const (
	March = iota // the nutcracker
	Volley
)

const (
	burns    = 2.6  // how long a slice of toast burns on the floor
	burnWide = 1.0  // and how far
	SlapWait = 0.9  // how long there is between the shadow and the arm
	slapWide = 1.75 // how far it reaches
	AllArms  = 8
)

// chase walks towards the cat, or round it when it is close enough.
func (g *Game) chase(f *Foe, flat V, far, dist, speed float64) {
	way := flat.Unit()
	if f.Bumped {
		f.side = -f.side
	}
	walk := V{X: -way.Z, Z: way.X}.Mul(f.side)
	if far > dist+4 || !g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) {
		walk = g.path(f, g.walk, 1.3)
	} else if far < dist {
		walk = walk.Sub(way).Unit()
	}
	if g.brink(f, walk) {
		f.side, walk = -f.side, V{}
	}
	steer(f, walk, speed*(1+0.12*float64(f.Part)), 5)
}

func (g *Game) toaster(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	switch f.Mode {
	case Walk: // it can only hop
		g.chase(f, flat, far, 8, speed)
		if f.Ground {
			f.Vel.Y = 4.2
			g.say(Event{Kind: Land, At: f.Pos})
		}
		if f.Wait <= 0 && far < 24 {
			if g.Arena.Sees(f.Mid(), p.Pos.Up(0.7)) && far < 15 {
				g.plan(f, 0.7, Toasts, Lever)
			} else {
				g.plan(f, 0.7, Toasts)
			}
		}
	case Aim:
		steer(f, V{}, 0, 9)
		if f.For > 0 {
			break
		}
		f.Mode, f.Wait = Walk, 1.9-0.35*float64(f.Part)
		if f.Plan == Lever {
			g.leap(f)
			break
		}
		for i := range 4 + 2*f.Part {
			to := p.Pos.Add(p.Vel.Flat().Mul(0.6))
			if i > 0 {
				to = to.Add(V{X: g.spread(6), Z: g.spread(6)})
			}
			from := f.Pos.Up(f.H)
			g.throwIt(f, Toast, from, g.lob(from, to.Up(0.1), 1.1+0.12*float64(i), 1), 0.34, 1)
		}
		f.Threw = 0.4
		g.say(Event{Kind: Throw, At: f.Mid(), N: 1})
	case Leap:
		if g.landed(f) {
			if f.Part > 0 { // and another one after it
				g.Shots = append(g.Shots, &Shot{Foe: true, Ring: true, Pos: f.Pos, R: -6, Life: 2.4})
			}
			g.rest(f, 1.9) // the lever is stuck
		}
	case Rest:
		steer(f, V{}, 0, 6)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.7
		}
		return face, 0
	}
	return face, 5
}

func (g *Game) sockMonster(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	if n := int((1 - f.HP/f.Full) * 9); n > f.Lost { // it comes apart
		f.Lost = n
		if g.count(Sock) < 9 {
			o := g.addFoe(Sock, f.Pos.Up(1))
			o.Vel = vec.Dir(g.chance()*6, 0).Mul(7).Up(7)
		}
	}
	switch f.Mode {
	case Walk:
		g.chase(f, flat, far, 7, speed)
		if f.Wait <= 0 && far < 22 && g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) {
			g.plan(f, 0.75, Tumble, Socks)
		}
	case Aim:
		steer(f, V{}, 0, 9)
		f.Way = flat.Unit()
		if f.For > 0 {
			break
		}
		f.Mode, f.Wait = Walk, 1.8-0.35*float64(f.Part)
		if f.Plan == Socks {
			g.fan(f, Stinker, 2+f.Part, 0.2, 21, 0.34, 0.1)
			break
		}
		f.Mode, f.For, f.tries = Rush, 5, 0
		g.say(Event{Kind: Roll, At: f.Mid()})
	case Rush:
		steer(f, f.Way, (15+1.5*float64(f.Part))*g.Mood.Fast, 9)
		face = vec.Yaw(f.Way)
		if f.Bumped || g.brink(f, f.Way) { // off in another direction, and more or less at the cat
			if f.tries++; f.tries > 3+f.Part {
				g.rest(f, 2.4)
				break
			}
			f.Way = vec.Dir(vec.Yaw(flat)+g.spread(0.45), 0)
			f.Vel = f.Way.Mul(8).Up(4)
			g.say(Event{Kind: Slam, At: f.Pos, N: 1})
		} else if f.For <= 0 {
			g.rest(f, 1.6)
		}
	case Rest:
		steer(f, V{}, 0, 5)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.8
		}
		return face, 0
	}
	return face, 5
}

func (g *Game) count(k FoeKind) (n int) {
	for _, f := range g.Foes {
		if f.Kind == k {
			n++
		}
	}
	return
}

// stray is a sock on its own. It hops after the cat.
func (g *Game) stray(f *Foe, far, speed float64) {
	way := g.path(f, g.walk, 1.3)
	if g.brink(f, way) {
		way = V{}
	}
	steer(f, way, speed, 5)
	if f.Ground {
		f.Vel.Y = 4.5
		if far < 5 || f.Bumped {
			f.Vel.Y = 7.4
		}
	}
}

// The cone keeps everything off that comes from in front.
func (g *Game) collar(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	switch f.Mode {
	case Walk:
		g.chase(f, flat, far, 6, speed)
		if f.Wait <= 0 && far < 20 && g.Arena.Sees(f.Mid(), p.Pos.Up(0.7)) {
			g.plan(f, 0.7, Bark, Fetch)
		}
		return face, 1.7 // it is slow to turn round with that thing on
	case Aim:
		steer(f, V{}, 0, 9)
		if f.Way = vec.Dir(f.Yaw, 0); f.For > 0 {
			return face, 2.4
		}
		f.Mode, f.For, f.tries = Rush, 1.5, 0
		if f.Plan == Fetch {
			g.say(Event{Kind: Roll, At: f.Mid()})
		}
	case Rush:
		if f.Plan == Bark { // woof, woof, woof
			steer(f, V{}, 0, 9)
			if f.For < 1.5-0.42*float64(f.tries) {
				f.tries++
				g.fan(f, Woof, 1+f.Part/2, 0.3, 19, 0.55, 0)
			}
			if f.tries > 2+f.Part/2 {
				f.Mode, f.Wait = Walk, 1.6-0.3*float64(f.Part)
			}
			return face, 1.7
		}
		steer(f, f.Way, 20*g.Mood.Fast, 6)
		face = vec.Yaw(f.Way)
		if f.Bumped && f.For < 1.35 {
			f.Vel = f.Way.Mul(-4)
			g.rest(f, 2.6) // the cone got stuck on something
		} else if f.For <= 0 || g.brink(f, f.Way) {
			g.rest(f, 1.3)
		}
	case Rest:
		steer(f, V{}, 0, 5)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.7
		}
		return face, 0
	}
	return face, 5
}

// shields says whether the cone is in the way of something that comes along like this.
func (f *Foe) shields(way V) bool {
	return (f.Kind == Collar || f.Kind == Beetle && f.Mad <= 0 && f.Held <= 0) && f.Mode != Rest && way.Flat().Unit().Dot(vec.Dir(f.Yaw, 0)) < -0.35
}

// back sends a shot back to where it came from. Most of them are lost on the way.
func (g *Game) back(s *Shot, f *Foe, at V) {
	g.say(Event{Kind: Block, At: at, Foe: f.Kind})
	if s.dead = true; f.Kind != Collar || g.chance() > 0.25 {
		return
	}
	to := g.P.Pos.Up(0.7).Add(V{X: g.spread(1.2), Y: g.spread(0.6), Z: g.spread(1.2)}).Sub(at).Unit()
	g.Shots = append(g.Shots, &Shot{Foe: true, What: Returned, Gun: s.Gun, Pos: at.Add(to.Mul(0.3)), Vel: to.Mul(24 * g.Mood.Fast), Life: 2, R: 0.18})
}

// Limbs is how many arms the octopus has left.
func (f *Foe) Limbs() int { return int(math.Ceil(f.HP / f.Full * AllArms)) }

func (g *Game) octopus(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	if n := AllArms - f.Limbs(); n > f.Lost && f.HP > 0 {
		f.Lost = n
		g.say(Event{Kind: Limb, At: f.Pos.Up(0.5), Foe: f.Kind})
		g.Pickups = append(g.Pickups, &Pickup{Kind: Orb, Pos: f.Pos.Up(1), Vel: 5})
	}
	switch f.Mode {
	case Walk:
		g.chase(f, flat, far, 9, speed)
		if f.Wait <= 0 && far < 24 {
			if g.Arena.Sees(f.Mid(), p.Pos.Up(0.7)) {
				g.plan(f, 0.7, Slap, Squirt)
			} else {
				g.plan(f, 0.7, Slap)
			}
		}
	case Aim:
		steer(f, V{}, 0, 9)
		if f.For > 0 {
			break
		}
		if f.Plan == Squirt {
			g.fan(f, Ink, 3+f.Part, 0.17, 18, 0.32, 0.05)
			f.Mode, f.Wait = Walk, 1.5-0.3*float64(f.Part)
			break
		}
		f.Mode, f.tries = Rush, 3+f.Part
		f.For = 0.45 * float64(f.tries)
	case Rush: // one arm after the other
		steer(f, V{}, 0, 9)
		if f.For < 0.45*float64(f.tries-1) {
			f.tries--
			at := p.Pos.Add(p.Vel.Flat().Mul(SlapWait * 0.7 * g.chance()))
			if floor := g.Arena.Height(at.X, at.Z); floor != nowhere && floor < p.Pos.Y+1 {
				at.Y = floor
			}
			g.Shots = append(g.Shots, &Shot{Foe: true, What: Tentacle, Pos: at, R: slapWide, Life: SlapWait + 0.5, Off: f.Pos.Sub(at)})
		}
		if f.For <= 0 {
			g.rest(f, 2)
		}
	case Rest:
		steer(f, V{}, 0, 6)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.8
		}
		return face, 0
	}
	return face, 5
}

func (g *Game) nutcracker(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	sees := g.Arena.Sees(f.Pos.Up(f.H*0.8), p.Pos.Up(0.7))
	switch f.Mode {
	case Walk: // always forwards
		way := g.path(f, g.walk, 1.3)
		if g.brink(f, way) || far < 4 {
			way = V{}
		}
		steer(f, way, speed*(1+0.15*float64(f.Part)), 6)
		if f.Bumped && f.Ground {
			f.Vel.Y = 7.4
		}
		if f.Wait <= 0 && far < 26 && sees {
			g.plan(f, 0.75, March, Volley)
		}
	case Aim:
		steer(f, V{}, 0, 9)
		if f.For > 0 {
			break
		}
		f.Mode, f.For, f.tries = Rush, 4+0.5*float64(f.Part), 0
		f.Way = flat.Unit()
	case Rush:
		if f.Plan == Volley {
			steer(f, V{}, 0, 9)
			if f.Wait <= 0 {
				f.Wait = 0.4
				from, fast := f.Pos.Up(f.H*0.8), 27*g.Mood.Fast
				to := p.Pos.Up(0.6).Add(p.Vel.Flat().Mul(0.7 * far / fast)).Sub(from)
				g.throwIt(f, Nut, from, to.Unit().Mul(fast), 0.34, 0)
				f.Threw = 0.2
				g.say(Event{Kind: Throw, At: from})
				f.tries++
			}
			if f.tries > 2+f.Part {
				f.Mode, f.Wait = Walk, 1.7-0.3*float64(f.Part)
			}
			break
		}
		// left, right, left, right, and its jaws go up and down
		f.Way = f.Way.To(g.path(f, g.walk, 1.3), 2.4*Tick).Unit()
		if g.brink(f, f.Way) {
			f.For = 0
		}
		steer(f, f.Way, (9.6+0.6*float64(f.Part))*g.Mood.Fast, 8)
		if f.Bumped && f.Ground {
			f.Vel.Y = 7.4
		}
		if f.For <= 0 {
			g.rest(f, 2.4) // its jaw is stuck
		}
	case Rest:
		steer(f, V{}, 0, 6)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.7
		}
		return face, 0
	}
	return face, 5
}

// special moves what somebody threw, if it is not something that just flies. It says whether it was.
func (g *Game) special(s *Shot) bool {
	p := &g.P
	d := p.Pos.Sub(s.Pos)
	switch s.What {
	case Flame:
		if d.Flat().Len() < burnWide+p.R*0.5 && d.Y > -0.6 && d.Y < 0.6 {
			g.hurt(s.Pos)
		}
		return true
	case Blow:
		if s.Age < 0 {
			return true
		}
		if s.Sits = s.Sits || g.settle(s); !s.Sits {
			s.dead = true
			return true
		}
		if s.Age >= BlowWait && s.Hops == 0 {
			s.Hops = 1
			g.say(Event{Kind: Crash, At: s.Pos, Text: g.Arena.Look})
			if d.Flat().Len() < s.R && d.Y > -0.8 && d.Y < 1.6 {
				g.hurt(s.Pos)
			}
		}
		return true
	case Tentacle:
		if s.Age >= SlapWait && s.Age < SlapWait+0.12 {
			if s.Hops == 0 {
				s.Hops = 1
				g.say(Event{Kind: Slam, At: s.Pos, N: 1})
			}
			if d.Flat().Len() < s.R && math.Abs(d.Y) < 1.3 {
				g.hurt(s.Pos)
			}
		}
		return true
	}
	return false
}

// strikes is what happens to something that was thrown when it hits a wall or the floor. It says whether anything is left.
func (g *Game) strikes(s *Shot, face V) bool {
	switch s.What {
	case Toast, Ember:
		if face.Y > 0.5 {
			g.say(Event{Kind: Puff, At: s.Pos, N: -1, Missile: s.What})
			s.What, s.Age, s.Life, s.Vel = Flame, 0, burns, V{}
			return true
		}
	case Nut: // it cracks
		for i := range 4 {
			way := face.Mul(4).Add(vec.Dir(float64(i)*1.6+g.chance(), 0).Mul(5)).Up(4)
			g.Shots = append(g.Shots, &Shot{Foe: true, What: Shell, Pos: s.Pos.Add(face.Mul(0.3)), Vel: way, Life: 2, R: 0.15, Drop: 0.8})
		}
	}
	return false
}
