package game

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

// run plays until the end, or for as long as anybody would.
func run(t *testing.T, mood int, seed uint64, perks Perks) *Game {
	t.Helper()
	with := Loadout{Paws: [2]Gun{Gun(seed % 4), Gun((seed + 1 + seed/4%3) % 4)}, Shoulder: Held + Gun(seed%2)}.Fit(perks)
	g := New(mood, seed, perks, with)
	b := &Bot{Shaky: 0.12, Slow: 3.5}
	places := []float64{}
	long := 25.0 * 60
	if mood == 0 { // nothing has to end there
		long = 8 * 60
	} else if perks[0] > 0 && perks[PerkFeral] == 0 { // the old perks get it far, but not on and on
		long = 35 * 60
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
	t.Logf("%s: %.0f s, %d shooed, %d bosses beaten, score %d, %.0f treats, places from %v, weapons %v of %v, level %d, upgrades %v", g.Mood.Name, g.Time, g.Shooed, g.Beat, g.Score, g.Treats, places, g.P.Rank, with, g.Level, g.Has)
	return g
}

// A run should last a while, and end at some point. What was kept from earlier runs should help.
func TestRuns(t *testing.T) {
	const seeds = 6
	var times [3][seeds]float64
	t.Run("all", func(t *testing.T) {
		for k, perks := range []Perks{{}, {4, 6, 4, 3, 3, 3, 1, 1, 2, PerkSpray: 1, PerkYarn: 1, PerkLaser: 1}, {4, 6, 4, 3, 3, 3, 1, 1, 2, 1, 1, 3, 3, 3, 3, 3, 1, 1, 1, 1, 1, 1, 1, 1, 1}} {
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

// Everybody should leave orbs behind, which come to the cat by themselves, and make levels.
func TestOrbs(t *testing.T) {
	g := empty()
	for kind := Squirrel; kind < Thief; kind++ {
		g.addFoe(kind, V{X: -10})
	}
	g.Shoo()
	g.tidy()
	orbs := []*Pickup{}
	for _, u := range g.Pickups {
		if u.Kind == Orb {
			orbs = append(orbs, u)
		}
	}
	if len(orbs) != 7 {
		t.Fatalf("%d orbs", len(orbs))
	}
	for range int(1 / Tick) {
		g.movePickups()
	}
	if d := orbs[0].Pos.Sub(g.P.Pos).Len(); d < 6 || d > 10.5 {
		t.Errorf("after a second it is %.1f away, which is not slow", d)
	}
	for range int(4 / Tick) {
		g.movePickups()
	}
	if g.Level != 2 || g.XP != 2 || g.due != 1 {
		t.Errorf("level %d, %d experience, %d to pick", g.Level, g.XP, g.due)
	}
	g.Step(Input{})
	if g.Phase != Choose || len(g.Offer) != 3 {
		t.Fatalf("phase %d, %d to pick from", g.Phase, len(g.Offer))
	}
	g.wait(PickAfter+0.1, Input{})
	c := g.Offer[0]
	g.Step(Input{Pick: 1})
	if g.Phase != Fight || c.Weapon && g.P.Rank[c.N] == 0 || !c.Weapon && g.Has[c.N] == 0 {
		t.Error("nothing came of it")
	}
}

// Only the hairballs are there without golden treats, and each of the others has a perk of its own.
func TestLoadout(t *testing.T) {
	for w := range Guns {
		if (Perks{}).Open(w) != (w == Hairball) {
			t.Errorf("%s: open is %v", Arms[w].Name, w != Hairball)
		}
		if w == Hairball {
			continue
		}
		one := Perks{}
		one[keys[w]] = 1
		for o := range Guns {
			if one.Open(o) != (o == w || o == Hairball) {
				t.Errorf("with the %s, the %s is wrong", Arms[w].Name, Arms[o].Name)
			}
		}
		l := Loadout{}.Fit(one)
		if !l.Has(w) || l.Paws[0] != Hairball {
			t.Errorf("the free place stays empty: %v", l)
		}
	}
	for _, c := range []struct{ from, want Loadout }{
		{Loadout{}, Loadout{[2]Gun{Hairball, Yarn}, Spray}},
		{Loadout{[2]Gun{Tennis, Rifle}, Laser}, Loadout{[2]Gun{Tennis, Rifle}, Laser}},
		{Loadout{[2]Gun{Laser, 99}, Yarn}, Loadout{[2]Gun{Hairball, Yarn}, Spray}},
		{Loadout{[2]Gun{Rifle, Rifle}, Laser}, Loadout{[2]Gun{Rifle, Hairball}, Laser}},
	} {
		if got := c.from.Fit(AllPerks()); got != c.want {
			t.Errorf("%v becomes %v", c.from, got)
		}
	}
	if got := (Loadout{[2]Gun{Tennis, Rifle}, Laser}).Fit(Perks{PerkTennis: 1}); got != (Loadout{[2]Gun{Tennis, Hairball}, Hairball}) {
		t.Errorf("locked ones stay in: %v", got)
	}
	if got := (Loadout{[2]Gun{Hairball, Yarn}, Spray}).Put(Rifle).Put(Laser).Put(Rifle); got != (Loadout{[2]Gun{Yarn, Rifle}, Laser}) {
		t.Errorf("put: %v", got)
	}
	g := New(1, 1, AllPerks(), Loadout{[2]Gun{Tennis, Rifle}, Laser})
	if g.P.Rank != [Guns]int{Rifle: 1, Tennis: 1, Laser: 2} || g.P.Gun != Tennis || g.P.Mount != Laser || g.P.Ammo[Tennis] != 320 {
		t.Errorf("it starts with %v, holding %d", g.P.Rank, g.P.Gun)
	}
}

// Whatever is picked, it never offers something twice, a weapon that was left at home, or something that is used up, and
// it ends. No path comes before the basic steps, and none that has not been bought.
func TestOffer(t *testing.T) {
	for seed := range uint64(60) {
		perks := Perks{PerkLuck: int(seed % 2), PerkTennis: 1, PerkSpray: 1}
		if seed%3 == 0 {
			perks[PerkServe] = 1
		}
		g := New(1, seed, perks, Loadout{[2]Gun{Hairball, Tennis}, Spray})
		g.Give(60)
		forks := 0
		for i := range 60 {
			if g.offer(); g.Phase != Choose {
				continue
			}
			seen := map[Choice]bool{}
			for _, c := range g.Offer {
				if seen[c] || c.Path != 0 || c.Weapon && (g.P.Rank[c.N] == 0 || g.Next(Gun(c.N)) == nil && !g.Fork(Gun(c.N))) || !c.Weapon && g.Has[c.N] >= Upgrades[c.N].Most {
					t.Errorf("%d: %v is among %v", i, c, g.Offer)
				}
				seen[c] = true
			}
			if len(g.Offer) > 3+int(seed%2) {
				t.Errorf("%d: %v", i, g.Offer)
			}
			c := g.Offer[g.rnd.IntN(len(g.Offer))]
			g.pick(c)
			if !g.AtFork() || g.Phase != Choose {
				continue
			}
			forks++
			w := Gun(c.N)
			if g.pick(Choice{Weapon: true, N: c.N, Path: 2}); (g.Phase == Fight) != perks.OpenPath(w, 2) {
				t.Errorf("second path of the %s: phase %d", Arms[w].Name, g.Phase)
			}
			if g.Phase == Choose {
				g.pick(Choice{Weapon: true, N: c.N, Path: 1})
			}
			if g.Phase != Fight || g.P.Path[w] == 0 || g.P.Rank[w] != len(Ranks[w])+1 {
				t.Errorf("after the fork: phase %d, path %d, step %d", g.Phase, g.P.Path[w], g.P.Rank[w])
			}
		}
		if arms, cat := g.left(); g.Phase != Fight || len(arms)+len(cat) > 0 || forks != 3 {
			t.Errorf("%v and %v are left, after %d forks", arms, cat, forks)
		}
		for _, w := range []Gun{Hairball, Tennis, Spray} {
			if g.P.Rank[w] != w.Steps() {
				t.Errorf("%s: %d steps of %d", Arms[w].Name, g.P.Rank[w], w.Steps())
			}
		}
	}
}

func TestRecharge(t *testing.T) {
	for w := Yarn; w < Held; w++ {
		g := empty()
		g.P.Rank[w], g.P.Gun, g.P.Ammo[w] = 1, w, 0
		wait := func(s float64) {
			for range int(s / Tick) {
				g.recharge()
			}
		}
		if wait(Arms[w].Fill/inHand - 0.1); g.P.Ammo[w] != 0 {
			t.Errorf("%s was reloaded too soon", Arms[w].Name)
		}
		if wait(0.2); g.P.Ammo[w] != Arms[w].Full || g.P.Load[w] != 0 {
			t.Errorf("%s was not reloaded in the paw: %.1f", Arms[w].Name, g.P.Ammo[w])
		}
		g.P.Ammo[w] = 2
		if wait(5); g.P.Ammo[w] != 2 {
			t.Errorf("%s filled up in the paw before it was empty", Arms[w].Name)
		}
		g.P.Ammo[w] = 0
		g.P.Gun = Hairball
		for range int(Arms[w].Fill * 0.95 / Tick) {
			g.recharge()
		}
		if g.P.Ammo[w] >= Arms[w].Full || Arms[w].Once && g.P.Ammo[w] > 0 {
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

// Putting a weapon away in the middle of reloading keeps what it has so far.
func TestReloadHalfway(t *testing.T) {
	g := empty()
	g.equip(Loadout{Paws: [2]Gun{Yarn, Rifle}})
	g.next = 1e9
	g.P.Ammo[Yarn] = 0
	half := g.Arm(Yarn).Fill / inHand / 2
	if g.wait(half+0.02, Input{Fire: true}); len(g.Shots) != 0 {
		t.Error("it fires while it reloads")
	}
	if far, long, yes := g.Reloading(); !yes || math.Abs(far-0.5) > 0.05 || math.Abs(long-2*half) > 1e-9 {
		t.Errorf("%.2f of %.2f, %v", far, long, yes)
	}
	g.Step(Input{Swap: 2})
	if g.Step(Input{}); g.P.Gun != Rifle || g.P.Ammo[Yarn] < 4 || g.P.Ammo[Yarn] > 4.2 {
		t.Errorf("put away in the middle: %.1f", g.P.Ammo[Yarn])
	}
	if g.Step(Input{Swap: 1}); g.P.Gun != Yarn {
		t.Error("it did not swap back")
	}
}

// The tennis ball machine keeps what is left, and only fills up once all of it is gone.
func TestTennisRefill(t *testing.T) {
	g := empty()
	g.P.Rank[Tennis], g.P.Ammo[Tennis] = 1, 50
	for range int(60 / Tick) {
		g.recharge()
	}
	if g.P.Ammo[Tennis] != 50 {
		t.Errorf("it went from 50 to %.0f", g.P.Ammo[Tennis])
	}
	g.P.Gun = Tennis
	g.wait(8, Input{Fire: true})
	if g.P.Ammo[Tennis] != 0 || g.P.Gun != Tennis || g.P.Load[Tennis] == 0 {
		t.Fatalf("%.0f left, holding %d", g.P.Ammo[Tennis], g.P.Gun)
	}
	g.P.Gun, g.P.Load[Tennis] = Hairball, 0
	g.Take()
	for s := 0.0; s < 49; s += Tick {
		g.recharge()
	}
	if e := g.Take(); g.P.Ammo[Tennis] != Arms[Tennis].Full || len(e) != 1 || e[0].Kind != Filled {
		t.Errorf("%.0f after 49 seconds, and %d events", g.P.Ammo[Tennis], len(e))
	}
}

// A new place fills up everything but the tennis ball machine.
func TestTennisCarriesOver(t *testing.T) {
	g := wild()
	g.P.Ammo[Tennis], g.P.Load[Tennis], g.P.Ammo[Spray] = 0, 0.5, 0
	g.leave()
	if g.P.Ammo[Tennis] != 0 || g.P.Load[Tennis] != 0.5 || g.P.Ammo[Spray] != g.Arm(Spray).Full {
		t.Errorf("ammo %v, load %v", g.P.Ammo, g.P.Load)
	}
}

// Every mighty pounce ends with one stamp, on the ground, also when it began in the air. A plain one has none.
func TestStamp(t *testing.T) {
	for _, c := range []struct {
		has  int
		jump bool
		want int
	}{{0, false, 0}, {1, false, 1}, {1, true, 1}} {
		g := empty()
		g.Has[UpPounce] = c.has
		g.wait(0.1, Input{})
		if c.jump {
			g.Step(Input{Jump: true, Hold: true})
			g.wait(0.2, Input{Hold: true})
		}
		g.Take()
		g.Step(Input{Dash: true, Ahead: 1})
		n := 0
		for range int(2 / Tick) {
			g.Step(Input{})
			for _, e := range g.Take() {
				if e.Kind == Stamp {
					if n++; !g.P.Ground {
						t.Error("it stamped in the air")
					}
				}
			}
		}
		if n != c.want {
			t.Errorf("%v: %d stamps", c, n)
		}
	}
}

// The spray bottle soaks everybody close by, on all sides, until it is empty. Then it fills up before it goes on.
func TestSpray(t *testing.T) {
	g := empty()
	g.equip(Loadout{Shoulder: Spray})
	full := g.P.Ammo[Spray]
	near := []*Foe{g.addFoe(Vacuum, V{Z: -4}), g.addFoe(Vacuum, V{X: 4}), g.addFoe(Vacuum, V{Z: 5})}
	far, hid := g.addFoe(Vacuum, V{Z: -10}), g.addFoe(Vacuum, V{X: -5})
	g.Arena.Solids = []Solid{box("wall", -4, 0, -3, -3, 4, 3)}
	for _, f := range g.Foes {
		f.HP, f.Full = 1e6, 1e6
	}
	pass := func(s float64) (n int) {
		g.Take()
		for range int(s / Tick) {
			g.shoulder()
		}
		for _, e := range g.Take() {
			if e.Kind == Shoot {
				n++
			}
		}
		return
	}
	if n := pass(1.5); float64(n) != full {
		t.Errorf("%d squirts, and not %.0f", n, full)
	}
	for _, f := range near {
		if f.HP == f.Full {
			t.Errorf("the one at %v is dry", f.Pos)
		}
	}
	if far.HP != far.Full || hid.HP != hid.Full {
		t.Error("it reached too far, or through a wall")
	}
	if n := pass(Arms[Spray].Fill * 0.7); n != 0 {
		t.Errorf("%d squirts before it was full", n)
	}
	if n := pass(Arms[Spray].Fill * 0.4); float64(n) != full {
		t.Errorf("%d squirts after it was full", n)
	}
	g.Foes = nil
	g.P.Ammo[Spray], g.P.Dry = 3, false
	if pass(Arms[Spray].Fill); g.P.Ammo[Spray] != full {
		t.Errorf("with nobody around it went from 3 to %.1f", g.P.Ammo[Spray])
	}
}

// has gives a weapon everything up to the end of one of its paths, or so many steps of that.
func (g *Game) has(w Gun, path, steps int) {
	g.P.Path[w], g.P.Rank[w] = path, len(Ranks[w])+steps
	g.Refill(w)
}

// Soaking wet reaches 20% further.
func TestSprayReach(t *testing.T) {
	g := empty()
	g.has(Spray, 0, 0)
	before := g.Arm(Spray).Wide
	if g.has(Spray, 1, 1); math.Abs(g.Arm(Spray).Wide/before-1.2) > 1e-9 {
		t.Errorf("from %.1f to %.1f", before, g.Arm(Spray).Wide)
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

// The laser takes the closest one in front, not too far away, and then has to charge.
func TestLaser(t *testing.T) {
	g := empty()
	g.equip(Loadout{Shoulder: Laser})
	near, far := g.addFoe(Vacuum, V{Z: -6}), g.addFoe(Vacuum, V{X: 3, Z: -12})
	others := []*Foe{g.addFoe(Vacuum, V{Z: 5}), g.addFoe(Vacuum, V{X: 5}), g.addFoe(Vacuum, V{X: -4, Z: -18})}
	for _, f := range g.Foes {
		f.Wet = 99
	}
	pass := func(s float64) {
		for range int(s / Tick) {
			g.shoulder()
		}
	}
	pass(1)
	if lost := near.Full - near.HP; lost < 80 || lost > 130 || far.HP != far.Full {
		t.Errorf("the near one lost %.0f, the far one %.0f", lost, far.Full-far.HP)
	}
	was := near.HP
	pass(2)
	if near.HP != was {
		t.Error("it did not stop to charge")
	}
	g.has(Laser, 1, 1)
	pass(4)
	if far.HP == far.Full {
		t.Error("the second dot did nothing")
	}
	for _, f := range others {
		if f.HP != f.Full {
			t.Errorf("it hit the one at %v", f.Pos)
		}
	}
}

// The yarn launcher holds eight balls of yarn and two mice, and neither uses up the other.
func TestMice(t *testing.T) {
	g := empty()
	g.P.Gun, g.P.Rank[Yarn] = Yarn, 1
	g.Refill(Yarn)
	if g.wait(1, Input{Alt: true}); len(g.Shots) != 0 {
		t.Error("it launched a mouse before that was unlocked")
	}
	g.has(Yarn, 1, 1)
	g.P.Ammo[Yarn] = 8
	count := func(in Input) (yarn, mice int) {
		g.Take()
		for range int(7 / Tick) {
			g.fire(in)
			for _, s := range g.Shots {
				if s.Toy {
					mice++
				} else if s.Gun == Yarn {
					yarn++
				}
			}
			g.Shots = nil
		}
		return
	}
	if yarn, mice := count(Input{Alt: true}); yarn != 0 || mice != 2 || g.P.Ammo[Yarn] != 8 || g.P.Gun != Yarn {
		t.Errorf("right click: %d yarn and %d mice, %.0f yarn left, holding %d", yarn, mice, g.P.Ammo[Yarn], g.P.Gun)
	}
	g.Refill(Yarn)
	g.P.Ammo[Yarn] = 3
	if yarn, mice := count(Input{Fire: true}); yarn != 3 || mice != 0 || g.P.Mice != 2 || g.P.Gun != Yarn {
		t.Errorf("click: %d yarn and %d mice, %.0f mice left, holding %d", yarn, mice, g.P.Mice, g.P.Gun)
	}
	if yarn, mice := count(Input{Fire: true, Alt: true}); yarn != 0 || mice != 2 || g.P.Gun != Yarn {
		t.Errorf("both: %d yarn and %d mice, holding %d", yarn, mice, g.P.Gun)
	}
	g.Take()
	g.P.Gun = Hairball
	for range MostMice * int(mouseBack/Tick+2) { // the mice take longer than the yarn
		g.recharge()
	}
	if e := g.Take(); g.P.Mice != MostMice || g.P.Ammo[Yarn] != 8 || len(e) != 1 {
		t.Errorf("filled up to %.1f mice and %.1f yarn, with %d events", g.P.Mice, g.P.Ammo[Yarn], len(e))
	}
}

// With a tube in each paw, each button fires its own, and both together fire twice as much.
func TestBothPaws(t *testing.T) {
	count := func(rank int, in Input) (right, left int) {
		g := empty()
		if g.P.Rank[Hairball] = rank; rank > len(Ranks[Hairball]) {
			g.P.Path[Hairball] = 1
		}
		for range int(3 / Tick) {
			g.fire(in)
		}
		for _, e := range g.Take() {
			if e.Kind == Shoot && e.Alt {
				left++
			} else if e.Kind == Shoot {
				right++
			}
		}
		if len(g.Shots) != left+right {
			t.Errorf("%d shots, and %d events", len(g.Shots), left+right)
		}
		return
	}
	all := len(Ranks[Hairball]) + 1
	if r, l := count(all-1, Input{Fire: true, Alt: true}); r == 0 || l != 0 {
		t.Errorf("before it is unlocked: %d and %d", r, l)
	}
	r, _ := count(all, Input{Fire: true})
	if r2, l := count(all, Input{Fire: true}); r2 != r || l != 0 {
		t.Errorf("right: %d and %d", r2, l)
	}
	if r2, l := count(all, Input{Alt: true}); r2 != 0 || l != r {
		t.Errorf("left: %d and %d", r2, l)
	}
	if r2, l := count(all, Input{Fire: true, Alt: true}); r2 != r || l != r {
		t.Errorf("both: %d and %d, and not %d", r2, l, r)
	}
}

// Everything that can be picked or bought is on the page once, with a name of its own, and picking it makes it known.
func TestUnlocks(t *testing.T) {
	all := map[string]Unlock{}
	for _, s := range Shelves() {
		for _, u := range s.All {
			if _, twice := all[u.ID]; twice || u.ID == "" || u.Name == "" || u.About == "" {
				t.Errorf("%+v", u)
			}
			if all[u.ID] = u; u.Known(nil, Perks{}) != u.Free || !u.Known(map[string]bool{u.ID: true}, Perks{}) {
				t.Errorf("%s is known at the wrong time", u.Name)
			}
		}
	}
	for i := range PerkList {
		p, n := Perks{}, 0
		p[i] = 1
		for _, u := range all {
			if u.Known(nil, p) && !u.Free {
				n++
			}
		}
		if want := map[bool]int{true: 2, false: 1}[i == PerkToy]; n != want {
			t.Errorf("%s makes %d things known", PerkList[i].Name, n)
		}
	}
	seen := map[string]bool{}
	for _, c := range []struct {
		with Loadout
		path int
	}{{Loadout{[2]Gun{Hairball, Yarn}, Spray}, 1}, {Loadout{[2]Gun{Hairball, Yarn}, Spray}, 2}, {Loadout{[2]Gun{Rifle, Tennis}, Laser}, 1}, {Loadout{[2]Gun{Rifle, Tennis}, Laser}, 2}} {
		perks := AllPerks()
		perks[PerkToy] = 0
		g := New(1, 5, perks, c.with)
		for g.Give(90); g.due > 0; {
			if g.offer(); g.Phase == Choose {
				if g.pick(g.Offer[0]); g.AtFork() && g.Phase == Choose {
					g.pick(g.Offer[c.path-1])
				}
			}
			g.P.Hearts = 1
			for _, e := range g.Take() {
				if e.Kind == Picked {
					seen[e.Text] = true
				}
			}
		}
	}
	for _, f := range FoeFiles() { // these come by themselves
		if u := all[FoeID(f.Kind)]; u.Name != f.Name || f.Does == "" || f.Tip == "" {
			t.Errorf("%+v is not in the wiki", f)
		}
		seen[FoeID(f.Kind)] = true
	}
	for id, u := range all {
		if !u.Known(seen, AllPerks()) {
			t.Errorf("%s (%s) never came", u.Name, id)
		}
	}
	for id := range seen {
		if _, ok := all[id]; !ok {
			t.Errorf("%s is not on the page", id)
		}
	}
}

// The jetpack is only among the choices after the triple jump.
func TestJetpackComesLater(t *testing.T) {
	g := empty()
	for hop := range 2 {
		g.Has[UpHop] = hop
		_, cat := g.left()
		if there := slices.Contains(cat, Choice{N: UpJet}); there != (hop == 1) {
			t.Errorf("with %d of the triple jump, the jetpack is there: %v", hop, there)
		}
	}
}

// They run to a toy, forget about the cat, and are there when it goes off.
func TestToy(t *testing.T) {
	g := empty()
	g.has(Yarn, 1, 1)
	g.P.Gun, g.P.Path[Yarn] = Yarn, 1
	g.P.Pos = V{Z: 18}
	var all []*Foe
	for kind := Squirrel; kind < Thief; kind++ {
		all = append(all, g.addFoe(kind, V{X: float64(kind)*5 - 8, Z: -4}))
	}
	s := g.shoot(V{Y: 1}, V{Z: -1}, g.Arm(Yarn))
	s.Toy = true
	g.sit(s)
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

// A later start comes with the level that people have by then, and somebody can survive it for a while.
func TestStartAt(t *testing.T) {
	for _, place := range []int{6, 11, 16} {
		g := New(1, uint64(place), Perks{PerkSpray: 1, PerkYarn: 1, PerkLaser: 1}, Loadout{[2]Gun{Hairball, Yarn}, Spray + Gun(place%2)})
		g.Skip(StartAt(place))
		ups := 0
		for _, n := range g.Has {
			ups += n
		}
		for _, n := range g.P.Rank {
			ups += n
		}
		if g.N != place-1 || g.Level != LevelAt(After(place-1)) || ups < g.Level {
			t.Errorf("map %d: at %d, level %d, %d upgrades", place, g.N+1, g.Level, ups)
		}
		b, from := &Bot{Shaky: 0.12, Slow: 3.5}, g.Time
		for g.Phase != Lost && g.Time < from+300 {
			g.Step(b.Play(g))
			g.Take()
		}
		t.Logf("map %d, level %d: %.0f s", place, LevelAt(from), g.Time-from)
		if g.Time-from < 20 {
			t.Errorf("map %d is over after %.0f s", place, g.Time-from)
		}
	}
}

// Starting in the middle of a run should be like having come that far.
func TestSkip(t *testing.T) {
	for n := range 40 {
		perks, with := Perks{}, Loadout{}
		if n%2 == 1 {
			perks, with = AllPerks(), Loadout{[2]Gun{Tennis, Yarn}, Laser}
			perks[PerkToy], perks[PerkLunch] = 0, 0
		}
		g := New(1, uint64(n), perks, with)
		g.Skip(Skip{N: n, Time: After(n), Look: looks[n%len(looks)], Picks: 2, Ups: true})
		has, all, own := 0, 0, 0 // the weapons themselves do not count
		for _, k := range g.Has {
			has += k
		}
		for w, k := range g.P.Rank {
			has += k
			if k > 0 {
				all += Gun(w).Steps()
				own++
			}
			if (k > len(Ranks[w])) != (g.P.Path[w] > 0) || k > Gun(w).Steps() {
				t.Errorf("%d: %d steps for the %s, path %d", n, k, Arms[w].Name, g.P.Path[w])
			}
		}
		for _, u := range Upgrades[:UpDinner] {
			all += u.Most
		}
		if want := min(n+LevelAt(After(n))-1, all-own); has-own != want || g.Level != LevelAt(After(n))+2 {
			t.Errorf("%d: %d upgrades and not %d, level %d", n, has, want, g.Level)
		}
		if g.Arena.Look != looks[n%len(looks)] || g.N != n || g.Time != After(n) || g.Boss != (n%5 == 4 || n%10 == 7) || g.P.Hearts != g.P.Most {
			t.Errorf("%d: %s, %d hearts of %d", n, g.Arena.Look, g.P.Hearts, g.P.Most)
		}
	}
}

// wild is an empty place for a cat that has everything.
func wild() *Game {
	g := empty()
	for i, p := range PerkList {
		g.Perks[i] = len(p.Price)
	}
	g.P.Paws = [2]Gun{Tennis, Rifle}
	for w := range Guns {
		g.P.Rank[w] = 1
		g.P.Ammo[w] = g.Arm(w).Full
	}
	g.Perks[PerkKitten] = 0
	return g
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

// The tennis ball machine has to be worth 40 golden treats: well ahead of the hairballs, with as many steps for both.
func TestTennisBeatsHairballs(t *testing.T) {
	for rank := 1; rank <= 3; rank++ {
		var did [Guns]float64
		for _, w := range []Gun{Hairball, Tennis} {
			g := empty()
			g.P.Rank[w], g.P.Gun = rank, w
			g.P.Ammo[w] = g.Arm(w).Full
			f := g.addFoe(Vacuum, V{Z: -12})
			f.HP = 1e6
			for range int(8 / Tick) {
				g.fire(Input{Fire: true})
				g.moveShots()
				f.Pos, f.Vel = V{Z: -12}, V{}
			}
			did[w] = (1e6 - f.HP) / 8
		}
		t.Logf("step %d: hairballs do %.0f a second, tennis balls %.0f", rank, did[Hairball], did[Tennis])
		if did[Tennis] < did[Hairball]*1.3 {
			t.Error("that is not worth it")
		}
	}
}

// Taking everything back leaves a cat with hairballs, and a run that goes on.
func TestForget(t *testing.T) {
	g := New(1, 3, Perks{4, 6, 4, 3, 3, 3, 1, 1, 2, 1, 1, 3, 3, 3, 3, 3}, Loadout{})
	g.Skip(Skip{N: 5, Time: 250, Ups: true, Picks: 2})
	g.Step(Input{})
	g.Forget()
	if g.Phase != Fight || g.Perks != (Perks{}) || g.P.Rank != [Guns]int{1} || g.P.Paws != [2]Gun{} || g.Level != 1 || g.P.Most != hearts || g.P.Hearts > hearts {
		t.Errorf("phase %d, level %d, weapons %v, %d hearts", g.Phase, g.Level, g.P.Rank, g.P.Most)
	}
	if g.wait(2, Input{Fire: true}); g.Phase != Fight {
		t.Error("it did not go on")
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

// Holding the button sets a chopstick on fire. Letting go shoots it, and it goes off where it lands.
func TestBurningChopstick(t *testing.T) {
	set := func(at ...V) (*Game, []*Foe) {
		g := empty()
		g.P.Rank[Rifle], g.P.Gun = 1, Rifle
		g.Refill(Rifle)
		g.Arena.Solids = []Solid{box("wall", -3, 0, -14, 3, 4, -13)}
		var all []*Foe
		for _, p := range at {
			all = append(all, g.addFoe(Vacuum, p))
		}
		return g, all
	}
	hold := func(g *Game, long float64, in Input) {
		for range int(long / Tick) {
			g.fire(in)
		}
	}
	booms := func(g *Game) (n int) {
		for _, e := range g.Take() {
			if e.Kind == Boom && e.Alt {
				n++
			}
		}
		return
	}
	g, all := set(V{Z: -6}, V{X: 2.2, Z: -6.5}, V{Z: -11})
	g.Take()
	hold(g, 0.5, Input{Alt: true, Fire: true})
	hold(g, 0.2, Input{})
	if g.P.Ammo[Rifle] != 16 || g.P.Heat != 0 || booms(g) != 0 {
		t.Errorf("let go too early: %.0f left, heat %.1f", g.P.Ammo[Rifle], g.P.Heat)
	}
	hold(g, 2, Input{Alt: true})
	if g.P.Heat != 1 || g.P.Ammo[Rifle] != 16 {
		t.Errorf("held: %.0f left, heat %.1f", g.P.Ammo[Rifle], g.P.Heat)
	}
	hold(g, 0.1, Input{})
	if booms(g) != 1 || g.P.Ammo[Rifle] != 15 {
		t.Errorf("let go: %.0f left", g.P.Ammo[Rifle])
	}
	if all[0].HP == all[0].Full || all[1].HP == all[1].Full || all[2].HP != all[2].Full {
		t.Errorf("%.0f, %.0f and %.0f of %.0f left", all[0].HP, all[1].HP, all[2].HP, all[0].Full)
	}
	g, all = set(V{X: 2, Z: -12}) // next to where it hits the wall
	hold(g, 2, Input{Alt: true})
	hold(g, 0.1, Input{})
	if booms(g) != 1 || all[0].HP == all[0].Full {
		t.Errorf("at the wall: %.0f left", all[0].HP)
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
	g := New(1, 1, Perks{}, Loadout{})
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

// The jetpack takes over after the second jump, runs dry, and fills up on the ground. It does not get anybody out.
func TestJetpack(t *testing.T) {
	top := func(has int) (high, burnt float64) {
		g := empty()
		g.Has[UpHop], g.Has[UpJet] = 1, has
		g.P.Fuel = g.Tank()
		g.wait(0.1, Input{})
		g.Step(Input{Jump: true, Hold: true, Ahead: 1})
		for range 2 {
			g.wait(0.3, Input{Hold: true, Ahead: 1})
			g.Step(Input{Jump: true, Hold: true, Ahead: 1})
		}
		for range int(6 / Tick) {
			g.Step(Input{Hold: true, Ahead: 1})
			high = math.Max(high, g.P.Pos.Y)
			if g.P.Jet {
				burnt += Tick
			}
			if p := g.P.Pos; math.Abs(p.X) > g.Arena.Half || math.Abs(p.Z) > g.Arena.Half {
				t.Fatalf("out at %v", p)
			}
		}
		if g.P.Fuel != g.Tank() || !g.P.Ground {
			t.Errorf("%d: %.2f of %.2f fuel after landing", has, g.P.Fuel, g.Tank())
		}
		return
	}
	none, _ := top(0)
	one, a := top(1)
	two, b := top(2)
	t.Logf("%.1f high without, %.1f with, %.1f with the bigger tank", none, one, two)
	if one < none+2.5 || two < one+3 || math.Abs(a-0.9) > 0.05 || math.Abs(b-1.8) > 0.05 {
		t.Errorf("burnt %.2f and %.2f seconds", a, b)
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
	g := New(1, 1, Perks{}, Loadout{})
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

// The flap opens for how many have been shooed out, and not for waiting.
func TestFlap(t *testing.T) {
	g := empty()
	g.N, g.Boss = 1, false
	g.P.Hearts = 1000
	for range int(60 / Tick) {
		g.Foes = nil
		g.Step(Input{})
	}
	if g.Ready || g.Left() != Quota(1) {
		t.Fatalf("waiting opens the flap, with %d left", g.Left())
	}
	for i := range Quota(1) {
		if g.Ready {
			t.Fatalf("it opens after %d", i)
		}
		g.addFoe(Squirrel, V{X: 15}).HP = 0
		g.Step(Input{})
	}
	if !g.Ready {
		t.Error("the flap stays shut")
	}
	g.N, g.Boss, g.Ready, g.Out = 4, true, false, 200
	g.Step(Input{})
	if g.Ready {
		t.Error("it opens in spite of the boss")
	}
	g.Boss = false
	g.Step(Input{})
	if !g.Ready {
		t.Error("it stays shut when the boss is gone")
	}
}
