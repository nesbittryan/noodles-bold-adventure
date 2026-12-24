package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// Power is what a full wild meter is spent on.
type Power int

const (
	Tame    Power = iota
	Zoomies       // three times the damage, very fast, and whoever is in the way goes flying
	Feral         // nothing hurts, and claws instead of weapons
)

// Cloud is catnip hanging in the air. Whoever breathes it goes for the others.
type Cloud struct {
	Pos          V
	R, Age, Life float64
}

// Kitten runs along and helps. Nothing can happen to it.
type Kitten struct {
	Pos       V
	Yaw, Step float64
	Hop       float64 // how high it is off the ground
	up        float64
	Threw     float64
	wait      float64
}

const (
	zoomHurt   = 3.0
	zoomFast   = 1.55
	feralFast  = 1.3
	clawReach  = 3.4
	clawWide   = 1.0 // in radians, to each side
	clawWait   = 0.19
	clawHurt   = 85.0
	bumpHurt   = 45.0
	biteHurt   = 24.0
	blastHurt  = 90.0
	kittenHurt = 9.0
	kittenWait = 0.75
	blastEvery = 8 // this many in a row
)

// tough is how much more they can take by now. What the powers do goes up with it, so that they stay strong.
func (g *Game) tough() float64 { t := g.Threat(); return 1 + 0.12*t + 0.02*t*t }

// powers runs the wild meter, the clouds and the kittens.
func (g *Game) powers(in Input) {
	p := &g.P
	p.cloud = math.Max(0, p.cloud-Tick)
	p.blast = math.Max(0, p.blast-Tick)
	if p.Power != Tame {
		if p.PowerFor -= Tick; p.PowerFor <= 0 {
			p.Power, p.Wild, p.Daze = Tame, 0, math.Max(p.Daze, 1)
			g.say(Event{Kind: Calm})
		}
	} else if p.Wild >= 1 {
		if n := g.Perks[PerkZoom]; in.Zoom && n > 0 {
			g.start(Zoomies, 4.5+1.5*float64(n))
		} else if n := g.Perks[PerkFeral]; in.Feral && n > 0 {
			g.start(Feral, 4+2*float64(n))
		}
	}
	if p.Power == Zoomies {
		for _, f := range g.Foes {
			d := f.Pos.Sub(p.Pos)
			if f.Bumps = math.Max(0, f.Bumps-Tick); f.Bumps <= 0 && f.there() && d.Flat().Len() < f.R+p.R+0.6 && math.Abs(d.Y) < 1.8 {
				f.Bumps = 0.35
				g.hit(f, bumpHurt*g.tough(), f.Mid(), d.Flat().Unit().Up(0.5).Mul(14))
			}
		}
	}
	for _, c := range g.Clouds {
		c.Age += Tick
		for _, f := range g.Foes {
			if !f.Kind.Boss() && f.Pos.Sub(c.Pos).Len() < c.R+f.R {
				f.Mad = math.Max(f.Mad, 2.5)
			}
		}
	}
	g.Clouds = keep(g.Clouds, func(c *Cloud) bool { return c.Age < c.Life })
	g.kittens()
}

func (g *Game) start(what Power, long float64) {
	p := &g.P
	p.Power, p.PowerFor, p.PowerAll, p.Wait = what, long, long, 0
	g.say(Event{Kind: Wilder, At: p.Pos, N: int(what)})
}

// CanGoWild says whether there is anything to fill the meter for.
func (g *Game) CanGoWild() bool { return g.Perks[PerkZoom]+g.Perks[PerkFeral] > 0 }

// fill adds to the meter. The bigger the crowds, the more of them it takes.
func (g *Game) fill(f *Foe) {
	p := &g.P
	if !g.CanGoWild() || p.Power != Tame || p.Wild >= 1 {
		return
	}
	much := 1 / (15 + 3.5*g.Threat())
	if f.Kind.Boss() {
		much = 1
	}
	if p.Wild = math.Min(1, p.Wild+much); p.Wild >= 1 {
		g.say(Event{Kind: Ready})
	}
}

// swipe is all there is to do when feral.
func (g *Game) swipe(in Input) {
	p := &g.P
	if !in.Fire || p.Wait > 0 {
		return
	}
	p.Wait = clawWait
	p.claw = 1 - p.claw
	eye, way := p.Pos.Up(Eye), vec.Dir(p.Yaw, p.Pitch)
	g.say(Event{Kind: Swipe, At: eye, To: way, N: p.claw})
	var next *Foe
	near := 10.0
	for _, f := range g.Foes {
		to := f.Mid().Sub(eye)
		d := math.Max(0, to.Len()-f.R)
		off := math.Acos(vec.Clamp(to.Unit().Dot(way), -1, 1)) - math.Atan2(f.R, to.Len())
		if off > clawWide || !g.Arena.Sees(eye, f.Mid()) {
			continue
		}
		if d < clawReach {
			g.hit(f, clawHurt*g.tough(), f.Mid(), way.Flat().Unit().Up(0.3).Mul(5))
		}
		if off < 0.5 && d < near {
			next, near = f, d
		}
	}
	if next != nil && near > 1.5 { // leap at them
		to := next.Pos.Sub(p.Pos).Flat().Unit()
		if !g.gap(&Foe{Body: p.Body}, next.Pos.Sub(p.Pos).Flat()) {
			p.Vel.X, p.Vel.Z = to.X*17, to.Z*17
		}
	}
}

