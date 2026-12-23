package game

import "math"

// Coin is what they drop. Each kind of animal has its own, and each weapon wants mostly one of them.
type Coin int

const (
	Nut Coin = iota
	Feather
	Quill
	Battery
	Coins
)

type Purse [Coins]int

var CoinNames = [Coins]string{"Acorns", "Feathers", "Quills", "Batteries"}

// drops is what each of them leaves behind, and how much of it.
var drops = [...]struct {
	Coin Coin
	N    int
}{Squirrel: {Nut, 2}, Pigeon: {Feather, 2}, Hedgehog: {Quill, 3}, Vacuum: {Battery, 3}, Thief: {}} // the thief leaves some of everything

// Rank is one thing to buy for a weapon. The numbers multiply what it had before, and 0 leaves it as it was.
type Rank struct {
	Name, About string
	Price       Purse
	Hurt, Wait  float64
	Full, Fill  float64 // how much it holds, and how long that takes to come back
	Wide        float64 // how far a bang or a squirt reaches
	Toy         bool    // its shots turn into toys
	More        bool    // the special thing that only this weapon can do, see fire
}

// Ranks are bought in this order. The first one is the weapon itself.
var Ranks = [Guns][]Rank{
	Hairball: {
		{Name: "Hairballs"},
		{Name: "Thicker fluff", About: "Every hit does half as much again", Price: Purse{Nut: 5}, Hurt: 1.5},
		{Name: "Quick paws", About: "Throw them a third faster", Price: Purse{Nut: 10, Feather: 4}, Wait: 0.75},
		{Name: "Two at a time", About: "Throw a pair with every throw", Price: Purse{Nut: 18, Quill: 6}, More: true},
	},
	Spray: {
		{Name: "Spray bottle", About: "Soaks everyone right in front of you. Does not reach far", Price: Purse{Nut: 5, Feather: 2}},
		{Name: "Bigger bottle", About: "Holds half as much again, and refills faster", Price: Purse{Nut: 4, Feather: 7}, Full: 1.5, Fill: 0.8},
		{Name: "Ice water", About: "Every hit does half as much again", Price: Purse{Feather: 10}, Hurt: 1.5},
		{Name: "Soaking wet", About: "Whoever gets wet is slow for a while", Price: Purse{Feather: 12, Battery: 5}, More: true},
	},
	Yarn: {
		{Name: "Yarn launcher", About: "It goes after them, then goes off. Good for crowds", Price: Purse{Nut: 6, Quill: 8}},
		{Name: "Squeaky mouse", About: "Every fifth one is a toy that they all run to, and then it goes off", Price: Purse{Nut: 8, Quill: 6}, Toy: true},
		{Name: "Bigger bang", About: "Reaches a third further", Price: Purse{Quill: 8}, Wide: 1.33},
		{Name: "Quick knitting", About: "Refills in half the time", Price: Purse{Feather: 5, Quill: 8}, Fill: 0.5},
		{Name: "Double knit", About: "Launches two at once", Price: Purse{Quill: 10, Battery: 6}, More: true},
	},
	Rifle: {
		{Name: "Chopstick rifle", About: "Slow, but very hard, and through everyone in line", Price: Purse{Nut: 6, Feather: 8}},
		{Name: "Sharper tip", About: "Every hit does half as much again", Price: Purse{Feather: 9, Quill: 4}, Hurt: 1.5},
		{Name: "Fresh rubber band", About: "Shoots half as often again", Price: Purse{Nut: 10, Feather: 9}, Wait: 0.66},
		{Name: "Splinters", About: "Whoever it shoos out bursts into splinters that hit everyone near", Price: Purse{Feather: 12, Quill: 8}, More: true},
	},
	Tennis: {
		{Name: "Tennis ball machine", About: "Takes a moment to get going. The balls bounce on to the next one", Price: Purse{Nut: 14, Feather: 6}},
		{Name: "Fresh felt", About: "Every hit does half as much again", Price: Purse{Nut: 16}, Hurt: 1.5},
		{Name: "Bigger basket", About: "Holds half as much again, and refills faster", Price: Purse{Nut: 14, Battery: 4}, Full: 1.5, Fill: 0.8},
		{Name: "Match point", About: "Balls bounce five times, and hit harder every time", Price: Purse{Nut: 20, Battery: 8}, More: true},
	},
	Cannon: {
		{Name: "Vacuum cannon", About: "Hold to suck in the small ones. Let go to fire them at the others", Price: Purse{Quill: 8, Battery: 6}},
		{Name: "Dust bombs", About: "Every hit does half as much again", Price: Purse{Battery: 8}, Hurt: 1.5},
		{Name: "Stronger motor", About: "Pulls from half as far again", Price: Purse{Quill: 6, Battery: 7}, Wide: 1.5},
		{Name: "Bigger bag", About: "Six fit in instead of three", Price: Purse{Quill: 10, Battery: 8}, More: true},
	},
	Shoulder: {
		{Name: "Shoulder laser", About: "Sits on your shoulder, and burns whoever is closest every few seconds", Price: Purse{Feather: 5, Battery: 6}},
		{Name: "Brighter dot", About: "Every hit does half as much again", Price: Purse{Battery: 7}, Hurt: 1.5},
		{Name: "Fresh batteries", About: "Fires again a third sooner", Price: Purse{Nut: 6, Battery: 7}, Wait: 0.67},
		{Name: "Two dots", About: "Burns the two closest at the same time", Price: Purse{Quill: 8, Battery: 8}, More: true},
	},
}

