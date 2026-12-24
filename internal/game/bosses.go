package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// Every kind of place has a boss of its own. The thief has none, and raids the others, see Raided.
var lairs = map[string]FoeKind{"garden": Sprinkler, "roofs": Queen, "moon": Mothership, "oak": Owl,
	"kitchen": Toaster, "laundry": SockMonster, "vet": Collar, "aquarium": Octopus, "christmas": Nutcracker}

// Lair is where a boss lives, or empty for the one that lives nowhere.
func Lair(k FoeKind) string {
	for look, who := range lairs {
		if who == k {
			return look
		}
	}
	return ""
}

// Boss says whether this is one of the big ones.
func (k FoeKind) Boss() bool { return k >= Thief && k < Sock }

// flies says whether nothing pulls it down just now.
func (f *Foe) flies() bool {
	switch f.Kind {
	case Pigeon, Mothership, Wasp, Piranha, Puffer, Jellyfish:
		return true
	case Queen, Owl, Syringe:
		return f.Mode != Rest
	}
	return false
}

// there says whether it can be hit.
func (f *Foe) there() bool { return f.HP > 0 && f.Mode != Under }

// What the thief can do.
const (
	Fan = iota
	Circle
	Charge
	Stomp
)

// And what the others can do.
const (
	Sweep = iota // the sprinkler: jets of water going round
	Spit         // and water that comes down from above
)
const (
	Dive = iota // the queen
	Flock
	Plumes
)
const (
	Suck = iota // the mothership
	Dust
)
const (
	Swoop = iota // the owl, in the dark
	Quills
)

// helpers is who comes when a boss gets crosser, the first and the second time. The thief takes whoever lives there.
var helpers = map[FoeKind][2][]FoeKind{
	Sprinkler:   {{Wasp, Wasp, Wasp, Hedgehog}, {Mole, Mole, Hedgehog, Wasp, Wasp}},
	Queen:       {{Pigeon, Pigeon, Pigeon}, {Pigeon, Pigeon, Pigeon, Rat, Rat, Rat}},
	Mothership:  {{Vacuum, SpaceMouse}, {Vacuum, SpaceMouse, SpaceMouse, Toad}},
	Owl:         {{Squirrel, Squirrel, Spider, Spider}, {Beetle, Spider, Spider, Spider, Squirrel}},
	Toaster:     {{Ant, Ant, Ant, Ant, Chili}, {Popcorn, Popcorn, Popcorn, Chili, Chili}},
	SockMonster: {{Sock, Sock, DustBunny}, {Sock, Sock, Sock, Iron}},
	Collar:      {{Flea, Flea, Flea, Flea}, {Syringe, PillBottle, Flea, Flea, Flea}},
	Octopus:     {{Piranha, Piranha, Piranha}, {Puffer, Jellyfish, Piranha, Piranha}},
	Nutcracker:  {{Gingerbread, Gingerbread, Bauble}, {Snowman, Snowman, Gingerbread, Gingerbread}},
}

