package game

const (
	UpQuick = iota
	UpGiant
	UpCatnip
	UpLives
	UpHop
	UpPounce
	UpSnack
	UpStatic
	UpPockets
)

// Upgrades are offered three at a time. Most is how often each can be picked.
var Upgrades = [...]struct {
	ID, Name, About string
	Most            int
}{
	{"quick", "Quick paws", "Shoot a fifth faster", 3},
	{"giant", "Giant hairball", "Every hit does a quarter more", 3},
	{"catnip", "Catnip", "Run faster", 2},
	{"lives", "Nine lives", "Two more hearts, and all of them full", 3},
	{"hop", "Triple hop", "One more jump in the air", 2},
	{"pounce", "Mighty pounce", "Pouncing hurts them, and is ready sooner", 2},
	{"snack", "Snack break", "More of them drop a fish", 2},
	{"static", "Static fur", "Hits spark across to another one nearby", 2},
	{"pockets", "Deep pockets", "Carry half as much again, and fill up now", 2},
}

func (g *Game) offer() {
	g.Offer = g.Offer[:0]
	for _, i := range g.rnd.Perm(len(Upgrades)) {
		if g.Has[i] >= Upgrades[i].Most || (i == UpPockets && !g.P.Has[Scatter]) {
			continue
		}
		if g.Offer = append(g.Offer, i); len(g.Offer) == 3 {
			break
		}
	}
	if len(g.Offer) == 0 {
		g.phase(g.afterPick)
		return
	}
	g.phase(Choose)
	g.say(Event{Kind: Offer})
}

func (g *Game) pick(i int) {
	g.Has[i]++
	p := &g.P
	switch i {
	case UpLives:
		p.Most += 2
		p.Hearts = p.Most
	case UpPockets:
		for w := Scatter; w < Guns; w++ {
			if p.Has[w] {
				p.Ammo[w] = g.Holds(w)
			}
		}
	}
	g.say(Event{Kind: Picked, N: i, Text: Upgrades[i].Name})
	g.phase(g.afterPick)
}