// Arm is a weapon with everything that was bought for it.
func (g *Game) Arm(w Gun) gunFacts {
	k := Arms[w]
	by := func(to *float64, much float64) {
		if much > 0 {
			*to *= much
		}
	}
	for _, r := range Ranks[w][:min(g.P.Rank[w], len(Ranks[w]))] {
		by(&k.Hurt, r.Hurt)
		by(&k.Wait, r.Wait)
		by(&k.Full, r.Full)
		by(&k.Fill, r.Fill)
		by(&k.Wide, r.Wide)
		k.More, k.Toy = k.More || r.More, k.Toy || r.Toy
	}
	k.Hurt *= 1 + sharper*float64(max(0, g.P.Rank[w]-len(Ranks[w])))
	k.Hurt *= 1 + 0.06*float64(g.Perks[PerkClaws])
	k.Fill /= 1 + 0.12*float64(g.Perks[PerkCharge])
	if w == Shoulder {
		k.Wait /= 1 + 0.12*float64(g.Perks[PerkCharge])
	}
	k.Full = math.Round(k.Full)
	return k
}

// Next is what can be bought for a weapon now, There is always something.
func (g *Game) Next(w Gun) *Rank {
	if n := g.P.Rank[w]; n < len(Ranks[w]) {
		return &Ranks[w][n]
	}
	more := g.P.Rank[w] - len(Ranks[w]) // when it has everything: a little more each time, for more each time
	r := &Rank{Name: "Even better", About: "Every hit does a little more"}
	r.Price[main[w]] = 12 + 5*more
	r.Price[main[(w+1)%Guns]] = 6 + 3*more
	return r
}

const sharper = 0.2 // adds up, so that a long run gets harder in the end

// main is what each weapon mostly costs.
var main = [Guns]Coin{Nut, Feather, Quill, Feather, Nut, Battery, Battery}

// Can says whether there is enough for the next thing for a weapon.
func (g *Game) Can(w Gun) bool {
	if g.Locked(w) {
		return false
	}
	r := g.Next(w)
	for c, n := range r.Price {
		if g.P.Purse[c] < n {
			return false
		}
	}
	return true
}

func (g *Game) buy(w Gun) {
	if w < 0 || w >= Guns || !g.Can(w) {
		g.say(Event{Kind: Dry})
		return
	}
	p, r := &g.P, g.Next(w)
	for c, n := range r.Price {
		p.Purse[c] -= n
	}
	p.Rank[w]++
	p.Ammo[w] = g.Arm(w).Full
	if p.Rank[w] == 1 && w < Held {
		p.Gun = w
	}
	g.say(Event{Kind: Bought, N: int(w), Text: r.Name})
}

// open stops the clock and shows the shop.
func (g *Game) open() {
	g.phase(Shop)
	g.say(Event{Kind: Opened})
}

func (g *Game) shop(in Input) {
	if g.Clock < 0.3 { // whatever was pressed was meant for something else
		return
	}
	if in.Buy > 0 {
		g.buy(Gun(in.Buy - 1))
	}
	if in.Shop {
		for w := range Guns {
			g.seen[w] = g.P.Rank[w]
			if g.Can(w) {
				g.seen[w]++
			}
		}
		g.phase(Fight)
		g.say(Event{Kind: Closed})
	}
}

// visit goes to the shop if there is something new to buy, and otherwise straight on.
func (g *Game) visit() {
	for w := range Guns {
		if g.Can(w) && g.seen[w] <= g.P.Rank[w] {
			g.open()
			return
		}
	}
	g.phase(Fight)
}

// drop leaves something behind where somebody was.
func (g *Game) drop(f *Foe) {
	if f.Kind == Thief {
		for c := range Coins {
			for range 8 {
				g.Pickups = append(g.Pickups, &Pickup{Kind: Money, Coin: c, Pos: f.Pos.Add(V{X: g.spread(3), Y: 1.5, Z: g.spread(3)}), Vel: 7 + g.spread(2)})
			}
		}
	}
	d := drops[f.Kind]
	for range d.N {
		if f.Pos.Y < -1 { // too far down to fetch
			g.P.Purse[d.Coin]++
			continue
		}
		at := f.Pos.Add(V{X: g.spread(0.5), Y: 0.8, Z: g.spread(0.5)})
		g.Pickups = append(g.Pickups, &Pickup{Kind: Money, Coin: d.Coin, Pos: at, Vel: 5 + g.spread(1)})
	}
}

// sweep picks up everything that is still lying around, so that nothing is lost on the way out.
func (g *Game) sweep() {
	for _, u := range g.Pickups {
		if u.Kind == Money {
			u.gone = true
			g.P.Purse[u.Coin]++
			g.say(Event{Kind: Got, At: u.Pos, N: int(u.Coin)})
		}
	}
	g.Pickups = keep(g.Pickups, func(u *Pickup) bool { return !u.gone })
}

// recharge fills up the weapons that are put away. The one in the paw has to wait.
func (g *Game) recharge() {
	p := &g.P
	for w := Spray; w < Held; w++ {
		if p.Rank[w] > 0 && p.Gun != w {
			k := g.Arm(w)
			p.Ammo[w] = math.Min(k.Full, p.Ammo[w]+k.Full/k.Fill*Tick)
		}
	}
}
