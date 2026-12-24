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
	jumpSpeed = 8.6  // reaches about one and a half cats high
	hopSpeed  = 8.0  // the second jump, in the air
	jetRise   = 5.0  // how fast the jetpack goes up
	jetPush   = 34.0 // and how soon it gets there
	jetFill   = 1.5  // how long it takes to fill up again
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
	Yarn
	Rifle
	Tennis
	Spray // from here on they sit on the shoulder, one at a time, and fire by themselves
	Laser
	Guns

	Held = Spray // how many of them go in the paw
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
	Can   Trait   // what is special about it, see ranks.go
	Once  bool    // it only fills up when it is empty, and then all at once
}

var Arms = [Guns]gunFacts{
	{Name: "Hairballs", Wait: 0.12, Hurt: 10, Speed: 72, R: 0.16},
	{Name: "Yarn launcher", Wait: 0.7, Hurt: 75, Speed: 34, R: 0.3, Full: 8, Fill: 9, Wide: 4},
	{Name: "Chopstick rail gun", Wait: 1.1, Hurt: 230, Full: 16, Fill: 8},
	{Name: "Tennis ball machine", Wait: 0.06, Hurt: 16, Speed: 66, R: 0.17, Full: 320, Fill: 48, Once: true},
	{Name: "Spray bottle", Wait: 0.16, Hurt: 40, Full: 6, Fill: 7, Wide: 6.5},
	{Name: "Shoulder laser", Wait: 6, Hurt: 15},
}

type Phase int

const (
	Fight  Phase = iota
	Choose       // picking an upgrade. The clock stands still
	Lost
)

type Player struct {
	Body
	Yaw, Pitch float64
	Hearts     int
	Most       int
	Daze       float64
	Jumps      int     // how many are left in the air
	Fuel       float64 // of the jetpack, in seconds
	Jet        bool    // it is on
	coyote     float64
	early      float64 // jump was pressed just before landing
	Dash       float64 // how much longer the pounce lasts
	DashRest   float64
	dashWay    V
	dashHit    map[*Foe]bool
	Slam       bool // the mighty pounce: a paw is up, and comes down where the cat lands
	Gun        Gun
	Paws       [2]Gun    // what the cat took along, see Loadout
	Rank       [Guns]int // how far each weapon has come. 0 is not having it
	Path       [Guns]int // which way it went after that, 1 or 2, or 0 when that is still open
	Ammo       [Guns]float64
	Load       [Guns]float64 // how far a weapon that fills up all at once has come, up to 1, and any weapon that reloads in the paw
	Mice       float64       // the toys of the yarn launcher, which are apart from its yarn
	Wait       float64
	Heat       float64 // how far the chopstick is that is being set on fire, up to 1
	Wait2      float64 // the same for the other way to fire
	safe       V
	slick      bool    // on something slippery
	Mount      Gun     // what is on the shoulder, or Hairball for nothing
	Dry        bool    // the spray bottle is empty, and has to fill up all the way first
	Charge     float64 // of the shoulder laser, up to 1
	Zapping    float64 // how much longer it fires
	Marks      [2]*Foe // who the one on the shoulder fires at. The second one is for the upgrade of the laser
	zap        float64
	Wild       float64 // the meter for the powers, up to 1
	Power      Power
	PowerFor   float64 // how much longer
	PowerAll   float64 // out of this much
	claw       int
	cloud      float64 // until catnip can be left again
	blast      float64
	Spin       float64 // of the tennis machine
	Warm       float64 // how much faster the hairballs come after so many hits, up to 1
	cool       float64 // until that goes down again
	balls      int     // how many tennis balls were fired, for every tenth
	topspin    float64 // how much harder they hit whoever is hit all the time, up to 1
	topped     *Foe    // and this is who
	hot        float64 // the same for the laser
	burnt      *Foe
	Walked     float64
}

type Shot struct {
	Gun     Gun
	Foe     bool // thrown by one of them
	What    Missile
	Ring    bool // the wave that runs along the ground when somebody heavy lands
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
	Toy     bool // it does not go off when it hits something, but sits down there first
	Sits    bool
	Drives  float64 // how much longer a wind-up mouse goes on before it sits down
	Paw     bool    // it is a hairball of the cat, and not of a kitten
	Bursts  int     // how often it still bursts: 2 for a big hairball that does it twice
	Bits    bool    // it is what is left after that
	Sticks  bool    // it slows them down
	Through bool    // it goes on through everybody
	Splits  bool    // it becomes two when it bounces
	Ace     bool    // the huge serve
	Off     V       // where it seemed to come from, which is the paw and not the eye
	dead    bool
}

// Missile is what somebody throws.
type Missile int

