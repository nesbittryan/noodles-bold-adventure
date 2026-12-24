package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// crossness is the colour of the eyes, which changes as a boss gets crosser.
func crossness(f *game.Foe) Color { return [3]Color{0xffffff, 0xffd84a, 0xff6a4a}[f.Part] }

// dizzy lets stars go round above somebody.
func dizzy(p Pen, high, wide, r, t float64) {
	for i := range 4 {
		a := t*4 + float64(i)*math.Pi/2
		star(p.At(math.Cos(a)*wide, high, math.Sin(a)*wide).Yaw(a), r)
	}
}

func crown(p Pen, r float64) {
	p = p.Of(Metal)
	p.Can(0, r*0.3, 0, r, r*0.3, 0xf7c23e)
	bare := p.Of(Lit)
	bare.Ink = 0
	for i := range 6 {
		s, c := math.Sincos(float64(i) * math.Pi / 3)
		p.Thorn(v(s*r*0.85, r*0.5, c*r*0.85), v(s*r*1.05, r*1.35, c*r*1.05), r*0.28, 0xf7c23e)
		bare.Ball(s*r*1.0, r*0.3, c*r*1.0, r*0.14, r*0.14, r*0.14, []Color{0xe8483f, 0x5fc4e8}[i%2])
	}
}

// eyes are two angry ones, so far apart.
func eyes(p Pen, apart, r float64, c Color) {
	p.Ink = 0
	for _, s := range []float64{-1, 1} {
		e := p.At(s*apart, 0, 0)
		e.Of(Lit).Ball(0, 0, 0, r, r, r*0.45, c)
		e.Of(Plain).Ball(-s*r*0.12, -r*0.05, -r*0.36, r*0.4, r*0.45, r*0.25, 0x14121f)
		e.Of(Plain).At(0, r*0.75, -r*0.2).Roll(s*0.4).Box(0, 0, 0, r*1.15, r*0.22, r*0.35, 0x1b1a2e)
	}
}

func sprinkler(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	for i := range 11 { // the soil that it pushed up
		s, c := math.Sincos(float64(i) * 0.571)
		q := 0.35 + 0.15*math.Sin(float64(i)*5)
		if f.Mode == game.Under {
			q += 0.12 * math.Sin(t*30+float64(i)*2)
		}
		p.Of(Soil).Ball(s*1.1, 0.02, c*1.1, q, q*0.8, q, 0x6b4a34)
	}
	if f.Mode == game.Under {
		p.Of(Soil).Ball(0, 0, 0, 1, 0.45+0.1*math.Sin(t*40), 1, 0x7a5640)
		bare.Of(Lit).Ring(0, 0.08, 0, 1.7+0.2*math.Sin(t*12), 0.12, 0xff6a3a)
		return
	}
	if f.Mode == game.Rest {
		dizzy(bare, 3.5, 0.8, 0.18, t)
		p = p.Roll(math.Sin(t*6) * 0.1)
	}
	if f.Mode == game.Aim {
		p = p.At(math.Sin(t*60)*0.04, 0, 0)
	}
	green := Color(0x3fa35a)
	p.Of(Metal).Can(0, 0.12, 0, 0.95, 0.14, 0x2f6f48)
	p.Of(Metal).Can(0, 0.95, 0, 0.62, 0.8, green)
	p.Of(Metal).Can(0, 1.72, 0, 0.72, 0.1, 0xf7c23e)
	p.Of(Metal).Can(0, 0.34, 0, 0.7, 0.08, 0xf7c23e)
	p.Of(Cloth).Rod(v(0.3, 0.3, 0.5), v(0.8, 0.12, 1.5), 0.16, 0x2f8f6a) // the hose
	p.Of(Cloth).Rod(v(0.8, 0.12, 1.5), v(0.1, 0, 2.2), 0.16, 0x2f8f6a)
	eyes(p.At(0, 1.32, -0.58), 0.27, 0.19, crossness(f))
	p.At(0, 0.86, -0.6).Of(Plain).Soft(0, 0, 0, 0.32, 0.12, 0.06, 0x1b1a2e)
	for i := range 4 {
		bare.Box(-0.21+float64(i)*0.14, 0.92, -0.66, 0.05, 0.05, 0.02, 0xffffff)
	}
	// the head turns by itself, with an arm for every jet
	h := p.Yaw(-f.Yaw + f.Spin)
	if f.Mode == game.Walk {
		h = p.Yaw(t * 1.5)
	}
	h.Of(Metal).Can(0, 2.0, 0, 0.36, 0.2, green.Mix(0xffffff, 0.25))
	for i := range 2 + f.Part {
		a := h.Yaw(float64(i) / float64(2+f.Part) * 2 * math.Pi).Of(Metal)
		a.Rod(v(0, 2.05, -0.2), v(0, 2.1, -0.85), 0.13, 0xf7c23e)
		a.Rod(v(0, 2.1, -0.85), v(0, 1.6, -1.05), 0.12, 0xf7c23e)
	}
	crown(p.At(0, 2.2, 0), 0.4)
}

