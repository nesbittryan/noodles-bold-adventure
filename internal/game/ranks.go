package game

import "math"

// Trait is something special that a step gives to a weapon. A weapon has all those of the steps that were picked.
type Trait uint64

const (
	TwoPaws     Trait = 1 << iota // hairballs: the left paw throws as well
	WarmedUp                      // throws get faster while they keep hitting
	HairStorm                     // both paws together throw a third one, through everybody
	BigHair                       // one big one, which bursts
	Sticky                        // what it bursts into slows them down
	ChainHair                     // and bursts once more
	Toys                          // yarn: it can launch mice too, see alt
	WindUp                        // which drive to where most of them are
	MouseTrap                     // and pull them together
	TwoBalls                      // two balls of yarn at once
	Tangles                       // the bang leaves them stuck
	LooseEnd                      // hurting one that is stuck hurts the others
	Splints                       // chopsticks: whoever is shooed out bursts into splinters
	Skewer                        // harder for everybody it went through already
	Ricochet                      // off the first wall, and through them again
	DryWood                       // the fire reaches further
	Embers                        // and goes on burning on the floor
	Fireworks                     // whoever it shoos out goes off too
	MoreHops                      // tennis balls: more bounces
	MultiBall                     // every tenth one splits
	MatchPoint                    // every bounce is harder than the last
	Straight                      // no bounces, but harder
	Topspin                       // harder and harder on the same one
	Ace                           // one huge serve
	Soaking                       // water: slows them down
	ColdSnap                      // and freezes them
	Nozzle                        // hard from close by
	LastDrop                      // the last squirt is a wave
	TwoDots                       // laser: two at the same time
	ChaseDot                      // they run after the dot
	HotDot                        // hotter and hotter on the same one
	BurnThrough                   // and on to the next one
)

// Rank is one step up for a weapon. The numbers multiply what it had before, and 0 leaves it as it was.
type Rank struct {
	ID          string // what it is remembered under, with the weapon. It has to stay the same
	Name, About string
	Hurt, Wait  float64
	Full, Fill  float64 // how much it holds, and how long that takes to come back
	Wide        float64 // how far a bang or a squirt reaches
	Can         Trait
}

// Path is one of the two ways a weapon can go after the steps in Ranks. Picking one closes the other.
type Path struct {
	Name, About string
	Steps       []Rank
}

// Ranks come in this order. The first one is the weapon itself.
var Ranks = [Guns][]Rank{
	Hairball: {
		{ID: "0", Name: "Hairballs"},
		{ID: "1", Name: "Thicker fluff", About: "Every hit does 50% more damage", Hurt: 1.5},
		{ID: "2", Name: "Quick paws", About: "Throw them 33% faster", Wait: 0.75},
	},
	Yarn: {
		{ID: "0", Name: "Yarn launcher", About: "It goes after them, then goes off. Good for crowds"},
		{ID: "2", Name: "Bigger bang", About: "Reaches 33% further", Wide: 1.33},
		{ID: "3", Name: "Quick knitting", About: "Refills and reloads in half the time", Fill: 0.5},
	},
	Rifle: {
		{ID: "0", Name: "Chopstick rail gun", About: "Goes through everyone in line. Hold right click to set one on fire, and it explodes where it lands"},
		{ID: "1", Name: "Sharper tip", About: "Every hit does 50% more damage", Hurt: 1.5},
		{ID: "2", Name: "Stronger magnets", About: "Shoots and charges 50% faster", Wait: 0.66},
	},
	Tennis: {
		{ID: "0", Name: "Tennis ball machine", About: "The balls bounce on to the next one. It has to be empty before it refills"},
		{ID: "1", Name: "Fresh felt", About: "Every hit does 50% more damage", Hurt: 1.5},
		{ID: "2", Name: "Bigger basket", About: "Holds 50% more, and refills faster", Full: 1.5, Fill: 0.8},
	},
	Spray: {
		{ID: "0", Name: "Spray bottle", About: "Sits on your shoulder, and soaks everyone close to you with a burst of squirts. Then it refills"},
		{ID: "1", Name: "Bigger bottle", About: "Holds 50% more, and refills faster", Full: 1.5, Fill: 0.8},
		{ID: "2", Name: "Ice water", About: "Every hit does 50% more damage", Hurt: 1.5},
	},
	Laser: {
		{ID: "0", Name: "Shoulder laser", About: "Sits on your shoulder, and burns whoever is closest in front of you"},
		{ID: "1", Name: "Brighter dot", About: "Every hit does 50% more damage", Hurt: 1.5},
		{ID: "2", Name: "Fresh batteries", About: "Fires 50% more often", Wait: 0.67},
	},
}