const (
	Acorn Missile = iota
	Water
	Bird
	Feather
	Fluff
	Toast
	Flame // what is left of it on the floor
	Stinker
	Woof
	Returned // a shot of the cat, from off the cone
	Tentacle
	Ink
	Nut
	Shell
	Ember // from a chili, which burns on the floor like toast does
	Rubbish
	Bolt
	Pill
	Spike
	Snowball
	Blow // whatever comes down from above in this world, see signature
	Missiles
)

type PickKind int

const (
	Fish PickKind = iota
	Orb           // experience
)

type Pickup struct {
	Kind PickKind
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
	Enter
	Slam
	Call
	Stun
	Nap
	Beaten // a boss has gone home, for now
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
	Splinters
	Warm     // a chopstick starts to burn
	Hot      // it is ready to go
	Stamp    // the paw comes down at the end of a mighty pounce
	Limb     // an arm of the octopus is gone
	Filled   // a weapon that is put away has everything again
	Drench   // water goes from the shoulder to somebody
	Reload   // the weapon in the paw is empty, and is being filled
	Reloaded // and that is done
	Rebound  // a chopstick comes off a wall, and To is how far it goes from there
	Freeze
	Wave   // the last squirt of a bottle
	Burst  // a big hairball
	Pop    // popcorn, N tenths wide
	Crash  // something came down from above, and Text is the look of the place
	Leader // a big one with a crown
	Unwrap // the toy that a boss has left was picked, and N is the perk
)

// Event is something that just happened, for whoever draws it and plays the sounds.
type Event struct {
	Kind    Kind
	At      V
	To      V
	N       int
	Text    string
	Foe     FoeKind
	Missile Missile
	Alt     bool // it was fired the other way. A chopstick is on fire then, and To is how far it came
}

type Input struct {
	Ahead, Side float64 // -1 to 1
	Yaw, Pitch  float64
	Jump        bool // just pressed
	Hold        bool // still held
	Dash        bool // just pressed
	Fire        bool
	Alt         bool    // the other way to fire, which only some weapons have
	Swap        int     // 1 or 2 for a weapon, 0 for none
	Zoom, Feral bool    // just pressed
	Kind        float64 // how far off a shot may be and still go where it was meant to, in radians
	Pick        int     // 1 to 4, when choosing
}

type Game struct {
	Arena    *Arena
	N        int     // how many places there were before this one
	Here     float64 // how long the cat has been in it
	Ready    bool    // the flap is open
	Out      int     // how many have been shooed out of this place
	Boss     bool    // somebody big has yet to be beaten here
	Who      FoeKind // and this is who
	Dark     float64 // how far the owl has put out the light, up to 1
	Phase    Phase
	Clock    float64 // time in this phase
	Time     float64 // time played
	Mood     Mood
	P        Player
	Foes     []*Foe
	Shots    []*Shot
	Pickups  []*Pickup
	Events   []Event
	Offer    []Choice
	Level    int
	XP       int     // towards the next level
	due      int     // how many levels still bring a choice
	gift     bool    // a new place brings one too
	box      float64 // how long until the toy that a boss has left can be picked, or 0 for none
	led      bool    // the ringleader has been here
	Has      [len(Upgrades)]int
	Score    int
	Combo    int
	ComboFor float64
	Best     int // the best combo
	Shooed   int
	Beat     int // how many bosses were beaten
	Perks    Perks
	Clouds   []*Cloud
	Kittens  []*Kitten
	Fires    []*Fire
	Treats   float64 // earned in this run, to keep
	spare    int     // lives
	budget   float64 // how much may still arrive, see arrive
	next     float64
	order    []int   // which looks come next
	throw    float64 // nobody else throws until this is over
	rnd      *rand.Rand
	walk     *grid
	roll     *grid
	think    float64
}

// New starts a run with what the cat takes along. Every seed gives other places.
func New(mood int, seed uint64, perks Perks, with Loadout) *Game {
	g := &Game{Level: 1, Mood: Moods[mood], Perks: perks, rnd: rand.New(rand.NewPCG(seed, 7))}
	most := hearts + perks[PerkFur]
	g.P = Player{Body: Body{R: 0.38, H: 1.2, Step: 0.45}, Hearts: most, Most: most}
	g.equip(with)
	g.Give(perks[PerkLunch])
	g.spare = perks[PerkLives]
	g.Enter(g.someplace())
	return g
}

// someplace makes the next place. A world lasts for five of them, and all of the worlds come by before one comes back.
func (g *Game) someplace() *Arena {
	if g.Arena != nil && g.Arena.Look != "" && Stage(g.N) != 0 {
		return Make(g.Arena.Look, g.rnd)
	}
	if len(g.order) == 0 {
		if g.order = g.rnd.Perm(len(looks)); g.Arena == nil || looks[g.order[0]] == g.Arena.Look {
			g.order = append(g.order[1:], g.order[0])
		}
	}
	look := looks[g.order[0]]
	g.order = g.order[1:]
	return Make(look, g.rnd)
}

