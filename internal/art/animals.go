package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

const ink = 0.022

// Coat is what one of the three is wearing, all year round.
type Coat struct {
	Fur, Shade, Paw, Belly, Eye, Ear Color
}

var Coats = map[string]Coat{
	"noodle": {0x34344f, 0x232338, 0xfbf6f0, 0xfbf6f0, 0xf2cf2e, 0xf08a9a},
	"tagoh":  {0xfaf4ee, 0x9a98a4, 0xfcd3d6, 0xffffff, 0x1d1a2b, 0xf79aa8},
	"pup":    {0xf0dcbb, 0xd2b48c, 0xffffff, 0xfffaf2, 0x1d1a2b, 0xf9c9cb},
}

// Cat draws one of the three sitting up and looking at whoever is there. Glee makes it bounce.
func Cat(p Pen, id string, t, glee float64) {
	k := Coats[id]
	p = p.Inked(ink).Of(Fur)
	hop := math.Abs(math.Sin(t*6)) * 0.25 * glee
	p = p.At(0, hop, 0)
	breath := math.Sin(t*2.2) * 0.012
	// body
	p.Soft(0, 0.42, 0.08, 0.36+breath, 0.44, 0.36, k.Fur)
	p.Ball(0, 0.22, 0.14, 0.44, 0.27, 0.42, k.Fur)
	q := p
	q.Ink = 0
	q.Ball(0, 0.5, -0.17, 0.2, 0.3, 0.14, k.Belly)
	for _, s := range []float64{-1, 1} {
		p.Rod(v(s*0.15, 0.42, -0.2), v(s*0.17, 0.08, -0.32), 0.095, k.Fur)
		p.Ball(s*0.17, 0.075, -0.37, 0.115, 0.08, 0.15, k.Paw)
		p.Ball(s*0.36, 0.08, -0.13, 0.13, 0.085, 0.2, k.Paw)
	}
	// tail
	tip := k.Fur
	if id == "tagoh" {
		tip = k.Shade
	}
	for i := range 9 {
		a := float64(i) / 8
		x := 0.32 + 0.34*math.Sin(a*2.4)
		p.Ball(x+math.Sin(t*2+a*3)*0.05*a, 0.1+a*a*0.6, 0.34+0.1*math.Sin(a*5), 0.085, 0.1, 0.085, k.Fur.Mix(tip, vec.Ease(0.45, 0.7, a)))
	}
	head(p.At(0, 1.02+breath, -0.05).Roll(math.Sin(t*1.1)*0.05).Pitch(math.Sin(t*0.8)*0.04), id, k, t)
}

