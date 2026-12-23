package game

import (
	"math"
	"math/rand/v2"
	"testing"
)

// run plays until the end, or for as long as anybody would.
func run(t *testing.T, mood int, seed uint64, perks Perks) *Game {
	t.Helper()
	g := New(mood, seed, perks)
	b := &Bot{Shaky: 0.12, Slow: 3.5}
	places := []float64{}
	long := 25.0 * 60
	if mood == 0 { // nothing has to end there
		long = 8 * 60
	}
	for g.Phase != Lost && g.Time < long {
		g.Step(b.Play(g))
		for _, e := range g.Take() {
			if e.Kind == Enter {
				places = append(places, math.Round(g.Time))
			}
		}
		if p := g.P.Pos; math.IsNaN(p.X+p.Y+p.Z) || math.Abs(p.X) > g.Arena.Half || p.Y > 40 {
			t.Fatalf("the cat is at %v", p)
		}
	}
	t.Logf("%s: %.0f s, %d shooed, thief beaten %d times, score %d, %.0f treats, places from %v, weapons %v, purse %v", g.Mood.Name, g.Time, g.Shooed, g.Beat, g.Score, g.Treats, places, g.P.Rank, g.P.Purse)
	return g
}

// A run should last a while, and end at some point. What was kept from earlier runs should help.
func TestRuns(t *testing.T) {
	const seeds = 6
	var times [3][seeds]float64
	t.Run("all", func(t *testing.T) {
		for k, perks := range []Perks{{}, {4, 6, 4, 3, 3, 3, 1, 1, 2}, {4, 6, 4, 3, 3, 3, 1, 1, 2, 1, 1, 1, 3, 3, 3, 3, 3}} {
			for mood := range Moods {
				for seed := range seeds {
					if k > 0 && mood != 1 || k == 2 && seed > 2 { // these take long, and say little more
						continue
					}
					t.Run(Moods[mood].Name, func(t *testing.T) {
						t.Parallel()
						g := run(t, mood, uint64(mood*10+seed+1), perks)
						if mood == 1 {
							times[k][seed] = g.Time
						}
						if mood > 0 && k < 2 && g.Phase != Lost {
							t.Errorf("still going after %.0f s, in place %d, %d around", g.Time, g.N, len(g.Foes))
						}
					})
				}
			}
		}
	})
	sum := func(k int) (s float64) {
		for _, x := range times[k] {
			s += x / seeds
		}
		if k == 2 {
			s *= 2
		}
		return
	}
	t.Logf("Bold lasts %.0f s, %.0f s with the old perks, and %.0f s with all of them", sum(0), sum(1), sum(2))
	if sum(0) < 150 || sum(1) < sum(0)*1.3 {
		t.Error("that is not how long it should last")
	}
}

func TestMake(t *testing.T) {
	for _, look := range looks {
		t.Run(look, func(t *testing.T) {
			t.Parallel()
			names, solids := map[string]bool{}, 0
			for seed := range uint64(150) {
				a := Make(look, rand.New(rand.NewPCG(seed, 1)))
				if f := a.flaw(); f != "" {
					t.Errorf("%d: %s", seed, f)
				}
				names[a.Name] = true
				solids += len(a.Solids)
			}
			t.Logf("%d names, %d solids each", len(names), solids/150)
		})
	}
}

// Every one of them should leave something behind that ends up in the purse, and that buys things.
func TestShop(t *testing.T) {
	g := empty()
	g.P.Pos = V{X: 10}
	for kind := Squirrel; kind < Thief; kind++ {
		g.addFoe(kind, V{X: -10})
	}
	g.phase(Fight)
	g.Shoo()
	g.tidy()
	if n := len(g.Pickups); n < 10 {
		t.Fatalf("only %d things were dropped", n)
	}
	g.sweep()
	if g.P.Purse != (Purse{2, 2, 3, 3}) {
		t.Fatalf("the purse has %v", g.P.Purse)
	}
	g.buy(Spray)
	if g.P.Rank[Spray] != 0 {
		t.Error("bought something without enough to pay for it")
	}
	g.P.Purse = Purse{Nut: 6, Feather: 2}
	g.Step(Input{Shop: true})
	g.wait(0.4, Input{})
	g.Step(Input{Buy: int(Spray) + 1})
	if g.P.Rank[Spray] != 1 || g.P.Purse != (Purse{Nut: 1}) || g.P.Gun != Spray {
		t.Errorf("rank %d, purse %v, holding %d", g.P.Rank[Spray], g.P.Purse, g.P.Gun)
	}
	g.Step(Input{Shop: true})
	if g.Phase != Fight {
		t.Errorf("phase %d after the shop", g.Phase)
	}
}

