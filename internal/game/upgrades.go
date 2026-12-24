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
	{"catnip", "Catnip", "Run faster", 2},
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
	N      int // which weapon, or which of the Upgrades
}

// PickAfter is how long it takes before anything can be picked, so that nobody picks by accident in the middle of a fight.
const PickAfter = 0.5

// Next is the next step up for a weapon, or nil when it has everything.
func (g *Game) Next(w Gun) *Rank {
	if n := g.P.Rank[w]; n < len(Ranks[w]) {
		return &Ranks[w][n]
	}
	return nil
}

// left is everything that can still be picked, in any order.
func (g *Game) left() (arms, cat []Choice) {
	for _, i := range g.rnd.Perm(int(Guns)) {
		if w := Gun(i); !g.Locked(w) && g.Next(w) != nil {
			arms = append(arms, Choice{true, i})
		}
	}
	for _, i := range g.rnd.Perm(len(Upgrades)) {
		if i == UpJet && g.Has[UpHop] == 0 { // it comes after the triple jump
			continue
		}
		if g.Has[i] < Upgrades[i].Most && (i != UpDinner || g.P.Hearts*2 <= g.P.Most) {
			cat = append(cat, Choice{false, i})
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
	if !g.armed() { // a second weapon comes first
		for i, c := range arms {
			if g.P.Rank[c.N] == 0 {
				arms[0], arms[i] = arms[i], arms[0]
				break
			}
		}
	}
	k := min(len(arms), 1+g.rnd.IntN(n-1)) // so many for weapons, and there is always something for the cat as well
	k = max(k, min(len(arms), n-len(cat)))
	g.Offer = append(append(g.Offer[:0], arms[:k]...), cat[:min(len(cat), n-k)]...)
	g.rnd.Shuffle(len(g.Offer), func(i, j int) { g.Offer[i], g.Offer[j] = g.Offer[j], g.Offer[i] })
	g.phase(Choose)
	g.say(Event{Kind: Offer, N: level})
}

// armed says whether there is anything but hairballs.
func (g *Game) armed() bool {
	for _, n := range g.P.Rank[Hairball+1:] {
		if n > 0 {
			return true
		}
	}
	return false
}

func (g *Game) pick(c Choice) {
	id := g.ID(c)
	g.gain(c)
	g.P.Heat = 0                       // nobody holds the button any more
	g.P.Daze = math.Max(g.P.Daze, 0.5) // a moment to look around again
	g.phase(Fight)
	g.say(Event{Kind: Picked, Text: id})
}

func (g *Game) gain(c Choice) {
	p := &g.P
	if c.Weapon {
		w := Gun(c.N)
		p.Rank[w]++
		g.Refill(w)
		if p.Rank[w] == 1 && w < Held {
			p.Gun = w
		} else if p.Rank[w] == 1 {
			g.mount(w)
		}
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