func head(p Pen, id string, k Coat, t float64) {
	bare := p
	bare.Ink = 0
	round := 0.4
	if id == "tagoh" {
		round = 0.45
	}
	p.Ball(0, 0, 0, round+0.03, round*0.86, round*0.9, k.Fur)
	for _, s := range []float64{-1, 1} {
		switch id {
		case "pup": // big ears that stick out
			a, b := v(s*0.3, 0.1, 0.02), v(s*0.68, 0.36, 0.05)
			p.Thorn(a, b, 0.17, k.Fur)
			bare.Thorn(a.Add(v(s*0.05, 0.02, -0.09)), a.To(b, 0.8).Add(v(0, 0, -0.07)), 0.1, k.Ear)
		default:
			a, b := v(s*0.24, 0.2, 0), v(s*0.35, 0.62, 0.02)
			p.Thorn(a, b, 0.17, k.Fur)
			bare.Thorn(a.Add(v(0, 0.02, -0.08)), a.To(b, 0.78).Add(v(0, 0, -0.06)), 0.105, k.Ear)
		}
	}
	face := -round * 0.9
	switch id {
	case "noodle": // a white blaze down to the chin, and a smudge beside the nose
		bare.Ball(0, -0.17, face+0.1, 0.22, 0.14, 0.13, k.Belly)
		bare.Thorn(v(0, -0.1, face+0.035), v(0, 0.24, face+0.09), 0.1, k.Belly)
		bare.Ball(0.085, -0.13, face-0.018, 0.035, 0.028, 0.02, k.Fur)
	case "tagoh": // a grey cap with stripes
		bare.Ball(0, 0.085, 0.045, round+0.005, round*0.85, round*0.9, k.Shade)
		for i := -2; i <= 2; i++ {
			x := float64(i) * 0.085
			bare.Ball(x, 0.215-math.Abs(x)*0.2, face+0.12+math.Abs(x)*0.25, 0.016, 0.09, 0.03, k.Shade)
		}
		for _, s := range []float64{-1, 1} {
			bare.Ball(s*0.26, -0.13, face+0.115, 0.07, 0.04, 0.03, 0xfbb9bd)
		}
		bare.Ball(0, -0.13, face+0.075, 0.15, 0.1, 0.1, k.Belly)
	case "pup": // hair, and a serious nose
		for i := range 15 {
			a, r := float64(i)*2.4, 0.05+0.02*float64(i)
			x, z := math.Cos(a)*r*0.8, math.Sin(a)*r*0.7
			p.Thorn(v(x, 0.24, z), v(x*1.5, 0.5+0.12*hash(i), z*1.4-0.06), 0.085, 0x2c2c33)
		}
		bare.Ball(0, 0.2, 0.05, 0.36, 0.2, 0.32, 0x3a3a42)
		bare.Ball(0, -0.14, face+0.02, 0.17, 0.12, 0.14, k.Belly)
	}
	nose, nx := k.Ear, 0.04
	if id == "pup" {
		nose, nx = 0x4a3030, 0.06
	}
	nz := face - 0.03
	if id == "pup" {
		nz = face - 0.11
	}
	bare.Ball(0, -0.09, nz, nx, 0.03, 0.03, nose)
	bare.Ball(0, -0.175, nz+0.035, 0.035, 0.018, 0.02, 0x5a3a40)
	open := 1.0
	if math.Mod(t+hash(int(k.Fur%97))*4, 4.3) < 0.13 {
		open = 0.12
	}
	for _, s := range []float64{-1, 1} { // eyes
		e := bare.At(s*0.185, 0.045, face+0.055).Yaw(s * 0.32)
		if id == "noodle" {
			e.Ball(0, 0, 0, 0.105, 0.105*open, 0.045, k.Eye)
			e.Ball(-s*0.008, 0, -0.03, 0.045, 0.082*open, 0.026, 0x14121f)
		} else {
			e.Ball(0, 0, 0, 0.085, 0.09*open, 0.045, k.Eye)
		}
		if open > 0.5 {
			e.Of(Lit).Ball(-s*0.03+0.01, 0.038, -0.045, 0.024, 0.024, 0.014, 0xffffff)
		}
		for i := range 2 { // whiskers
			y := -0.1 - float64(i)*0.05
			bare.Rod(v(s*0.2, y, face+0.1), v(s*0.58, y+0.05-float64(i)*0.08, face+0.02), 0.006, 0xe6dfe8)
		}
	}
}

// Foe draws one of them.
func Foe(p Pen, f *game.Foe, look string, t float64) {
	p = p.At(f.Pos.X, f.Pos.Y, f.Pos.Z).Yaw(f.Yaw).Inked(ink * 1.2).Of(Fur)
	if f.Hurt > 0 {
		p.Flash = float32(f.Hurt / 0.12)
	}
	if f.Age < 0 {
		return
	}
	space := look == "moon"
	switch f.Kind {
	case game.Squirrel:
		squirrel(p, f, 0xa8713c, 0xd09a5e, 0x6b4526, false, t)
		if space {
			bubble(p, 0, 1.02, -0.1, 0.56)
		}
	case game.Thief:
		squirrel(p.Size(2.35), f, 0xc4562a, 0xee8347, 0x7a2f16, true, t)
	case game.Pigeon:
		pigeon(p, f, t)
		if space {
			bubble(p, 0, 0.78, -0.42, 0.34)
		}
	case game.Hedgehog:
		hedgehog(p, f, t)
		if space && f.Mode != game.Rush {
			bubble(p, 0, 0.5, -0.55, 0.42)
		}
	case game.Vacuum:
		vacuum(p, f, t)
	}
}

func bubble(p Pen, x, y, z, r float64) {
	p.Of(Metal).Ring(x, y-r*0.72, z, r*0.72, r*0.5, 0xe8ecf5)
	p.Light(v(x, y, z), r*1.25, 0x6fb8e8, 0.28)
	p.Of(Lit).Ball(x+r*0.42, y+r*0.5, z-r*0.62, r*0.1, r*0.16, r*0.05, 0xffffff)
}