// boss decides what a big one does next. It says which way it looks, and how fast it turns.
func (g *Game) boss(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	part := 0
	if f.HP < f.Full*2/3 {
		part = 1
	}
	if f.HP < f.Full/3 {
		part = 2
	}
	if part > f.Part { // it gets crosser, and calls for help
		f.Part = part
		g.say(Event{Kind: Call, At: f.Mid(), N: part, Foe: f.Kind})
		come := helpers[f.Kind][part-1]
		if all := g.guests(); f.Kind == Thief && len(all) > 0 {
			come = []FoeKind{all[0].Kind, all[0].Kind, all[1].Kind, all[len(all)-1].Kind, all[0].Kind}[:3+part]
		}
		for i, k := range come {
			g.addFoe(k, g.Arena.Spawns[(i+1)%len(g.Arena.Spawns)])
		}
		g.Pickups = append(g.Pickups, &Pickup{Kind: Fish, Pos: g.Arena.Middle})
		g.rage(f)
	}
	if f.Fury > 0 {
		if f.Fury -= Tick; f.Fury > 0 {
			if f.Vel = f.Vel.To(V{}, math.Min(1, 6*Tick)); !f.flies() {
				f.Vel.Y = 0
			}
			return face, 0
		}
		f.Wait = 0.2
	}
	f.Wait -= Tick * 0.3 * float64(1+f.Part) // it gets less and less patient
	g.signature(f, far)
	if f.Pos.Y < -6 { // nobody gets rid of it like that
		f.Pos, f.Vel, f.Mode, f.For = g.away(), V{}, Rest, 1
		if f.flies() {
			f.Pos.Y += 5
		}
		g.say(Event{Kind: Arrive, At: f.Mid(), Foe: f.Kind})
	}
	g.unstick(f, far)
	switch f.Kind {
	case Sprinkler:
		return g.sprinkler(f, far, face)
	case Queen:
		return g.queen(f, flat, far, speed, face)
	case Mothership:
		return g.mothership(f, flat, far, speed, face)
	case Owl:
		return g.owl(f, flat, far, speed, face)
	case Toaster:
		return g.toaster(f, flat, far, speed, face)
	case SockMonster:
		return g.sockMonster(f, flat, far, speed, face)
	case Collar:
		return g.collar(f, flat, far, speed, face)
	case Octopus:
		return g.octopus(f, flat, far, speed, face)
	case Nutcracker:
		return g.nutcracker(f, flat, far, speed, face)
	}
	return g.thief(f, flat, far, speed, face)
}

// shove squeezes the cat out from under a boss, or it would see nothing but the inside of it.
func (g *Game) shove() {
	p := &g.P
	for _, f := range g.Foes {
		d := p.Pos.Sub(f.Pos)
		if !f.Kind.Boss() || f.HP <= 0 || f.Mode == Under || p.Dash > 0 || d.Y < -p.H || d.Y > f.R*2 || d.Flat().Len() > f.R+0.3 {
			continue
		}
		way := d.Flat().Unit()
		if d.Flat().Len() < 0.05 {
			way = vec.Dir(f.Yaw, 0)
		}
		p.Vel = p.Vel.Add(way.Mul(130 * Tick))
	}
}

// unstick lets a big one come in somewhere else, when it does not get to the cat for a long time.
func (g *Game) unstick(f *Foe, far float64) {
	if f.stuck += Tick; f.Kind == Sprinkler || f.stuck < 5 {
		return
	}
	still := f.Pos.Sub(f.last).Flat().Len() < 1.5 && !g.Arena.Sees(f.Mid(), g.P.Pos.Up(0.7)) && far > 4
	f.stuck, f.last = 0, f.Pos
	if still && f.Mode == Walk {
		g.say(Event{Kind: Puff, At: f.Mid(), N: -1})
		f.Pos, f.Vel = g.away(), V{}
		if f.flies() {
			f.Pos.Y += 5
		}
		f.last = f.Pos
		g.say(Event{Kind: Arrive, At: f.Mid(), Foe: f.Kind})
	}
}

// plan picks what to do next, but not the same thing twice unless there is nothing else.
func (g *Game) plan(f *Foe, long float64, options ...int) {
	last := f.Plan
	for range 9 {
		if f.Plan = options[g.rnd.IntN(len(options))]; f.Plan != last {
			break
		}
	}
	f.Mode, f.For = Aim, long*(1-0.1*float64(f.Part))/math.Sqrt(g.Mood.Rate)
	g.say(Event{Kind: Warn, At: f.Mid(), Foe: f.Kind, N: f.Plan})
}

// rest is when to hit it.
func (g *Game) rest(f *Foe, long float64) {
	f.Mode, f.For = Rest, long
	g.say(Event{Kind: Stun, At: f.Mid(), Foe: f.Kind})
}

func (g *Game) throwIt(f *Foe, what Missile, from, vel V, r, drop float64) *Shot {
	s := &Shot{Foe: true, What: what, Pos: from, Vel: vel, Life: 5, R: r, Drop: drop}
	g.Shots = append(g.Shots, s)
	return s
}

// lob is how fast to throw something so that it comes down at a spot after a while.
func (g *Game) lob(from, to V, long, drop float64) V {
	d := to.Sub(from)
	return V{X: d.X / long, Y: d.Y/long + 0.5*g.Arena.Gravity*drop*long, Z: d.Z / long}
}