func TestRecharge(t *testing.T) {
	for w := Spray; w < Held; w++ {
		g := empty()
		g.P.Rank[w], g.P.Gun, g.P.Ammo[w] = 1, w, 0
		g.wait(2, Input{})
		if g.P.Ammo[w] != 0 {
			t.Errorf("%s filled up while it was held", Arms[w].Name)
		}
		g.P.Gun = Hairball
		for range int(Arms[w].Fill * 0.95 / Tick) {
			g.recharge()
		}
		if g.P.Ammo[w] >= Arms[w].Full {
			t.Errorf("%s was full too soon", Arms[w].Name)
		}
		for range int(Arms[w].Fill * 0.06 / Tick) {
			g.recharge()
		}
		if g.P.Ammo[w] != Arms[w].Full {
			t.Errorf("%s has %.1f of %.0f", Arms[w].Name, g.P.Ammo[w], Arms[w].Full)
		}
	}
}

// The spray bottle is for up close, and only for that.
func TestSpray(t *testing.T) {
	for _, c := range []struct {
		at   V
		hits bool
	}{{V{Z: -4}, true}, {V{Z: -9}, false}, {V{X: 4}, false}, {V{Z: 4}, false}} {
		g := empty()
		g.P.Rank[Spray], g.P.Gun, g.P.Ammo[Spray] = 1, Spray, 5
		f := g.addFoe(Squirrel, c.at)
		g.fire(Input{Fire: true})
		if (f.HP <= 0) != c.hits {
			t.Errorf("the one at %v has %.0f left", c.at, f.HP)
		}
	}
}

// Yarn goes after somebody who is well off to the side.
func TestYarnSeeks(t *testing.T) {
	for _, at := range []V{{X: 5, Z: -14}, {X: -6, Y: 5, Z: -14}, {X: 2, Z: -5}, {X: 8, Z: -20}} {
		g := empty()
		g.P.Rank[Yarn], g.P.Gun, g.P.Ammo[Yarn] = 1, Yarn, 5
		f := g.addFoe(Vacuum, at)
		g.fire(Input{Fire: true})
		for range 120 {
			g.moveShots()
		}
		if f.HP > f.Full-60 {
			t.Errorf("the one at %v has %.0f of %.0f left", at, f.HP, f.Full)
		}
	}
}

// The shoulder laser takes the closest one, wherever that is, and then has to charge.
func TestShoulder(t *testing.T) {
	g := empty()
	g.P.Rank[Shoulder] = 1
	near, far := g.addFoe(Vacuum, V{Z: 6}), g.addFoe(Vacuum, V{Z: -12})
	near.Wet, far.Wet = 99, 99
	g.wait(1, Input{})
	if lost := near.Full - near.HP; lost < 80 || lost > 130 || far.HP != far.Full {
		t.Errorf("the near one lost %.0f, the far one %.0f", lost, far.Full-far.HP)
	}
	was := near.HP
	g.wait(2, Input{})
	if near.HP != was {
		t.Error("it did not stop to charge")
	}
	g.P.Rank[Shoulder] = len(Ranks[Shoulder])
	g.wait(2, Input{})
	if far.HP == far.Full {
		t.Error("the second dot did nothing")
	}
}

// One load of yarn is ten, and two of those are toys.
func TestToyEveryFifth(t *testing.T) {
	g := empty()
	g.P.Gun, g.P.Rank[Yarn] = Yarn, len(Ranks[Yarn])
	g.P.Ammo[Yarn] = g.Arm(Yarn).Full
	toys := []int{}
	for i := 1; g.P.Ammo[Yarn] >= 1; i++ {
		g.P.Wait, g.Shots = 0, nil
		due := g.ToyIn() == 1
		g.fire(Input{Fire: true})
		n := 0
		for _, s := range g.Shots {
			if s.Toy {
				n++
				toys = append(toys, i)
			}
		}
		if (n == 1) != due {
			t.Errorf("shot %d had %d toys", i, n)
		}
	}
	if len(toys) != 2 || toys[0] != 5 || toys[1] != 10 {
		t.Errorf("toys at %v", toys)
	}
}

// They run to a toy, forget about the cat, and are there when it goes off.
func TestToy(t *testing.T) {
	g := empty()
	g.P.Rank[Yarn], g.P.Gun, g.P.Ammo[Yarn] = 2, Yarn, 5
	g.P.Pos = V{Z: 18}
	var all []*Foe
	for kind := Squirrel; kind < Thief; kind++ {
		all = append(all, g.addFoe(kind, V{X: float64(kind)*5 - 8, Z: -4}))
	}
	g.sit(g.shoot(V{Y: 1}, V{Z: -1}, g.Arm(Yarn)))
	g.wait(2.4, Input{})
	for _, f := range all {
		if d := f.Pos.Sub(V{}).Len(); d > 3 || f.HP < f.Full {
			t.Errorf("%s is %.1f away with %.0f of %.0f", facts[f.Kind].Name, d, f.HP, f.Full)
		}
	}
	g.wait(0.4, Input{})
	for _, f := range all {
		if f.HP == f.Full {
			t.Errorf("%s got away", facts[f.Kind].Name)
		}
	}
}