func squirrel(p Pen, f *game.Foe, fur, light, dark Color, mask bool, t float64) {
	bare := p
	bare.Ink = 0
	run := math.Min(1, f.Vel.Flat().Len()/3)
	leg := math.Sin(f.Step*3.2) * run
	if mask {
		leg = math.Sin(f.Step*1.6) * run
	}
	crouch := 0.0
	if f.Mode == game.Aim {
		crouch = 0.1
	}
	if f.Mode == game.Rest { // seeing stars
		p, bare = p.Roll(math.Sin(t*5)*0.12), bare.Roll(math.Sin(t*5)*0.12)
		for i := range 4 {
			a := t*4 + float64(i)*math.Pi/2
			star(bare.At(math.Cos(a)*0.55, 1.65, math.Sin(a)*0.55).Yaw(a), 0.09)
		}
	}
	p, bare = p.At(0, -crouch*0.6+math.Abs(leg)*0.05, 0), bare.At(0, -crouch*0.6+math.Abs(leg)*0.05, 0)
	// the tail comes up behind and curls over at the top
	for i := range 9 {
		a := float64(i) / 8
		s := math.Sin(t*3+a*2.5) * 0.06 * a
		r := 0.13 + 0.2*math.Sin(math.Min(1, a*1.15+0.1)*math.Pi*0.85)
		p.Ball(s, 0.22+a*1.12, 0.36+0.3*math.Sin(a*math.Pi*0.9)+a*a*0.08, r*0.8, r, r*0.85, fur.Mix(light, a*0.6))
	}
	for _, s := range []float64{-1, 1} { // feet
		p.Soft(s*0.2, 0.07+math.Max(0, s*leg)*0.14, -0.08-s*leg*0.22, 0.12, 0.08, 0.22, dark)
		p.Ball(s*0.2, 0.26, 0.04, 0.17, 0.2, 0.2, fur)
	}
	p.Soft(0, 0.48, 0, 0.29, 0.38, 0.26, fur)
	bare.Ball(0, 0.46, -0.14, 0.21, 0.31, 0.16, 0xf7e2bd)
	h, hb := p.At(0, 1.02, -0.08), bare.At(0, 1.02, -0.08)
	h.Ball(0, 0, 0, 0.35, 0.3, 0.33, fur)
	hb.Ball(0, 0.1, 0.02, 0.27, 0.22, 0.28, fur.Mix(light, 0.6))
	h.Ball(0, -0.1, -0.24, 0.17, 0.12, 0.13, 0xf7e2bd) // muzzle
	hb.Ball(0, -0.05, -0.37, 0.045, 0.035, 0.03, 0x3a2420)
	hb.Box(0, -0.2, -0.33, 0.04, 0.045, 0.015, 0xffffff)
	for _, s := range []float64{-1, 1} {
		h.Thorn(v(s*0.19, 0.2, 0.02), v(s*0.27, 0.52, 0.04), 0.1, fur)
		hb.Thorn(v(s*0.19, 0.2, -0.04), v(s*0.255, 0.43, 0), 0.06, light)
		if !mask {
			hb.Ball(s*0.19, 0.03, -0.27, 0.075, 0.095, 0.05, 0x14121f)
			hb.Of(Lit).Ball(s*0.17+0.02, 0.07, -0.315, 0.025, 0.028, 0.015, 0xffffff)
			hb.At(s*0.18, 0.145, -0.285).Roll(s*0.35).Box(0, 0, 0, 0.075, 0.016, 0.02, dark) // cross
		}
	}
	if mask {
		h.Soft(0, 0.045, -0.055, 0.365, 0.105, 0.31, 0x24243a)
		h.Thorn(v(0.3, 0.03, 0.16), v(0.56, -0.12+math.Sin(t*7)*0.05, 0.36), 0.07, 0x24243a)
		h.Thorn(v(0.3, 0.03, 0.16), v(0.62, 0.1+math.Sin(t*6)*0.05, 0.34), 0.07, 0x24243a)
		hot := Color(0xffffff)
		if f.Part > 0 {
			hot = 0xffd84a
		}
		if f.Part > 1 {
			hot = 0xff6a4a
		}
		for _, s := range []float64{-1, 1} {
			e := hb.At(s*0.16, 0.05, -0.345).Yaw(s * 0.25).Roll(-s * 0.25)
			e.Of(Lit).Ball(0, 0, 0, 0.085, 0.055, 0.03, hot)
			e.Ball(-s*0.02, 0, -0.022, 0.028, 0.034, 0.02, 0x14121f)
		}
	}
	// arms, with something to throw
	up := 0.0
	if f.Mode == game.Aim {
		up = 1
	} else if f.Threw > 0 {
		up = -0.6
	}
	for _, s := range []float64{-1, 1} {
		hand := v(s*0.16, 0.5, -0.34)
		if s > 0 {
			hand = hand.Add(v(up*0.22, math.Max(0, up)*0.75, -0.1+up*0.24))
		}
		p.Rod(v(s*0.27, 0.68, -0.05), hand, 0.07, fur)
		p.Ball(hand.X, hand.Y, hand.Z, 0.085, 0.085, 0.085, light)
		if s > 0 && f.Threw <= 0 {
			Acorn(p.At(hand.X, hand.Y+0.1, hand.Z-0.05), 0.13)
		}
	}
}