// jets are what the sprinkler sweeps round with.
func jets(p Pen, g *game.Game, f *game.Foe, t float64) {
	for i, j := range g.Jets(f) {
		way := j[1].Sub(j[0])
		side := way.Unit().Cross(v(0, 1, 0))
		q := p.Of(Lit)
		q.Rod(j[0], j[1], 0.13, 0x9fe0ff)
		q.Rod(j[0], j[1], 0.07, 0xffffff)
		for k := range 16 {
			at := math.Mod(t*2.4+float64(k)/16, 1)
			o := j[0].Add(way.Mul(at)).Add(side.Mul(0.2 * math.Sin(float64(k*7+i)))).Up(0.18 * math.Cos(float64(k*5)))
			q.Ball(o.X, o.Y, o.Z, 0.08, 0.08, 0.08, 0xd6f4ff)
		}
		for k := range 3 {
			o := j[1].Up(0.1 + 0.25*float64(k))
			p.Light(o, 0.7, 0x9fe0ff, 0.35)
		}
	}
}

func mothership(p Pen, f *game.Foe, t float64) {
	p = p.Of(Metal).At(0, 0.1*math.Sin(t*2), 0)
	bare := p
	bare.Ink = 0
	switch f.Mode {
	case game.Rest: // choking
		dizzy(bare, 2.6, 1.2, 0.2, t)
		p = p.Roll(math.Sin(t*13) * 0.12).Pitch(math.Sin(t*9) * 0.08)
	case game.Aim:
		p = p.At(math.Sin(t*50)*0.05, 0, 0)
	case game.Rush:
		p = p.Pitch(0.16)
	}
	bare = p
	bare.Ink = 0
	p.Can(0, 0.55, 0, 2.0, 0.24, 0x3a3f52)
	p.Can(0, 0.86, 0, 1.75, 0.1, 0xe8ebf4)
	p.Can(0, 0.24, 0, 1.4, 0.14, 0x545b75)
	bare.Of(Lit).Can(0, 0.1, 0, 1.1, 0.02, 0x6fe0ff)
	p.Soft(0, 0.5, -1.25, 1.35, 0.3, 0.85, 0x545b75)
	bare.Soft(0, 0.42, -2.06, 1.1, 0.17, 0.08, 0x14121f) // its mouth
	for i := range 8 {
		bare.Box(-0.94+float64(i)*0.27, 0.56, -2.12, 0.07, 0.07, 0.03, 0xffffff)
	}
	p.Of(Glass).Ball(0, 1.0, 0.25, 0.85, 0.65, 0.85, 0x7fb8d8)
	for i := range 12 {
		s, c := math.Sincos(float64(i) * math.Pi / 6)
		on := Color(0x5a2030)
		if (int(t*8)+i)%4 == 0 {
			on = 0xff5a6a
		}
		bare.Of(Lit).Ball(s*2.0, 0.55, c*2.0, 0.11, 0.11, 0.11, on)
	}
	eyes(p.At(0, 1.08, -1.05).Pitch(0.2), 0.55, 0.3, [3]Color{0xff8a7a, 0xffb04a, 0xff4d3d}[f.Part])
	for _, s := range []float64{-1, 1} { // aerials
		p.Rod(v(s*0.4, 1.5, 0.5), v(s*0.8, 2.15, 0.7), 0.04, 0xc4cadb)
		bare.Of(Lit).Ball(s*0.8, 2.15, 0.7, 0.1, 0.1, 0.1, 0x6fe0ff)
	}
	p.Light(v(0, 0, 0), 2.6, 0x6fe0ff, 0.3)
	if f.Mode == game.Rush {
		for i := range 22 {
			k := math.Mod(t*1.5+float64(i)/22, 1)
			d := 11 * (1 - k)
			a := float64(i)*1.9 + t*3
			bare.Of(Lit).Ball(math.Cos(a)*(0.4+d*0.2), 0.45+math.Sin(a)*(0.1+d*0.14), -2.1-d, 0.04, 0.04, 0.5, 0xd6e6ff)
		}
	}
}

