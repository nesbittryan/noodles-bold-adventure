package game

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// Five places of a world come in a row, then the next world, and none comes back before all of them were there.
func TestWorlds(t *testing.T) {
	g := New(1, 3, Perks{}, Loadout{})
	var worlds []string
	for n := range WorldLong * len(looks) {
		if g.N != n {
			t.Fatalf("at %d and not %d", g.N, n)
		}
		look := g.Arena.Look
		if Stage(n) == 0 {
			if slices.Contains(worlds, look) {
				t.Errorf("%s comes back", look)
			}
			worlds = append(worlds, look)
		} else if look != worlds[len(worlds)-1] {
			t.Errorf("place %d is in %s", n, look)
		}
		if last := Stage(n) == WorldLong-1; last && (!g.Boss || g.Who != lairs[look]) || !last && g.Boss && g.Who != Thief {
			t.Errorf("place %d, %s: boss %v, %s", n, look, g.Boss, FoeName(g.Who))
		}
		g.Boss = false
		g.leave()
	}
}

// Everybody lives in one world only, and turns up there and nowhere else.
func TestCasts(t *testing.T) {
	home := map[FoeKind]string{}
	for _, look := range looks {
		for _, c := range casts[look] {
			if home[c.Kind] != "" {
				t.Errorf("%s is in %s and %s", FoeName(c.Kind), look, home[c.Kind])
			}
			home[c.Kind] = look
		}
	}
	for k := range FoeKinds {
		if !k.Boss() && home[k] == "" {
			t.Errorf("%s lives nowhere", FoeName(k))
		}
	}
	for _, look := range looks {
		g := New(1, 1, Perks{}, Loadout{})
		g.Skip(Skip{N: 5, Time: 200, Look: look})
		came := map[FoeKind]bool{}
		for range int(90 / Tick) {
			g.P.Hearts = g.P.Most
			g.Step(Input{Pick: 1})
			for _, f := range g.Foes {
				if came[f.Kind] = true; home[f.Kind] != look {
					t.Fatalf("%s is in %s", FoeName(f.Kind), look)
				}
			}
			if len(g.Foes) > 12 {
				g.Shoo()
			}
		}
		if len(came) != 3 {
			t.Errorf("%d kinds came in %s", len(came), look)
		}
	}
}

// Everybody finds the cat, hurts it if it only runs in circles, and stays in the place.
func TestCritters(t *testing.T) {
	for k := range FoeKinds {
		if k.Boss() {
			continue
		}
		t.Run(FoeName(k), func(t *testing.T) {
			t.Parallel()
			hurts, rests, lost := 0, 0, 0
			for seed := range uint64(4) {
				g := New(1, seed, Perks{}, Loadout{})
				g.Enter(Make(Home(k), rand.New(rand.NewPCG(seed, 2))))
				g.Boss = false
				for i := range int(40 / Tick) {
					if g.next = 1e9; g.count(k) < 2 {
						g.addFoe(k, g.away())
					}
					g.P.Hearts = g.P.Most
					g.Step(Input{Ahead: 0.5, Yaw: float64(i) * Tick * 1.3, Pick: 1})
					for _, e := range g.Take() {
						if e.Kind == Ouch {
							hurts++
						}
					}
					for _, f := range g.Foes {
						if p := f.Pos; math.IsNaN(p.X+p.Y+p.Z) || math.Abs(p.X) > g.Arena.Half+1 || math.Abs(p.Z) > g.Arena.Half+1 || p.Y > 40 {
							t.Fatalf("it is at %v", p)
						}
						if f.Pos.Y < -8 {
							lost++
						}
						if f.Mode == Rest {
							rests++
						}
					}
				}
			}
			t.Logf(FoeName(k)+" hurts %d times in 160 s, rests %.0f s, falls %d", hurts, float64(rests)*Tick, lost)
			if hurts < 3 {
				t.Errorf("it only hurts %d times", hurts)
			}
		})
	}
}

