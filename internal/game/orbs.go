package game

import "math"

// Experience: everybody who is shooed out leaves orbs behind, which drift to the cat by themselves. Enough of them make
// a level, and every level brings a choice, see upgrades.go.

// worth is how many orbs each of them leaves.
var worth = [...]int{Squirrel: 1, Pigeon: 1, Hedgehog: 2, Vacuum: 3, Thief: 30, Sprinkler: 20, Queen: 20, Mothership: 20, Owl: 20, Toaster: 20, SockMonster: 20, Collar: 20, Octopus: 20, Nutcracker: 20, Sock: 1,
	Wasp: 1, Mole: 2, Rat: 1, Raccoon: 2, SpaceMouse: 1, Toad: 2, Spider: 1, Beetle: 2, Ant: 1, Chili: 1, Popcorn: 1, DustBunny: 2, Iron: 2, Flea: 1, PillBottle: 1,
	Syringe: 2, Piranha: 1, Puffer: 2, Jellyfish: 2, Gingerbread: 1, Snowman: 2, Bauble: 2}

// crumbs is how likely they are to leave something, compared with the others. There are very many of the small ones.
func crumbs(k FoeKind) float64 {
	if facts[k].HP < 27 && k != Pigeon {
		return 0.45
	}
	return 1
}

// How orbs drift, in metres a second. The cat is faster than that, until they are close.
const (
	orbRests = 0.6 // seconds before it starts
	orbSlow  = 2.5
	orbMore  = 1.4 // faster by this much every second
	orbFast  = 9.0
	orbNear  = 3.5 // from here on it hurries
)

func (g *Game) drop(f *Foe) {
	n := worth[f.Kind]
	switch {
	case f.Big:
		n = bigOrbs
	case f.Bit:
		n = 0
	case n == 1 && g.chance() > crumbs(f.Kind)+0.15:
		n = 0
	}
	for range n {
		at := f.Pos.Add(V{X: g.spread(f.R + 0.3), Y: 0.8, Z: g.spread(f.R + 0.3)})
		at.Y = math.Max(at.Y, -1)
		g.Pickups = append(g.Pickups, &Pickup{Kind: Orb, Pos: at, Vel: 4 + g.spread(1.5)})
	}
}

// drift moves an orb, and says whether it has arrived.
func (g *Game) drift(u *Pickup) bool {
	if u.Age < orbRests {
		u.Vel -= g.Arena.Gravity * Tick
		u.Pos.Y += u.Vel * Tick
		if floor := g.Arena.Height(u.Pos.X, u.Pos.Z); floor != nowhere {
			u.Pos.Y = math.Max(u.Pos.Y, floor+0.3)
		}
		return false
	}
	to := g.P.Pos.Up(0.6).Sub(u.Pos)
	fast := math.Min(orbFast, orbSlow+orbMore*(u.Age-orbRests)) * (1 + 0.3*float64(g.Perks[PerkNose]))
	if to.Len() < orbNear {
		fast += 9
	}
	u.Pos = u.Pos.Add(to.Unit().Mul(math.Min(to.Len(), fast*Tick)))
	return to.Len() < 0.8
}

// sweep takes in every orb that is still on its way, so that nothing is lost on the way out.
func (g *Game) sweep() {
	n := 0
	g.Pickups = keep(g.Pickups, func(u *Pickup) bool {
		if u.Kind == Orb {
			n++
		}
		return u.Kind != Orb
	})
	g.learn(n)
}

// Need is how much experience the next level takes.
func (g *Game) Need() int { return need(g.Level) }

func need(level int) int { return 3 + 2*level + level*level/4 }

func (g *Game) learn(n int) {
	for g.XP += n; g.XP >= g.Need(); {
		g.XP -= g.Need()
		g.Level++
		g.due++
	}
}

// Give is for cheats: so many levels at once.
func (g *Game) Give(n int) {
	g.Level += n
	g.due += n
}
