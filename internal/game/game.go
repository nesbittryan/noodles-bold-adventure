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
	runSpeed  = 9.0
	jumpSpeed = 8.6 // reaches about one and a half cats high
	hopSpeed  = 8.0 // the second jump, in the air
	dashSpeed = 25.0
	dashTime  = 0.17
	DashRest  = 0.8 // between pounces
	hearts    = 7
	dazeTime  = 1.0 // how long nothing can hurt you after a hit
)

// Mood is how hard it is.
type Mood struct {
	Name        string
	Tough, Rate float64 // how much the animals can take, and how often they attack
	Fast        float64 // how fast they and their acorns are
	Points      float64
}

var Moods = []Mood{{"Cosy", 0.75, 0.6, 0.78, 0.5}, {"Bold", 1, 1, 1, 1}, {"Wild", 1.15, 1.35, 1.15, 2}}

type Gun int

const (
	Hairball Gun = iota
	Scatter
	Yarn
	Laser
	Guns
)

type gunFacts struct {
	Name  string
	Wait  float64
	Hurt  float64
	Speed float64
	R     float64
	Full  float64 // how much it can hold. The first one never runs out
	Fill  float64 // how many seconds it takes to fill up again, while it is put away
	Wide  float64 // how far a bang reaches
	More  bool    // it has its special upgrade
}

var Arms = [Guns]gunFacts{
	{Name: "Hairballs", Wait: 0.15, Hurt: 10, Speed: 42, R: 0.16},
	{Name: "Fluff blaster", Wait: 0.72, Hurt: 7, Speed: 40, R: 0.13, Full: 16, Fill: 10},
	{Name: "Yarn launcher", Wait: 0.85, Hurt: 62, Speed: 21, R: 0.3, Full: 8, Fill: 16, Wide: 3.8},
	{Name: "Laser pointer", Wait: 0.05, Hurt: 5.6, Full: 160, Fill: 13},
}

type Phase int

const (
	Ready  Phase = iota // a moment to breathe before a wave
	Fight               // the wave
	Choose              // picking an upgrade. The clock stands still
	Shop                // buying things. The clock stands still here too
	Leave               // the arena is won
	Lost
	Won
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
	Beam       float64 // how far the laser reaches right now, 0 when it is off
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
	Wave
	Clear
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
	Win
	Zap
)

// Event is something that just happened, for whoever draws it and plays the sounds.
type Event struct {
	Kind Kind
	At   V
	To   V
	N    int
	Text string
	Foe  FoeKind
}

type Input struct {
	Ahead, Side float64 // -1 to 1
	Yaw, Pitch  float64
	Jump        bool // just pressed
	Hold        bool // still held
	Dash        bool // just pressed
	Fire        bool
	Swap        int     // 1 to 4 for a weapon, 0 for none
	Kind        float64 // how far off a shot may be and still go where it was meant to, in radians
	Pick        int     // 1 to 3, when choosing
	Buy         int     // 1 to 4, in the shop
	Shop        bool    // just pressed: goes in, or out
}

type Game struct {
	Arenas    []*Arena
	Arena     *Arena
	N         int // which arena
	Wave      int
	Phase     Phase
	Clock     float64 // time in this phase
	Time      float64 // time played
	Mood      Mood
	P         Player
	Foes      []*Foe
	Shots     []*Shot
	Pickups   []*Pickup
	Events    []Event
	Offer     []int
	Has       [len(Upgrades)]int
	Score     int
	Combo     int
	ComboFor  float64
	Best      int // the best combo
	Shooed    int
	Naps      int
	queue     []FoeKind
	next      float64
	throw     float64 // nobody else throws until this is over
	afterPick Phase
	afterShop Phase
	shopClock float64
	seen      [Guns]int // what the shop has already shown and could have been bought
	rnd       *rand.Rand
	walk      *grid
	roll      *grid
	think     float64
}

func New(mood int, seed uint64) *Game {
	g := &Game{Arenas: Arenas(), Mood: Moods[mood], rnd: rand.New(rand.NewPCG(seed, 7))}
	g.P = Player{Body: Body{R: 0.38, H: 1.2, Step: 0.45}, Hearts: hearts, Most: hearts}
	g.P.Rank[Hairball] = 1
	g.Go(0)
	return g
}

// Go starts an arena from its first wave.
func (g *Game) Go(n int) {
	g.N, g.Arena, g.Wave = n, g.Arenas[n], 0
	a := g.Arena
	g.walk, g.roll = newGrid(a), newGrid(a)
	p := &g.P
	p.Pos, p.Vel, p.Yaw, p.Pitch, p.safe = a.Start, V{}, a.Yaw, 0, a.Start
	p.Daze, p.Dash, p.DashRest, p.Beam, p.Wait = 0, 0, 0, 0, 0
	g.Foes, g.Shots, g.Pickups = nil, nil, nil
	g.phase(Ready)
	g.say(Event{Kind: Enter, Text: a.Name})
}

