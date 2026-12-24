package game

import "math"

const (
	UpCatnip = iota
	UpLives
	UpHop
	UpJet
	UpPounce
	UpSnack
	UpStatic
	UpDinner
)

// Upgrades are for the cat. What is for the weapons is in ranks.go. Most is how often each can be picked.
var Upgrades = [...]struct {
	ID, Name, About string
	Most            int
}{
	{"catnip", "Fast feet", "Run faster", 2},
	{"lives", "Nine lives", "Two more hearts, and all of them full", 3},
	{"hop", "Triple jump", "One more jump in the air", 1},
	{"jet", "Jetpack", "After the third jump, hold Space to fly for a moment", 2},
	{"pounce", "Mighty pounce", "Pouncing hurts them, ends in a paw slam, and is ready sooner", 2},
	{"snack", "Snack break", "More of them drop a fish", 2},
	{"static", "Static fur", "Hits spark across to another one nearby", 2},
	{"dinner", "Big dinner", "All hearts full again", 1 << 30},
}

// Up is what an upgrade is called, and what it does when it is picked now.
func (g *Game) Up(i int) (name, about string) { return upgrade(i, g.Has[i]) }

func upgrade(i, has int) (name, about string) {
	if i == UpJet && has > 0 {
		return "Bigger tank", "Twice as much fuel for the jetpack"
	}
	return Upgrades[i].Name, Upgrades[i].About
}

// Choice is one of the things to pick from: a step up for a weapon, or something for the cat.
type Choice struct {
	Weapon bool
	N      int  // which weapon, or which of the Upgrades
	Path   int  // 1 or 2 for one of the paths of the weapon, at the fork
	Toy    bool // a new toy for keeps, and N is which of the PerkList
}

// PickAfter is how long it takes before anything can be picked, so that nobody picks by accident in the middle of a fight.
const PickAfter = 0.5

// left is everything that can still be picked, in any order.
func (g *Game) left() (arms, cat []Choice) {
	for _, i := range g.rnd.Perm(int(Guns)) {
		if w := Gun(i); g.P.Rank[w] > 0 && (g.Fork(w) || g.Next(w) != nil) {
			arms = append(arms, Choice{Weapon: true, N: i})
		}
	}
	for _, i := range g.rnd.Perm(len(Upgrades)) {
		if i == UpJet && g.Has[UpHop] == 0 { // it comes after the triple jump
			continue
		}
		if g.Has[i] < Upgrades[i].Most && (i != UpDinner || g.P.Hearts*2 <= g.P.Most) {
			cat = append(cat, Choice{N: i})
		}
	}
	return
}

// offer stops the clock and lets the cat pick something, for a new place or for a level.
func (g *Game) offer() {
	level := 0
	if g.gift {
		g.gift = false
	} else {
		level = g.Level - g.due + 1
		g.due--
	}
	arms, cat := g.left()
	if len(arms)+len(cat) == 0 { // it has everything there is
		g.P.Hearts = min(g.P.Most, g.P.Hearts+1)
		g.earn(1)
		g.say(Event{Kind: Eat, At: g.P.Pos})
		return
	}
	n := 3 + g.Perks[PerkLuck]
	k := min(len(arms), 1+g.rnd.IntN(n-1)) // so many for weapons, and there is always something for the cat as well
	k = max(k, min(len(arms), n-len(cat)))
	g.Offer = append(append(g.Offer[:0], arms[:k]...), cat[:min(len(cat), n-k)]...)
	g.rnd.Shuffle(len(g.Offer), func(i, j int) { g.Offer[i], g.Offer[j] = g.Offer[j], g.Offer[i] })
	g.phase(Choose)
	g.say(Event{Kind: Offer, N: level})
}

// Shut says whether something that is on offer still has to be bought first.
func (g *Game) Shut(c Choice) bool { return c.Path > 0 && !g.Perks.OpenPath(Gun(c.N), c.Path) }

// AtFork says whether the cat is picking a path now, and not an upgrade.
func (g *Game) AtFork() bool { return len(g.Offer) > 0 && g.Offer[0].Path > 0 }

func (g *Game) pick(c Choice) {
	if g.Shut(c) {
		g.say(Event{Kind: Dry})
		return
	}
	if c.Weapon && c.Path == 0 && g.Fork(Gun(c.N)) { // both paths come next to each other
		g.Offer = append(g.Offer[:0], Choice{Weapon: true, N: c.N, Path: 1}, Choice{Weapon: true, N: c.N, Path: 2})
		g.phase(Choose)
		g.say(Event{Kind: Offer, N: PathOffer})
		return
	}
	id := ""
	if c.Toy {
		g.Perks[c.N]++
		g.say(Event{Kind: Unwrap, N: c.N})
	} else {
		id = g.ID(c)
		g.gain(c)
	}
	g.P.Heat = 0                       // nobody holds the button any more
	g.P.Daze = math.Max(g.P.Daze, 0.5) // a moment to look around again
	g.phase(Fight)
	g.say(Event{Kind: Picked, Text: id})
}

func (g *Game) gain(c Choice) {
	p := &g.P
	if c.Weapon {
		w := Gun(c.N)
		if c.Path > 0 {
			p.Path[w] = c.Path
		}
		p.Rank[w]++
		g.Refill(w)
		return
	}
	g.Has[c.N]++
	switch c.N {
	case UpLives:
		p.Most += 2
		p.Hearts = p.Most
	case UpDinner:
		p.Hearts = p.Most
	case UpJet:
		p.Fuel = g.Tank()
	}
}

// What golden treats are given for, besides every 20 seconds.
const (
	PlaceTreats = 4
	BossTreats  = 20
	noToys      = 30 // instead of a toy, when all of them are there already
)

const boxAfter = 1.6 // how long there is to look at a boss running off

// toys is everything new that a boss may leave behind, weapons first.
func (g *Game) toys() (out []int) {
	for w := range Guns {
		if i := keys[w]; w != Hairball && !g.Perks.Open(w) {
			out = append(out, i)
		}
	}
	arms := len(out)
	for _, i := range []int{PerkZoom, PerkFeral, PerkCatnip, PerkKitten, PerkBlast} {
		if g.Perks[i] == 0 {
			out = append(out, i)
		}
	}
	for w := range Guns {
		if g.Perks.Open(w) && g.Perks[wider[w]] == 0 {
			out = append(out, wider[w])
		}
	}
	mix := func(l []int) { g.rnd.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] }) }
	mix(out[:arms])
	mix(out[arms:])
	return
}

// unpack lets the cat pick a toy that the boss has dropped. It is there for good, and costs nothing.
func (g *Game) unpack() {
	all := g.toys()
	if len(all) == 0 {
		g.earn(noToys)
		return
	}
	arms := 0
	for arms < len(all) && g.weapon(all[arms]) {
		arms++
	}
	g.Offer = g.Offer[:0]
	take := func(n int) {
		for _, i := range all[:n] {
			g.Offer = append(g.Offer, Choice{Toy: true, N: i})
		}
		all = all[n:]
	}
	first := min(arms, 2)
	if len(all)-arms == 0 {
		first = min(arms, 3)
	}
	take(first)
	all = all[arms-first:]
	take(min(len(all), 3-first))
	g.phase(Choose)
	g.say(Event{Kind: Offer, N: BoxOffer})
}

func (g *Game) weapon(perk int) bool {
	for w := Yarn; w < Guns; w++ {
		if keys[w] == perk {
			return true
		}
	}
	return false
}

// The N of an Offer when it is not for a level or a new place.
const (
	PathOffer = -1
	BoxOffer  = -2
)