// Paths are what every weapon can become. The first one comes with the weapon, and the second one has to be bought, see
// wider.
var Paths = [Guns][2]Path{
	Hairball: {
		{"One in each paw", "For speed", []Rank{
			{ID: "3", Name: "One in each paw", About: "Right click throws with the left paw. Use them one by one, or both together", Can: TwoPaws},
			{ID: "a2", Name: "Warmed up", About: "Throws get faster while you keep hitting, up to 50%", Can: WarmedUp},
			{ID: "a3", Name: "Hair storm", About: "Both paws together throw a third hairball, which goes through everyone", Can: HairStorm},
		}},
		{"The big one", "For a big burst", []Rank{
			{ID: "b1", Name: "Big hairball", About: "Throws a third as often, hits four times as hard, and bursts into six small ones", Hurt: 4, Wait: 3, Can: BigHair},
			{ID: "b2", Name: "Sticky fluff", About: "The small ones slow down whoever they hit", Can: Sticky},
			{ID: "b3", Name: "Chain reaction", About: "The small ones burst once more", Can: ChainHair},
		}},
	},
	Yarn: {
		{"Mouse house", "Lure them in", []Rank{
			{ID: "1", Name: "Squeaky mouse", About: "Right click launches a toy that they all run to, and then it goes off. You have two, and they come back by themselves", Can: Toys},
			{ID: "a2", Name: "Wind-up mouse", About: "The mouse drives to the biggest group before it squeaks", Can: WindUp},
			{ID: "a3", Name: "Mouse trap", About: "Pulls everyone near it together, just before it goes off", Can: MouseTrap},
		}},
		{"Tangle", "Hold them still", []Rank{
			{ID: "4", Name: "Double knit", About: "Launches two at once", Can: TwoBalls},
			{ID: "b2", Name: "Tangled up", About: "The bang leaves them stuck in yarn for two seconds. Bosses only slow down", Can: Tangles},
			{ID: "b3", Name: "Loose end", About: "Hurting one that is tangled hurts the others for 50% of it", Can: LooseEnd},
		}},
	},
	Rifle: {
		{"Straight through", "For lines", []Rank{
			{ID: "3", Name: "Splinters", About: "Whoever it shoos out bursts into splinters that hit everyone near", Can: Splints},
			{ID: "a2", Name: "Skewer", About: "Hits 25% harder for everyone it has already gone through", Can: Skewer},
			{ID: "a3", Name: "Ricochet", About: "Bounces off the first wall, and goes through everyone again", Can: Ricochet},
		}},
		{"Kindling", "For fire", []Rank{
			{ID: "b1", Name: "Dry wood", About: "Burning chopsticks explode 50% wider", Can: DryWood},
			{ID: "b2", Name: "Embers", About: "The explosion leaves a fire on the floor for three seconds", Can: Embers},
			{ID: "b3", Name: "Fireworks", About: "Whoever the fire shoos out explodes too", Can: Fireworks},
		}},
	},
	Tennis: {
		{"Full court", "For crowds", []Rank{
			{ID: "a1", Name: "Extra bounce", About: "Balls bounce four times, up from two", Can: MoreHops},
			{ID: "a2", Name: "Multi-ball", About: "Every tenth ball splits in two when it bounces", Can: MultiBall},
			{ID: "3", Name: "Match point", About: "Balls bounce five times, and every bounce is harder than the last", Can: MatchPoint},
		}},
		{"Hard serve", "For bosses", []Rank{
			{ID: "b1", Name: "Tight strings", About: "Balls fly straight and hit 50% harder, but no longer bounce", Hurt: 1.5, Can: Straight},
			{ID: "b2", Name: "Topspin", About: "Hitting the same one keeps adding damage, up to double", Can: Topspin},
			{ID: "b3", Name: "Ace", About: "Right click spends 40 balls on one huge serve that stuns. Bosses only slow down", Can: Ace},
		}},
	},
	Spray: {
		{"Soaker", "Slow them down", []Rank{
			{ID: "3", Name: "Soaking wet", About: "Water slows them down, and reaches 20% further", Wide: 1.2, Can: Soaking},
			{ID: "a2", Name: "Cold snap", About: "Three squirts in a row freeze them for a moment. Bosses only slow down", Can: ColdSnap},
		}},
		{"Pressure washer", "For damage", []Rank{
			{ID: "b1", Name: "Power nozzle", About: "Hits twice as hard within three metres, and pushes them back", Can: Nozzle},
			{ID: "b2", Name: "Last drop", About: "The last squirt of every bottle is a wave with triple damage", Can: LastDrop},
		}},
	},
	Laser: {
		{"Two dots", "For crowds", []Rank{
			{ID: "3", Name: "Two dots", About: "Burns the two closest at the same time", Can: TwoDots},
			{ID: "a2", Name: "Chase the dot", About: "Whoever is hit runs after the dot for two seconds, away from you", Can: ChaseDot},
		}},
		{"Hot dot", "For bosses", []Rank{
			{ID: "b1", Name: "Hot dot", About: "Stays on one of them, and burns harder the longer it does, up to triple", Can: HotDot},
			{ID: "b2", Name: "Burn through", About: "When one is shooed out, the beam goes on to the next, just as hot", Can: BurnThrough},
		}},
	},
}

