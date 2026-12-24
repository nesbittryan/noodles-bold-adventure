package game

import "math"

// Rank is one step up for a weapon. The numbers multiply what it had before, and 0 leaves it as it was.
type Rank struct {
	Name, About string
	Hurt, Wait  float64
	Full, Fill  float64 // how much it holds, and how long that takes to come back
	Wide        float64 // how far a bang or a squirt reaches
	Toy         bool    // it can launch toys as well
	More        bool    // the special thing that only this weapon can do, see fire
}

// Ranks come in this order. The first one is the weapon itself.
var Ranks = [Guns][]Rank{
	Hairball: {
		{Name: "Hairballs"},
		{Name: "Thicker fluff", About: "Every hit does 50% more damage", Hurt: 1.5},
		{Name: "Quick paws", About: "Throw them 33% faster", Wait: 0.75},
		{Name: "One in each paw", About: "Right click throws with the left paw. Use them one by one, or both together", More: true},
	},
	Yarn: {
		{Name: "Yarn launcher", About: "It goes after them, then goes off. Good for crowds"},
		{Name: "Squeaky mouse", About: "Right click launches a toy that they all run to, and then it goes off. Holds two", Toy: true},
		{Name: "Bigger bang", About: "Reaches 33% further", Wide: 1.33},
		{Name: "Quick knitting", About: "Refills in half the time", Fill: 0.5},
		{Name: "Double knit", About: "Launches two at once", More: true},
	},
	Rifle: {
		{Name: "Chopstick rail gun", About: "Goes through everyone in line. Hold right click to set one on fire, and it explodes where it lands"},
		{Name: "Sharper tip", About: "Every hit does 50% more damage", Hurt: 1.5},
		{Name: "Stronger magnets", About: "Shoots and charges 50% faster", Wait: 0.66},
		{Name: "Splinters", About: "Whoever it shoos out bursts into splinters that hit everyone near", More: true},
	},
	Tennis: {
		{Name: "Tennis ball machine", About: "The balls bounce on to the next one. It has to be empty before it refills"},
		{Name: "Fresh felt", About: "Every hit does 50% more damage", Hurt: 1.5},
		{Name: "Bigger basket", About: "Holds 50% more, and refills faster", Full: 1.5, Fill: 0.8},
		{Name: "Match point", About: "Balls hit harder, and bounce five times", Hurt: 1.4, More: true},
	},
	Spray: {
		{Name: "Spray bottle", About: "Sits on your shoulder, and soaks everyone close to you with a burst of squirts. Then it refills"},
		{Name: "Bigger bottle", About: "Holds 50% more, and refills faster", Full: 1.5, Fill: 0.8},
		{Name: "Ice water", About: "Every hit does 50% more damage", Hurt: 1.5},
		{Name: "Soaking wet", About: "Water slows them down, and reaches 20% further", Wide: 1.2, More: true},
	},
	Laser: {
		{Name: "Shoulder laser", About: "Sits on your shoulder, and burns whoever is closest in front of you"},
		{Name: "Brighter dot", About: "Every hit does 50% more damage", Hurt: 1.5},
		{Name: "Fresh batteries", About: "Fires 50% more often", Wait: 0.67},
		{Name: "Two dots", About: "Burns the two closest at the same time", More: true},
	},
}

// Arm is a weapon with everything that was picked for it.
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
	k.Hurt *= 1 + 0.06*float64(g.Perks[PerkClaws])
	k.Fill /= 1 + 0.12*float64(g.Perks[PerkCharge])
	if w == Laser {
		k.Wait /= 1 + 0.12*float64(g.Perks[PerkCharge])
	}
	k.Full = math.Round(k.Full)
	return k
}

// recharge fills up the weapons that are put away. The one in the paw has to wait, and what is on the shoulder sees to
// itself.
func (g *Game) recharge() {
	p := &g.P
	for w := Yarn; w < Held; w++ {
		k := g.Arm(w)
		if p.Rank[w] == 0 || p.Gun == w || p.Ammo[w] >= k.Full && (!k.Toy || p.Mice >= MostMice) {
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
		if k.Toy {
			p.Mice = math.Min(MostMice, p.Mice+MostMice/k.Fill*Tick)
		}
		if p.Ammo[w] >= k.Full && (!k.Toy || p.Mice >= MostMice) {
			g.say(Event{Kind: Filled, N: int(w)})
		}
	}
}
