package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

type FoeKind int

const (
	Squirrel FoeKind = iota
	Pigeon
	Hedgehog
	Vacuum
	Thief
)

var facts = [...]struct {
	Name     string
	HP, R, H float64
	Speed    float64
	Points   int
}{
	{"Squirrel", 32, 0.62, 1.4, 6.6, 100},
	{"Pigeon", 22, 0.6, 1.0, 8.6, 120},
	{"Hedgehog", 75, 0.7, 1.1, 3.9, 180},
	{"Robot vacuum", 150, 0.95, 0.8, 5.2, 250},
	{"The Thief", 900, 1.75, 3.2, 6.0, 3000},
}

type Mode int

const (
	Walk Mode = iota
	Aim       // about to do something: this is the warning
	Rush      // rolling, swooping or charging
	Rest      // tired out
	Leap      // the thief, in the air
)

type Foe struct {
	Body
	Kind   FoeKind
	HP     float64
	Full   float64
	Yaw    float64
	Mode   Mode
	For    float64 // how much longer in this mode
	Wait   float64 // before the next attack
	Age    float64
	Hurt   float64 // it was hit just now
	Threw  float64
	Wet    float64 // it is slow for this much longer
	Mad    float64 // it goes for the others for this much longer
	Bite   float64
	Eaten  bool // it went into the vacuum cannon
	Bumps  float64
	Caught float64 // in the pull of the vacuum cannon
	Step   float64 // for the legs
	Way    V
	side   float64
	turn   float64
	Part   int // how cross the thief is: 0, 1 or 2
	Plan   int // what the thief will do next
	stuck  float64
	tries  int
	last   V
}

// Mid is the middle of its body, which is what gets hit.
func (f *Foe) Mid() V {
	if f.Kind == Vacuum {
		return f.Pos.Up(0.45)
	}
	return f.Pos.Up(f.H * 0.5)
}

func (g *Game) addFoe(kind FoeKind, at V) *Foe {
	k := facts[kind]
	f := &Foe{Kind: kind, HP: k.HP * g.Mood.Tough * g.tough(), Body: Body{Pos: at, R: k.R, H: k.H, Step: 0.45}, Age: g.chance() * 9, Wait: 1 + g.chance()*1.5, side: 1, last: at}
	f.Full = f.HP
	f.Yaw = vec.Yaw(g.P.Pos.Sub(at))
	if g.chance() < 0.5 {
		f.side = -1
	}
	if kind == Pigeon {
		f.Pos.Y += 5
	}
	if kind == Thief {
		f.Wait = 2.5
		g.say(Event{Kind: Call, At: at})
	}
	g.Foes = append(g.Foes, f)
	g.say(Event{Kind: Arrive, At: f.Mid(), Foe: kind})
	return f
}

// Pose puts somebody down in a certain mood, for looking at them.
func (g *Game) Pose(kind FoeKind, at V, m Mode) {
	f := g.addFoe(kind, at)
	f.Mode, f.For, f.Wait = m, 60, 60
	f.Pos.Y = at.Y
}

// Shoo sends everybody away at once.
func (g *Game) Shoo() {
	for _, f := range g.Foes {
		f.HP = 0
	}
}

// hit takes something off f, and pushes it.
func (g *Game) hit(f *Foe, much float64, at, push V) {
	if f.HP <= 0 {
		return
	}
	if g.P.Power == Zoomies {
		much *= zoomHurt
	}
	if f.Kind == Hedgehog && f.Mode == Rush { // curled up tight
		much *= 0.35
		g.say(Event{Kind: Block, At: at, Foe: f.Kind})
	}
	if f.Kind == Thief && f.Mode == Rest {
		much *= 1.6
	}
	g.damage(f, much, at, push)
	if n := g.Has[UpStatic]; n > 0 && g.chance() < 0.35 {
		for _, o := range g.Foes {
			if o != f && o.HP > 0 && o.Mid().Sub(at).Len() < 6 {
				g.say(Event{Kind: Zap, At: at, To: o.Mid()})
				g.damage(o, much*0.4*float64(n), o.Mid(), V{})
				break
			}
		}
	}
}
func (g *Game) damage(f *Foe, much float64, at, push V) {
	f.HP -= much
	f.Hurt = math.Max(f.Hurt, math.Min(0.12, 0.015+much*0.01))
	switch f.Kind {
	case Thief:
		push = V{}
	case Vacuum:
		push = push.Mul(0.3)
	}
	f.Vel = f.Vel.Add(push)
	g.say(Event{Kind: Bop, At: at, N: int(math.Ceil(much)), Foe: f.Kind})
}