func owl(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	flap, lean := math.Sin(f.Age*7)*0.8, 0.0
	switch f.Mode {
	case game.Rush:
		flap, lean = -0.15, -0.8
	case game.Rest:
		flap = -1.1
		dizzy(bare, 3.1, 0.9, 0.18, t)
		p = p.Roll(math.Sin(t*5) * 0.1)
	}
	p = p.At(0, 1.2, 0).Pitch(lean).At(0, -1.2, 0)
	bare = p
	bare.Ink = 0
	brown, light, dark := Color(0x7a5a3e), Color(0xe8d4a8), Color(0x4a3424)
	p.Ball(0, 1.05, 0.05, 0.95, 1.1, 0.85, brown)
	bare.Ball(0, 0.95, -0.3, 0.7, 0.85, 0.65, light)
	for i := range 12 { // the pattern on its chest
		x, y := float64(i%4)*0.3-0.45, 0.55+float64(i/4)*0.32
		bare.Thorn(v(x, y+0.12, -0.9+math.Abs(x)*0.3), v(x, y-0.1, -0.93+math.Abs(x)*0.3), 0.06, dark)
	}
	h := p.At(0, 2.1, -0.08)
	h.Ball(0, 0, 0, 0.82, 0.68, 0.72, brown)
	hb := h
	hb.Ink = 0
	for _, s := range []float64{-1, 1} {
		hb.Ball(s*0.33, 0.02, -0.42, 0.42, 0.44, 0.3, light)
		e := hb.At(s*0.33, 0.06, -0.68).Yaw(s * 0.2)
		c := [3]Color{0xffd84a, 0xffa83a, 0xff5a3a}[f.Part]
		if f.Mode == game.Rest {
			for _, k := range []float64{-1, 1} {
				e.Roll(k*math.Pi/4).Box(0, 0, -0.05, 0.22, 0.05, 0.03, 0x14121f)
			}
		} else {
			e.Of(Lit).Ball(0, 0, 0, 0.26, 0.26, 0.1, c)
			e.Ball(0, 0, -0.08, 0.12, 0.15, 0.05, 0x14121f)
			e.Light(v(0, 0, -0.1), 0.75, c, 0.45)
		}
		h.Thorn(v(s*0.42, 0.35, 0), v(s*0.75, 0.95, 0.1), 0.2, dark)                     // ears
		hb.At(s*0.36, 0.36, -0.68).Roll(s*0.45).Soft(0, 0, 0, 0.36, 0.08, 0.1, 0xf0ece4) // his eyebrows are white by now
		w := p.At(s*0.75, 1.4, 0.05).Roll(s * flap)                                      // wings
		w.Soft(s*0.65, 0, 0.05, 0.75, 0.08, 0.6, brown)
		o := w.At(s*1.3, 0, 0.05).Roll(s * flap * 0.5)
		o.Soft(s*0.45, 0, 0.1, 0.6, 0.06, 0.5, dark)
		for k := range 3 {
			o.Soft(s*(0.95+0.08*float64(k)), 0, -0.15+float64(k)*0.28, 0.35, 0.04, 0.1, light)
		}
		for k := range 3 {
			p.Thorn(v(s*0.35, 0.15, -0.15), v(s*0.35+float64(k-1)*0.16, -0.05, -0.55), 0.08, 0xf0b04a)
		}
	}
	h.Thorn(v(0, -0.05, -0.65), v(0, -0.32, -0.95), 0.14, 0xf0b04a)
	hb.Thorn(v(0, -0.35, -0.6), v(0, -0.95, -0.75), 0.22, 0xf0ece4) // and so is his beard
	p.Soft(0, 0.5, 0.95, 0.45, 0.07, 0.5, dark)
}

