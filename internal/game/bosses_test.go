package game

import (
	"math"
	"testing"
)

// Every boss should turn up where it lives, do everything it can, hurt somebody who is not careful, and be beaten in the end.
func TestBosses(t *testing.T) {
	for _, look := range append(looks, "") {
		name, n := look, 4 // always as tough as it is at the end of the first world
		if look == "" {    // the thief, who may be anywhere
			name, n = "anywhere", 7
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			long, hurts, did := 0.0, 0, map[int]bool{}
			const seeds = 4
			for seed := range uint64(seeds) {
				g := New(1, seed, Perks{PerkSpray: 1, PerkYarn: 1, PerkRifle: 1}, Loadout{[2]Gun{Hairball, Yarn + Gun(seed%2)}, Spray})
				g.Skip(Skip{N: n, Time: After(4), Look: look, Ups: true})
				who, b := g.Who, &Bot{Shaky: 0.12, Slow: 3.5}
				if look != "" && who != lairs[look] {
					t.Fatalf("%s is in the %s", FoeName(who), look)
				}
				came := 0.0
				for g.Beat == 0 && g.Here < 360 {
					g.P.Hearts = g.P.Most
					g.Step(b.Play(g))
					for _, f := range g.Foes {
						if f.Kind != who {
							continue
						}
						if came == 0 {
							came = g.Here
						}
						if f.Mode == Aim {
							did[f.Plan] = true
						}
						if p := f.Pos; math.IsNaN(p.X+p.Y+p.Z) || p.Y > 30 || p.Y < -12 {
							t.Fatalf("%s is at %v", FoeName(who), p)
						}
					}
					for _, e := range g.Take() {
						if e.Kind == Ouch {
							hurts++
						}
					}
				}
				if g.Beat == 0 {
					t.Errorf("seed %d: %s is still there", seed, FoeName(who))
				}
				long += (g.Here - came) / seeds
			}
			t.Logf(name+" takes %.0f s, and hurts %d times. Did %v", long, hurts/seeds, did)
			if long < 40 {
				t.Errorf("it is over after %.0f s, which is no fight", long)
			}
			if len(did) < 2 {
				t.Errorf("it only did %v", did)
			}
		})
	}
}

// Each boss has something that it cannot stand.
func TestBossWeaknesses(t *testing.T) {
	g := empty()
	g.P.Rank[Yarn], g.P.Gun = 1, Yarn
	g.Refill(Yarn)
	m := g.addFoe(Mothership, V{Y: -3, Z: -9})
	m.Mode, m.For = Rush, 9
	for range int(2 / Tick) {
		g.Step(Input{Fire: true})
	}
	if m.Mode != Rest {
		t.Error("the mothership did not choke on the yarn")
	}

	g = empty()
	o := g.addFoe(Owl, V{Y: -3, Z: -9})
	o.Wait = 9
	g.explode(o.Mid(), 10, 3, false)
	if o.Mode == Rest {
		t.Error("any bang dazzles the owl")
	}
	g.explode(o.Mid(), 10, 3, true)
	if o.Mode != Rest {
		t.Error("fire does not dazzle the owl")
	}
}

func TestSprinklerJets(t *testing.T) {
	for _, jump := range []bool{false, true} {
		g := empty()
		g.P.Pos = V{Z: 6}
		f := g.addFoe(Sprinkler, V{})
		f.Mode, f.For, f.Spin = Rush, 9, math.Pi/2
		hurts := 0
		for range int(6 / Tick) {
			in := Input{Hold: true}
			for _, j := range g.Jets(f) {
				if way := j[1].Sub(j[0]).Unit(); jump && way.Dot(g.P.Pos.Flat().Unit()) > 0.93 {
					in.Jump = g.P.Ground
				}
			}
			g.Step(in)
			for _, e := range g.Take() {
				if e.Kind == Ouch {
					hurts++
				}
			}
		}
		if (hurts == 0) != jump {
			t.Errorf("jumping is %v, and it hurt %d times", jump, hurts)
		}
		f.Mode, f.For = Under, 9
		was := f.HP
		g.hit(f, 100, f.Mid(), V{})
		if f.HP != was || g.Prey(V{Y: 1, Z: 6}, V{Z: -1}, 1, nil) != nil {
			t.Error("it can be hit under the ground")
		}
	}
}

func TestBossIn(t *testing.T) {
	if BossIn(4, "roofs") != Queen || BossIn(7, "roofs") != Thief || BossIn(17, "moon") != Thief || BossIn(9, "moon") != Mothership {
		t.Error("the wrong ones are there")
	}
}

// Nobody has to sit inside a boss.
func TestShove(t *testing.T) {
	g := empty()
	f := g.addFoe(Toaster, g.P.Pos.Add(V{X: 0.1}))
	f.Mode, f.For = Rest, 9
	for range 120 {
		g.Step(Input{})
	}
	if far := g.P.Pos.Sub(f.Pos).Flat().Len(); far < f.R {
		t.Errorf("the cat is still %.2f from the middle of it", far)
	}
}
