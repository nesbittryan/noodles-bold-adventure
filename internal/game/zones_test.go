package game

import (
	"math"
	"testing"
)

func ouches(g *Game) (n int) {
	for _, e := range g.Take() {
		if e.Kind == Ouch {
			n++
		}
	}
	return
}

func TestZones(t *testing.T) {
	with := func(z Zone, seconds float64, in Input, look func(*Game)) *Game {
		g := empty()
		g.Arena.Zones = []Zone{z}
		g.Take()
		for range int(seconds / Tick) {
			g.Step(in)
			if look != nil {
				look(g)
			}
		}
		return g
	}
	if g := with(Zone{Kind: Stove, R: 2}, 3, Input{}, nil); ouches(g) != 0 {
		t.Error("a cold stove hurts")
	}
	if g := with(Zone{Kind: Stove, R: 2}, 5, Input{}, nil); ouches(g) == 0 {
		t.Error("a hot stove does not hurt")
	}
	slide := func(z Zone) float64 {
		g := with(z, 0.5, Input{Ahead: 1}, nil)
		for range int(0.3 / Tick) {
			g.Step(Input{})
		}
		return g.P.Vel.Flat().Len()
	}
	if on, off := slide(Zone{Kind: Butter, R: 15}), slide(Zone{Kind: Butter, R: 1, Pos: V{X: 15}}); on < off+2 {
		t.Errorf("%.1f on butter, and %.1f without", on, off)
	}
	top := 0.0
	with(Zone{Kind: Lift, R: 2, Long: 7}, 4, Input{}, func(g *Game) { top = math.Max(top, g.P.Pos.Y) })
	if top < 6 || top > 9 {
		t.Errorf("the bubbles go up to %.1f", top)
	}
	if g := with(Zone{Kind: Wind, R: 2, Pos: V{Z: -1}, Way: V{Z: 1}, Long: 9}, 1.5, Input{}, nil); g.P.Pos.Z < 3 {
		t.Errorf("the wind only got it to %.1f", g.P.Pos.Z)
	}
	g := empty()
	g.Arena.Zones = []Zone{{Kind: Soft, R: 2}}
	g.P.Pos.Y, g.P.Ground = 4, false
	up := 0.0
	for range int(1.5 / Tick) {
		if g.Step(Input{}); g.P.Vel.Y > 0 {
			up = math.Max(up, g.P.Pos.Y)
		}
	}
	if up < 1.5 {
		t.Errorf("the socks only throw it %.1f high", up)
	}
}

func TestMovers(t *testing.T) {
	g := empty()
	g.Arena.Solids = []Solid{box("engine", -1, 0, -1, 1, 1, 1), box("door", 4, 0, 9, 8, 3, 9.5)}
	for i := range g.Arena.Solids {
		g.Arena.Solids[i].Moves = true
	}
	g.Arena.Movers = []Mover{{I: 0, Path: []V{{X: -6}, {X: 6}}, Fast: 5, Runs: true}, {I: 1, Door: V{X: 4}, home: V{X: 6, Z: 9.25}}}
	g.P.Pos = V{X: 5}
	g.Take()
	g.wait(2.4, Input{})
	if ouches(g) != 1 {
		t.Error("the train does not hurt")
	}
	g.P.Pos, g.P.Vel = g.Arena.Solids[0].Mid().Up(0.5), V{}
	was := g.P.Pos
	g.wait(0.5, Input{})
	if d := g.P.Pos.Sub(was).Len(); d < 2 || ouches(g) != 0 {
		t.Errorf("it takes nobody along: %.1f", d)
	}
	if g.Arena.Movers[1].Open > 0 {
		t.Error("the door is open")
	}
	g.P.Pos = V{X: 6, Z: 7}
	g.wait(0.6, Input{})
	if g.Arena.Movers[1].Open < 1 || math.Abs(g.Arena.Solids[1].Min.X-8) > 0.01 {
		t.Error("the door is shut")
	}
}

func TestCone(t *testing.T) {
	for _, front := range []bool{true, false} {
		g := empty()
		g.P.Pos = V{Z: 9}
		f := g.addFoe(Collar, V{})
		f.Yaw = math.Pi // towards the cat, which is at the back of the place
		if !front {
			f.Yaw = 0
		}
		returned := 0
		for range 60 {
			s := g.shoot(V{Y: 1.2, Z: 4}, V{Z: -1}, g.Arm(Hairball))
			for !s.dead {
				g.moveShots()
			}
			for _, s := range g.Shots {
				if s.What == Returned {
					returned++
				}
			}
			g.Shots = nil
		}
		if hurt := f.Full - f.HP; front != (hurt == 0) || front != (returned > 3) {
			t.Errorf("from the front is %v: it lost %.0f, and %d came back", front, hurt, returned)
		}
	}
}

func TestToastAndTentacle(t *testing.T) {
	g := empty()
	f := g.addFoe(Toaster, V{X: 10})
	f.Mode, f.For = Rest, 99
	g.Take()
	g.throwIt(f, Toast, V{X: 3, Y: 3}, g.lob(V{X: 3, Y: 3}, V{}, 0.8, 1), 0.3, 1)
	g.P.Daze = 0
	g.P.Pos = V{X: -4}
	g.wait(1, Input{})
	if len(g.Shots) != 1 || g.Shots[0].What != Flame || g.Shots[0].Pos.Flat().Len() > 0.8 {
		t.Fatalf("no toast on the floor: %v", g.Shots)
	}
	g.P.Pos = V{}
	g.Step(Input{})
	if ouches(g) != 1 {
		t.Error("it does not burn")
	}
	g.P.Daze, g.Shots = 0, []*Shot{{Foe: true, What: Tentacle, R: slapWide, Life: 2}}
	g.wait(SlapWait-0.05, Input{})
	if ouches(g) != 0 {
		t.Error("the shadow hurts")
	}
	g.wait(0.1, Input{})
	if ouches(g) != 1 {
		t.Error("the arm does not")
	}
	o := g.addFoe(Octopus, V{X: -9})
	if o.Limbs() != 8 {
		t.Errorf("%d arms", o.Limbs())
	}
	if o.HP *= 0.4; o.Limbs() != 4 {
		t.Errorf("%d arms", o.Limbs())
	}
}