// tidy takes away everyone who has had enough.
func (g *Game) tidy() {
	boss, boast := false, false
	for _, f := range g.Foes {
		if f.Pos.Y < -9 {
			f.HP = 0
		}
		if f.HP > 0 {
			continue
		}
		if f.Kind == Thief {
			boss = true
			g.Boss = false
			g.Beat++
			g.Treats += 10 * g.Mood.Treats
			g.say(Event{Kind: Beaten, At: f.Mid()})
		}
		g.Shooed++
		g.Combo++
		g.ComboFor = 3.2
		g.Best = max(g.Best, g.Combo)
		boast = boast || g.Combo%blastEvery == 0
		g.fill(f)
		points := int(float64(facts[f.Kind].Points*min(g.Combo, 8)) * g.Mood.Points)
		g.Score += points
		g.say(Event{Kind: Gone, At: f.Mid(), N: points, Foe: f.Kind, Quiet: f.Eaten})
		g.drop(f)
		if f.Pos.Y < -5 {
			continue
		}
		// where there are more of them, each has less to spare, or a crowd would only make things easier
		if g.chance() < (0.15+0.12*float64(g.Has[UpSnack])+0.1*(1-g.Mood.Rate))/(1+0.05*g.Threat()*g.Threat()) {
			g.Pickups = append(g.Pickups, &Pickup{Kind: Fish, Pos: f.Pos.Up(0.8), Vel: 5})
		}
	}
	g.Foes = keep(g.Foes, func(f *Foe) bool { return f.HP > 0 })
	if boast {
		g.boast()
	}
	if boss { // the rest run for it too
		for _, f := range g.Foes {
			g.say(Event{Kind: Gone, At: f.Mid(), Foe: f.Kind})
		}
		for _, f := range g.Foes {
			g.drop(f)
		}
		g.Foes = nil
	}
}

func (g *Game) throwAcorn(f *Foe, way V, speed float64) {
	from := f.Pos.Up(f.H * 0.8)
	g.Shots = append(g.Shots, &Shot{Foe: true, Pos: from, Vel: way.Mul(speed), Life: 5, R: 0.2, Drop: 0.12})
}

// steer walks towards way at a speed, without stopping dead.
func steer(f *Foe, way V, speed, k float64) {
	v := f.Vel.Flat().To(way.Mul(speed), math.Min(1, k*Tick))
	f.Vel.X, f.Vel.Z = v.X, v.Z
}

// path is the way to the cat round whatever is in between.
func (g *Game) path(f *Foe, m *grid, hop float64) V {
	if way, ok := m.next(g.Arena, f.Pos, hop); ok {
		return way
	}
	if g.Arena.Void { // better to wait than to walk off the edge
		return V{}
	}
	return g.P.Pos.Sub(f.Pos).Flat().Unit()
}

// brink says whether a step this way would be a step into nothing.
func (g *Game) brink(f *Foe, way V) bool {
	if !g.Arena.Void {
		return false
	}
	p := f.Pos.Add(way.Unit().Mul(f.R + 0.9))
	return g.Arena.Height(p.X, p.Z) < f.Pos.Y-1.6
}