// missile is anything that is thrown and is not an acorn.
func missile(p Pen, o *game.Shot) {
	q := p.At(o.Pos.X, o.Pos.Y, o.Pos.Z).Inked(ink)
	face := q.Yaw(vec.Yaw(o.Vel))
	switch o.What {
	case game.Water:
		q.Of(Lit).Ball(0, 0, 0, o.R, o.R*1.15, o.R, 0x8fdcff)
		p.Light(o.Pos, 0.8, 0x6fd0ff, 0.4)
	case game.Bird:
		flap := math.Sin(o.Age*26+o.Pos.X) * 0.6
		face.Of(Fur).Ball(0, 0, 0, 0.2, 0.19, 0.34, 0xa9a2d8)
		face.Of(Fur).Ball(0, 0.14, -0.28, 0.14, 0.14, 0.14, 0x6a5aa8)
		face.Thorn(v(0, 0.12, -0.38), v(0, 0.1, -0.58), 0.05, 0xf5b04a)
		for _, s := range []float64{-1, 1} {
			face.Of(Fur).At(s*0.15, 0.06, 0).Roll(s*flap).Soft(s*0.26, 0, 0.04, 0.27, 0.03, 0.17, 0xd4cff0)
			face.Of(Lit).Ball(s*0.11, 0.18, -0.36, 0.035, 0.035, 0.035, 0xff6a4a)
		}
		p.Light(o.Pos, 0.8, 0xff9ac0, 0.3)
	case game.Feather:
		face.Pitch(math.Asin(vec.Clamp(o.Vel.Unit().Y, -1, 1))).Roll(o.Age*7).Of(Cloth).Soft(0, 0, 0, 0.13, 0.025, 0.42, 0xf0e4c4)
		p.Light(o.Pos, 0.7, 0xffc46a, 0.4)
	case game.Fluff:
		w := q.Yaw(o.Age * 5).Pitch(o.Age * 7).Of(Wool)
		w.Ball(0, 0, 0, o.R, o.R, o.R, 0x8a8698)
		w.Ball(o.R*0.6, o.R*0.3, 0, o.R*0.6, o.R*0.6, o.R*0.6, 0xa9a4b8)
		w.Ball(-o.R*0.5, -o.R*0.3, o.R*0.3, o.R*0.65, o.R*0.65, o.R*0.65, 0x76728a)
		p.Light(o.Pos, 0.8, 0xd0c4ff, 0.3)
	case game.Toast:
		w := q.Yaw(o.Age * 5).Pitch(o.Age * 8).Of(Wood)
		w.Soft(0, 0, 0, 0.34, 0.34, 0.1, 0xb06a30)
		w.Ink = 0
		w.Soft(0, 0, 0, 0.26, 0.26, 0.115, 0xf0c080)
		p.Light(o.Pos, 1.1, 0xff7a2a, 0.55)
	case game.Flame:
		k := math.Min(1, (o.Life-o.Age)*2)
		b := q.Of(Lit)
		b.Ink = 0
		q.Of(Wood).Soft(0, 0.02, 0, 0.34, 0.07, 0.34, 0x3a2018)
		b.Ring(0, 0, 0, 1.0, 0.1, 0xff5a2a)
		for i := range 9 {
			s, c := math.Sincos(float64(i)*0.7 + o.Age*0.5)
			r := 0.75 * math.Sqrt(float64(i%3+1)/3)
			b.Thorn(v(s*r, 0, c*r), v(s*r*0.8, (0.55+0.25*math.Sin(o.Age*19+float64(i)*2))*k, c*r*0.8), 0.19, []Color{0xffd84a, 0xff7a2a}[i%2])
		}
		p.Light(o.Pos.Up(0.3), 1.6, 0xff7a2a, 0.5*k)
	case game.Stinker:
		sock(q.Yaw(o.Age*9).Pitch(o.Age*6), 0.6, sockColors[int(math.Abs(o.Vel.X)*3)%len(sockColors)])
		p.Light(o.Pos, 0.9, 0xb8f06a, 0.4)
	case game.Woof: // it can be heard, and seen
		b := face.Of(Lit).Pitch(math.Pi / 2)
		b.Ink = 0
		for i := range 3 {
			b.Ring(0, float64(i)*0.3, 0, o.R*(1.2-0.3*float64(i)), 0.3, []Color{0xffffff, 0xffe08a, 0xffb04a}[i])
		}
		p.Light(o.Pos, 1, 0xffd84a, 0.35)
	case game.Returned:
		q.Of(Wool).Ball(0, 0, 0, o.R, o.R, o.R, hairs[o.Gun])
		p.Light(o.Pos, 0.9, 0xff5a4a, 0.55)
	case game.Tentacle:
		tentacle(p, o)
	case game.Ink:
		q.Of(Glass).Ball(0, 0, 0, o.R, o.R*0.85, o.R, 0x2a1a4a)
		q.Of(Glass).Ball(0.1, 0.18, 0.05, o.R*0.6, o.R*0.5, o.R*0.6, 0x4a2f7a)
		p.Light(o.Pos, 0.9, 0x9a6aff, 0.5)
	case game.Nut:
		q.Yaw(o.Age*9).Pitch(o.Age*7).Of(Bark).Ball(0, 0, 0, o.R, o.R, o.R*1.15, 0xb07a48)
		p.Light(o.Pos, 0.9, 0xff8a3a, 0.5)
	case game.Ember:
		b := q.Of(Lit)
		b.Ink = 0
		b.Ball(0, 0, 0, o.R, o.R, o.R, 0xff7a2a)
		b.Ball(0, 0, 0, o.R*0.6, o.R*1.3, o.R*0.6, 0xffd84a)
		p.Light(o.Pos, 1.1, 0xff7a2a, 0.6)
	case game.Rubbish:
		tin(q.Yaw(o.Age*6).Pitch(o.Age*8), 0.24)
		p.Light(o.Pos, 0.8, 0xff8a3a, 0.35)
	case game.Bolt:
		way := o.Vel.Unit()
		p.Of(Lit).Inked(0).Rod(o.Pos.Sub(way.Mul(0.55)), o.Pos.Add(way.Mul(0.2)), 0.09, 0xff5a8a)
		p.Of(Lit).Inked(0).Rod(o.Pos.Sub(way.Mul(0.4)), o.Pos.Add(way.Mul(0.25)), 0.045, 0xffffff)
		p.Light(o.Pos, 0.9, 0xff5a8a, 0.55)
	case game.Pill:
		w := q.Yaw(o.Age * 9).Pitch(o.Age * 7)
		w.Ball(0, 0.1, 0, 0.13, 0.18, 0.13, 0xffffff)
		w.Ball(0, -0.1, 0, 0.13, 0.18, 0.13, 0xe8483f)
		p.Light(o.Pos, 0.7, 0xff6a6a, 0.4)
	case game.Spike:
		way := o.Vel.Unit()
		p.Inked(0.012).Thorn(o.Pos.Sub(way.Mul(0.35)), o.Pos.Add(way.Mul(0.35)), 0.09, 0xb0702a)
		p.Light(o.Pos, 0.7, 0xffd84a, 0.4)
	case game.Snowball:
		q.Of(Stone).Ball(0, 0, 0, o.R, o.R, o.R, 0xf4f8ff)
		p.Light(o.Pos, 0.9, 0x9fd8ff, 0.4)
	case game.Shell:
		q.Yaw(o.Age*12).Pitch(o.Age*9).Of(Bark).Soft(0, 0, 0, 0.17, 0.06, 0.13, 0x8a5a32)
		p.Light(o.Pos, 0.5, 0xff8a3a, 0.4)
	}
}