// catnip is left behind by a pounce.
func (g *Game) catnip() {
	n := float64(g.Perks[PerkCatnip])
	if p := &g.P; n > 0 && p.cloud <= 0 {
		p.cloud = 7 - 1.3*n
		c := &Cloud{Pos: p.Pos.Up(0.7), R: 1.15 * (2.7 + 0.5*n), Life: 3 + 0.7*n}
		g.Clouds = append(g.Clouds, c)
		g.say(Event{Kind: Whiff, At: c.Pos})
	}
}

// dotted is running after a red dot, which goes away from the cat.
func (g *Game) dotted(f *Foe, speed float64) V {
	f.Mode, f.Wait = Walk, math.Max(f.Wait, 0.4)
	way := f.Pos.Sub(g.P.Pos).Flat().Unit()
	if g.brink(f, way) {
		way = V{}
	}
	steer(f, way, speed, 9)
	return f.Pos.Add(f.Pos.Sub(g.P.Pos).Flat())
}

// riot is what somebody does who has breathed catnip.
func (g *Game) riot(f *Foe, speed float64) V {
	f.Mode, f.stuck, f.turn = Walk, 0, 0
	f.Wait = math.Max(f.Wait, 0.8)
	f.Bite = math.Max(0, f.Bite-Tick)
	var at *Foe
	near := 18.0
	for _, o := range g.Foes {
		if d := o.Mid().Sub(f.Mid()).Len() - o.R; o != f && o.there() && d < near && g.Arena.Sees(f.Mid(), o.Mid()) {
			at, near = o, d
		}
	}
	if at == nil {
		g.run(f, f.Pos, speed)
		return f.Pos.Sub(vec.Dir(f.Yaw+1, 0))
	}
	g.run(f, at.Pos, speed)
	if near < f.R+0.8 && f.Bite <= 0 {
		f.Bite = 0.4
		g.damage(at, biteHurt*g.tough(), at.Mid(), at.Pos.Sub(f.Pos).Flat().Unit().Mul(3))
	}
	return at.Pos
}

// boast is the blast that a long combo sets off.
func (g *Game) boast() {
	p := &g.P
	n := float64(g.Perks[PerkBlast])
	if n == 0 || p.blast > 0 {
		return
	}
	p.blast = 2.5
	wide := 7 + 2*n
	at := p.Pos.Up(0.6)
	g.say(Event{Kind: Blast, At: at, N: int(wide * 10)})
	for _, f := range g.Foes {
		if to := f.Mid().Sub(at); to.Len()-f.R < wide {
			g.hit(f, blastHurt*g.tough()*(0.7+0.3*n), f.Mid(), to.Flat().Unit().Up(0.4).Mul(12))
		}
	}
}

func (g *Game) kittens() {
	p := &g.P
	for len(g.Kittens) < g.Perks[PerkKitten] {
		g.Kittens = append(g.Kittens, &Kitten{Pos: p.Pos, Yaw: p.Yaw, wait: 1 + float64(len(g.Kittens))*0.25})
	}
	for i, k := range g.Kittens {
		side := [3]float64{-0.62, 0.62, -0.3}[i%3]
		goal := p.Pos.Add(vec.Dir(p.Yaw+side, 0).Mul([3]float64{3.2, 3.4, 5.2}[i%3]))
		if h := g.Arena.Height(goal.X, goal.Z); h == nowhere || math.Abs(h-p.Pos.Y) > 1.4 || !g.Arena.Sees(p.Pos.Up(0.6), goal.Up(0.6)) {
			goal = p.Pos.Sub(vec.Dir(p.Yaw+side*1.5, 0).Mul(0.9)) // there is no room: stay close
		}
		was := k.Pos
		to := goal.Sub(k.Pos).Flat()
		if to.Len() > 14 {
			k.Pos = goal
		} else if to.Len() > 0.35 {
			k.Pos = k.Pos.Add(to.Mul(math.Min(1, 5*Tick)))
		}
		floor := g.Arena.Height(k.Pos.X, k.Pos.Z)
		if floor == nowhere || floor > p.Pos.Y+1.6 {
			floor = p.Pos.Y
		}
		k.Pos.Y += (floor - k.Pos.Y) * math.Min(1, 14*Tick)
		fast := k.Pos.Sub(was).Flat().Len()
		k.Step += fast
		if k.Hop <= 0 && (math.Abs(floor-k.Pos.Y) > 0.3 || (fast > 0.02 && g.chance() < 0.01)) {
			k.up = 4
		}
		if k.up != 0 || k.Hop > 0 {
			k.up -= 20 * Tick
			if k.Hop += k.up * Tick; k.Hop <= 0 {
				k.Hop, k.up = 0, 0
			}
		}
		face := p.Yaw
		if fast > 0.01 {
			face = vec.Yaw(to)
		}
		k.wait -= Tick
		k.Threw = math.Max(0, k.Threw-Tick)
		head := k.Pos.Up(0.6 + k.Hop)
		if at := g.closest(head, nil); at != nil && at.Mid().Sub(head).Len() < 20 {
			face = vec.Yaw(at.Mid().Sub(head))
			if k.wait <= 0 {
				k.wait, k.Threw = kittenWait, 0.2
				fast := Arms[Hairball].Speed * 0.7
				to := at.Mid().Add(at.Vel.Mul(at.Mid().Sub(head).Len() / fast)).Sub(head).Unit()
				g.Shots = append(g.Shots, &Shot{Gun: Hairball, Pos: head, Vel: to.Mul(fast), Life: 1.2, R: 0.13, Hurt: kittenHurt * g.tough()})
				g.say(Event{Kind: Mew, At: head})
			}
		}
		k.Yaw += vec.Clamp(vec.Turn(k.Yaw, face), -9*Tick, 9*Tick)
	}
}