// fan throws a few things at the cat at once, next to each other.
func (g *Game) fan(f *Foe, what Missile, n int, apart, speed, r, drop float64) {
	from := f.Mid()
	base := g.P.Pos.Up(0.6).Sub(from).Unit()
	for i := -n; i <= n; i++ {
		s, c := math.Sincos(float64(i) * apart)
		g.throwIt(f, what, from, V{X: base.X*c - base.Z*s, Y: base.Y, Z: base.X*s + base.Z*c}.Mul(speed*g.Mood.Fast), r, drop)
	}
	f.Threw = 0.3
	g.say(Event{Kind: Throw, At: from, N: 1})
}

// hover flies round the cat, so far away and so high above it.
func (g *Game) hover(f *Foe, flat V, far, dist, high, speed float64) {
	way := flat.Unit()
	if f.Bumped {
		f.side, f.turn = -f.side, 0.8
	}
	want := V{X: -way.Z, Z: way.X}.Mul(f.side).Add(way.Mul(vec.Clamp((far-dist)/4, -1.5, 1.5))).Unit().Mul(speed)
	want.Y = vec.Clamp((g.P.Pos.Y+high+math.Sin(f.Age*1.7)*0.5-f.Pos.Y)*2, -7, 7)
	if f.turn -= Tick; f.turn > 0 {
		want.Y = 6
	}
	f.Vel = f.Vel.To(want, math.Min(1, 4*Tick))
}

func (g *Game) stay(f *Foe) { f.Vel = f.Vel.To(V{}, math.Min(1, 5*Tick)) }

func (g *Game) thief(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p, part := &g.P, f.Part
	turnBy := 5.0
	switch f.Mode {
	case Walk:
		way := flat.Unit()
		across := V{X: -way.Z, Z: way.X}.Mul(f.side)
		if f.Bumped {
			f.side = -f.side
		}
		if far > 14 || !g.Arena.Sees(f.Mid(), p.Pos.Up(0.7)) {
			across = g.path(f, g.walk, 1.3)
		} else if far < 7 {
			across = across.Sub(way).Unit()
		}
		steer(f, across, speed*(1+0.15*float64(part)), 4)
		if f.Wait <= 0 {
			options := []int{Fan, Fan, Charge}
			if part > 0 {
				options = []int{Fan, Circle, Charge, Stomp}
			}
			last := f.Plan
			for f.Plan = options[g.rnd.IntN(len(options))]; f.Plan == last && f.Plan != Fan; {
				f.Plan = options[g.rnd.IntN(len(options))]
			}
			if !g.Arena.Sees(f.Mid(), p.Pos.Up(0.7)) {
				f.Plan = Circle
			}
			f.Mode, f.For = Aim, [...]float64{0.55, 0.7, 0.85, 0.6}[f.Plan]/math.Sqrt(g.Mood.Rate)
			g.say(Event{Kind: Warn, At: f.Mid(), Foe: Thief, N: f.Plan})
		}
	case Aim:
		steer(f, V{}, 0, 9)
		f.Way = flat.Unit()
		if f.For > 0 {
			break
		}
		f.Mode, f.Wait = Walk, 1.7-0.35*float64(part)
		switch f.Plan {
		case Fan:
			n := 2 + part
			base := p.Pos.Up(0.6).Sub(f.Pos.Up(f.H * 0.8)).Unit()
			for i := -n; i <= n; i++ {
				s, c := math.Sincos(float64(i) * 0.16)
				g.throwAcorn(f, V{X: base.X*c - base.Z*s, Y: base.Y + 0.02, Z: base.X*s + base.Z*c}, 23*g.Mood.Fast)
			}
			f.Threw = 0.3
			g.say(Event{Kind: Throw, At: f.Mid(), N: 1})
		case Circle:
			for i := range 18 {
				d := vec.Dir(float64(i)/18*2*math.Pi+f.Age, -0.06)
				g.throwAcorn(f, d, 15*g.Mood.Fast)
			}
			f.Threw = 0.3
			g.say(Event{Kind: Throw, At: f.Mid(), N: 1})
		case Charge:
			f.Mode, f.For = Rush, 1.7
			g.say(Event{Kind: Roll, At: f.Mid()})
		case Stomp:
			g.leap(f)
		}
	case Rush:
		steer(f, f.Way, 22*g.Mood.Fast, 6)
		face = vec.Yaw(f.Way)
		if f.Bumped && f.For < 1.5 { // into a wall: now is the time to hit it
			g.rest(f, 2.4)
			f.Vel = f.Way.Mul(-5)
		} else if f.For <= 0 || g.brink(f, f.Way) {
			f.Mode = Walk
		}
	case Leap:
		if g.landed(f) {
			f.Mode, f.Wait = Walk, 1.2-0.2*float64(part)
		}
	case Rest:
		steer(f, V{}, 0, 4)
		turnBy = 0
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.8
		}
	}
	return face, turnBy
}