// Starting in the middle of a run should be like having come that far.
func TestSkip(t *testing.T) {
	for n := range 40 {
		g := New(1, uint64(n), Perks{})
		g.Skip(Skip{N: n, Time: After(n), Look: looks[n%len(looks)], Coins: 30, Ups: true})
		has := 0
		for _, k := range g.Has {
			has += k
		}
		if g.Arena.Look != looks[n%len(looks)] || g.N != n || g.Time != After(n) || g.Boss != (n%3 == 2) || has != min(n, 13) || g.P.Purse[Quill] != 30 || g.P.Hearts != g.P.Most || g.Phase != Shop {
			t.Errorf("%d: %s, %d upgrades, purse %v, %d hearts of %d, phase %d", n, g.Arena.Look, has, g.P.Purse, g.P.Hearts, g.P.Most, g.Phase)
		}
	}
}

// wild is an empty place for a cat that has everything.
func wild() *Game {
	g := empty()
	for i, p := range PerkList {
		g.Perks[i] = len(p.Price)
	}
	for w := range Guns {
		g.P.Rank[w] = 1
		g.P.Ammo[w] = g.Arm(w).Full
	}
	g.P.Rank[Shoulder], g.Perks[PerkKitten] = 0, 0
	return g
}

func TestLocked(t *testing.T) {
	g := empty()
	g.Give(500)
	if g.Can(Rifle) || g.Can(Tennis) || g.Can(Cannon) || !g.Can(Yarn) || !g.Can(Shoulder) {
		t.Error("the shop has the wrong things")
	}
	g.Perks[PerkTennis] = 1
	if g.buy(Tennis); g.P.Rank[Tennis] != 1 || g.P.Gun != Tennis {
		t.Error("could not buy what was unlocked")
	}
}

// A chopstick goes through everybody in line, but not through walls.
func TestRifle(t *testing.T) {
	g := wild()
	g.P.Gun = Rifle
	a, b, c := g.addFoe(Vacuum, V{Z: -6}), g.addFoe(Vacuum, V{Z: -10}), g.addFoe(Vacuum, V{Z: -16})
	g.Arena.Solids = []Solid{box("wall", -3, 0, -14, 3, 4, -13)}
	g.fire(Input{Fire: true, Kind: 0.1})
	if a.HP > 0 || b.HP > 0 || c.HP != c.Full {
		t.Errorf("%.0f, %.0f and %.0f left", a.HP, b.HP, c.HP)
	}
}

func TestTennisBounces(t *testing.T) {
	g := wild()
	g.P.Gun = Tennis
	a, b := g.addFoe(Vacuum, V{Z: -6}), g.addFoe(Vacuum, V{X: 6, Z: -6})
	for range 120 {
		g.fire(Input{Fire: true})
		g.moveShots()
	}
	if a.HP == a.Full || b.HP == b.Full {
		t.Errorf("%.0f and %.0f of %.0f left", a.HP, b.HP, a.Full)
	}
}

// Hold to pull a small one in, let go to fire it. Big ones stay where they are.
func TestVacuumCannon(t *testing.T) {
	g := wild()
	g.P.Gun = Cannon
	g.addFoe(Squirrel, V{Z: -6})
	big := g.addFoe(Vacuum, V{Z: -9})
	g.wait(0.9, Input{Fire: true})
	if len(g.P.Belly) != 1 || g.Shooed != 1 || g.P.Hearts != g.P.Most {
		t.Fatalf("%d in the bag, %d shooed, %d hearts", len(g.P.Belly), g.Shooed, g.P.Hearts)
	}
	was := big.HP
	g.wait(0.5, Input{})
	if len(g.P.Belly) != 0 || big.HP >= was {
		t.Errorf("%d in the bag, and the big one has %.0f of %.0f", len(g.P.Belly), big.HP, was)
	}
}

func TestZoomies(t *testing.T) {
	g := wild()
	g.Step(Input{Zoom: true})
	if g.P.Power != Tame {
		t.Fatal("went off with an empty meter")
	}
	g.P.Wild = 1
	f := g.addFoe(Vacuum, V{Z: -7})
	g.Step(Input{Zoom: true})
	g.wait(1, Input{Ahead: 1})
	if g.P.Power != Zoomies || f.HP > f.Full*0.5 || g.P.Hearts != g.P.Most {
		t.Errorf("power %d, %.0f of %.0f left, %d hearts", g.P.Power, f.HP, f.Full, g.P.Hearts)
	}
	g.wait(10, Input{})
	if g.P.Power != Tame || g.P.Wild > 0.5 {
		t.Error("it never ends")
	}
}

