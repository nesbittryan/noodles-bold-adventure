package game

import "math"

// Skip is where a run should start when it does not start at the beginning.
type Skip struct {
	N     int     // how many places have gone by
	Time  float64 // how long it has been going on, which decides how bad it is
	Look  string  // empty for any of them
	Ups   bool    // as many levels and upgrades as there would have been by now, picked at random
	Picks int     // so many more levels, to pick for
}

// After is about how long it takes to get through so many places, for somebody who never hangs about.
func After(n int) float64 { return float64(n) * (flapAfter + 5) }

// LevelAt is about which level somebody has after so many seconds.
func LevelAt(time float64) int { return 1 + int(0.13*math.Pow(time, 0.75)) }

// Skip jumps there. It is meant for right after New.
func (g *Game) Skip(to Skip) {
	g.N, g.Time = to.N, to.Time
	if to.Ups {
		level := LevelAt(to.Time)
		for range to.N + level - 1 {
			arms, cat := g.left()
			all := append(arms, cat...)
			if len(all) == 0 {
				break
			}
			g.gain(all[g.rnd.IntN(len(all))])
		}
		g.Level += level - 1
	}
	g.Give(to.Picks)
	g.Events = nil
	if g.order = nil; to.Look == "" {
		g.Enter(g.someplace())
	} else {
		g.Enter(Make(to.Look, g.rnd))
	}
}