func star(p Pen, r float64) {
	p = p.Of(Lit)
	p.Ink = 0
	for i := range 3 {
		p.Roll(float64(i)*math.Pi/3).Ball(0, 0, 0, r, r*0.3, r*0.25, 0xffe26a)
	}
}

func Acorn(p Pen, r float64) {
	p.Ball(0, 0, 0, r*0.85, r, r*0.85, 0xd99a4a)
	p.Ball(0, r*0.55, 0, r*1.05, r*0.6, r*1.05, 0x6f4526)
	p.Rod(v(0, r, 0), v(0, r*1.6, 0), r*0.16, 0x6f4526)
}

func pigeon(p Pen, f *game.Foe, t float64) {
	flap := math.Sin(f.Age * 17)
	lean := -0.1
	switch f.Mode {
	case game.Aim:
		flap, lean = math.Sin(f.Age*34), 0.35
	case game.Rush:
		flap, lean = -0.2+0.1*math.Sin(f.Age*30), -0.35
	}
	p = p.At(0, 0.5, 0).Pitch(lean).At(0, flap*-0.05, 0)
	bare := p
	bare.Ink = 0
	p.Ball(0, 0, 0.02, 0.31, 0.29, 0.44, 0x8b93b8)
	bare.Ball(0, -0.08, -0.08, 0.25, 0.23, 0.35, 0xb4bbdb)
	p.Soft(0, 0.03, 0.58, 0.2, 0.04, 0.26, 0x565e85)
	p.Ball(0, 0.17, -0.3, 0.19, 0.22, 0.18, 0x5fb89a)
	bare.Ball(0, 0.1, -0.32, 0.2, 0.09, 0.19, 0xa978c9)
	p.Ball(0, 0.37, -0.4, 0.19, 0.18, 0.19, 0x5a6aa8)
	p.Thorn(v(0, 0.34, -0.55), v(0, 0.3, -0.8), 0.07, 0xf5b04a)
	bare.Ball(0, 0.38, -0.58, 0.06, 0.035, 0.05, 0xe8e8f2)
	hot := f.Mode == game.Aim && math.Mod(t, 0.14) < 0.07
	for _, s := range []float64{-1, 1} {
		c := Color(0xf07a2b)
		if hot {
			c = 0xffffff
		}
		e := bare.At(s*0.135, 0.42, -0.5).Yaw(s * 0.7)
		e.Of(Lit).Ball(0, 0, 0, 0.058, 0.058, 0.03, c)
		e.Ball(0, 0, -0.02, 0.026, 0.03, 0.02, 0x14121f)
		e.At(0, 0.05, -0.01).Roll(-s*0.4).Box(0, 0, 0, 0.065, 0.014, 0.025, 0x35406f)
		w := p.At(s*0.24, 0.1, -0.05).Roll(s * flap * 0.9)
		w.Soft(s*0.27, 0, 0, 0.3, 0.035, 0.24, 0x9aa2c7)
		o := w.At(s*0.52, 0, 0).Roll(s * flap * 0.5)
		o.Soft(s*0.2, 0, 0.06, 0.28, 0.028, 0.2, 0xc4cbe6)
		o.Soft(s*0.42, 0, 0.12, 0.14, 0.025, 0.15, 0x4d5478)
		p.Rod(v(s*0.1, -0.22, 0.08), v(s*0.1, -0.36, 0.14), 0.025, 0xe0705d)
	}
}