// A ringleader comes once, is bigger, and leaves more.
func TestRingleader(t *testing.T) {
	g := New(1, 5, Perks{}, Loadout{})
	g.Skip(Skip{N: 1, Look: "garden"})
	g.Out = Quota(1) / 2
	g.next = 1e9
	g.Step(Input{})
	g.Step(Input{})
	if len(g.Foes) != 1 || !g.Foes[0].Big || g.Foes[0].HP < 150 {
		t.Fatalf("%d came", len(g.Foes))
	}
	had := g.Treats
	g.Shoo()
	g.tidy()
	if got := g.Treats - had; got < bigTreats {
		t.Errorf("it left %.1f treats", got)
	}
}

// The first boss of a run leaves enough for something new, even for somebody who has nothing, and a toy besides.
func TestBossLeavesAToy(t *testing.T) {
	g := New(1, 5, Perks{}, Loadout{})
	for range WorldLong - 1 {
		g.Time += placeFor
		g.earn(placeFor / 20)
		g.leave()
		g.gift = false
	}
	f := g.addFoe(g.Who, g.away())
	f.HP = 0
	g.wait(boxAfter+0.2, Input{})
	if g.Phase != Choose || len(g.Offer) != 3 {
		t.Fatalf("phase %d, %d to pick from", g.Phase, len(g.Offer))
	}
	arms := 0
	for _, c := range g.Offer {
		if !c.Toy || g.Perks[c.N] > 0 {
			t.Errorf("%+v is on offer", c)
		}
		if g.weapon(c.N) {
			arms++
		}
	}
	if arms != 2 {
		t.Errorf("%d weapons are on offer", arms)
	}
	c := g.Offer[1]
	g.wait(PickAfter+0.1, Input{})
	g.Step(Input{Pick: 2})
	if g.Perks[c.N] != 1 || g.Phase != Fight {
		t.Error("the toy is not there")
	}
	t.Logf("%.0f treats after the first boss", g.Treats)
	for _, group := range Groups[:3] {
		for _, i := range group.All {
			if first := float64(PerkList[i].Price[0]); first > g.Treats {
				t.Errorf("%s costs %.0f", PerkList[i].Name, first)
			}
		}
	}

	g.Perks = AllPerks() // nothing is left, so there are treats
	had := g.Treats
	g.unpack()
	if g.Phase != Fight || g.Treats < had+noToys {
		t.Error("there is nothing instead of a toy")
	}
}

// A boss cannot be beaten in one go: it stops twice, and nothing hurts it for a moment.
func TestBossParts(t *testing.T) {
	for k := Thief; k < Sock; k++ {
		g := empty()
		g.P.Pos = V{Z: 12}
		f := g.addFoe(k, V{})
		f.Wait = 99
		for part := 1; part <= 2; part++ {
			g.damage(f, 1e6, f.Mid(), V{})
			g.Step(Input{})
			if f.HP <= 0 || f.Part != part || f.Fury <= 0 {
				t.Fatalf("%s: %.0f left, part %d", FoeName(k), f.HP, f.Part)
			}
			was := f.HP
			if g.hit(f, 1e6, f.Mid(), V{}); f.HP != was {
				t.Errorf("%s can be hurt while it rages", FoeName(k))
			}
			for f.Fury > 0 {
				g.P.Hearts = g.P.Most
				g.Step(Input{Pick: 1})
			}
		}
		g.damage(f, 1e6, f.Mid(), V{})
		if f.HP > 0 {
			t.Errorf("%s never goes", FoeName(k))
		}
	}
}

// Something comes down where the ring on the floor was, and only there.
func TestBlow(t *testing.T) {
	for _, away := range []float64{0, 3} {
		g := empty()
		g.blow(V{X: away}, 0.2, nil)
		had := g.P.Hearts
		g.wait(BlowWait+0.8, Input{})
		if hurt := g.P.Hearts < had; hurt != (away == 0) {
			t.Errorf("%.0f m away, it hurts: %v", away, hurt)
		}
		if len(g.Shots) > 0 {
			t.Error("it stays there")
		}
	}
}