// Enter puts the cat into a place.
func (g *Game) Enter(a *Arena) {
	g.Arena, g.Here, g.Ready, g.Out, g.budget, g.next = a, 0, false, 0, 4, 1.5
	g.Boss, g.Who, g.Dark = Hides(g.N), BossIn(g.N, a.Look), 0
	g.led, a.Light = false, lights[Stage(g.N)]
	g.walk, g.roll = newGrid(a), newGrid(a)
	p := &g.P
	p.Fuel, p.Jet = g.Tank(), false
	p.Pos, p.Vel, p.Yaw, p.Pitch, p.safe = a.Start, V{}, a.Yaw, 0, a.Start
	p.Daze, p.Dash, p.DashRest, p.Wait, p.Wait2, p.Heat, p.Slam = 0, 0, 0, 0, 0, 0, false
	p.Charge, p.Zapping, p.Marks = 1, 0, [2]*Foe{}
	for w := Yarn; w <= Spray; w++ {
		if !Arms[w].Once { // that one goes on with what it has
			g.Refill(w)
		}
	}
	g.Foes, g.Shots, g.Pickups, g.Clouds, g.Kittens, g.Fires = nil, nil, nil, nil, nil, nil
	p.Spin, p.Warm, p.topped, p.topspin, p.burnt, p.hot = 0, 0, nil, 0, nil, 0
	if a.Treat != (V{}) { // it stays until it is eaten
		g.Pickups = append(g.Pickups, &Pickup{Kind: Fish, Pos: a.Treat, Age: math.Inf(-1)})
	}
	g.phase(Fight)
	g.say(Event{Kind: Enter, Text: a.Name})
}

// leave goes through the flap. There is something to pick on the way.
func (g *Game) leave() {
	g.sweep()
	g.N++
	g.earn(PlaceTreats)
	g.Score += int(500 * g.Mood.Points)
	g.Enter(g.someplace())
	g.gift = true
}

// earn adds golden treats.
func (g *Game) earn(n float64) { g.Treats += n * 1.21 * g.Mood.Treats }

func (g *Game) phase(p Phase)            { g.Phase, g.Clock = p, 0 }
func (g *Game) say(e Event)              { g.Events = append(g.Events, e) }
func (g *Game) chance() float64          { return g.rnd.Float64() }
func (g *Game) spread(k float64) float64 { return (g.rnd.Float64()*2 - 1) * k }