// leap jumps to where the cat is. There is a wave along the ground where it comes down, see landed.
func (g *Game) leap(f *Foe) {
	f.Mode, f.For = Leap, 3
	f.Vel = g.P.Pos.Sub(f.Pos).Flat().Mul(0.85)
	f.Vel.Y = 14
	g.say(Event{Kind: Jump, At: f.Mid()})
}

func (g *Game) landed(f *Foe) bool {
	if !f.Ground || f.For > 2.8 {
		return false
	}
	f.Vel = V{}
	g.wave(f.Pos)
	return true
}

func (g *Game) wave(at V) {
	g.Shots = append(g.Shots, &Shot{Foe: true, Ring: true, Pos: at, R: 1, Life: 1.9})
	g.say(Event{Kind: Slam, At: at})
}

// The sprinkler king stands still, but not for long: it goes under, and comes up somewhere else.
const (
	jetHigh = 0.55
	jetFar  = 13.0
)

func (g *Game) sprinkler(f *Foe, far, face float64) (float64, float64) {
	p := &g.P
	f.Vel.X, f.Vel.Z = 0, 0
	turnBy := 6.0
	switch f.Mode {
	case Walk:
		if f.Wait > 0 {
			break
		}
		if f.tries++; f.tries > 2 || far > jetFar || !g.Arena.Sees(f.Mid(), p.Pos.Up(0.7)) {
			g.say(Event{Kind: Slam, At: f.Pos, Foe: f.Kind, N: 1})
			f.Mode, f.For, f.tries = Under, 1.4-0.15*float64(f.Part), 0
			f.Pos = g.burrow(f.Pos)
			break
		}
		g.plan(f, 0.7, Sweep, Spit)
	case Aim:
		if f.Spin = f.Yaw + math.Pi/float64(2+f.Part); f.For > 0 { // the jets begin on both sides of the cat
			break
		}
		if f.Plan == Sweep {
			f.Mode, f.For = Rush, 4.5
			f.side = -f.side
			break
		}
		for i := range 7 + 3*f.Part {
			to := p.Pos.Add(p.Vel.Flat().Mul(0.5))
			if i > 0 {
				to = to.Add(V{X: g.spread(5), Z: g.spread(5)})
			}
			from := f.Pos.Up(f.H)
			g.throwIt(f, Water, from, g.lob(from, to, 0.95+0.05*float64(i), 1), 0.32, 1)
		}
		f.Threw = 0.3
		g.say(Event{Kind: Throw, At: f.Mid(), N: 1})
		f.Mode, f.Wait = Walk, 1.1-0.25*float64(f.Part)
	case Rush:
		turnBy = 0
		f.Spin += f.side * (0.95 + 0.15*float64(f.Part)) * g.Mood.Fast * Tick
		for _, j := range g.Jets(f) {
			way := j[1].Sub(j[0])
			d := p.Pos.Sub(j[0]).Flat()
			along := d.Dot(way.Unit())
			if high := p.Pos.Y - j[0].Y; along > 0 && along < way.Len() && high < 0.2 && high > -p.H && d.Sub(way.Unit().Mul(along)).Len() < p.R+0.15 {
				g.hurt(f.Mid())
			}
		}
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.9
		}
	case Rest:
		turnBy = 0
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 0.4
		}
	case Under:
		if f.For > 0 {
			break
		}
		g.say(Event{Kind: Slam, At: f.Pos, Foe: f.Kind})
		if d := p.Pos.Sub(f.Pos); d.Len() < f.R+1.2 {
			g.hurt(f.Mid())
			p.Vel = p.Vel.Add(d.Flat().Unit().Mul(9)).Up(5)
		}
		g.rest(f, 1.6)
	}
	return face, turnBy
}

