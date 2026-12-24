package game

import (
	"math"
	"testing"
)

// armed is an empty place, with one weapon that has come so many steps along a path.
func armed(w Gun, path, steps int) *Game {
	g := empty()
	l := Loadout{Paws: [2]Gun{w, w}}
	if w >= Held {
		l = Loadout{Shoulder: w}
	}
	g.equip(l)
	g.has(w, path, steps)
	return g
}

// dummy is somebody to shoot at who does not mind.
func (g *Game) dummy(kind FoeKind, at V) *Foe {
	f := g.addFoe(kind, at)
	f.Pos.Y = 0
	f.HP, f.Full = 1e6, 1e6
	return f
}
func (f *Foe) lost() float64 { return f.Full - f.HP }

// shots goes on for a while without anybody moving.
func (g *Game) shots(seconds float64, in Input) (seen map[Kind]int) {
	seen = map[Kind]int{}
	for range int(seconds / Tick) {
		g.recharge()
		g.fire(in)
		g.shoulder()
		g.moveShots()
		g.burnFires()
		for _, e := range g.Take() {
			seen[e.Kind]++
		}
	}
	return
}

// Every path of every weapon has the same number of steps, and every step does something of its own.
func TestPaths(t *testing.T) {
	seen := Trait(0)
	for w, two := range Paths {
		if len(Ranks[w]) != 3 || len(two[0].Steps) != len(two[1].Steps) {
			t.Errorf("%s: %d basic steps, then %d or %d", Arms[w].Name, len(Ranks[w]), len(two[0].Steps), len(two[1].Steps))
		}
		for i, path := range two {
			for n, r := range path.Steps {
				if r.Can == 0 || seen&r.Can != 0 {
					t.Errorf("%s does nothing new", r.Name)
				}
				seen |= r.Can
				if g := armed(Gun(w), i+1, n+1); !g.Arm(Gun(w)).Has(r.Can) || !g.P.has(Gun(w), r.Can) {
					t.Errorf("%s does not come with its step", r.Name)
				}
			}
		}
	}
}

func TestHairballPaths(t *testing.T) {
	throws := func(g *Game) int {
		g.dummy(Vacuum, V{Z: -8})
		g.shots(3, Input{Fire: true})
		return g.shots(3, Input{Fire: true})[Shoot]
	}
	if cold, warm := throws(armed(Hairball, 1, 1)), throws(armed(Hairball, 1, 2)); float64(warm) < float64(cold)*1.35 || float64(warm) > float64(cold)*1.55 {
		t.Errorf("warmed up: %d throws, up from %d", warm, cold)
	}
	storm := func(steps int) float64 {
		g := armed(Hairball, 1, steps)
		g.dummy(Vacuum, V{Z: -6})
		back := g.dummy(Vacuum, V{Z: -10})
		g.shots(2, Input{Fire: true, Alt: true})
		return back.lost()
	}
	if a, b := storm(2), storm(3); a != 0 || b == 0 {
		t.Errorf("behind the first one: %.0f before the storm, %.0f with it", a, b)
	}
	for steps, want := range []int{0, 6, 6, 24} {
		if steps == 0 {
			continue
		}
		g := armed(Hairball, 2, steps)
		f := g.dummy(Vacuum, V{Z: -8})
		near := g.dummy(Vacuum, V{X: 2.5, Z: -8})
		g.Step(Input{})
		g.fire(Input{Fire: true})
		if len(g.Shots) != 1 || math.Abs(g.Shots[0].Hurt-60) > 1e-9 {
			t.Fatalf("%d shots", len(g.Shots))
		}
		bits, was := 0, map[*Shot]bool{}
		for range int(1.5 / Tick) {
			g.moveShots()
			for _, s := range g.Shots {
				if s.Bits && !was[s] {
					was[s] = true
					bits++
				}
			}
		}
		if f.lost() < 60 || bits < 6 || bits != want {
			t.Errorf("step %d: %d bits, %.0f lost", steps, bits, f.lost())
		}
		if (near.Wet > 0) != (steps > 1 && near.lost() > 0) {
			t.Errorf("step %d: the one next to it is slow for %.1f", steps, near.Wet)
		}
	}
}

