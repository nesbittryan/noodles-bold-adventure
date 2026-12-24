//go:build js && wasm

package main

import (
	"math"
	"math/rand/v2"
	"syscall/js"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// tools are for trying things out. Open the page with #debug on the end of the address, and use them in the console:
// noodles.go("moon", 2, 5, 7) for the third place of a run, which is a moon, five minutes in, made from seed 7.
// noodles.bot() plays by itself.
func (a *app) tools() {
	t := window.Get("Object").New()
	add := func(name string, f func(x []js.Value) any) {
		t.Set(name, js.FuncOf(func(_ js.Value, x []js.Value) any { return f(x) }))
	}
	add("go", func(x []js.Value) any {
		if a.g == nil {
			a.play()
		}
		a.g.N, a.g.Time = x[1].Int(), float64(x[2].Int())*60
		a.g.Enter(game.Make(x[0].String(), rand.New(rand.NewPCG(uint64(x[3].Int()), 1))))
		return nil
	})
	add("bot", func([]js.Value) any {
		if a.bot == nil {
			a.bot = &game.Bot{Shaky: 0.05, Slow: 5}
		} else {
			a.bot = nil
		}
		return nil
	})
	add("place", func(x []js.Value) any {
		a.g.P.Pos = game.V{X: x[0].Float(), Y: x[1].Float(), Z: x[2].Float()}
		a.yaw, a.pitch = x[3].Float(), x[4].Float()
		return nil
	})
	add("stand", func(x []js.Value) any { // somewhere with a good view, looking up by so much
		m, best := a.g.Arena.Middle, 0.0
		for i := range 32 {
			yaw := float64(i) * math.Pi / 16
			see := math.Inf(1)
			for _, k := range []float64{-0.25, 0, 0.25} {
				t, _, _ := a.g.Arena.Ray(m.Up(0.4), vec.Dir(yaw+k, 0), 40)
				see = min(see, t)
			}
			if see > best {
				best, a.yaw = see, yaw
			}
		}
		a.g.P.Pos, a.pitch = m, x[0].Float()
		return best
	})
	add("foe", func(x []js.Value) any { // somebody to look at, so far ahead
		d := game.V{X: math.Sin(a.yaw), Z: -math.Cos(a.yaw)}.Mul(x[1].Float())
		a.g.Pose(game.FoeKind(x[0].Int()), a.g.P.Pos.Add(d), game.Mode(x[2].Int()))
		if f := a.g.Foes[len(a.g.Foes)-1]; len(x) > 3 { // not just to look at
			f.For, f.Wait = 0, x[3].Float()
		}
		return nil
	})
	add("face", func([]js.Value) any { // look the boss in the eye
		for _, f := range a.g.Foes {
			if f.Kind.Boss() {
				d := f.Pos.Sub(a.g.P.Pos)
				a.yaw, a.pitch = vec.Yaw(d), -0.02
			}
		}
		return nil
	})
	add("wear", func(x []js.Value) any { // the boss has only so much left, from 0 to 1
		for _, f := range a.g.Foes {
			if f.Kind.Boss() {
				f.HP = f.Full * x[0].Float()
			}
		}
		return nil
	})
	add("orb", func(x []js.Value) any { // some experience, so far ahead and to the side
		at := a.g.P.Pos.Add(vec.Dir(a.yaw, 0).Mul(x[0].Float())).Add(vec.Dir(a.yaw+math.Pi/2, 0).Mul(x[1].Float()))
		a.g.Pickups = append(a.g.Pickups, &game.Pickup{Kind: game.Orb, Pos: at.Up(0.6)})
		return nil
	})
	add("shoo", func([]js.Value) any { a.g.Shoo(); return nil })                       // everybody goes
	add("level", func(x []js.Value) any { a.g.Give(x[0].Int()); return nil })          // so many levels up
	add("up", func(x []js.Value) any { a.g.Has[x[0].Int()] = x[1].Int(); return nil }) // so many steps of an upgrade for the cat
	add("ammo", func(x []js.Value) any {                                               // fill what is in the paw, from 0 to 1
		a.g.P.Ammo[a.g.P.Gun] = math.Round(x[0].Float() * a.g.Arm(a.g.P.Gun).Full)
		return nil
	})
	add("mice", func(x []js.Value) any { a.g.P.Mice = x[0].Float(); return nil })
	add("open", func([]js.Value) any { a.g.Out, a.g.Boss = 1000, false; return nil }) // the flap
	add("flap", func([]js.Value) any { f := a.g.Arena.Flap; return []any{f.X, f.Y, f.Z} })
	add("lead", func([]js.Value) any { a.g.Out = game.Quota(a.g.N) - 1; return nil }) // the ringleader comes, where there is one
	add("crown", func([]js.Value) any {                                               // and stands in front of the cat
		for _, f := range a.g.Foes {
			if f.Big {
				f.Pos = a.g.P.Pos.Add(vec.Dir(a.yaw, 0).Mul(5))
			}
		}
		return nil
	})
	add("heal", func(x []js.Value) any { a.g.P.Hearts = x[0].Int(); return nil })
	add("nap", func([]js.Value) any { a.g.P.Hearts = 0; a.g.Nap(); return nil })
	add("gun", func(x []js.Value) any { // puts a weapon in the paw or on the shoulder
		p, w := &a.g.P, game.Gun(x[0].Int())
		if w >= game.Held {
			p.Mount = w
		} else {
			if p.Slot(w) == 0 {
				p.Paws[1] = w
			}
			p.Gun = w
		}
		p.Rank[w] = max(1, p.Rank[w])
		a.g.Refill(w)
		return nil
	})
	add("path", func(x []js.Value) any { // a weapon that has gone so many steps along one of its paths
		w := x[0].Int()
		a.g.P.Path[w], a.g.P.Rank[w] = x[1].Int(), len(game.Ranks[w])+x[2].Int()
		return nil
	})
	add("rank", func(x []js.Value) any { a.g.P.Rank[x[0].Int()] = x[1].Int(); return nil }) // how far a weapon has come
	add("perks", func(x []js.Value) any {                                                   // so many steps of every perk
		for i := range a.g.Perks {
			a.g.Perks[i] = min(x[0].Int(), len(game.PerkList[i].Price))
		}
		return nil
	})
	add("charge", func(x []js.Value) any { // how full that is, from 0 to 1
		a.g.P.Charge, a.g.P.Ammo[game.Spray] = x[0].Float(), math.Round(x[0].Float()*a.g.Arm(game.Spray).Full)
		return nil
	})
	add("wild", func([]js.Value) any { a.g.P.Wild = 1; return nil })
	add("hold", func([]js.Value) any { a.hold = true; return nil })
	add("pass", func(x []js.Value) any { // move on by so many seconds, and draw once
		for s := x[0].Float(); s > 0 && a.mode == playing; s -= 1.0 / 60 {
			a.advance(1.0 / 60)
			a.scene.Pass(1.0 / 60)
			a.t += 1.0 / 60
		}
		a.pass(a.last + 1.0/60)
		return nil
	})
	add("state", func([]js.Value) any {
		if a.g == nil {
			return "title"
		}
		p := &a.g.P
		return map[string]any{"arena": a.g.N, "look": a.g.Arena.Look, "ready": a.g.Ready, "treats": a.treats, "earned": a.g.Treats, "phase": int(a.g.Phase), "hearts": p.Hearts, "level": a.g.Level, "xp": a.g.XP, "score": a.g.Score, "x": p.Pos.X, "y": p.Pos.Y, "z": p.Pos.Z, "yaw": a.yaw, "pitch": a.pitch, "mode": int(a.mode), "gun": int(p.Gun), "foes": len(a.g.Foes), "time": a.g.Time, "locked": a.locked}
	})
	window.Set("noodles", t)
}