// Jets is where the water of a sprinkler goes just now: from and to.
func (g *Game) Jets(f *Foe) (out [][2]V) {
	if f.Kind != Sprinkler || f.Mode != Rush {
		return
	}
	n := 2 + f.Part
	for i := range n {
		from, way := f.Pos.Up(jetHigh), vec.Dir(f.Spin+float64(i)/float64(n)*2*math.Pi, 0)
		t, _, _ := g.Arena.Ray(from, way, jetFar)
		out = append(out, [2]V{from, from.Add(way.Mul(t))})
	}
	return
}

// burrow is where to come up again: in sight of the cat, but not right on top of it.
func (g *Game) burrow(now V) V {
	best, spot := math.Inf(1), now
	for _, s := range g.Arena.Spawns {
		d := s.Sub(g.P.Pos).Len()
		if s.Y > 0.3 || s.Sub(now).Len() < 4 || d < 4 {
			continue
		}
		if d = math.Abs(d-8) + g.chance()*3; !g.Arena.Sees(s.Up(1.5), g.P.Pos.Up(0.7)) {
			d += 12
		}
		if d < best {
			best, spot = d, s
		}
	}
	return spot
}

// The pigeon queen stays up there, except when she dives and gets her beak stuck.
func (g *Game) queen(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	to := p.Pos.Up(0.3).Sub(f.Mid())
	switch f.Mode {
	case Walk:
		g.hover(f, flat, far, 10, 5.5, speed*(1+0.12*float64(f.Part)))
		if f.Wait <= 0 && far < 24 && g.Arena.Sees(f.Mid(), p.Pos.Up(0.7)) {
			if f.Part == 0 {
				g.plan(f, 0.75, Dive, Flock)
			} else {
				g.plan(f, 0.65, Dive, Flock, Plumes)
			}
		}
	case Aim:
		g.stay(f)
		f.Way = to.Unit()
		if f.For > 0 {
			break
		}
		f.Mode, f.Wait = Walk, 1.8-0.35*float64(f.Part)
		switch f.Plan {
		case Dive:
			f.Mode, f.For = Rush, 1.6
			g.say(Event{Kind: Roll, At: f.Mid()})
		case Flock: // in formation, like geese
			fast := 17 * g.Mood.Fast
			way := p.Pos.Up(0.6).Add(p.Vel.Flat().Mul(0.35 * to.Len() / fast)).Sub(f.Mid()).Unit()
			side := way.Cross(V{Y: 1}).Unit()
			n := 2 + f.Part
			for i := -n; i <= n; i++ {
				k := float64(i)
				g.throwIt(f, Bird, f.Mid().Add(side.Mul(k*1.25)).Sub(way.Mul(math.Abs(k)*0.9)), way.Mul(fast), 0.36, 0)
			}
			g.say(Event{Kind: Throw, At: f.Mid(), N: 1})
		case Plumes:
			g.fan(f, Feather, 5+f.Part, 0.13, 20, 0.2, 0)
		}
	case Rush:
		f.Way = f.Way.To(to.Unit(), 0.8*Tick).Unit()
		f.Vel = f.Vel.To(f.Way.Mul(25*g.Mood.Fast), math.Min(1, 8*Tick))
		face = vec.Yaw(f.Way)
		switch {
		case f.Ground || f.Bumped:
			f.Vel = V{}
			g.rest(f, 2.8)
		case f.For <= 0 || f.Pos.Y < p.Pos.Y-1.5:
			f.Mode, f.Wait = Walk, 1
		}
	case Rest:
		steer(f, V{}, 0, 8)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 1.2
		}
		return face, 0
	}
	return face, 5
}