// Again starts this arena over after a nap, keeping every upgrade and everything in the purse.
func (g *Game) Again() {
	g.P.Hearts = g.P.Most
	g.Score = g.Score * 3 / 4
	g.Combo = 0
	g.sweep()
	g.Go(g.N)
}

func (g *Game) phase(p Phase)            { g.Phase, g.Clock = p, 0 }
func (g *Game) say(e Event)              { g.Events = append(g.Events, e) }
func (g *Game) chance() float64          { return g.rnd.Float64() }
func (g *Game) spread(k float64) float64 { return (g.rnd.Float64()*2 - 1) * k }

// LastWave says whether this is the last one in this arena.
func (g *Game) LastWave() bool { return g.Wave == len(g.Arena.Waves)-1 }

// Left is how many are still to be shooed out in this wave.
func (g *Game) Left() int { return len(g.Foes) + len(g.queue) }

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
	case Lost, Won:
		return
	case Ready:
		if g.Clock > 2.4 {
			g.begin()
		}
	case Leave:
		if g.Clock > 2.2 {
			g.Go(g.N + 1)
			return
		}
	}
	if in.Shop {
		g.open(g.Phase, g.Clock)
		return
	}
	g.Time += Tick
	g.recharge()
	g.movePlayer(in)
	g.fire(in)
	g.moveShots()
	if g.Phase == Fight {
		g.arrive()
	}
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
	if g.Phase == Fight && len(g.queue) == 0 && len(g.Foes) == 0 {
		g.won()
	}
}

// Take hands over what has happened since the last time.
func (g *Game) Take() []Event {
	e := g.Events
	g.Events = nil
	return e
}

func (g *Game) begin() {
	g.queue = g.queue[:0]
	for _, c := range g.Arena.Waves[g.Wave] {
		g.queue = append(g.queue, letters[c])
	}
	if g.queue[0] != Thief {
		g.rnd.Shuffle(len(g.queue), func(i, j int) { g.queue[i], g.queue[j] = g.queue[j], g.queue[i] })
	}
	g.next = 0
	g.phase(Fight)
	g.say(Event{Kind: Wave, N: g.Wave + 1})
}

func (g *Game) arrive() {
	if g.next -= Tick; g.next > 0 || len(g.queue) == 0 || len(g.Foes) >= 9 {
		return
	}
	g.next = 0.55
	var spot V
	best := -1.0
	for range 3 { // somewhere not too close
		s := g.Arena.Spawns[g.rnd.IntN(len(g.Arena.Spawns))]
		if d := math.Min(s.Sub(g.P.Pos).Len(), 14); d > best {
			best, spot = d, s
		}
	}
	if g.queue[0] == Thief {
		spot = g.Arena.Spawns[0]
	}
	g.addFoe(g.queue[0], spot)
	g.queue = g.queue[1:]
}

func (g *Game) won() {
	g.say(Event{Kind: Clear, N: g.Wave + 1})
	g.sweep()
	g.Score += int(float64(250*(g.N+1)) * g.Mood.Points)
	for _, s := range g.Shots {
		s.dead = s.dead || s.Foe
	}
	last := g.LastWave()
	if last && g.N == len(g.Arenas)-1 {
		g.phase(Won)
		g.say(Event{Kind: Win})
		return
	}
	g.afterPick = Ready
	if last {
		g.afterPick = Leave
	} else {
		g.Wave++
	}
	if last || g.Wave%2 == 0 || g.N == len(g.Arenas)-1 {
		g.offer()
		return
	}
	g.visit(Ready)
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
	}
	speed := runSpeed * (1 + 0.12*float64(g.Has[UpCatnip]))
	if p.Dash > 0 {
		p.Dash -= Tick
		p.Vel = p.dashWay.Mul(dashSpeed)
		if p.Dash <= 0 {
			p.Vel = p.dashWay.Mul(speed * 1.25)
		}
	} else {
		flat, goal := p.Vel.Flat(), want.Mul(speed)
		k := 13.0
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
	if p.Daze > 0 || p.Dash > 0 || g.Phase == Won || g.Phase == Lost || g.Phase == Choose || g.Phase == Shop {
		return
	}
	p.Hearts--
	p.Daze = dazeTime
	g.Combo, g.ComboFor = 0, 0
	g.say(Event{Kind: Ouch, At: from})
	if p.Hearts <= 0 {
		g.Naps++
		g.phase(Lost)
		g.say(Event{Kind: Nap})
	}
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
		if u.Age > 0.4 && to.Len() < 4 {
			u.Pos = u.Pos.Add(to.Unit().Mul(12 * Tick))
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
