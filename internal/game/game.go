// Package game has all the rules: moving, shooting, the animals, and what happens when. Nothing here draws anything or
// makes a sound, so it can be tested without a browser. Times are in seconds.
package game

import (
	"math"
	"math/rand/v2"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

const Tick = 1.0 / 120 // the rules move on in steps of this long

// How the cat moves.
const (
	Eye       = 1.0
	runSpeed  = 11.0
	jumpSpeed = 8.6 // reaches about one and a half cats high
	hopSpeed  = 8.0 // the second jump, in the air
	dashSpeed = 30.0
	dashTime  = 0.17
	DashRest  = 0.65 // between pounces
	hearts    = 7
	dazeTime  = 1.0 // how long nothing can hurt you after a hit
)

// Mood is how hard it is.
type Mood struct {
	Name        string
	Tough, Rate float64 // how much the animals can take, and how often they attack
	Fast        float64 // how fast they and their acorns are
	Points      float64
	Treats      float64 // how many golden treats, compared with Bold
}

var Moods = []Mood{{"Cosy", 0.75, 0.6, 0.78, 0.5, 0.7}, {"Bold", 1, 1, 1, 1, 1}, {"Wild", 1.15, 1.35, 1.15, 2, 1.6}}

type Gun int

const (
	Hairball Gun = iota
	Spray
	Yarn
	Rifle
	Tennis
	Cannon
	Shoulder // this one fires by itself
	Guns

	Held = Shoulder // how many of them go in the paw
)

type gunFacts struct {
	Name  string
	Wait  float64
	Hurt  float64
	Speed float64
	R     float64
	Full  float64 // how much it can hold. The first one never runs out
	Fill  float64 // how many seconds it takes to fill up again, while it is put away
	Wide  float64 // how far a bang or a squirt reaches
	More  bool    // it has its special upgrade
	Toy   bool    // its shots turn into toys
}

var Arms = [Guns]gunFacts{
	{Name: "Hairballs", Wait: 0.12, Hurt: 10, Speed: 72, R: 0.16},
	{Name: "Spray bottle", Wait: 0.38, Hurt: 120, Full: 12, Fill: 7, Wide: 5.5},
	{Name: "Yarn launcher", Wait: 0.7, Hurt: 75, Speed: 34, R: 0.3, Full: 10, Fill: 11, Wide: 4},
	{Name: "Chopstick rifle", Wait: 1.1, Hurt: 230, Full: 8, Fill: 9},
	{Name: "Tennis ball machine", Wait: 0.06, Hurt: 11, Speed: 58, R: 0.17, Full: 150, Fill: 12},
	{Name: "Vacuum cannon", Wait: 0.4, Hurt: 170, Speed: 44, R: 0.45, Full: 12, Fill: 12, Wide: 10},
	{Name: "Shoulder laser", Wait: 3.5, Hurt: 15},
}

type Phase int

const (
	Fight  Phase = iota
	Choose       // picking an upgrade. The clock stands still
	Shop         // buying things. The clock stands still here too
	Lost
)

type Player struct {
	Body
	Yaw, Pitch float64
	Hearts     int
	Most       int
	Daze       float64
	Jumps      int // how many are left in the air
	coyote     float64
	early      float64 // jump was pressed just before landing
	Dash       float64 // how much longer the pounce lasts
	DashRest   float64
	dashWay    V
	dashHit    map[*Foe]bool
	Gun        Gun
	Rank       [Guns]int // how much was bought for each weapon. 0 is not having it
	Ammo       [Guns]float64
	Purse      Purse
	Wait       float64
	safe       V
	Charge     float64 // of the shoulder laser, up to 1
	Zapping    float64 // how much longer it fires
	Marks      [2]*Foe // who it fires at. The second one is for the upgrade
	zap        float64
	Wild       float64 // the meter for the powers, up to 1
	Power      Power
	PowerFor   float64 // how much longer
	PowerAll   float64 // out of this much
	claw       int
	cloud      float64 // until catnip can be left again
	blast      float64
	Spin       float64   // of the tennis machine
	Belly      []FoeKind // who is in the vacuum cannon
	Sucks      bool
	thrown     int // how many times yarn was launched
	Walked     float64
}

type Shot struct {
	Gun     Gun
	Foe     bool // thrown by one of them
	Ring    bool // the wave that runs along the ground when the thief lands
	Pos     V
	Vel     V
	Age     float64
	Life    float64
	R, Hurt float64
	Drop    float64
	Goal    *Foe // who it is after
	Hops    int  // how often it can still bounce on to somebody else
	Gain    float64
	last    *Foe
	Body    FoeKind // who was fired out of the vacuum cannon
	Toy     bool    // it does not go off when it hits something, but sits down there first
	Sits    bool
	Off     V // where it seemed to come from, which is the paw and not the eye
	dead    bool
}

type PickKind int

const (
	Fish PickKind = iota
	Money
)

type Pickup struct {
	Kind PickKind
	Coin Coin
	Pos  V
	Vel  float64
	Age  float64
	gone bool
}

type Kind int

const (
	Shoot Kind = iota
	Dry
	Bop
	Block
	Gone
	Puff
	Boom
	Ouch
	Jump
	Hop
	Land
	Pounce
	Bounce
	Fell
	Eat
	Got
	Throw
	Warn
	Roll
	Arrive
	Open // the way to the next place
	Offer
	Picked
	Opened // the shop
	Closed
	Bought
	Enter
	Slam
	Call
	Stun
	Nap
	Beaten // the thief has gone home, for now
	Again  // up again, thanks to a spare life
	Zap
	Squeak // a toy sits down
	Wilder // a power starts
	Calm
	Ready // the meter is full
	Swipe
	Whiff // catnip
	Blast
	Mew
	Gulp
	Splinters
)

// Event is something that just happened, for whoever draws it and plays the sounds.
type Event struct {
	Kind  Kind
	At    V
	To    V
	N     int
	Text  string
	Foe   FoeKind
	Quiet bool // nothing to see: it happened right in front of the nose
}

type Input struct {
	Ahead, Side float64 // -1 to 1
	Yaw, Pitch  float64
	Jump        bool // just pressed
	Hold        bool // still held
	Dash        bool // just pressed
	Fire        bool
	Swap        int     // 1 to 6 for a weapon, 0 for none
	Zoom, Feral bool    // just pressed
	Kind        float64 // how far off a shot may be and still go where it was meant to, in radians
	Pick        int     // 1 to 3, when choosing
	Buy         int     // 1 to 7, in the shop
	Shop        bool    // just pressed: goes in, or out
}

type Game struct {
	Arena    *Arena
	N        int     // how many places there were before this one
	Here     float64 // how long the cat has been in it
	Ready    bool    // the flap is open
	Boss     bool    // the thief has yet to be beaten here
	Phase    Phase
	Clock    float64 // time in this phase
	Time     float64 // time played
	Mood     Mood
	P        Player
	Foes     []*Foe
	Shots    []*Shot
	Pickups  []*Pickup
	Events   []Event
	Offer    []int
	Has      [len(Upgrades)]int
	Score    int
	Combo    int
	ComboFor float64
	Best     int // the best combo
	Shooed   int
	Beat     int // how often the thief was beaten
	Perks    Perks
	Clouds   []*Cloud
	Kittens  []*Kitten
	Treats   float64 // earned in this run, to keep
	spare    int     // lives
	budget   float64 // how much may still arrive, see arrive
	next     float64
	order    []int     // which looks come next
	throw    float64   // nobody else throws until this is over
	seen     [Guns]int // what the shop has already shown and could have been bought
	rnd      *rand.Rand
	walk     *grid
	roll     *grid
	think    float64
}

// New starts a run. Every seed gives other places.
func New(mood int, seed uint64, perks Perks) *Game {
	g := &Game{Mood: Moods[mood], Perks: perks, rnd: rand.New(rand.NewPCG(seed, 7))}
	most := hearts + perks[PerkFur]
	g.P = Player{Body: Body{R: 0.38, H: 1.2, Step: 0.45}, Hearts: most, Most: most}
	g.P.Rank[Hairball] = 1
	g.P.Rank[Spray] = perks[PerkToy]
	for c := range g.P.Purse {
		g.P.Purse[c] = 3 * perks[PerkLunch]
	}
	g.spare = perks[PerkLives]
	g.Enter(g.someplace())
	return g
}

// someplace makes a new place. All of the looks come by before one of them comes back.
func (g *Game) someplace() *Arena {
	if len(g.order) == 0 {
		if g.order = g.rnd.Perm(len(looks)); g.Arena == nil || looks[g.order[0]] == g.Arena.Look {
			g.order = append(g.order[1:], g.order[0])
		}
	}
	look := looks[g.order[0]]
	g.order = g.order[1:]
	return Make(look, g.rnd)
}

// Hides says whether the thief is in the place that comes after n others.
func Hides(n int) bool { return n%3 == 2 }

// Enter puts the cat into a place.
func (g *Game) Enter(a *Arena) {
	g.Arena, g.Here, g.Ready, g.budget, g.next = a, 0, false, 4, 1.5
	g.Boss = Hides(g.N)
	g.walk, g.roll = newGrid(a), newGrid(a)
	p := &g.P
	p.Pos, p.Vel, p.Yaw, p.Pitch, p.safe = a.Start, V{}, a.Yaw, 0, a.Start
	p.Daze, p.Dash, p.DashRest, p.Wait = 0, 0, 0, 0
	p.Charge, p.Zapping, p.Marks = 1, 0, [2]*Foe{}
	for w := Spray; w < Held; w++ {
		p.Ammo[w] = g.Arm(w).Full
	}
	g.Foes, g.Shots, g.Pickups, g.Clouds, g.Kittens = nil, nil, nil, nil, nil
	p.Belly, p.Spin, p.Sucks = nil, 0, false
	g.phase(Fight)
	g.say(Event{Kind: Enter, Text: a.Name})
}

// leave goes through the flap. There is something to pick on the way.
func (g *Game) leave() {
	g.sweep()
	g.N++
	g.Treats += 3 * g.Mood.Treats
	g.Score += int(500 * g.Mood.Points)
	g.Enter(g.someplace())
	g.offer()
}

func (g *Game) phase(p Phase)            { g.Phase, g.Clock = p, 0 }
func (g *Game) say(e Event)              { g.Events = append(g.Events, e) }
func (g *Game) chance() float64          { return g.rnd.Float64() }
func (g *Game) spread(k float64) float64 { return (g.rnd.Float64()*2 - 1) * k }

// Step moves everything on by one Tick. Events pile up until they are taken with Take.
func (g *Game) Step(in Input) {
	g.Clock += Tick
	switch g.Phase {
	case Choose:
		if in.Pick >= 1 && in.Pick <= len(g.Offer) && g.Clock > 0.35 {
			g.pick(g.Offer[in.Pick-1])
		}
		return
	case Shop:
		g.shop(in)
		return
	case Lost:
		return
	}
	if in.Shop {
		g.open()
		return
	}
	g.Time += Tick
	g.Here += Tick
	g.Treats += Tick / 20 * g.Mood.Treats
	g.recharge()
	g.movePlayer(in)
	g.powers(in)
	g.fire(in)
	g.shoulder()
	g.moveShots()
	g.arrive()
	g.think -= Tick
	if g.think <= 0 {
		g.think = 0.2
		g.walk.aim(g.Arena, g.P.Pos, 1.3)
		g.roll.aim(g.Arena, g.P.Pos, 0.4)
	}
	for _, f := range g.Foes {
		g.moveFoe(f)
	}
	g.tidy()
	g.movePickups()
	if g.ComboFor -= Tick; g.ComboFor <= 0 {
		g.Combo = 0
	}
	if !g.Ready && !g.Boss && g.Here > flapAfter {
		g.Ready = true
		g.say(Event{Kind: Open, At: g.Arena.Flap})
	}
	if to := g.P.Pos.Sub(g.Arena.Flap); g.Ready && g.Phase == Fight && to.Flat().Len() < 1.1 && math.Abs(to.Y) < 1.5 {
		g.leave()
	}
}

// Take hands over what has happened since the last time.
func (g *Game) Take() []Event {
	e := g.Events
	g.Events = nil
	return e
}

const (
	flapAfter  = 45.0 // how long it takes for the flap to open
	thiefAfter = 12.0 // how long the thief waits before it shows itself
)

// Opens is how long it still takes for the flap to open.
func (g *Game) Opens() float64 { return flapAfter - g.Here }

// Threat is how bad it is by now. It starts at 0, and goes up by one every 40 seconds.
func (g *Game) Threat() float64 { return g.Time / 40 }

// comers says who may turn up, from what threat on, how much each of them counts, and how likely each is.
var comers = [...]struct{ from, cost, often float64 }{
	Squirrel: {0, 1, 5}, Pigeon: {0.6, 1.2, 5}, Hedgehog: {1.4, 2.2, 2.5}, Vacuum: {2.4, 3.5, 1.8},
}

// arrive lets them in, a few at a time, and more and more as time goes by.
func (g *Game) arrive() {
	threat := g.Threat()
	if g.Boss && g.Here > thiefAfter && !g.around(Thief) {
		g.addFoe(Thief, g.away())
	}
	pace := (0.24 + 0.08*threat + 0.013*threat*threat) * math.Sqrt(g.Mood.Rate)
	pace *= 1 + 0.55*math.Sin(g.Here*2*math.Pi/24-1) // it comes and goes, so that there is time to breathe
	if g.around(Thief) {
		pace *= 0.35
	}
	g.budget = math.Min(g.budget+pace*Tick, 6+1.5*threat)
	if g.next -= Tick; g.next > 0 || len(g.Foes) >= min(5+int(1.5*threat), 34) {
		return
	}
	total := 0.0
	for _, c := range comers {
		if threat >= c.from {
			total += c.often
		}
	}
	pick := g.chance() * total
	for kind, c := range comers {
		if threat < c.from {
			continue
		}
		if pick -= c.often; pick > 0 {
			continue
		}
		if g.budget >= c.cost {
			g.budget -= c.cost
			g.addFoe(FoeKind(kind), g.away())
			g.next = 0.35 / (1 + 0.1*threat)
		} else {
			g.next = 0.5 // save up for it
		}
		return
	}
}

func (g *Game) around(kind FoeKind) bool {
	for _, f := range g.Foes {
		if f.Kind == kind {
			return true
		}
	}
	return false
}

// away is somewhere to arrive, not too close to the cat.
func (g *Game) away() V {
	var spot V
	best := -1.0
	for range 3 {
		s := g.Arena.Spawns[g.rnd.IntN(len(g.Arena.Spawns))]
		if d := math.Min(s.Sub(g.P.Pos).Len(), 14); d > best {
			best, spot = d, s
		}
	}
	return spot
}

func (g *Game) movePlayer(in Input) {
	p, a := &g.P, g.Arena
	p.Yaw, p.Pitch = in.Yaw, vec.Clamp(in.Pitch, -1.5, 1.5)
	p.Daze = math.Max(0, p.Daze-Tick)
	p.DashRest = math.Max(0, p.DashRest-Tick)
	want := vec.Dir(p.Yaw, 0).Mul(in.Ahead).Add(vec.Dir(p.Yaw+math.Pi/2, 0).Mul(in.Side))
	if want.Len() > 1 {
		want = want.Unit()
	}
	if in.Dash && p.DashRest <= 0 {
		p.dashWay = want.Unit()
		if want.Len() < 0.1 {
			p.dashWay = vec.Dir(p.Yaw, 0)
		}
		p.Dash, p.DashRest = dashTime, DashRest*math.Pow(0.75, float64(g.Has[UpPounce]))
		p.dashHit = map[*Foe]bool{}
		g.say(Event{Kind: Pounce, At: p.Pos})
		g.catnip()
	}
	speed := runSpeed * (1 + 0.04*float64(g.Perks[PerkLegs])) * (1 + 0.12*float64(g.Has[UpCatnip]))
	switch p.Power {
	case Zoomies:
		speed *= zoomFast
	case Feral:
		speed *= feralFast
	}
	if p.Dash > 0 {
		p.Dash -= Tick
		p.Vel = p.dashWay.Mul(dashSpeed)
		if p.Dash <= 0 {
			p.Vel = p.dashWay.Mul(speed * 1.25)
		}
	} else {
		flat, goal := p.Vel.Flat(), want.Mul(speed)
		k := 16.0
		if !p.Ground {
			k = 3.2
			if want.Len() < 0.1 {
				k = 0.4
			} else if flat.Len() > speed && flat.Dot(goal) > 0 { // keep going after a big push
				k = 1.1
			}
		}
		flat = flat.To(goal, math.Min(1, k*Tick))
		p.Vel.X, p.Vel.Z = flat.X, flat.Z
		p.Vel.Y -= a.Gravity * Tick
	}
	if p.early -= Tick; in.Jump {
		p.early = 0.12
	}
	if p.coyote -= Tick; p.Ground {
		p.coyote = 0.1
		p.Jumps = 1 + g.Has[UpHop]
	}
	if p.early > 0 {
		if p.coyote > 0 {
			p.Vel.Y, p.early, p.coyote = jumpSpeed, 0, 0
			g.say(Event{Kind: Jump, At: p.Pos})
		} else if p.Jumps > 0 && in.Jump {
			p.Vel.Y, p.early = hopSpeed, 0
			p.Jumps--
			g.say(Event{Kind: Hop, At: p.Pos})
		}
	}
	if !in.Hold && p.Vel.Y > 3.5 && p.Vel.Y < jumpSpeed { // let go early for a smaller jump
		p.Vel.Y -= 26 * Tick
	}
	air, fall := !p.Ground, p.Vel.Y
	a.Move(&p.Body, Tick)
	if p.Ground {
		p.Walked += p.Vel.Flat().Len() * Tick
		if air && fall < -5 {
			g.say(Event{Kind: Land, At: p.Pos, N: int(-fall)})
		}
		if !a.Void || g.wide(p.Pos) {
			p.safe = p.Pos
		}
		for _, pad := range a.Pads {
			if p.Pos.Sub(pad.Pos).Len() < pad.R {
				p.Vel = pad.Push.Add(p.Vel.Flat().Mul(0.45))
				p.Ground, p.coyote, p.Dash = false, 0, 0
				p.Jumps = 1 + g.Has[UpHop]
				g.say(Event{Kind: Bounce, At: pad.Pos})
			}
		}
	}
	if p.Pos.Y < -9 {
		p.Pos, p.Vel, p.Daze, p.Dash = p.safe, V{}, 0, 0
		g.say(Event{Kind: Fell, At: p.Pos})
		g.hurt(p.Pos.Up(-3))
	}
	if g.Has[UpPounce] > 0 && p.Dash > 0 {
		for _, f := range g.Foes {
			if !p.dashHit[f] && f.Mid().Sub(p.Pos.Up(0.6)).Len() < f.R+1.3 {
				p.dashHit[f] = true
				g.hit(f, 35*float64(g.Has[UpPounce]), f.Mid(), p.dashWay.Mul(8))
			}
		}
	}
}

// wide says whether there is firm ground on every side.
func (g *Game) wide(p V) bool {
	for _, o := range [4]V{{X: 1}, {X: -1}, {Z: 1}, {Z: -1}} {
		if math.Abs(g.Arena.Height(p.X+o.X, p.Z+o.Z)-p.Y) > 0.5 {
			return false
		}
	}
	return true
}

// hurt takes a heart, unless something just did.
func (g *Game) hurt(from V) {
	p := &g.P
	if p.Daze > 0 || p.Dash > 0 || p.Power == Feral || g.Phase == Lost || g.Phase == Choose || g.Phase == Shop {
		return
	}
	p.Hearts--
	p.Daze = dazeTime
	g.Combo, g.ComboFor = 0, 0
	g.say(Event{Kind: Ouch, At: from})
	if p.Hearts <= 0 {
		if g.spare > 0 {
			g.spare--
			p.Hearts, p.Daze = (p.Most+1)/2, 3
			g.say(Event{Kind: Again, At: p.Pos})
			return
		}
		g.Nap()
	}
}

// Nap ends the run.
func (g *Game) Nap() {
	g.sweep()
	g.phase(Lost)
	g.say(Event{Kind: Nap})
}

func (g *Game) movePickups() {
	p := &g.P
	for _, u := range g.Pickups {
		u.Age += Tick
		if floor := g.Arena.Height(u.Pos.X, u.Pos.Z); u.Pos.Y > floor && floor != nowhere {
			u.Vel -= g.Arena.Gravity * Tick
			u.Pos.Y = math.Max(floor, u.Pos.Y+u.Vel*Tick)
		}
		to := p.Pos.Sub(u.Pos)
		if u.Kind == Fish && p.Hearts >= p.Most {
			continue
		}
		if u.Age > 0.3 && to.Len() < 4+1.5*float64(g.Perks[PerkNose]) {
			u.Pos = u.Pos.Add(to.Unit().Mul(18 * Tick))
		}
		if to.Flat().Len() > 1.1 || math.Abs(to.Y) > 1.5 {
			continue
		}
		u.gone = true
		switch u.Kind {
		case Fish:
			p.Hearts++
			g.say(Event{Kind: Eat, At: u.Pos})
		case Money:
			p.Purse[u.Coin]++
			g.say(Event{Kind: Got, At: u.Pos, N: int(u.Coin)})
		}
	}
	g.Pickups = keep(g.Pickups, func(u *Pickup) bool { return !u.gone && (u.Kind == Money || u.Age < 40) })
}

func keep[T any](list []T, yes func(T) bool) []T {
	n := 0
	for _, x := range list {
		if yes(x) {
			list[n] = x
			n++
		}
	}
	clear(list[n:])
	return list[:n]
}
