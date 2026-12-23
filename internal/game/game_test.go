package game

import (
	"math"
	"testing"
)

// run plays a whole game and says how it went.
func run(t *testing.T, mood int, seed uint64) *Game {
	t.Helper()
	g := New(mood, seed)
	b := &Bot{Shaky: 0.12, Slow: 3.5}
	ends, hits := []float64{}, 0
	for g.Phase != Won && g.Time < 45*60 && g.Naps < 25 {
		if g.Phase == Lost {
			g.Again()
		}
		g.Step(b.Play(g))
		for _, e := range g.Take() {
			if e.Kind == Ouch {
				hits++
			}
			if e.Kind == Enter {
				ends = append(ends, math.Round(g.Time))
			}
		}
		if p := g.P.Pos; math.IsNaN(p.X+p.Y+p.Z) || math.Abs(p.X) > g.Arena.Half || p.Y > 40 {
			t.Fatalf("the cat is at %v", p)
		}
	}
	t.Logf("%s: phase %d, arena %d wave %d, %.0f s, %d naps, %d hits, score %d, best combo %d, arenas from %v, weapons %v, purse %v", g.Mood.Name, g.Phase, g.N, g.Wave, g.Time, g.Naps, hits, g.Score, g.Best, ends, g.P.Rank, g.P.Purse)
	if g.Phase != Won {
		for _, f := range g.Foes {
			t.Logf("  left: %s at %v hp %.0f mode %d", FoeName(f.Kind), f.Pos, f.HP, f.Mode)
		}
		t.Error("it was not won")
	}
	return g
}

func TestCanBeWon(t *testing.T) {
	for mood := range Moods {
		for seed := range uint64(3) {
			t.Run(Moods[mood].Name, func(t *testing.T) { t.Parallel(); run(t, mood, uint64(mood)*3+seed+1) })
		}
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
	if n := len(g.Pickups); n < 6 {
		t.Fatalf("only %d things were dropped", n)
	}
	g.sweep()
	if g.P.Purse != (Purse{1, 1, 2, 2}) {
		t.Fatalf("the purse has %v", g.P.Purse)
	}
	g.buy(Scatter)
	if g.P.Rank[Scatter] != 0 {
		t.Error("bought something without enough to pay for it")
	}
	g.P.Purse = Purse{Nut: 6, Feather: 2}
	g.Step(Input{Shop: true})
	g.wait(0.4, Input{})
	g.Step(Input{Buy: int(Scatter) + 1})
	if g.P.Rank[Scatter] != 1 || g.P.Purse != (Purse{Nut: 1}) || g.P.Gun != Scatter {
		t.Errorf("rank %d, purse %v, holding %d", g.P.Rank[Scatter], g.P.Purse, g.P.Gun)
	}
	g.Step(Input{Shop: true})
	if g.Phase != Fight {
		t.Errorf("phase %d after the shop", g.Phase)
	}
}

func TestRecharge(t *testing.T) {
	for w := Scatter; w < Guns; w++ {
		g := empty()
		g.P.Rank[w], g.P.Gun = 1, w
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

func empty() *Game {
	g := New(1, 1)
	g.Arena = &Arena{Half: 20, Gravity: 24, Waves: []string{"s"}, Start: V{}, Spawns: []V{{X: 15}}}
	g.Arenas = []*Arena{g.Arena, g.Arena}
	g.Go(0)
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
	g := New(1, 1)
	g.Go(1)
	g.wait(0.2, Input{})
	g.P.Pos = V{X: 11, Y: 0, Z: 8}
	was := g.P.Hearts
	g.wait(2, Input{})
	if g.P.Hearts != was-1 || g.P.Pos.Y < -0.1 {
		t.Errorf("%d hearts of %d, at %v", g.P.Hearts, was, g.P.Pos)
	}
}

// Everything that starts somewhere should start on firm ground, and be able to reach the cat.
func TestArenas(t *testing.T) {
	for _, a := range Arenas() {
		g := newGrid(a)
		g.aim(a, a.Start, 1.3)
		for _, s := range a.Spawns {
			if h := a.Height(s.X, s.Z); h != s.Y {
				t.Errorf("%s: arriving at %v, but the ground is at %v", a.Name, s, h)
			}
			if g.steps[g.cell(a, s)] == unreached {
				t.Errorf("%s: no way from %v to the start", a.Name, s)
			}
		}
		for _, p := range a.Pads {
			if h := a.Height(p.Pos.X, p.Pos.Z); h != p.Pos.Y {
				t.Errorf("%s: a pad at %v, but the ground is at %v", a.Name, p.Pos, h)
			}
		}
		for _, p := range []V{a.Start, a.Prize} {
			if h := a.Height(p.X, p.Z); h != p.Y {
				t.Errorf("%s: %v should be on the ground, at %v", a.Name, p, h)
			}
		}
	}
}

// A gap that is only just too narrow would be a trap.
func TestNoTraps(t *testing.T) {
	for _, a := range Arenas() {
		for i, s := range a.Solids {
			for _, o := range a.Solids[i+1:] {
				if s.Max.Y <= o.Min.Y || o.Max.Y <= s.Min.Y || math.Abs(s.Max.Y-o.Max.Y) > 90 {
					continue
				}
				gap := 0.0
				switch {
				case s.Round && o.Round:
					gap = s.Mid().Sub(o.Mid()).Flat().Len() - s.radius() - o.radius()
				case s.Round:
					gap, _ = o.apart(s.Mid().X, s.Mid().Z, s.radius())
				case o.Round:
					gap, _ = s.apart(o.Mid().X, o.Mid().Z, o.radius())
				default:
					dx, dz := math.Max(s.Min.X-o.Max.X, o.Min.X-s.Max.X), math.Max(s.Min.Z-o.Max.Z, o.Min.Z-s.Max.Z)
					gap = math.Hypot(math.Max(dx, 0), math.Max(dz, 0))
				}
				if gap > 0.01 && gap < 1 {
					t.Errorf("%s: only %.2f between a %s at %v and a %s at %v", a.Name, gap, s.Kind, s.Mid(), o.Kind, o.Mid())
				}
			}
		}
	}
}