func (g *Game) moveFoe(f *Foe) {
	if f.HP <= 0 {
		return
	}
	p := &g.P
	eye := p.Pos.Up(0.7)
	to := eye.Sub(f.Mid())
	flat := to.Flat()
	far := flat.Len()
	hurry := 1 + 0.004*g.Threat()*g.Threat() // they lose their patience
	f.Age += Tick
	f.For -= Tick
	f.Wait -= Tick * g.Mood.Rate * hurry
	f.Hurt = math.Max(0, f.Hurt-Tick)
	f.Threw = math.Max(0, f.Threw-Tick)
	g.throw -= Tick * hurry / float64(len(g.Foes))
	speed := facts[f.Kind].Speed * g.Mood.Fast
	face := vec.Yaw(flat)
	turnBy := 7.0
	if f.Wet = math.Max(0, f.Wet-Tick); f.Wet > 0 {
		speed *= 0.5
		if f.Kind == Thief {
			speed *= 1.5
		}
	}

	kind := f.Kind
	f.Mad, f.Caught = math.Max(0, f.Mad-Tick), math.Max(0, f.Caught-Tick)
	if f.Caught > 0 {
		kind, f.Mode, f.stuck = -1, Walk, 0
		f.Wait = math.Max(f.Wait, 0.6)
	} else if f.Mad > 0 {
		kind, face = -1, vec.Yaw(g.riot(f, speed).Sub(f.Pos))
	} else if toy := g.lure(f); toy != nil {
		g.play(f, toy, speed)
		kind, face = -1, vec.Yaw(toy.Pos.Sub(f.Pos))
	}
	switch kind {
	case Squirrel: // keeps its distance, scampers about, and throws
		if f.turn -= Tick; f.turn <= 0 || f.Bumped {
			f.turn = 0.5 + g.chance()*0.7
			if g.chance() < 0.45 || f.Bumped {
				f.side = -f.side
			}
			way := flat.Unit()
			across := V{X: -way.Z, Z: way.X}.Mul(f.side)
			switch {
			case far > 15 || !g.Arena.Sees(f.Mid(), eye):
				f.Way = g.path(f, g.walk, 1.3)
				f.turn = 0.25
			case far < 6:
				f.Way = across.Sub(way.Mul(1.2)).Unit()
			default:
				f.Way = across.Add(way.Mul(g.spread(0.6))).Unit()
			}
		}
		if g.brink(f, f.Way) {
			f.Way, f.turn = f.Way.Mul(-1), 0.4
		}
		if f.Mode == Aim {
			steer(f, V{}, 0, 12)
			if f.For <= 0 {
				f.Mode, f.Threw = Walk, 0.3
				fast := 22 * g.Mood.Fast
				lead := eye.Add(p.Vel.Flat().Mul(0.55 * to.Len() / fast)).Up(0.012 * to.Len())
				g.throwAcorn(f, lead.Sub(f.Pos.Up(f.H*0.8)).Unit(), fast)
				g.say(Event{Kind: Throw, At: f.Mid()})
			}
		} else {
			steer(f, f.Way, speed, 9)
			if f.Ground && (f.Bumped || g.chance() < 0.004) {
				f.Vel.Y = 7.2
			}
			// nobody throws from behind the cat's back, or all at once: that would not be fair
			if ahead := to.Unit().Mul(-1).Dot(vec.Dir(p.Yaw, 0)); f.Wait <= 0 && far < 26 && g.throw <= 0 && ahead > 0.25 && g.Arena.Sees(f.Pos.Up(f.H*0.8), eye) {
				f.Mode, f.For, f.Wait = Aim, 0.38/g.Mood.Rate, 1.7+g.chance()*1.6
				g.throw = 0.35 / g.Mood.Rate
			}
		}
	case Pigeon: // circles over everything, then swoops
		want := V{}
		switch f.Mode {
		case Walk:
			around := flat.Unit()
			around = V{X: -around.Z, Z: around.X}.Mul(f.side)
			want = around.Add(flat.Unit().Mul(vec.Clamp((far-9)/5, -1, 1))).Unit().Mul(speed)
			want.Y = (p.Pos.Y + 4.6 + math.Sin(f.Age*2)*0.8 - f.Pos.Y) * 2
			if f.Bumped {
				f.side = -f.side
				want.Y = 6
			}
			if f.Wait <= 0 && far < 16 && g.Arena.Sees(f.Mid(), eye) {
				f.Mode, f.For = Aim, 0.55
				g.say(Event{Kind: Warn, At: f.Mid(), Foe: Pigeon})
			}
		case Aim:
			want = V{Y: 1.5}
			f.Way = to.Unit()
			if f.For <= 0 {
				f.Mode, f.For = Rush, 1.3
			}
		case Rush:
			f.Way = f.Way.To(to.Unit(), 0.9*Tick).Unit()
			want = f.Way.Mul(18 * g.Mood.Fast)
			face = vec.Yaw(f.Way)
			if f.For <= 0 || f.Bumped || f.Ground || f.Pos.Y < p.Pos.Y-0.6 {
				f.Mode, f.Wait = Walk, 2.2+g.chance()*2
			}
		}
		f.Vel = f.Vel.To(want, math.Min(1, 5*Tick))
	case Hedgehog: // plods along, then curls up and rolls
		switch f.Mode {
		case Walk:
			steer(f, g.path(f, g.walk, 1.3), speed, 8)
			if f.Bumped && f.Ground {
				f.Vel.Y = 7.4
			}
			if f.Wait <= 0 && far < 15 && f.Ground && math.Abs(to.Y) < 2.2 && g.Arena.Sees(f.Mid(), eye) && !g.gap(f, flat) {
				f.Mode, f.For = Aim, 0.6
				g.say(Event{Kind: Warn, At: f.Mid(), Foe: Hedgehog})
			}
		case Aim:
			steer(f, V{}, 0, 10)
			f.Way = flat.Unit()
			if f.For <= 0 {
				f.Mode, f.For = Rush, 1.15
				g.say(Event{Kind: Roll, At: f.Mid()})
			}
		case Rush:
			steer(f, f.Way, 18*g.Mood.Fast, 9)
			face = vec.Yaw(f.Way)
			if f.For <= 0 || f.Bumped || g.brink(f, f.Way) {
				f.Mode, f.For, f.Wait = Rest, 0.9, 2+g.chance()*1.5
				if f.Bumped {
					f.For = 1.5 // that hurt
					g.say(Event{Kind: Stun, At: f.Mid()})
				}
			}
		case Rest:
			steer(f, V{}, 0, 8)
			if f.For <= 0 {
				f.Mode = Walk
			}
		}
	case Vacuum: // never hurries, never stops, and pulls the cat in
		turnBy = 3.2
		way := g.path(f, g.roll, 0.4)
		if g.brink(f, way) {
			way = V{}
		}
		steer(f, way, speed*(1+0.5*(1-f.HP/f.Full)), 3)
		if far < 8 && math.Abs(to.Y) < 2 && g.Arena.Sees(f.Mid(), eye) && math.Abs(vec.Turn(f.Yaw, face)) < 0.8 && p.Dash <= 0 {
			p.Vel = p.Vel.Sub(flat.Unit().Mul(14 * (1 - far/9) * Tick))
			f.Threw = 0.1
		}
	case Thief:
		face, turnBy = g.thief(f, flat, far, speed, face)
	}

	f.Yaw += vec.Clamp(vec.Turn(f.Yaw, face), -turnBy*Tick, turnBy*Tick)
	if f.Kind != Pigeon && f.Caught <= 0 {
		f.Vel.Y -= g.Arena.Gravity * Tick
	}
	for _, o := range g.Foes { // no standing inside each other
		if d := f.Pos.Sub(o.Pos); o != f && math.Abs(d.Y) < 1.2 {
			if gap := f.R + o.R - d.Flat().Len(); gap > 0 {
				f.Vel = f.Vel.Add(d.Flat().Unit().Mul(gap * 20 * Tick))
			}
		}
	}
	if gap := f.R + p.R + 0.6 - far; p.Daze > 0 && gap > 0 && f.Kind != Thief { // room to get away after a hit
		f.Vel = f.Vel.Sub(flat.Unit().Mul(gap * 60 * Tick))
	}
	g.Arena.Move(&f.Body, Tick)
	f.Step += f.Vel.Flat().Len() * Tick
	if f.stuck += Tick; f.stuck > 1.5 && f.Kind != Thief { // hop out of wherever it got stuck
		if f.Pos.Sub(f.last).Flat().Len() > 0.6 || (far < 4 && g.Arena.Sees(f.Mid(), g.P.Pos.Up(Eye))) {
			f.tries = 0
		} else if f.tries++; f.Ground && f.Kind != Vacuum && f.Mode == Walk {
			f.Vel.Y = 8
		}
		if f.stuck, f.last = 0, f.Pos; f.tries > 5 { // no use: come in again somewhere else
			g.say(Event{Kind: Puff, At: f.Mid(), N: -1})
			f.Pos, f.Vel, f.tries, f.Mode = g.Arena.Spawns[g.rnd.IntN(len(g.Arena.Spawns))], V{}, 0, Walk
			g.say(Event{Kind: Arrive, At: f.Mid(), Foe: f.Kind})
		}
	}
	if d := p.Pos.Up(0.6).Sub(f.Mid()); d.Flat().Len() < f.R+p.R+0.05 && math.Abs(d.Y) < f.H*0.5+0.45 && f.Mode != Rest && f.Mad <= 0 && f.Caught <= 0 && p.Power == Tame {
		g.hurt(f.Mid())
	}
}