func hedgehog(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	spike := func(p Pen, front bool) {
		for i := range 46 {
			a, y := float64(i)*2.399, 1-2*(float64(i)+0.5)/46
			r := math.Sqrt(1 - y*y)
			d := v(math.Cos(a)*r, y, math.Sin(a)*r)
			if front && (d.Z < -0.55 || d.Y < -0.35) {
				continue
			}
			c := Color(0x5a4336)
			if i%3 == 0 {
				c = 0xf0d9ae
			}
			p.Thorn(d.Mul(0.4), d.Mul(0.72).Add(v(0, 0, 0.07)), 0.085, c)
		}
	}
	if f.Mode == game.Rush || f.Mode == game.Aim { // curled up
		roll := 0.0
		if f.Mode == game.Rush {
			roll = -f.Step * 1.7
		} else {
			p = p.At(math.Sin(t*50)*0.03, 0, 0)
		}
		q := p.At(0, 0.62, 0).Pitch(roll)
		q.Ball(0, 0, 0, 0.52, 0.52, 0.52, 0x6e5342)
		spike(q, false)
		return
	}
	leg := math.Sin(f.Step * 4)
	b := p.At(0, 0.5+math.Abs(leg)*0.03, 0.05).Roll(leg * 0.05)
	b.Ball(0, 0, 0, 0.5, 0.45, 0.55, 0x6e5342)
	spike(b.At(0, 0.02, 0.05), true)
	p.Ball(0, 0.4, -0.45, 0.31, 0.28, 0.28, 0xf0d9ae)
	p.Thorn(v(0, 0.36, -0.62), v(0, 0.42, -0.98), 0.14, 0xf0d9ae)
	bare.Ball(0, 0.42, -0.97, 0.065, 0.06, 0.06, 0x14121f)
	for _, s := range []float64{-1, 1} {
		bare.Ball(s*0.15, 0.5, -0.67, 0.05, 0.065, 0.04, 0x14121f)
		bare.Of(Lit).Ball(s*0.14, 0.525, -0.705, 0.018, 0.02, 0.012, 0xffffff)
		p.Ball(s*0.26, 0.62, -0.42, 0.085, 0.09, 0.05, 0xd9b98a)
		p.Soft(s*0.24, 0.07, -0.25-s*leg*0.12, 0.11, 0.07, 0.15, 0xd9b98a)
		p.Soft(s*0.26, 0.07, 0.3+s*leg*0.12, 0.11, 0.07, 0.15, 0xd9b98a)
	}
	if f.Mode == game.Rest {
		for i := range 3 {
			a := t*4 + float64(i)*2.1
			star(bare.At(math.Cos(a)*0.4, 1.15, math.Sin(a)*0.4-0.2).Yaw(a), 0.09)
		}
	}
}

func vacuum(p Pen, f *game.Foe, t float64) {
	p = p.Of(Metal).At(0, 0.02+math.Sin(t*40)*0.006, 0)
	bare := p
	bare.Ink = 0
	p.Can(0, 0.3, 0, 0.92, 0.2, 0x3a3f52)
	p.Can(0, 0.52, 0, 0.86, 0.05, 0xe8ebf4)
	bare.Can(0, 0.575, 0, 0.6, 0.012, 0xc4cadb)
	p.Can(0, 0.62, 0.22, 0.26, 0.06, 0x3a3f52)
	p.Soft(0, 0.28, -0.5, 0.8, 0.15, 0.5, 0x545b75) // the bumper
	cross := Color(0xff4d3d)
	for _, s := range []float64{-1, 1} { // two lights that look like eyes
		e := bare.At(s*0.3, 0.62, -0.42).Yaw(s * 0.2).Roll(-s * 0.3)
		e.Of(Lit).Shine(1).Soft(0, 0, 0, 0.17, 0.06, 0.06, cross)
		w := p.At(s*0.72, 0.06, -0.62).Yaw(t * 9 * s) // brushes
		for i := range 3 {
			a := float64(i) * 2.09
			w.Rod(v(0, 0, 0), v(math.Cos(a)*0.38, 0, math.Sin(a)*0.38), 0.03, 0xf0c23c)
		}
	}
	p.Light(v(0, 0.62, -0.55), 0.7, cross, 0.35)
	p.Of(Lit).Shine(0.6).Ball(0, 0.7, 0.22, 0.09, 0.05, 0.09, Color(0x59e08a).Mix(0xff4d3d, 1-f.HP/f.Full))
	if f.Threw > 0 { // pulling
		for i := range 5 {
			k := math.Mod(t*1.6+float64(i)/5, 1)
			d := 4.5 * (1 - k)
			a := float64(i)*1.9 + t*3
			bare.Of(Lit).Ball(math.Cos(a)*d*0.18, 0.4+math.Sin(a)*d*0.12, -0.9-d, 0.025, 0.025, 0.28, 0xd6e6ff)
		}
	}
}
