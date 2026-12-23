package game

// Skip is where a run should start when it does not start at the beginning.
type Skip struct {
	N     int     // how many places have gone by
	Time  float64 // how long it has been going on, which decides how bad it is
	Look  string  // empty for any of them
	Coins int     // so many of each
	Ups   bool    // as many upgrades as there would have been by now, picked at random
}

// After is about how long it takes to get through so many places, for somebody who never hangs about.
func After(n int) float64 { return float64(n) * (flapAfter + 5) }

// Skip jumps there. It is meant for right after New.
func (g *Game) Skip(to Skip) {
	g.N, g.Time = to.N, to.Time
	if to.Ups {
		for range to.N {
			var can []int
			for i, u := range Upgrades {
				if i != UpDinner && g.Has[i] < u.Most {
					can = append(can, i)
				}
			}
			if len(can) == 0 {
				break
			}
			g.gain(can[g.rnd.IntN(len(can))])
		}
	}
	g.Give(to.Coins)
	g.Events = nil
	if g.order = nil; to.Look == "" {
		g.Enter(g.someplace())
	} else {
		g.Enter(Make(to.Look, g.rnd))
	}
	g.visit()
}

// Give puts so many of each coin into the purse.
func (g *Game) Give(n int) {
	for c := range g.P.Purse {
		g.P.Purse[c] += n
	}
}
