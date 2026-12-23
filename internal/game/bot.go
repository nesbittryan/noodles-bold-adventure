package game

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// Bot is a middling player, used to check that the game can be won, and to show it off.
type Bot struct {
	Shaky      float64 // how badly it aims, in radians
	Slow       float64 // how fast it can turn, in radians a second
	yaw, pitch float64
	wobble     float64
	side       float64
	t          float64
	map_       *grid
	arena      *Arena
}

// Play decides what to press.
func (b *Bot) Play(g *Game) Input {
	p := &g.P
	if b.side == 0 {
		b.side = 1
	}
	b.t += Tick
	in := Input{Kind: 0.02, Hold: true}
	if g.Phase == Choose {
		in.Pick = 1
		for i, c := range g.Offer { // new weapons first, and then whatever comes first
			if c.Weapon && p.Rank[c.N] == 0 {
				in.Pick = i + 1
			}
		}
		in.Yaw, in.Pitch = b.yaw, b.pitch
		return in
	}
	if b.arena != g.Arena {
		b.arena, b.map_, b.yaw = g.Arena, newGrid(g.Arena), g.Arena.Yaw
	}
	eye := p.Pos.Up(Eye)
	var foe *Foe
	near := math.Inf(1)
	for _, f := range g.Foes {
		if !f.there() {
			continue
		}
		d := f.Mid().Sub(eye).Len()
		if !g.Arena.Sees(eye, f.Mid()) {
			d += 30
		}
		if f.Kind.Boss() && d > 8 { // the big one first, unless somebody else is really close
			d = math.Max(8, d-8)
		}
		if d < near {
			near, foe = d, f
		}
	}
	goal := g.Arena.Middle
	if g.Ready {
		goal = g.Arena.Flap
	}
	for _, u := range g.Pickups {
		if u.Kind == Fish && p.Hearts < p.Most {
			goal = u.Pos
		}
	}
	aim := vec.Dir(b.yaw, 0)
	way := V{}
	if int(b.t/Tick)%30 == 0 {
		to := goal
		if foe != nil && near > 30 {
			to = foe.Pos
		}
		b.map_.aim(g.Arena, to, 1.3)
	}
	if to, ok := b.map_.next(g.Arena, p.Pos, 1.3); ok {
		way = to
		if g.Arena.Height(p.Pos.X+to.X*0.9, p.Pos.Z+to.Z*0.9) > p.Pos.Y+0.45 {
			in.Jump = true
		}
	}
	if foe != nil {
		lead := foe.Mid()
		if s := Arms[p.Gun].Speed; s > 0 {
			lead = lead.Add(foe.Vel.Mul(near / s * 0.8))
		}
		aim = lead.Sub(eye).Unit()
		in.Fire = near < 30
		in.Alt = in.Fire
		switch p.Gun {
		case Rifle: // half of them burn
			in.Alt = in.Fire && p.Heat < 1 && int(p.Ammo[Rifle])%2 == 0
		case Spray:
			n := 0
			for _, f := range g.Foes {
				if f.Mid().Sub(eye).Len() < 6 {
					n++
				}
			}
			in.Alt = n > 3
		}
		if near < 30 && !g.Ready && (!foe.Kind.Boss() || near < 9) {
			flat := foe.Pos.Sub(p.Pos).Flat().Unit()
			side := V{X: -flat.Z, Z: flat.X}.Mul(b.side)
			move := side
			if near < 8 {
				move = side.Sub(flat)
			}
			if h := g.Arena.Height(p.Pos.X+move.X*1.6, p.Pos.Z+move.Z*1.6); h > p.Pos.Y-1.5 && h < p.Pos.Y+1.2 && math.Abs(p.Pos.X) < g.Arena.Half-2 && math.Abs(p.Pos.Z) < g.Arena.Half-2 {
				way = move.Unit()
			} else {
				b.side = -b.side
			}
		}
		if (foe.Mode == Rush && near < 5) || near < 2.5 {
			in.Dash = !g.Arena.Void
			in.Jump = true
		}
		if p.Wild >= 1 && near < 12 && len(g.Foes) > 4 {
			in.Feral = p.Hearts < 4
			in.Zoom = !in.Feral || g.Perks[PerkFeral] == 0
		}
		for _, w := range []Gun{Yarn, Tennis, Rifle, Spray} {
			if near < 5 && p.Rank[Spray] > 0 && p.Ammo[Spray] >= 1 {
				in.Swap = int(Spray) + 1
				break
			}
			if p.Rank[w] > 0 && p.Ammo[w] >= 1 && !(w == Yarn && near < 5) && w != Spray {
				in.Swap = int(w) + 1
				break
			}
		}
	}
	for _, s := range g.Shots {
		if s.Ring && math.Abs(p.Pos.Sub(s.Pos).Flat().Len()-s.R) < 2.5 {
			in.Jump = true
		}
	}
	b.wobble += (math.Sin(b.t*3.1)*b.Shaky - b.wobble) * Tick * 5
	turn := b.Slow * Tick
	b.yaw += vec.Clamp(vec.Turn(b.yaw, vec.Yaw(aim)+b.wobble), -turn, turn)
	b.pitch += vec.Clamp(math.Asin(vec.Clamp(aim.Y, -1, 1))+b.wobble*0.5-b.pitch, -turn, turn)
	in.Yaw, in.Pitch = b.yaw, b.pitch
	in.Ahead, in.Side = way.Dot(vec.Dir(b.yaw, 0)), way.Dot(vec.Dir(b.yaw+math.Pi/2, 0))
	return in
}
