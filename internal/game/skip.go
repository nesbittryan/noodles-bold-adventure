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
func After(n int) float64 { return float64(n) * placeFor }

// LevelAt is about which level somebody has after so many seconds.
func LevelAt(time float64) int { return 1 + int(0.13*math.Pow(time, 0.75)) }

// Starts is every map, counted from 1, that a run can start at for somebody who has reached so far: where a world begins.
func Starts(reached int) (out []int) {
	for n := 1; n <= max(1, reached); n += WorldLong {
		out = append(out, n)
	}
	return
}

// StartAt is a start at a later map, counted from 1, with what somebody has on average when they get there.
func StartAt(place int) Skip { return Skip{N: place - 1, Time: After(place - 1), Ups: true} }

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
			c := all[g.rnd.IntN(len(all))]
			if c.Weapon && g.Fork(Gun(c.N)) {
				if c.Path = 1 + g.rnd.IntN(2); g.Shut(c) {
					c.Path = 1
				}
			}
			g.gain(c)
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

// Forget is for cheats: everything that was picked or bought is gone, and the run goes on with hairballs.
func (g *Game) Forget() {
	p := &g.P
	g.Perks, g.Has, g.spare = Perks{}, [len(Upgrades)]int{}, 0
	g.Level, g.XP, g.due, g.gift, g.Offer = 1, 0, 0, false, nil
	p.Rank, p.Path, p.Ammo, p.Load = [Guns]int{}, [Guns]int{}, [Guns]float64{}, [Guns]float64{}
	g.equip(Loadout{})
	p.Most = hearts
	p.Hearts = min(p.Hearts, p.Most)
	p.Power, p.PowerFor, p.Wild, p.Spin, p.Fuel, p.Mice, p.Heat = Tame, 0, 0, 0, 0, 0, 0
	p.Dry = false
	p.Charge, p.Zapping, p.Marks = 1, 0, [2]*Foe{}
	g.Clouds, g.Kittens, g.Fires = nil, nil, nil
	if g.Phase == Choose {
		g.phase(Fight)
	}
}