// The mothership swallows whatever is in front of it. Wool is more than it can take.
func (g *Game) mothership(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	sees := g.Arena.Sees(f.Mid(), p.Pos.Up(0.7))
	switch f.Mode {
	case Walk:
		g.hover(f, flat, far, 9, 2.8, speed*(1+0.15*float64(f.Part)))
		if f.Wait <= 0 && far < 20 && sees {
			g.plan(f, 0.8, Suck, Dust)
		}
	case Aim:
		g.stay(f)
		if f.For > 0 {
			break
		}
		f.Mode, f.Wait = Walk, 1.6-0.3*float64(f.Part)
		if f.Plan == Suck {
			f.Mode, f.For = Rush, 3.2+0.4*float64(f.Part)
			g.say(Event{Kind: Roll, At: f.Mid()})
		} else {
			g.fan(f, Fluff, 3+f.Part, 0.2, 15, 0.4, 0)
		}
	case Rush:
		want := flat.Unit().Mul(speed * 0.5)
		want.Y = vec.Clamp((p.Pos.Y+0.4-f.Pos.Y)*2, -4, 4)
		if f.Bumped {
			want.Y = 4
		}
		f.Vel = f.Vel.To(want, math.Min(1, 4*Tick))
		if pull := 1 - far/17; pull > 0 && sees && p.Dash <= 0 {
			p.Vel = p.Vel.Sub(flat.Unit().Mul(8.5 * pull * p.grip() * Tick))
			f.Threw = 0.1
		}
		for _, s := range g.Shots { // and everything else
			if to := f.Mid().Sub(s.Pos); !s.Foe && !s.Sits && to.Len() < 14 {
				s.Vel = s.Vel.To(to.Unit().Mul(s.Vel.Len()), math.Min(1, 6*Tick))
			}
		}
		if f.For <= 0 { // full
			g.rest(f, 1.5)
		}
	case Rest:
		g.stay(f)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 1
		}
		return face, 0
	}
	return face, 3
}

// swallow is what happens when a ball of wool gets into the mothership.
func (g *Game) swallow(f *Foe) {
	if f.Kind == Mothership && f.Mode == Rush {
		g.rest(f, 4)
	}
}

// The owl puts out the light before he comes down. He cannot stand anything bright.
func (g *Game) owl(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	to := p.Pos.Up(0.5).Sub(f.Mid())
	switch f.Mode {
	case Walk:
		g.hover(f, flat, far, 11, 4.8, speed*(1+0.12*float64(f.Part)))
		if f.Wait <= 0 && far < 26 {
			g.plan(f, 0.7, Swoop, Quills)
			if f.Plan == Swoop {
				f.For = 1.9
			}
		}
	case Aim:
		if f.Plan == Swoop && f.For > 0.5 { // he goes somewhere else while it gets dark
			g.hover(f, flat, far, 12, 4, speed*2.6)
		} else {
			g.stay(f)
		}
		f.Way = to.Unit()
		if f.For > 0 {
			break
		}
		f.Mode, f.Wait = Walk, 1.6-0.3*float64(f.Part)
		if f.Plan == Swoop {
			f.Mode, f.For = Rush, 1.4 // without a sound
		} else {
			g.fan(f, Feather, 4+2*f.Part, 0.15, 19, 0.2, 0)
		}
	case Rush:
		f.Way = f.Way.To(to.Unit(), 0.9*Tick).Unit()
		f.Vel = f.Vel.To(f.Way.Mul(24*g.Mood.Fast), math.Min(1, 8*Tick))
		face = vec.Yaw(f.Way)
		if f.For <= 0 || f.Ground || f.Bumped {
			f.Vel = f.Vel.Mul(0.2)
			g.rest(f, 1.9)
		}
	case Rest:
		steer(f, V{}, 0, 8)
		if f.For <= 0 {
			f.Mode, f.Wait = Walk, 1
		}
		return face, 0
	}
	return face, 5
}

// dazzle is what a fire does to the owl.
func (g *Game) dazzle(f *Foe) {
	if f.Kind == Owl && f.Mode != Rest {
		f.Vel = V{}
		g.rest(f, 3.4)
	}
}