func TestYarnPaths(t *testing.T) {
	mouse := func(steps int) (*Game, *Shot) {
		g := armed(Yarn, 1, steps)
		s := g.shoot(V{Y: 0.3}, V{Z: -1}, g.Arm(Yarn))
		s.Toy = true
		g.sit(s)
		return g, s
	}
	g, s := mouse(2)
	g.addFoe(Hedgehog, V{X: -7})
	for i := range 4 {
		g.addFoe(Hedgehog, V{X: 8, Z: float64(i) - 2})
	}
	g.shots(1.2, Input{})
	if s.Pos.X < 5 || !s.Sits {
		t.Errorf("the mouse is at %v", s.Pos)
	}
	g, s = mouse(3)
	s.Drives, s.Age = 0, s.Life-0.45
	f := g.dummy(Hedgehog, V{X: 7})
	for range int(0.4 / Tick) {
		g.Step(Input{})
	}
	if d := f.Pos.Sub(s.Pos).Flat().Len(); d > 3.5 {
		t.Errorf("not pulled in: %.1f away", d)
	}
	tangle := func(steps int) (a, b, far *Foe, g *Game) {
		g = armed(Yarn, 2, steps)
		a, b, far = g.dummy(Hedgehog, V{Z: -10}), g.dummy(Hedgehog, V{X: 2, Z: -10}), g.dummy(Hedgehog, V{X: 12})
		g.unravel(&Shot{Hurt: 10}, V{X: 1, Y: 0.4, Z: -10})
		return
	}
	if a, b, _, _ := tangle(1); a.Held != 0 || b.Held != 0 {
		t.Error("tangled too early")
	}
	a, b, far, g := tangle(2)
	if a.Held != 2 || b.Tied != 2 || far.Held != 0 {
		t.Errorf("held for %.1f, %.1f and %.1f", a.Held, b.Tied, far.Held)
	}
	at := a.Pos
	g.P.Pos = V{Z: -5}
	if g.wait(1.5, Input{}); a.Pos.Sub(at).Flat().Len() > 1.2 {
		t.Errorf("it walked from %v to %v", at, a.Pos)
	}
	if g.wait(1.5, Input{}); a.Held != 0 || a.Pos.Sub(at).Flat().Len() < 0.5 {
		t.Error("it never gets loose")
	}
	for steps, want := range map[int]float64{2: 0, 3: 50} {
		a, b, far, g := tangle(steps)
		was, was2 := b.HP, far.HP
		g.hit(a, 100, a.Mid(), V{})
		if math.Abs(was-b.HP-want) > 1e-6 || far.HP != was2 {
			t.Errorf("step %d: the other one lost %.0f", steps, was-b.HP)
		}
	}
	boss := armed(Yarn, 2, 2)
	thief := boss.dummy(Thief, V{Z: -10})
	if boss.unravel(&Shot{Hurt: 10}, V{Y: 0.5, Z: -10}); thief.Held != 0 || thief.Wet == 0 {
		t.Error("a boss is held, or does not slow down")
	}
}

func TestRiflePaths(t *testing.T) {
	line := func(steps int) (a, b *Foe) {
		g := armed(Rifle, 1, steps)
		g.Arena.Solids = []Solid{box("wall", -3, 0, -14, 3, 4, -13)}
		b, a = g.dummy(Vacuum, V{Z: -10}), g.dummy(Vacuum, V{Z: -6}) // in the wrong order
		g.fire(Input{Fire: true, Kind: 0.1})
		return
	}
	if a, b := line(1); math.Abs(a.lost()-b.lost()) > 1 {
		t.Errorf("%.0f and %.0f", a.lost(), b.lost())
	}
	a, b := line(2)
	if math.Abs(b.lost()/a.lost()-1.25) > 0.01 {
		t.Errorf("skewered: %.0f and %.0f", a.lost(), b.lost())
	}
	once := a.lost()
	if a, _ := line(3); a.lost() < once*1.9 {
		t.Errorf("off the wall: %.0f, and %.0f without it", a.lost(), once)
	}
	fire := func(steps int, tough float64) (g *Game, all []*Foe) {
		g = armed(Rifle, 2, steps)
		for i := range 5 {
			f := g.addFoe(Hedgehog, V{X: float64(i) * 2.3, Z: -8})
			f.HP = tough
			all = append(all, f)
		}
		g.P.Heat = 1
		g.fire(Input{})
		return
	}
	g, all := fire(1, 1e6)
	if w := all[1].HP; w == 1e6 || len(g.Fires) != 0 {
		t.Errorf("%.0f left, %d fires", w, len(g.Fires))
	}
	g, all = fire(2, 1e6)
	was := all[0].HP
	if len(g.Fires) != 1 {
		t.Fatalf("%d fires", len(g.Fires))
	}
	if g.shots(3.1, Input{}); all[0].HP >= was || len(g.Fires) != 0 {
		t.Errorf("from %.0f to %.0f, %d fires", was, all[0].HP, len(g.Fires))
	}
	_, all = fire(2, 10)
	if all[4].HP <= 0 {
		t.Error("the last one went without fireworks")
	}
	if _, all = fire(3, 10); all[4].HP > 0 {
		t.Error("the fireworks did not get to the last one")
	}
}