func TestFeral(t *testing.T) {
	g := wild()
	g.P.Wild = 1
	f := g.addFoe(Hedgehog, V{Z: -6})
	g.Step(Input{Feral: true})
	g.hurt(V{})
	g.wait(1, Input{Fire: true})
	if f.HP > 0 || g.P.Hearts != g.P.Most || len(g.Shots) > 0 {
		t.Errorf("%.0f left, %d hearts, %d shots", f.HP, g.P.Hearts, len(g.Shots))
	}
}

func TestCatnip(t *testing.T) {
	g := wild()
	g.P.Pos = V{Z: 5}
	a, b := g.addFoe(Hedgehog, V{X: 1}), g.addFoe(Hedgehog, V{X: -1})
	g.P.Pos = V{}
	g.Step(Input{Dash: true, Ahead: 1})
	g.P.Pos = V{Z: 15}
	g.wait(2, Input{})
	if a.HP == a.Full || b.HP == b.Full {
		t.Errorf("%.0f and %.0f of %.0f left", a.HP, b.HP, a.Full)
	}
}

func TestKittensAndBlast(t *testing.T) {
	g := wild()
	g.Perks[PerkKitten] = 3
	f := g.addFoe(Vacuum, V{Z: -12})
	g.wait(3, Input{})
	if len(g.Kittens) != 3 || f.HP == f.Full {
		t.Errorf("%d kittens, %.0f of %.0f left", len(g.Kittens), f.HP, f.Full)
	}
	g = wild()
	f = g.addFoe(Vacuum, V{Z: -6})
	g.Combo, g.ComboFor = blastEvery-1, 1
	g.addFoe(Squirrel, V{Z: 12}).HP = 0
	g.tidy()
	if f.HP == f.Full {
		t.Error("no blast")
	}
}

func empty() *Game {
	g := New(1, 1, Perks{})
	g.Enter(&Arena{Half: 20, Gravity: 24, Start: V{}, Spawns: []V{{X: 15}}, Flap: V{Z: 19}})
	g.next = 1e9 // nobody comes
	return g
}
func (g *Game) wait(seconds float64, in Input) {
	for range int(seconds / Tick) {
		g.Step(in)
		in.Jump, in.Dash = false, false
	}
}

func TestJumps(t *testing.T) {
	g := empty()
	g.wait(0.1, Input{})
	high := func(hop bool) float64 {
		top := 0.0
		g.Step(Input{Jump: true, Hold: true})
		for i := range 240 {
			g.Step(Input{Hold: true, Jump: hop && i == 40})
			top = math.Max(top, g.P.Pos.Y)
		}
		return top
	}
	if one := high(false); one < 1.35 || one > 1.7 {
		t.Errorf("a jump reaches %.2f", one)
	}
	if two := high(true); two < 2.5 || two > 3.2 {
		t.Errorf("two jumps reach %.2f", two)
	}
}

func TestPounceIsSafe(t *testing.T) {
	g := empty()
	g.wait(0.1, Input{})
	g.Step(Input{Dash: true, Ahead: 1})
	was := g.P.Hearts
	g.hurt(V{})
	if g.P.Hearts != was {
		t.Error("hurt in the middle of a pounce")
	}
	g.wait(0.3, Input{})
	g.hurt(V{})
	g.hurt(V{})
	if g.P.Hearts != was-1 {
		t.Error("one hit should take one heart, and only one")
	}
}

func TestShotsStopAtWalls(t *testing.T) {
	g := empty()
	g.Arena.Solids = []Solid{box("wall", -3, 0, -6, 3, 4, -5)}
	f := g.addFoe(Vacuum, V{Z: -9})
	was := f.HP
	for range 60 {
		g.fire(Input{Fire: true})
		g.moveShots()
	}
	if f.HP != was {
		t.Error("shot through a wall")
	}
	g.Arena.Solids = nil
	for range 60 {
		g.fire(Input{Fire: true})
		g.moveShots()
	}
	if f.HP >= was {
		t.Error("missed something straight ahead")
	}
}

func TestFallingCostsOneHeart(t *testing.T) {
	g := New(1, 1, Perks{})
	g.Enter(Make("roofs", g.rnd))
	g.next = 1e9
	g.wait(0.2, Input{})
	g.P.Pos = V{X: 30.2, Y: -1, Z: 30.2}
	was := g.P.Hearts
	g.wait(2, Input{})
	if g.P.Hearts != was-1 || g.P.Pos.Y < -0.1 {
		t.Errorf("%d hearts of %d, at %v", g.P.Hearts, was, g.P.Pos)
	}
}