// night makes it dark while the owl is about to come down, and light again after that.
func (g *Game) night() {
	want := 0.0
	for _, f := range g.Foes {
		if f.Kind == Owl && f.Plan == Swoop && (f.Mode == Aim || f.Mode == Rush) {
			want = 1
		}
	}
	k := 3.5
	if g.Dark > want { // or there is ink in its eyes
		k = 1.3
	}
	g.Dark += (want - g.Dark) * math.Min(1, k*Tick)
}

// rage is what happens between two parts of a fight: for a moment nothing hurts it, and a wave goes out from it.
func (g *Game) rage(f *Foe) {
	f.Fury, f.Next = 1.5, 0.8
	if f.Mode != Under {
		f.Mode, f.Wait = Walk, 0
	}
	if floor := g.Arena.Height(f.Pos.X, f.Pos.Z); floor != nowhere {
		g.wave(V{X: f.Pos.X, Y: floor, Z: f.Pos.Z})
	}
}

// How the blows of a boss come down, see signature.
type pattern int

const (
	scatter pattern = iota // all around the cat
	chasing                // one after the other, wherever the cat is by then
	row                    // from the boss to the cat, and on
	circle                 // around the cat, with a way out
)

var signatures = map[FoeKind]pattern{Thief: scatter, Sprinkler: chasing, Queen: row, Mothership: circle, Owl: scatter,
	Toaster: row, SockMonster: scatter, Collar: circle, Octopus: circle, Nutcracker: chasing}

const (
	BlowWait = 1.0 // how long there is between the ring on the floor and what comes down in it
	blowWide = 1.7
)

// signature is what every boss does besides everything else, once it has been hurt enough: something comes down all over
// the place. There is a ring on the floor where it will.
func (g *Game) signature(f *Foe, far float64) {
	if f.Part == 0 || f.Mode == Rest || far > 30 {
		return
	}
	if f.Next -= Tick * g.Mood.Rate; f.Next > 0 {
		return
	}
	f.Next = 8.5 - 2.5*float64(f.Part)
	p := &g.P
	g.say(Event{Kind: Warn, At: f.Mid(), Foe: f.Kind, N: -1})
	switch n := 4 + 2*f.Part; signatures[f.Kind] {
	case scatter:
		for i := range n + 2 {
			to := p.Pos.Add(p.Vel.Flat().Mul(0.5))
			if i > 0 {
				to = to.Add(vec.Dir(float64(i)*2.4+f.Age, 0).Mul(2.5 + 5*g.chance()))
			}
			g.blow(to, 0.08*float64(i), nil)
		}
	case chasing:
		for i := range n {
			g.blow(p.Pos, 0.4*float64(i), f)
		}
	case row:
		way := p.Pos.Sub(f.Pos).Flat().Unit()
		for i := range n + 3 {
			g.blow(f.Pos.Add(way.Mul(2+2.7*float64(i))), 0.12*float64(i), nil)
			if f.Part > 1 {
				g.blow(f.Pos.Add(vec.Dir(vec.Yaw(way)+0.5, 0).Mul(2+2.7*float64(i))), 0.12*float64(i), nil)
			}
		}
	case circle:
		out := g.rnd.IntN(8)
		for i := range 8 {
			if i != out && i != (out+1)%8 {
				g.blow(p.Pos.Add(vec.Dir(float64(i)*math.Pi/4, 0).Mul(3.4)), 0, nil)
			}
		}
		g.blow(p.Pos, 0.35, nil)
	}
}

// blow lets something come down at a spot after so long. With after, the spot is where the cat is when the ring appears.
func (g *Game) blow(at V, later float64, after *Foe) {
	g.Shots = append(g.Shots, &Shot{Foe: true, What: Blow, Pos: at, R: blowWide, Age: -later, Life: BlowWait + 0.4, Goal: after})
}

// settle puts a blow on the floor when its ring appears. It says whether there is a floor.
func (g *Game) settle(s *Shot) bool {
	if s.Goal != nil {
		s.Pos = g.P.Pos.Add(g.P.Vel.Flat().Mul(0.45))
	}
	floor := g.Arena.Height(s.Pos.X, s.Pos.Z)
	if floor == nowhere || floor < -6 || math.Abs(s.Pos.X) > g.Arena.Half || math.Abs(s.Pos.Z) > g.Arena.Half {
		return false
	}
	s.Pos.Y = floor
	return true
}
