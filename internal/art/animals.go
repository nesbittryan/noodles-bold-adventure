package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

const ink = 0.022

// The coat Noodle is wearing, all year round.
const (
	noodleFur  Color = 0x34344f
	noodleDark Color = 0x24243a
	noodlePaw  Color = 0xfbf6f0
	noodleEye  Color = 0xf7d22c
	noodleEar  Color = 0xf08a9a
)

// paint puts a patch on the shape that it was cut from, just in front of it.
func (p Pen) paint(mesh Mesh, layer int, c Color) {
	p.Ink = 0
	p.Shape(mesh, 0, 0, -0.003*float64(layer), 1, 1, 1, c)
}

// Cat draws Noodle sitting up and looking at whoever is there. Glee makes it bounce.
func Cat(p Pen, t, glee float64) {
	p = p.Inked(ink*0.8).Of(Fur).At(0, math.Abs(math.Sin(t*6))*0.25*glee, 0)
	breath := math.Sin(t*2.2) * 0.01
	p.Shape(Chest, 0, 0, 0, 1+breath, 1+breath*0.5, 1+breath, noodleFur)
	p.paint(Bib, 1, noodlePaw)
	for _, s := range []float64{-1, 1} {
		p.Shape(Haunch, s*0.165, 0, 0.07, 1, 1, 1, noodleFur)
		p.Rod(v(s*0.1, 0.52, -0.13), v(s*0.105, 0.27, -0.2), 0.072, noodleFur)
		p.Rod(v(s*0.105, 0.29, -0.195), v(s*0.11, 0.05, -0.225), 0.056, noodleFur)
		p.Shape(Foot, s*0.112, 0.055, -0.27, 0.078, 0.055, 0.115, noodlePaw)
		p.Shape(Foot, s*0.235, 0.05, -0.1, 0.08, 0.05, 0.14, noodlePaw)
	}
	// the tail comes round the side and stands up, with a white tip
	at := func(a float64) V {
		return v(0.1+0.42*math.Sin(a*2.3)+math.Sin(t*2+a*3)*0.05*a, 0.08+a*a*0.72, 0.36-0.05*math.Sin(a*4))
	}
	const n = 5
	for i := range n {
		a, b := float64(i)/n, (float64(i)+1.12)/n
		if i == n-1 {
			p.Rod(at(a), at(1), 0.058, noodlePaw)
			p.Thorn(at(1).To(at(a), 0.05), at(a).To(at(1), 1.45), 0.058, noodlePaw)
		} else {
			p.Rod(at(a), at(b), 0.074-0.004*float64(i), noodleFur)
		}
	}
	noodleHead(p.At(0, 1.08+breath, -0.06).Roll(math.Sin(t*1.1)*0.05).Pitch(math.Sin(t*0.8)*0.04), t)
}

func noodleHead(p Pen, t float64) {
	bare := p
	bare.Ink = 0
	p.Shape(Head, 0, 0, 0, 1, 1, 1, noodleFur)
	p.Shine(0.12).paint(Blaze, 1, noodlePaw)
	for _, s := range []float64{-1, 1} {
		a, b := v(s*0.2, 0.17, -0.02), v(s*0.3, 0.62, 0.02)
		p.Thorn(a, b, 0.15, noodleFur)
		bare.Thorn(a.Add(v(0, 0.04, -0.075)), a.To(b, 0.8).Add(v(0, 0, -0.06)), 0.085, noodleEar)
	}
	if math.Mod(t+2, 4.3) > 0.13 { // or else it blinks
		p.Shine(0.45).paint(Iris, 1, noodleEye)
		p.paint(Slit, 2, 0x14121f)
		p.Of(Lit).paint(Glint, 3, 0xffffff)
	}
	// the nose, the mouth, and a smudge beside them
	bare.Shape(Foot, 0, -0.055, -0.385, 0.045, 0.026, 0.03, noodleEar)
	bare.Rod(v(0, -0.08, -0.383), v(0, -0.125, -0.362), 0.007, 0x5a3a40)
	for _, s := range []float64{-1, 1} {
		bare.Rod(v(0, -0.123, -0.364), v(s*0.055, -0.15, -0.342), 0.007, 0x5a3a40)
		for i := range 2 { // whiskers
			y := -0.1 - float64(i)*0.05
			bare.Rod(v(s*0.16, y, -0.29), v(s*0.56, y+0.07-float64(i)*0.09, -0.3), 0.0055, 0xe6dfe8)
		}
	}
	bare.Ball(0.085, -0.1, -0.352, 0.03, 0.024, 0.014, noodleFur)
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
	if f.Size() != 1 {
		p = p.Size(f.Size())
	}
	if f.Big && f.Mode != game.Under { // a ringleader
		h := f.H / f.Size()
		crown(p.At(0, h+0.12+0.04*math.Sin(t*3), 0), 0.24)
		p.Light(v(0, h*0.6, 0), 1.6, 0xffd84a, 0.3)
	}
	if f.Fury > 0 { // nothing hurts it now
		p = p.At(math.Sin(t*47)*0.07, 0, math.Cos(t*53)*0.07)
		p.Light(v(0, f.H*0.5, 0), f.R*2.4, 0xff4a2a, 0.55+0.25*math.Sin(t*25))
	}
	space := look == "moon" || look == "aquarium"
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
	case game.Sprinkler:
		sprinkler(p, f, t)
	case game.Queen:
		pigeon(p.Size(2.3), f, t)
	case game.Mothership:
		mothership(p, f, t)
	case game.Owl:
		owl(p, f, t)
	case game.Toaster:
		toaster(p, f, t)
	case game.SockMonster:
		sockMonster(p, f, t)
	case game.Collar:
		collar(p, f, t)
	case game.Octopus:
		octopus(p, f, t)
	case game.Nutcracker:
		nutcracker(p, f, t)
	case game.Sock:
		stray(p, f, t)
	default:
		critter(p, f, t)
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
	case game.Rest: // her beak is stuck
		flap, lean = -0.9+0.5*math.Sin(f.Age*21), -1.1
		up := p
		up.Ink = 0
		dizzy(up, 1.35, 0.45, 0.09, t)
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
	if f.Kind == game.Queen {
		crown(p.At(0, 0.52, -0.38).Pitch(-0.1), 0.13)
		p.Of(Cloth).At(0, 0.22, 0.2).Pitch(-0.25).Soft(0, 0, 0.1, 0.24, 0.04, 0.42, 0xc92f4a)
		p.Of(Cloth).Ring(0, 0.2, -0.32, 0.2, 0.6, 0xfff6ea)
	}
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