// lure is the toy that somebody cannot take their eyes off. The thief knows better.
func (g *Game) lure(f *Foe) *Shot {
	if f.Kind == Thief || f.Mode > Aim {
		return nil
	}
	var best *Shot
	near := toyCalls
	for _, s := range g.Shots {
		if d := s.Pos.Sub(f.Pos).Len(); s.Sits && d < near && g.Arena.Sees(f.Mid(), s.Pos.Up(0.3)) {
			best, near = s, d
		}
	}
	return best
}

// play runs to a toy, and hops about when it is there.
func (g *Game) play(f *Foe, toy *Shot, speed float64) {
	f.Mode, f.stuck, f.turn = Walk, 0, 0
	f.Wait = math.Max(f.Wait, 0.6)
	g.run(f, toy.Pos, speed)
}

// run goes straight for something, a good deal faster than usual.
func (g *Game) run(f *Foe, there V, speed float64) {
	to := there.Sub(f.Pos)
	if f.Kind == Pigeon {
		f.Vel = f.Vel.To(to.Up(0.6).Unit().Mul(speed*1.6*math.Min(1, to.Len())), math.Min(1, 6*Tick))
		return
	}
	way := to.Flat().Unit()
	if to.Flat().Len() < 1 || g.brink(f, way) {
		steer(f, V{}, 0, 9)
		if f.Ground && f.Kind != Vacuum && g.chance() < 0.02 {
			f.Vel.Y = 4
		}
		return
	}
	steer(f, way, speed*1.6, 9)
	if f.Bumped && f.Ground && f.Kind != Vacuum {
		f.Vel.Y = 7.4
	}
}