func TestTennisPaths(t *testing.T) {
	ball := func(path, steps int) *Shot {
		g := armed(Tennis, path, steps)
		g.shots(0.1, Input{Fire: true})
		return g.Shots[0]
	}
	if a, b, c, d := ball(1, 1), ball(1, 3), ball(2, 1), ball(1, 0); a.Hops != 4 || b.Hops != 5 || b.Gain <= 1 || c.Hops != 0 || d.Hops != 2 {
		t.Errorf("%d, %d, %d and %d bounces", a.Hops, b.Hops, c.Hops, d.Hops)
	}
	g := armed(Tennis, 1, 2)
	g.shots(1.5, Input{Fire: true})
	n := 0
	for i := range 40 {
		g.Shots = nil
		if g.P.Wait = 0; true {
			g.fire(Input{Fire: true})
		}
		if g.Shots[0].Splits {
			n++
		}
		if i == 39 && n != 4 {
			t.Errorf("%d of 40 split", n)
		}
	}
	g = armed(Tennis, 1, 2)
	a, _ := g.dummy(Vacuum, V{Z: -6}), g.dummy(Vacuum, V{X: 4, Z: -6})
	s := &Shot{Gun: Tennis, Hops: 2, Gain: 1, Splits: true, Hurt: 5}
	if g.bounce(s, a, a.Mid()); len(g.Shots) != 1 || s.Splits || g.Shots[0].Splits {
		t.Errorf("it became %d", len(g.Shots)+1)
	}
	spin := func(steps int) float64 {
		g := armed(Tennis, 2, steps)
		f := g.dummy(Vacuum, V{Z: -6})
		g.shots(3, Input{Fire: true})
		was := f.HP
		g.shots(1, Input{Fire: true})
		return was - f.HP
	}
	if a, b := spin(1), spin(2); b < a*1.8 || b > a*2.1 {
		t.Errorf("topspin: from %.0f to %.0f", a, b)
	}
	g = armed(Tennis, 2, 3)
	f, h := g.dummy(Vacuum, V{Z: -6}), g.dummy(Vacuum, V{Z: -10})
	full := g.P.Ammo[Tennis]
	if g.shots(0.9, Input{Alt: true}); g.P.Ammo[Tennis] != full-aceCosts || f.Held == 0 || h.lost() == 0 || f.lost() < 500 {
		t.Errorf("ace: %.0f balls gone, held %.1f, %.0f and %.0f lost", full-g.P.Ammo[Tennis], f.Held, f.lost(), h.lost())
	}
	g.P.Ammo[Tennis] = 20
	if g.shots(2, Input{Alt: true}); g.P.Ammo[Tennis] != 20 {
		t.Error("an ace for half the price")
	}
}

func TestShoulderPaths(t *testing.T) {
	g := armed(Spray, 1, 2)
	f, thief := g.dummy(Hedgehog, V{Z: -3}), g.dummy(Thief, V{Z: 5})
	if n := g.shots(2, Input{})[Freeze]; n != 1 || f.Held == 0 || thief.Held != 0 || thief.Wet == 0 {
		t.Errorf("%d frozen, held for %.1f", n, f.Held)
	}
	soak := func(path, steps int, at float64) (float64, int) {
		g := armed(Spray, path, steps)
		f := g.dummy(Vacuum, V{Z: -at})
		n := g.shots(2, Input{})[Wave]
		return f.lost(), n
	}
	plain, _ := soak(1, 0, 3)
	hard, _ := soak(2, 1, 3)
	if math.Abs(hard/plain-2) > 0.01 {
		t.Errorf("from close by: %.0f, and %.0f before", hard, plain)
	}
	plain, _ = soak(1, 0, 6)
	far, _ := soak(2, 1, 6)
	drop, waves := soak(2, 2, 6)
	if far != plain || waves != 1 || drop < far*1.15 {
		t.Errorf("from further away: %.0f, %.0f, and %.0f with %d waves", plain, far, drop, waves)
	}
	g = armed(Laser, 1, 2)
	f = g.dummy(Hedgehog, V{Z: -5})
	was := f.Pos
	if g.wait(1.5, Input{}); f.lost() == 0 || f.Pos.Z > was.Z-3 {
		t.Errorf("it went from %v to %v", was, f.Pos)
	}
	burn := func(steps int) (first, later float64) {
		g := armed(Laser, 2, steps)
		f := g.dummy(Vacuum, V{Z: -5})
		g.shots(1, Input{})
		first = f.lost()
		g.shots(12, Input{})
		was := f.HP
		g.shots(g.Arm(Laser).Wait+0.5, Input{})
		return first, was - f.HP
	}
	if a, b := burn(1); b < a*1.5 {
		t.Errorf("hot dot: %.0f at first, %.0f later", a, b)
	}
	jump := func(steps int) float64 {
		g := armed(Laser, 2, steps)
		a, b := g.dummy(Vacuum, V{Z: -5}), g.dummy(Vacuum, V{X: 2, Z: -8})
		a.HP, g.P.hot, g.P.burnt = 1, 1, a
		g.shots(1, Input{})
		return b.lost()
	}
	if a, b := jump(1), jump(2); b < a*1.4 {
		t.Errorf("burn through: %.0f, and %.0f without", b, a)
	}
}
