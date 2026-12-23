package game

const (
	UpCatnip = iota
	UpLives
	UpHop
	UpPounce
	UpSnack
	UpStatic
	UpDinner
)

// Upgrades are for the cat, and free. What is for the weapons is in shop.go. Three are offered on the way into every new place. Most is how often each can be picked.
var Upgrades = [...]struct {
	ID, Name, About string
	Most            int
}{
	{"catnip", "Catnip", "Run faster", 2},
	{"lives", "Nine lives", "Two more hearts, and all of them full", 3},
	{"hop", "Triple hop", "One more jump in the air", 2},
	{"pounce", "Mighty pounce", "Pouncing hurts them, and is ready sooner", 2},
	{"snack", "Snack break", "More of them drop a fish", 2},
	{"static", "Static fur", "Hits spark across to another one nearby", 2},
	{"dinner", "Big dinner", "All hearts full again", 1 << 30},
}

func (g *Game) offer() {
	g.Offer = g.Offer[:0]
	for _, i := range g.rnd.Perm(len(Upgrades)) {
		if g.Has[i] >= Upgrades[i].Most || (i == UpDinner && g.P.Hearts == g.P.Most) {
			continue
		}
		if g.Offer = append(g.Offer, i); len(g.Offer) == 3+g.Perks[PerkLuck] {
			break
		}
	}
	if len(g.Offer) == 0 {
		g.visit()
		return
	}
	g.phase(Choose)
	g.say(Event{Kind: Offer})
}

func (g *Game) pick(i int) {
	g.gain(i)
	g.say(Event{Kind: Picked, N: i, Text: Upgrades[i].Name})
	g.visit()
}

func (g *Game) gain(i int) {
	g.Has[i]++
	p := &g.P
	switch i {
	case UpLives:
		p.Most += 2
		p.Hearts = p.Most
	case UpDinner:
		p.Hearts = p.Most
	}
}