// Step moves everything on by one Tick. Events pile up until they are taken with Take.
func (g *Game) Step(in Input) {
	g.Clock += Tick
	switch g.Phase {
	case Choose:
		if in.Pick >= 1 && in.Pick <= len(g.Offer) && g.Clock > PickAfter {
			g.pick(g.Offer[in.Pick-1])
		}
		return
	case Lost:
		return
	}
	if g.box > 0 {
		if g.box -= Tick; g.box <= 0 {
			g.box = 0
			g.unpack()
			return
		}
	}
	if g.gift || g.due > 0 {
		g.offer()
		return
	}
	g.Time += Tick
	g.Here += Tick
	g.earn(Tick / 20)
	g.recharge()
	g.movers()
	g.zones()
	g.movePlayer(in)
	g.powers(in)
	g.fire(in)
	g.shoulder()
	g.moveShots()
	g.burnFires()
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
	g.shove()
	g.tidy()
	g.night()
	g.movePickups()
	if g.ComboFor -= Tick; g.ComboFor <= 0 {
		g.Combo = 0
	}
	if !g.Ready && g.Left() == 0 {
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
	bossAfter = 5.0  // how long a boss waits before it shows itself
	placeFor  = 50.0 // how long it takes to get through a place, more or less
)

// Quota is how many have to be shooed out of the place after n others before its flap opens, if there is no boss.
func Quota(n int) int {
	if n < WorldLong { // the first world goes quickly
		return 12 + 4*n
	}
	return min(5+7*n, 120)
}

// Left is how many still have to go before the flap opens. Where a boss hides, only the boss counts.
func (g *Game) Left() int {
	switch {
	case g.Boss:
		return 1
	case Hides(g.N):
		return 0
	}
	return max(0, Quota(g.N)-g.Out)
}

// Threat is how bad it is by now. It starts at 0, and goes up by one every 34 seconds.
func (g *Game) Threat() float64 { return g.Time / threatFor }

const threatFor = 34.0

// arrive lets them in, a few at a time, and more and more as time goes by.
func (g *Game) arrive() {
	threat := g.Threat()
	g.ringleader()
	if g.Boss && g.Here > bossAfter && !g.around(g.Who) {
		at := g.away()
		if g.Who == Sprinkler {
			at = g.burrow(at)
		}
		g.addFoe(g.Who, at)
	}
	pace := (0.24 + 0.08*threat + 0.013*threat*threat) * math.Sqrt(g.Mood.Rate)
	pace *= 1 + 0.55*math.Sin(g.Here*2*math.Pi/24-1) // it comes and goes, so that there is time to breathe
	if g.Boss && g.around(g.Who) {
		pace *= 0.35
	}
	g.budget = math.Min(g.budget+pace*Tick, 6+1.5*threat)
	if g.next -= Tick; g.next > 0 || len(g.Foes) >= min(5+int(1.5*threat), 34) {
		return
	}
	total, all := 0.0, g.guests()
	for _, c := range all {
		total += c.Often
	}
	pick := g.chance() * total
	for _, c := range all {
		if pick -= c.Often; pick > 0 {
			continue
		}
		if g.budget < c.Cost {
			g.next = 0.5 // save up for it
			return
		}
		g.budget -= c.Cost
		at := g.away()
		for i := range c.Pack {
			spot := at
			if i > 0 { // close together, but not in the same spot
				spot = at.Add(vec.Dir(float64(i)*2.4, 0).Mul(0.4))
			}
			g.addFoe(c.Kind, spot)
		}
		g.next = 0.35 / (1 + 0.1*threat)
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
		p.Slam = g.Has[UpPounce] > 0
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
		k := p.grip()
		if !p.Ground {
			k = 3.2
			if p.Jet {
				k = 6
			}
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
	g.fly(in)
	if !in.Hold && p.Vel.Y > 3.5 && p.Vel.Y < jumpSpeed { // let go early for a smaller jump
		p.Vel.Y -= 26 * Tick
	}
	air, fall := !p.Ground, p.Vel.Y
	a.Move(&p.Body, Tick)
	if a.Top > 0 && p.Pos.Y > a.Top {
		p.Pos.Y, p.Vel.Y = a.Top, math.Min(0, p.Vel.Y)
	}
	if p.Ground {
		p.Walked += p.Vel.Flat().Len() * Tick
		if air && fall < -5 {
			g.say(Event{Kind: Land, At: p.Pos, N: int(-fall)})
			if g.soft(p.Pos) {
				p.Vel.Y, p.Ground = math.Min(12, -fall*0.85), false
				g.say(Event{Kind: Bounce, At: p.Pos})
			}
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
	if p.Slam && p.Dash <= 0 && p.Ground {
		p.Slam = false
		g.say(Event{Kind: Stamp, At: p.Pos, To: p.Vel.Flat(), Text: a.Look})
	}
	if p.Pos.Y < -9 {
		p.Pos, p.Vel, p.Daze, p.Dash, p.Slam = p.safe, V{}, 0, 0, false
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

// Tank is how long the jetpack lasts, in seconds, or 0 without one.
func (g *Game) Tank() float64 { return [...]float64{0, 0.9, 1.8}[g.Has[UpJet]] }

// fly is the jetpack: after the last jump, for as long as the button is held and there is fuel. It fills up on the ground.
func (g *Game) fly(in Input) {
	p, tank := &g.P, g.Tank()
	if p.Ground {
		p.Fuel = math.Min(tank, p.Fuel+tank/jetFill*Tick)
	}
	p.Jet = in.Hold && !p.Ground && p.Jumps == 0 && p.Dash <= 0 && p.Fuel > 0 && p.Vel.Y <= jetRise
	if p.Jet {
		p.Fuel = math.Max(0, p.Fuel-Tick)
		p.Vel.Y = math.Min(jetRise, p.Vel.Y+(g.Arena.Gravity+jetPush)*Tick)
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
	if p.Daze > 0 || p.Dash > 0 || p.Power == Feral || g.Phase == Lost || g.Phase == Choose {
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
		if u.Kind == Orb {
			if u.gone = g.drift(u); u.gone {
				g.learn(1)
				g.say(Event{Kind: Got, At: u.Pos})
			}
			continue
		}
		if floor := g.Arena.Height(u.Pos.X, u.Pos.Z); u.Pos.Y > floor && floor != nowhere {
			u.Vel -= g.Arena.Gravity * Tick
			u.Pos.Y = math.Max(floor, u.Pos.Y+u.Vel*Tick)
		}
		to := p.Pos.Sub(u.Pos)
		if p.Hearts >= p.Most {
			continue
		}
		if u.Age > 0.3 && to.Len() < 4+float64(g.Perks[PerkNose]) {
			u.Pos = u.Pos.Add(to.Unit().Mul(18 * Tick))
		}
		if to.Flat().Len() > 1.1 || math.Abs(to.Y) > 1.5 {
			continue
		}
		u.gone = true
		p.Hearts++
		g.say(Event{Kind: Eat, At: u.Pos})
	}
	g.Pickups = keep(g.Pickups, func(u *Pickup) bool { return !u.gone && (u.Kind == Orb || u.Age < 40) })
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