// gap says whether there is a hole on the way.
func (g *Game) gap(f *Foe, to V) bool {
	if !g.Arena.Void {
		return false
	}
	for k := 0.1; k < 1; k += 0.1 {
		if q := f.Pos.Add(to.Mul(k)); g.Arena.Height(q.X, q.Z) < f.Pos.Y-1.6 {
			return true
		}
	}
	return false
}

// What the thief can do.
const (
	Fan = iota
	Circle
	Charge
	Stomp
)

func (g *Game) thief(f *Foe, flat V, far, speed, face float64) (float64, float64) {
	p := &g.P
	turnBy := 5.0
	part := 0
	if f.HP < f.Full*2/3 {
		part = 1
	}
	if f.HP < f.Full/3 {
		part = 2
	}
	if part > f.Part { // it gets crosser, and calls for help
		f.Part = part
		g.say(Event{Kind: Call, At: f.Mid(), N: part})
		more := []FoeKind{Squirrel, Squirrel, Hedgehog}
		if part == 2 {
			more = []FoeKind{Pigeon, Pigeon, Squirrel, Hedgehog}
		}
		for i, k := range more {
			g.addFoe(k, g.Arena.Spawns[(i+1)%len(g.Arena.Spawns)])
		}
		g.Pickups = append(g.Pickups, &Pickup{Kind: Fish, Pos: g.Arena.Middle})
	}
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
			f.Mode, f.For = Leap, 3
			f.Vel = p.Pos.Sub(f.Pos).Flat().Mul(0.85)
			f.Vel.Y = 14
			g.say(Event{Kind: Jump, At: f.Mid()})
		}
	case Rush:
		steer(f, f.Way, 22*g.Mood.Fast, 6)
		face = vec.Yaw(f.Way)
		if f.Bumped && f.For < 1.5 { // into a wall: now is the time to hit it
			f.Mode, f.For = Rest, 2.4
			f.Vel = f.Way.Mul(-5)
			g.say(Event{Kind: Stun, At: f.Mid(), Foe: Thief})
		} else if f.For <= 0 {
			f.Mode = Walk
		}
	case Leap:
		if f.Ground && f.For < 2.8 {
			f.Mode, f.Wait = Walk, 1.2-0.2*float64(part)
			f.Vel = V{}
			g.Shots = append(g.Shots, &Shot{Foe: true, Ring: true, Pos: f.Pos, R: 1, Life: 1.9})
			g.say(Event{Kind: Slam, At: f.Pos})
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

// FoeName is what to call one of them.
func FoeName(k FoeKind) string { return facts[k].Name }