// Steps is how many steps a weapon has in a run, with the weapon itself.
func (w Gun) Steps() int { return len(Ranks[w]) + len(Paths[w][0].Steps) }

// picked is every step a weapon has by now.
func (p *Player) picked(w Gun) []Rank {
	n := p.Rank[w]
	if n <= len(Ranks[w]) {
		return Ranks[w][:n]
	}
	all := Ranks[w][:len(Ranks[w]):len(Ranks[w])]
	if k := p.Path[w]; k > 0 {
		steps := Paths[w][k-1].Steps
		all = append(all, steps[:min(n-len(Ranks[w]), len(steps))]...)
	}
	return all
}

// Fork says whether the next thing for a weapon is to pick one of its paths.
func (g *Game) Fork(w Gun) bool { return g.P.Rank[w] == len(Ranks[w]) && g.P.Path[w] == 0 }

// Next is the next step up for a weapon, or nil when it has everything, or has to pick a path first.
func (g *Game) Next(w Gun) *Rank {
	n := g.P.Rank[w]
	if n < len(Ranks[w]) {
		return &Ranks[w][n]
	}
	if k := g.P.Path[w]; k > 0 {
		if steps := Paths[w][k-1].Steps; n-len(Ranks[w]) < len(steps) {
			return &steps[n-len(Ranks[w])]
		}
	}
	return nil
}

// Has says whether a weapon has something special.
func (k gunFacts) Has(t Trait) bool { return k.Can&t != 0 }

// Arm is a weapon with everything that was picked for it.
func (g *Game) Arm(w Gun) gunFacts {
	k := Arms[w]
	by := func(to *float64, much float64) {
		if much > 0 {
			*to *= much
		}
	}
	for _, r := range g.P.picked(w) {
		by(&k.Hurt, r.Hurt)
		by(&k.Wait, r.Wait)
		by(&k.Full, r.Full)
		by(&k.Fill, r.Fill)
		by(&k.Wide, r.Wide)
		k.Can |= r.Can
	}
	k.Hurt *= 1 + 0.06*float64(g.Perks[PerkClaws])
	k.Fill /= 1 + 0.12*float64(g.Perks[PerkCharge])
	if w == Laser {
		k.Wait /= 1 + 0.12*float64(g.Perks[PerkCharge])
	}
	k.Full = math.Round(k.Full)
	return k
}

// mouseBack is how many seconds it takes until there is another mouse.
const mouseBack = 14.0

// inHand is how much sooner a weapon is full again in the paw than when it is put away.
const inHand = 3.0

// Reloading says how far the weapon in the paw is with that, from 0 to 1, and how many seconds it takes in all.
func (g *Game) Reloading() (far, long float64, yes bool) {
	p := &g.P
	if p.Gun == Hairball || p.Ammo[p.Gun] >= 1 {
		return 0, 0, false
	}
	return p.Load[p.Gun], g.Arm(p.Gun).Fill / inHand, true
}

// recharge fills up the weapons. The one in the paw does so only once it is empty, all at once, but sooner. The others do
// it bit by bit. What is on the shoulder sees to itself.
func (g *Game) recharge() {
	p := &g.P
	for w := Yarn; w < Held; w++ {
		if p.Rank[w] == 0 {
			continue
		}
		k := g.Arm(w)
		if k.Has(Toys) && p.Mice < MostMice { // they take their own time, wherever the launcher is
			p.Mice = math.Min(MostMice, p.Mice+Tick/mouseBack)
		}
		if p.Gun == w {
			if p.Ammo[w] >= 1 {
				continue
			}
			if p.Load[w] == 0 {
				p.Load[w] = p.Ammo[w] / k.Full
				g.say(Event{Kind: Reload, N: int(w)})
			}
			if p.Load[w] += Tick * inHand / k.Fill; p.Load[w] >= 1 {
				p.Ammo[w], p.Load[w] = k.Full, 0
				g.say(Event{Kind: Reloaded, N: int(w)})
			}
			continue
		}
		if p.Load[w] > 0 && !k.Once { // it was put away in the middle of that
			p.Ammo[w], p.Load[w] = math.Max(p.Ammo[w], math.Floor(p.Load[w]*k.Full)), 0
		}
		if p.Ammo[w] >= k.Full {
			continue
		}
		if k.Once {
			if p.Ammo[w] >= 1 {
				continue
			}
			if p.Load[w] += Tick / k.Fill; p.Load[w] >= 1 {
				p.Ammo[w], p.Load[w] = k.Full, 0
			}
		} else {
			p.Ammo[w] = math.Min(k.Full, p.Ammo[w]+k.Full/k.Fill*Tick)
		}
		if p.Ammo[w] >= k.Full {
			g.say(Event{Kind: Filled, N: int(w)})
		}
	}
}

// has says the same without working out all the rest.
func (p *Player) has(w Gun, t Trait) bool {
	for _, r := range p.picked(w) {
		if r.Can&t != 0 {
			return true
		}
	}
	return false
}
