package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

// The animals and things that live in only one world each. All of them look at -Z.

// face is two eyes that look cross, apart from the middle by so much.
func face(p Pen, y, z, apart, r float64) { eyes(p.At(0, y, z), apart, r, 0xffffff) }

// legs are little feet that run, so many on each side.
func legs(p Pen, n int, wide, long, r, step float64, c Color) {
	for i := range n {
		z := 0.0
		if n > 1 {
			z = (float64(i)/float64(n-1) - 0.5) * long
		}
		for _, s := range []float64{-1, 1} {
			k := math.Sin(step + float64(i)*2 + s*1.5)
			p.Rod(v(s*wide*0.5, 0.28, z), v(s*wide, 0.05+0.08*math.Max(0, k), z+0.12*k), r, c)
		}
	}
}

func critter(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	if f.Mode == game.Rest && f.Kind != game.Syringe {
		dizzy(bare, f.H/f.Size()+0.35, 0.4, 0.08, t)
		p = p.Roll(math.Sin(t*6) * 0.1)
	}
	if f.Mode == game.Aim {
		p = p.At(math.Sin(t*55)*0.025, 0, 0)
	}
	bare = p
	bare.Ink = 0
	step := f.Step * 5
	switch f.Kind {
	case game.Wasp:
		wasp(p, bare, f)
	case game.Mole:
		mole(p, bare, f, t)
	case game.Rat:
		rat(p, bare, f, step, t)
	case game.Raccoon:
		raccoon(p, bare, f, t)
	case game.SpaceMouse:
		spaceMouse(p, bare, f, t)
	case game.Toad:
		toad(p, bare, f, t)
	case game.Spider:
		spider(p, bare, f)
	case game.Beetle:
		beetle(p, bare, f, step)
	case game.Ant:
		p = p.Of(Metal)
		legs(p, 3, 0.34, 0.4, 0.03, step*1.6, 0x4a1c14)
		p.Ball(0, 0.3, 0.32, 0.19, 0.17, 0.25, 0x8a2f1c)
		p.Ball(0, 0.27, 0.02, 0.11, 0.1, 0.13, 0xa83a22)
		p.Ball(0, 0.32, -0.24, 0.17, 0.16, 0.16, 0x8a2f1c)
		face(p, 0.37, -0.37, 0.08, 0.055)
		for _, s := range []float64{-1, 1} {
			p.Rod(v(s*0.07, 0.45, -0.28), v(s*0.18, 0.62, -0.45), 0.018, 0x4a1c14)
		}
	case game.Chili:
		chili(p, bare, f, t)
	case game.Popcorn:
		popcorn(p, bare, f, t)
	case game.DustBunny:
		hop := vecClamp(f.Vel.Y*0.06, -0.3, 0.3)
		p = p.Of(Wool).Pitch(-hop)
		for i := range 9 { // it is mostly fluff
			s, c := math.Sincos(float64(i) * 0.7)
			r := 0.27 + 0.08*hash(i)
			p.Ball(s*0.32, 0.45+0.16*math.Sin(float64(i)*2.3), c*0.36+0.05, r, r, r, Color(0x9a94a8).Mix(0xc4bed0, hash(i+40)))
		}
		p.Ball(0, 0.62, -0.25, 0.32, 0.3, 0.3, 0xb4aec2)
		for _, s := range []float64{-1, 1} {
			p.Rod(v(s*0.13, 0.8, -0.2), v(s*(0.2+0.05*math.Sin(t*5)), 1.3, 0.02+hop), 0.09, 0xb4aec2)
			bare.Rod(v(s*0.13, 0.85, -0.27), v(s*0.19, 1.22, -0.08+hop), 0.045, 0xf0a8b8)
			p.Soft(s*0.24, 0.1, -0.2, 0.13, 0.09, 0.26, 0xc4bed0)
		}
		face(p, 0.68, -0.52, 0.13, 0.1)
		bare.Ball(0, 0.55, -0.56, 0.05, 0.035, 0.03, 0xf0a8b8)
	case game.Iron:
		iron(p, bare, f, t)
	case game.Flea:
		p = p.Of(Metal).Pitch(-0.05 * f.Vel.Y)
		p.Ball(0, 0.36, 0.06, 0.17, 0.26, 0.29, 0x5a2a1c)
		for i := range 3 {
			bare.Of(Metal).Ring(0, 0.36, 0.02+float64(i)*0.09, 0.2-0.02*float64(i), 0.25, 0x7a3c26)
		}
		p.Ball(0, 0.42, -0.2, 0.14, 0.14, 0.13, 0x7a3c26)
		face(p, 0.47, -0.31, 0.07, 0.055)
		for _, s := range []float64{-1, 1} { // the long legs at the back
			p.Rod(v(s*0.14, 0.3, 0.1), v(s*0.26, 0.55, 0.32), 0.04, 0x4a2014)
			p.Rod(v(s*0.26, 0.55, 0.32), v(s*0.26, 0.04-0.012*math.Max(0, f.Vel.Y), 0.24), 0.03, 0x4a2014)
			p.Rod(v(s*0.12, 0.3, -0.1), v(s*0.24, 0.05, -0.2), 0.025, 0x4a2014)
		}
	case game.PillBottle:
		wob := math.Sin(f.Step*4) * 0.12 * math.Min(1, f.Vel.Flat().Len()/3)
		p = p.Roll(wob)
		bare = bare.Roll(wob)
		legs(p, 1, 0.28, 0, 0.07, f.Step*4, 0xf4f4f8)
		p.Of(Glass).Can(0, 0.68, 0, 0.42, 0.45, 0xf08a2a)
		bare.Of(Plain).Can(0, 0.55, 0, 0.435, 0.17, 0xfffaf0)
		bare.Of(Plain).Box(0, 0.56, -0.43, 0.05, 0.12, 0.02, 0xe8483f)
		bare.Of(Plain).Box(0, 0.56, -0.43, 0.12, 0.05, 0.02, 0xe8483f)
		face(p, 0.92, -0.42, 0.16, 0.1)
		open := 0.0
		if f.Mode == game.Aim || f.Threw > 0 {
			open = 0.28
		}
		p.At(0, 1.2+open, open*0.6).Pitch(open*1.6).Can(0, 0, 0, 0.45, 0.11, 0xfffaf0)
	case game.Syringe:
		syringe(p, bare, f, t)
	case game.Piranha:
		piranha(p, bare, f, t)
	case game.Puffer:
		puffer(p, bare, f, t)
	case game.Jellyfish:
		jellyfish(p, bare, f, t)
	case game.Gingerbread:
		gingerbread(p, bare, f, t)
	case game.Snowman:
		snowman(p, bare, f, t)
	case game.Bauble:
		bauble(p, bare, f)
	}
}

func vecClamp(x, a, b float64) float64 { return math.Max(a, math.Min(b, x)) }

func wasp(p, bare Pen, f *game.Foe) {
	tilt := 0.35
	if f.Mode == game.Rush {
		tilt = -0.5
	} else if f.Mode == game.Aim {
		tilt = 0.8
	}
	p, bare = p.At(0, 0.4, 0).Pitch(tilt), bare.At(0, 0.4, 0).Pitch(tilt)
	for i := range 4 { // stripes, down to the sting
		k := float64(i)
		p.Ball(0, -0.05*k, 0.08+0.13*k, 0.22-0.035*k, 0.21-0.035*k, 0.12, []Color{0xffc832, 0x1f1a24}[i%2])
	}
	p.Thorn(v(0, -0.18, 0.5), v(0, -0.26, 0.82), 0.05, 0x1f1a24)
	p.Ball(0, 0.02, -0.1, 0.17, 0.16, 0.16, 0x1f1a24)
	p.Ball(0, 0.07, -0.31, 0.17, 0.16, 0.14, 0xffc832)
	face(p, 0.12, -0.42, 0.09, 0.075)
	flap := math.Sin(f.Age * 60)
	for _, s := range []float64{-1, 1} {
		p.Rod(v(s*0.06, 0.2, -0.36), v(s*0.16, 0.36, -0.52), 0.016, 0x1f1a24)
		for i := range 2 {
			bare.Of(Glass).At(s*0.1, 0.16, -0.05+0.12*float64(i)).Roll(s*(0.35+0.5*flap)).Soft(s*0.3, 0, 0.08, 0.28, 0.012, 0.11, 0xd8f0ff)
		}
	}
}

func mole(p, bare Pen, f *game.Foe, t float64) {
	soil := p.Of(Soil)
	if f.Mode == game.Under {
		shake, r := 0.05*math.Sin(t*30), 0.62
		if f.Plan == 1 {
			shake, r = 0.12*math.Sin(t*50), 0.9
			bare.Of(Lit).Ring(0, 0.08, 0, 1.7, 0.14, 0xff6a3a)
		}
		soil.Ball(0, 0, 0, r, 0.34+shake, r, 0x7a5640)
		for i := range 7 {
			s, c := math.Sincos(float64(i)*0.9 + math.Floor(f.Step*2))
			soil.Ball(s*r, 0.03, c*r, 0.2, 0.17+shake, 0.2, 0x6b4a34)
		}
		return
	}
	dark, pink := Color(0x4a4258), Color(0xf09aa8)
	p.Ball(0, 0.5, 0.05, 0.43, 0.5, 0.42, dark)
	p.Ball(0, 0.82, -0.12, 0.33, 0.29, 0.33, dark)
	p.Thorn(v(0, 0.78, -0.35), v(0, 0.8, -0.76), 0.16, dark.Mix(pink, 0.3))
	bare.Ball(0, 0.8, -0.74, 0.09, 0.08, 0.08, pink)
	for _, s := range []float64{-1, 1} {
		bare.Of(Glass).Ball(s*0.14, 0.93, -0.38, 0.11, 0.11, 0.05, 0x1b1a2e) // dark glasses
		up := 0.1 * math.Sin(t*8+s)
		q := p.At(s*0.46, 0.5+up, -0.28)
		q.Soft(0, 0, 0, 0.19, 0.2, 0.08, pink)
		for i := range 4 {
			q.Thorn(v((float64(i)-1.5)*0.09, 0.12, -0.03), v((float64(i)-1.5)*0.11, 0.36, -0.12), 0.04, 0xfff6e6)
		}
		p.Soft(s*0.22, 0.06, -0.2, 0.13, 0.07, 0.2, pink)
	}
	bare.Rod(v(-0.25, 0.94, -0.36), v(0.25, 0.94, -0.36), 0.02, 0x1b1a2e)
}

func rat(p, bare Pen, f *game.Foe, step, t float64) {
	c, pink := Color(0x6a6474), Color(0xf09aa8)
	if f.Mode == game.Rush {
		p = p.Pitch(0.25)
	}
	legs(p, 2, 0.24, 0.42, 0.045, step, pink)
	p.Ball(0, 0.34, 0.12, 0.25, 0.24, 0.42, c)
	p.Ball(0, 0.42, -0.28, 0.19, 0.18, 0.22, c)
	p.Thorn(v(0, 0.39, -0.4), v(0, 0.35, -0.66), 0.12, c)
	bare.Ball(0, 0.355, -0.65, 0.045, 0.04, 0.04, pink)
	bare.Box(0, 0.28, -0.52, 0.035, 0.05, 0.015, 0xffffff)
	face(p, 0.5, -0.42, 0.1, 0.065)
	for _, s := range []float64{-1, 1} {
		p.Ball(s*0.18, 0.6, -0.2, 0.12, 0.13, 0.04, c)
		bare.Ball(s*0.18, 0.6, -0.235, 0.08, 0.09, 0.03, pink)
	}
	last := v(0, 0.3, 0.5)
	for i := 1; i <= 4; i++ {
		k := float64(i)
		q := v(0.1*math.Sin(t*9+k*1.3), 0.3+0.05*k, 0.5+0.17*k)
		p.Rod(last, q, 0.045-0.007*k, pink)
		last = q
	}
}

func raccoon(p, bare Pen, f *game.Foe, t float64) {
	c, light, dark := Color(0x7c7a8c), Color(0xd8d4dc), Color(0x24223a)
	leg := math.Sin(f.Step*3) * math.Min(1, f.Vel.Flat().Len()/3)
	for i := range 6 { // a tail with rings
		k := float64(i) / 5
		r := 0.2 - 0.05*k
		p.Ball(0.1*math.Sin(t*3+k*2), 0.3+0.75*k, 0.42+0.32*math.Sin(k*2.4), r, r*0.95, r, []Color{c, dark}[i%2])
	}
	for _, s := range []float64{-1, 1} {
		p.Soft(s*0.22, 0.08+math.Max(0, s*leg)*0.12, -0.08-s*leg*0.2, 0.14, 0.09, 0.23, dark)
	}
	p.Ball(0, 0.52, 0.02, 0.42, 0.44, 0.37, c)
	bare.Ball(0, 0.48, -0.17, 0.29, 0.34, 0.22, light)
	h, hb := p.At(0, 1.12, -0.08), bare.At(0, 1.12, -0.08)
	h.Ball(0, 0, 0, 0.4, 0.31, 0.32, c)
	hb.Soft(0, 0.02, -0.07, 0.39, 0.11, 0.27, dark) // the mask
	hb.Ball(0, 0.17, -0.12, 0.22, 0.09, 0.2, light)
	h.Ball(0, -0.11, -0.28, 0.16, 0.11, 0.15, light)
	hb.Ball(0, -0.06, -0.43, 0.05, 0.04, 0.035, 0x14121f)
	face(h, 0.03, -0.34, 0.16, 0.085)
	for _, s := range []float64{-1, 1} {
		h.Ball(s*0.27, 0.28, 0, 0.12, 0.13, 0.06, c)
		hb.Ball(s*0.27, 0.28, -0.05, 0.07, 0.08, 0.03, light)
	}
	up := 0.0
	if f.Mode == game.Aim {
		up = 0.75
	}
	for _, s := range []float64{-1, 1} { // it holds a tin over its head
		hand := v(s*0.2, 0.62+up, -0.42+up*0.45)
		p.Rod(v(s*0.34, 0.78, -0.02), hand, 0.085, c)
		p.Ball(hand.X, hand.Y, hand.Z, 0.09, 0.09, 0.09, dark)
	}
	if f.Threw <= 0 {
		tin(p.At(0, 0.68+up, -0.45+up*0.45), 0.2)
	}
}

// tin is a can that somebody has thrown away.
func tin(p Pen, r float64) {
	p.Of(Metal).Can(0, 0, 0, r*0.8, r, 0xc4ccd8)
	p.Ink = 0
	p.Of(Plain).Can(0, 0, 0, r*0.83, r*0.55, 0xe8483f)
	p.Of(Metal).At(0, r*1.25, r*0.5).Pitch(0.9).Can(0, 0, 0, r*0.75, r*0.08, 0xe8ebf4)
}

func spaceMouse(p, bare Pen, f *game.Foe, t float64) {
	white, blue, pink := Color(0xe8ebf4), Color(0x3f7fd8), Color(0xf0a8b8)
	leg := math.Sin(f.Step*3.5) * math.Min(1, f.Vel.Flat().Len()/3)
	for _, s := range []float64{-1, 1} {
		p.Soft(s*0.16, 0.09+math.Max(0, s*leg)*0.12, -0.04-s*leg*0.18, 0.12, 0.1, 0.18, blue)
	}
	p.Of(Cloth).Soft(0, 0.42, 0, 0.29, 0.29, 0.23, white)
	p.Of(Metal).Soft(0, 0.48, 0.27, 0.2, 0.23, 0.1, 0x8d96b0) // air for the way home
	bare.Of(Lit).Box(0, 0.45, -0.235, 0.11, 0.055, 0.02, 0x6fe0ff)
	h, hb := p.At(0, 0.9, -0.03), bare.At(0, 0.9, -0.03)
	h.Ball(0, 0, 0, 0.23, 0.2, 0.22, 0x9a94a8)
	h.Thorn(v(0, -0.04, -0.13), v(0, -0.06, -0.33), 0.1, 0xb4aec2)
	hb.Ball(0, -0.06, -0.32, 0.035, 0.03, 0.03, pink)
	face(h, 0.05, -0.17, 0.09, 0.065)
	for _, s := range []float64{-1, 1} {
		h.Ball(s*0.19, 0.19, 0.02, 0.12, 0.13, 0.04, 0x9a94a8)
		hb.Ball(s*0.19, 0.19, -0.02, 0.08, 0.09, 0.03, pink)
	}
	h.Of(Metal).Ring(0, -0.2, 0, 0.27, 0.5, 0x8d96b0)
	h.Light(v(0, 0.02, 0), 0.52, 0x6fb8e8, 0.25)
	hot := Color(0x6fe0ff)
	if f.Mode == game.Aim {
		hot = Color(0xff5a8a).Mix(0xffffff, 0.5+0.5*math.Sin(t*30))
	}
	p.Of(Cloth).Rod(v(0.26, 0.55, 0), v(0.2, 0.5, -0.3), 0.08, white) // a ray gun
	p.Of(Metal).Rod(v(0.18, 0.55, -0.24), v(0.18, 0.55, -0.62), 0.055, 0xe8483f)
	p.Of(Metal).Ring(0.18, 0.55, -0.5, 0.09, 0.4, 0xf7c23e)
	bare.Of(Lit).Ball(0.18, 0.55, -0.65, 0.07, 0.07, 0.07, hot)
	p.Of(Cloth).Rod(v(-0.26, 0.55, 0), v(0.08, 0.5, -0.3), 0.08, white)
}

func toad(p, bare Pen, f *game.Foe, t float64) {
	c, light := Color(0x7a8fc8), Color(0xc8d4f4)
	flat, long := 1.0, 0.0
	switch f.Mode {
	case game.Aim:
		flat = 0.75
	case game.Leap:
		long = 1
	}
	p.Ball(0, 0.45*flat, 0.08, 0.6, 0.42*flat, 0.6, c)
	bare.Ball(0, 0.3*flat, -0.12, 0.5, 0.29*flat, 0.46, light)
	bare.Soft(0, 0.42*flat, -0.5, 0.36, 0.025, 0.05, 0x24304a)
	for i := range 7 { // craters, more or less
		s, k := math.Sincos(float64(i)*0.9 + 0.4)
		bare.Ball(s*0.36, 0.72*flat+0.05*k, 0.1+k*0.33, 0.1, 0.06, 0.1, 0x5a6ca8)
	}
	for _, s := range []float64{-1, 1} {
		p.Ball(s*0.27, 0.8*flat, -0.27, 0.17, 0.17, 0.16, c)
		face(p.At(s*0.27, 0, 0), 0.84*flat, -0.4, 0, 0.11)
		p.Ball(s*0.52, 0.24, 0.3, 0.22, 0.22+0.1*long, 0.34, c)
		p.Rod(v(s*0.55, 0.2, 0.4), v(s*0.6, 0.06-0.1*long, 0.2+0.75*long), 0.1, c)
		p.Soft(s*0.6, 0.05-0.1*long, 0.05+0.85*long, 0.18, 0.05, 0.24, light)
		p.Rod(v(s*0.38, 0.35*flat, -0.32), v(s*0.44, 0.06, -0.5-0.1*long), 0.08, c)
	}
	k := 0.16 + 0.05*math.Sin(t*7)
	p.Of(Glass).Ball(0, 0.2, -0.46, k*1.6, k, k, light)
}

func spider(p, bare Pen, f *game.Foe) {
	c := Color(0x4a3a5c)
	y, lift := 0.42, 0.0
	switch f.Mode {
	case game.Aim:
		y = 0.24
	case game.Rush:
		lift = 0.35
	}
	p.Ball(0, y+0.08, 0.32, 0.33, 0.3, 0.36, c)
	bare.Ball(0, y+0.28, 0.36, 0.12, 0.13, 0.18, 0xff8a3a) // a mark on its back
	p.Ball(0, y, -0.08, 0.22, 0.19, 0.22, c)
	face(p, y+0.1, -0.26, 0.1, 0.08)
	for _, s := range []float64{-1, 1} {
		bare.Of(Lit).Ball(s*0.05, y+0.19, -0.22, 0.03, 0.03, 0.02, 0xffe26a)
		bare.Of(Lit).Ball(s*0.17, y+0.16, -0.19, 0.025, 0.025, 0.02, 0xffe26a)
		p.Thorn(v(s*0.06, y-0.08, -0.26), v(s*0.05, y-0.2, -0.3), 0.035, 0xfff6e6)
		for i := range 4 {
			a := (float64(i)-1.5)*0.55 + 0.15*math.Sin(f.Step*7+float64(i)*2+s)
			sn, cs := math.Sincos(a)
			knee := v(s*cs*0.52, y+0.3+lift*0.4, sn*0.6)
			p.Rod(v(s*0.12, y, sn*0.15-0.05), knee, 0.045, c)
			p.Rod(knee, v(s*cs*0.95, 0.02+lift, sn*1.0+lift*0.6), 0.032, 0x6a5a80)
		}
	}
}

func beetle(p, bare Pen, f *game.Foe, step float64) {
	c := Color(0x2f6a5a)
	legs(p, 3, 0.62, 0.8, 0.06, step, 0x1f2a30)
	m := p.Of(Metal)
	m.Ball(0, 0.52, 0.22, 0.58, 0.42, 0.68, c)
	bare.Of(Metal).Box(0, 0.93, 0.22, 0.02, 0.03, 0.55, 0x14302a)
	m.Ball(0, 0.5, -0.38, 0.46, 0.33, 0.3, 0x3f8a72)
	m.Ball(0, 0.46, -0.66, 0.29, 0.22, 0.2, 0x1f3a3a)
	face(p, 0.6, -0.8, 0.17, 0.09)
	for _, s := range []float64{-1, 1} { // horns like a stag
		a, b, e := v(s*0.16, 0.5, -0.78), v(s*0.46, 0.72, -1.1), v(s*0.2, 0.92, -1.45)
		m.Rod(a, b, 0.09, 0x7a3a24)
		m.Thorn(b, e, 0.09, 0x7a3a24)
		m.Thorn(b, v(s*0.3, 0.6, -1.4), 0.06, 0x7a3a24)
	}
	if f.Mode != game.Rest { // where shots bounce off
		p.Light(v(0, 0.6, -1), 0.8, 0x8fffd8, 0.16)
	}
}

func chili(p, bare Pen, f *game.Foe, t float64) {
	leg := math.Sin(f.Step*4) * math.Min(1, f.Vel.Flat().Len()/3)
	hot := Color(0xe03a2a)
	if f.Mode == game.Aim {
		hot = hot.Mix(0xffb03a, 0.5+0.5*math.Sin(t*30))
	}
	for _, s := range []float64{-1, 1} {
		p.Rod(v(s*0.12, 0.35, 0), v(s*0.15, 0.06, -s*leg*0.22), 0.05, 0x3f8a3a)
		p.Soft(s*0.15, 0.05, -0.06-s*leg*0.22, 0.09, 0.05, 0.15, 0x3f8a3a)
	}
	sh := p.Of(Metal)
	sh.Ball(0, 0.92, 0, 0.32, 0.3, 0.3, hot)
	sh.Ball(0, 0.65, 0.03, 0.27, 0.28, 0.25, hot)
	sh.Ball(0, 0.42, 0.12, 0.19, 0.2, 0.18, hot)
	sh.Thorn(v(0, 0.36, 0.16), v(0.05, 0.28, 0.62), 0.14, hot)
	p.Can(0, 1.18, 0, 0.2, 0.06, 0x4fa348)
	p.Rod(v(0, 1.2, 0), v(0.08, 1.45, 0.06), 0.05, 0x3f8a3a)
	face(p, 0.98, -0.28, 0.13, 0.1)
	open := 0.05
	if f.Mode == game.Aim || f.Threw > 0 {
		open = 0.12
	}
	bare.Ball(0, 0.74, -0.24, 0.13, open, 0.06, 0x3a1010)
	bare.Of(Lit).Ball(0, 0.73, -0.27, 0.08, open*0.6, 0.04, 0xffb03a)
	for i := range 3 { // steam from its ears
		k := math.Mod(t*1.5+float64(i)/3, 1)
		for _, s := range []float64{-1, 1} {
			bare.Of(Wool).Ball(s*(0.32+0.25*k), 1+0.35*k, 0, 0.07*(1-k)+0.02, 0.07*(1-k)+0.02, 0.07*(1-k)+0.02, 0xffffff)
		}
	}
}

func popcorn(p, bare Pen, f *game.Foe, t float64) {
	k, c := 1.0, Color(0xffc832)
	if f.Mode == game.Aim {
		k = 1.15 + 0.12*math.Sin(t*45)
		c = c.Mix(0xff5a2a, 0.5+0.5*math.Sin(t*25))
		bare.Of(Lit).Ring(0, 0.1, 0, game.PopWide, 0.12, 0xff6a3a)
		p.Light(v(0, 0.5, 0), 1.2, 0xff7a2a, 0.5)
	}
	leg := math.Sin(f.Step*5) * 0.18
	for _, s := range []float64{-1, 1} {
		p.Soft(s*0.15, 0.06, -0.05-s*leg, 0.1, 0.06, 0.16, 0xb06a2a)
	}
	q := p.At(0, 0.14, 0).Size(k)
	q.Of(Metal).Ball(0, 0.32, 0, 0.35, 0.36, 0.32, c)
	q.Of(Metal).Thorn(v(0, 0.55, 0), v(0, 0.88, 0.03), 0.22, c.Mix(0xfff0c0, 0.5))
	for i := range 4 { // it has begun to burst
		s, z := math.Sincos(float64(i)*1.4 + 0.7)
		q.Of(Wool).Ball(s*0.24, 0.6+0.05*float64(i%2), z*0.2+0.06, 0.15, 0.14, 0.15, 0xfffaf0)
	}
	face(q, 0.4, -0.3, 0.13, 0.1)
}

func iron(p, bare Pen, f *game.Foe, t float64) {
	hot := 0.15
	if f.Mode == game.Aim || f.Mode == game.Rush {
		hot = 0.8 + 0.2*math.Sin(t*20)
	}
	plate := Color(0xc4ccd8).Mix(0xff5a2a, hot)
	m := p.Of(Metal)
	m.Box(0, 0.13, 0.22, 0.52, 0.08, 0.52, plate)
	m.Thorn(v(0, 0.13, -0.25), v(0, 0.13, -1.05), 0.36, plate)
	m.Soft(0, 0.42, 0.22, 0.47, 0.24, 0.48, 0x3f7fd8)
	m.Ball(0, 0.38, -0.3, 0.38, 0.23, 0.42, 0x3f7fd8)
	for _, z := range []float64{-0.2, 0.55} {
		p.Rod(v(0, 0.6, z), v(0, 0.98, z), 0.08, 0x24304a)
	}
	p.Rod(v(0, 1.0, -0.32), v(0, 1.0, 0.68), 0.1, 0x24304a)
	bare.Of(Lit).Ball(0, 0.68, 0.18, 0.1, 0.06, 0.1, 0xff5a4d)
	face(p, 0.5, -0.6, 0.17, 0.11)
	p.Light(v(0, 0.12, -0.2), 1.1, 0xff6a2a, 0.45*hot)
	p.Rod(v(0.2, 0.6, 0.68), v(0.35+0.1*math.Sin(t*4), 0.4, 1.15), 0.035, 0x24304a) // the cord
	p.Box(0.36+0.1*math.Sin(t*4), 0.38, 1.22, 0.08, 0.06, 0.08, 0x24304a)
	for i := range 4 {
		k := math.Mod(t*1.3+float64(i)/4, 1)
		bare.Of(Wool).Ball(math.Sin(float64(i)*2)*0.45, 0.2+0.8*k, 0.3+0.3*k, 0.13*(1-k)+0.01, 0.13*(1-k)+0.01, 0.13*(1-k)+0.01, 0xffffff)
	}
}

func syringe(p, bare Pen, f *game.Foe, t float64) {
	tilt, back := -0.15, 0.0
	switch f.Mode {
	case game.Aim:
		tilt, back = math.Asin(vecClamp(f.Way.Y, -1, 1)), 0.18
		bare.Of(Lit).Rod(v(0, 0.4, -0.9), v(0, 0.4+14*f.Way.Y, -14), 0.012, 0xff5a6a) // where it will go
	case game.Rush:
		tilt = math.Asin(vecClamp(f.Way.Y, -1, 1))
	case game.Rest:
		tilt = -0.5 + 0.1*math.Sin(t*25)
	}
	p, bare = p.At(0, 0.4, 0).Pitch(tilt), bare.At(0, 0.4, 0).Pitch(tilt)
	p.Of(Glass).Rod(v(0, 0, 0.4), v(0, 0, -0.42), 0.2, 0xd8f0ff)
	bare.Of(Lit).Rod(v(0, 0, 0.1+back), v(0, 0, -0.4), 0.215, 0x6fe88a)
	for i := range 4 {
		bare.Box(0, 0.2, 0.25-float64(i)*0.15, 0.09, 0.02, 0.012, 0x1b1a2e)
	}
	p.Of(Metal).Rod(v(0, 0, -0.42), v(0, 0, -0.52), 0.1, 0x8d96b0)
	p.Of(Metal).Thorn(v(0, 0, -0.5), v(0, 0, -1.05), 0.035, 0xe8ebf4)
	p.Rod(v(0, 0, 0.4), v(0, 0, 0.44), 0.29, 0xf4f4f8)
	p.Rod(v(0, 0, 0.44), v(0, 0, 0.68+back), 0.06, 0xf4f4f8)
	p.Rod(v(0, 0, 0.68+back), v(0, 0, 0.73+back), 0.2, 0xf4f4f8)
	for _, s := range []float64{-1, 1} {
		eyes(p.At(s*0.19, 0.07, -0.26).Yaw(-s*1.1), 0, 0.09, 0xffffff)
		if f.Mode != game.Rest {
			bare.Of(Glass).At(s*0.18, 0.1, 0.1).Roll(s*(0.4+0.5*math.Sin(t*38))).Soft(s*0.25, 0, 0, 0.24, 0.015, 0.12, 0xffffff)
		}
	}
}

func piranha(p, bare Pen, f *game.Foe, t float64) {
	wag := math.Sin(t*14+f.Age) * 0.3
	p, bare = p.At(0, 0.36, 0).Yaw(wag*0.3), bare.At(0, 0.36, 0).Yaw(wag*0.3)
	jaw := 0.06 + 0.05*math.Sin(t*9)
	if f.Mode == game.Aim || f.Mode == game.Rush {
		jaw = 0.2
	}
	p.Ball(0, 0.04, 0.05, 0.19, 0.3, 0.4, 0x3f8a9a)
	bare.Ball(0, -0.07, 0, 0.17, 0.2, 0.33, 0xff6a4a)
	p.Soft(0, 0.02, -0.33, 0.16, 0.1, 0.15, 0x3f8a9a)
	q := p.At(0, -0.1, -0.22).Pitch(-jaw * 2.5)
	q.Soft(0, -0.02, -0.14, 0.15, 0.06, 0.2, 0xff6a4a)
	for i := range 5 {
		x := (float64(i) - 2) * 0.06
		bare.Thorn(v(x, -0.06, -0.45), v(x, -0.17, -0.46), 0.03, 0xffffff)
		q.Thorn(v(x, 0.02, -0.3), v(x, 0.13, -0.31), 0.028, 0xffffff)
	}
	for _, s := range []float64{-1, 1} {
		eyes(p.At(s*0.15, 0.13, -0.27).Yaw(-s*0.8), 0, 0.085, 0xffe26a)
		p.At(s*0.17, -0.05, 0.02).Roll(s*(-0.5+0.3*math.Sin(t*10))).Soft(s*0.12, 0, 0.05, 0.13, 0.02, 0.09, 0x2f6a7a)
	}
	p.Thorn(v(0, 0.24, 0.1), v(0, 0.55, 0.3), 0.12, 0x2f6a7a)
	tail := p.At(0, 0.04, 0.4).Yaw(wag)
	tail.Thorn(v(0, 0, 0.25), v(0, 0, -0.05), 0.13, 0x3f8a9a)
	tail.Soft(0, 0.13, 0.27, 0.025, 0.15, 0.1, 0x2f6a7a)
	tail.Soft(0, -0.13, 0.27, 0.025, 0.15, 0.1, 0x2f6a7a)
}

func puffer(p, bare Pen, f *game.Foe, t float64) {
	k := 0.8 + 0.03*math.Sin(t*3)
	switch f.Mode {
	case game.Aim:
		k = 1.25 + 0.05*math.Sin(t*40)
	case game.Rest:
		k = 0.62
	}
	q, qb := p.At(0, 0.55, 0).Size(k), bare.At(0, 0.55, 0).Size(k)
	q.Ball(0, 0, 0, 0.55, 0.52, 0.55, 0xf7c23e)
	qb.Ball(0, -0.12, -0.05, 0.5, 0.42, 0.51, 0xfff6e0)
	for i := range 30 {
		a, y := float64(i)*2.399, 1-2*(float64(i)+0.5)/30
		r := math.Sqrt(1 - y*y)
		d := v(math.Cos(a)*r, y, math.Sin(a)*r)
		if d.Z < -0.6 {
			continue
		}
		long := 0.2
		if f.Mode == game.Aim {
			long = 0.36
		} else if f.Mode == game.Rest {
			long = 0.06
		}
		q.Thorn(d.Mul(0.5), d.Mul(0.52+long), 0.05, 0xb0702a)
	}
	face(q, 0.14, -0.48, 0.23, 0.14)
	q.At(0, -0.12, -0.55).Pitch(math.Pi/2).Ring(0, 0, 0, 0.08, 1.1, 0xf08a6a)
	for _, s := range []float64{-1, 1} {
		q.At(s*0.52, 0, 0).Roll(s*0.6*math.Sin(t*13)).Soft(s*0.15, 0, 0.03, 0.16, 0.025, 0.13, 0xf08a2a)
	}
	q.At(0, 0, 0.5).Yaw(0.4*math.Sin(t*9)).Soft(0, 0, 0.17, 0.025, 0.2, 0.17, 0xf08a2a)
}

func jellyfish(p, bare Pen, f *game.Foe, t float64) {
	pulse := math.Sin(t * 3.2)
	c, glow := Color(0xc88af0), 0.3
	if f.Mode == game.Aim {
		c, glow = c.Mix(0xffffff, 0.5+0.5*math.Sin(t*32)), 0.9
		bare.Of(Lit).Ring(0, 0.1, 0, game.ZapWide, 0.1, 0xffe26a)
		bare.Of(Lit).Ring(0, 0.1, 0, game.ZapWide*(1-vecClamp(f.For/0.85, 0, 1)), 0.2, 0xffffff)
	}
	p.Of(Glass).Ball(0, 0.95, 0, 0.55-0.05*pulse, 0.4+0.05*pulse, 0.55-0.05*pulse, c)
	bare.Of(Lit).Ball(0, 0.9, 0, 0.24, 0.2, 0.24, Color(0xff9ae0).Mix(0xffffff, glow*0.4))
	p.Of(Glass).Ring(0, 0.78, 0, 0.52-0.05*pulse, 0.5, 0xe8b8ff)
	face(p, 0.95, -0.49, 0.19, 0.12)
	for i := range 8 {
		s, k := math.Sincos(float64(i) * math.Pi / 4)
		last := v(s*0.38, 0.75, k*0.38)
		for j := 1; j <= 4; j++ {
			d := float64(j)
			q := v(s*(0.38-0.03*d)+0.07*math.Sin(t*3+d+float64(i)), 0.75-0.2*d, k*(0.38-0.03*d)+0.07*math.Cos(t*2.6+d+float64(i)))
			bare.Of(Lit).Rod(last, q, 0.04-0.006*d, c.Mix(0xffffff, 0.3))
			last = q
		}
	}
	p.Light(v(0, 0.8, 0), 1.3, c, glow*0.6)
}

func gingerbread(p, bare Pen, f *game.Foe, t float64) {
	c, icing := Color(0xb0702f), Color(0xfffaf0)
	run := math.Sin(f.Step*4) * math.Min(1, f.Vel.Flat().Len()/3)
	p, bare = p.Of(Stone).Roll(run*0.12).At(0, math.Abs(run)*0.07, 0), bare.Roll(run*0.12).At(0, math.Abs(run)*0.07, 0)
	for _, s := range []float64{-1, 1} {
		p.Rod(v(s*0.12, 0.45, 0), v(s*0.17, 0.12, -s*run*0.25), 0.12, c)
		p.Rod(v(s*0.2, 0.68, 0), v(s*0.46, 0.68+0.2*math.Sin(t*9+s), s*run*0.2-0.05), 0.1, c)
		bare.Rod(v(s*0.09, 0.2, -0.12-s*run*0.2), v(s*0.27, 0.2, -0.12-s*run*0.2), 0.025, icing)
	}
	p.Soft(0, 0.58, 0, 0.25, 0.25, 0.11, c)
	p.Ball(0, 1.0, 0, 0.29, 0.28, 0.13, c)
	for i := range 2 {
		bare.Ball(0, 0.5+0.17*float64(i), -0.13, 0.045, 0.045, 0.03, []Color{0xe8483f, 0x3fa35a}[i])
	}
	face(p, 1.05, -0.13, 0.11, 0.075)
	for i := range 5 { // it smiles
		a := (float64(i) - 2) * 0.35
		bare.Ball(math.Sin(a)*0.15, 0.97-math.Cos(a)*0.1, -0.14, 0.024, 0.024, 0.02, icing)
	}
}

func snowman(p, bare Pen, f *game.Foe, t float64) {
	white := Color(0xf4f8ff)
	p, bare = p.Of(Stone).Roll(0.05*math.Sin(f.Step*3)), bare.Roll(0.05*math.Sin(f.Step*3))
	p.Ball(0, 0.4, 0, 0.55, 0.45, 0.55, white)
	p.Ball(0, 0.98, 0, 0.4, 0.36, 0.4, white)
	p.Ball(0, 1.45, 0, 0.29, 0.27, 0.29, white)
	p.Of(Cloth).Ring(0, 1.22, 0, 0.3, 0.8, 0xe8483f)
	p.Of(Cloth).Soft(0.2, 1.05, -0.33, 0.07, 0.2, 0.04, 0xe8483f)
	for i := range 3 {
		bare.Ball(0, 0.8+float64(i)*0.14, -0.4, 0.04, 0.04, 0.03, 0x1b1a2e)
	}
	face(p, 1.52, -0.25, 0.11, 0.08)
	p.Of(Plain).Thorn(v(0, 1.43, -0.25), v(0, 1.4, -0.62), 0.06, 0xf08a2a)
	p.Of(Cloth).Can(0, 1.68, 0, 0.35, 0.03, 0x24223a)
	p.Of(Cloth).Can(0, 1.86, 0, 0.22, 0.17, 0x24223a)
	bare.Of(Cloth).Can(0, 1.75, 0, 0.23, 0.05, 0xe8483f)
	up := 0.0
	if f.Mode == game.Aim {
		up = 0.55
	} else if f.Threw > 0 {
		up = -0.2
	}
	for _, s := range []float64{-1, 1} {
		k := math.Max(0, s) * up
		hand := v(s*0.72, 1.1+k+0.05*math.Sin(t*4), -0.25+k*0.3)
		p.Of(Bark).Rod(v(s*0.33, 1.02, 0), hand, 0.035, 0x6b4a34)
		p.Of(Bark).Rod(hand, hand.Add(v(s*0.1, 0.13, -0.02)), 0.022, 0x6b4a34)
		p.Of(Bark).Rod(hand, hand.Add(v(s*0.15, 0.02, -0.04)), 0.022, 0x6b4a34)
		if s > 0 && f.Mode != game.Rush {
			p.Ball(hand.X, hand.Y+0.18, hand.Z, 0.18, 0.18, 0.18, white)
		}
	}
}

var baubles = []Color{0xe8483f, 0x3f9fd8, 0xf7c23e, 0x5fae57, 0xb06ad0}

func bauble(p, bare Pen, f *game.Foe) {
	c := baubles[int(f.Full*7)%len(baubles)]
	q, qb := p.At(0, 0.62, 0), bare.At(0, 0.62, 0)
	if f.Mode == game.Rush {
		q, qb = q.Pitch(-f.Step*1.6), qb.Pitch(-f.Step*1.6)
	} else {
		q, qb = q.Roll(0.1*math.Sin(f.Step*2)), qb.Roll(0.1*math.Sin(f.Step*2))
	}
	q.Of(Metal).Ball(0, 0, 0, 0.6, 0.6, 0.6, c)
	qb.Of(Metal).Ring(0, 0, 0, 0.6, 0.16, 0xffffff)
	for i := range 8 {
		s, k := math.Sincos(float64(i) * math.Pi / 4)
		qb.Of(Lit).Ball(s*0.52, 0.24, k*0.52, 0.055, 0.055, 0.055, 0xffe26a)
		qb.Of(Lit).Ball(s*0.52, -0.24, k*0.52, 0.055, 0.055, 0.055, 0xffe26a)
	}
	q.Of(Metal).Can(0, 0.62, 0, 0.16, 0.08, 0xf7c23e)
	q.Of(Metal).At(0, 0.8, 0).Pitch(math.Pi/2).Ring(0, 0, 0, 0.1, 0.4, 0xf7c23e)
	if f.Mode != game.Rush {
		face(q, 0.08, -0.52, 0.2, 0.13)
	}
}

// blow is what comes down where the ring on the floor is: another thing in every world.
func blow(p Pen, o *game.Shot, look string) {
	if o.Age < 0 || !o.Sits {
		return
	}
	at := p.At(o.Pos.X, o.Pos.Y, o.Pos.Z)
	at.Ink = 0
	k := math.Min(1, o.Age/game.BlowWait)
	after := math.Max(0, o.Age-game.BlowWait) / 0.4
	if after == 0 {
		at.Of(Lit).Ring(0, 0.07, 0, o.R, 0.2, Color(0xffd84a).Mix(0xff3a3a, k))
		at.Of(Lit).Ring(0, 0.06, 0, o.R*k, 0.45, Color(0xff9a3a).Mix(0xff3a3a, k))
	}
	switch look {
	case "garden", "aquarium", "moon": // a column of water, bubbles or light
		c, d := Color(0x6fd0ff), Color(0xe8faff)
		if look == "moon" {
			c, d = 0xb8a0ff, 0xffffff
		}
		if after == 0 {
			at.Light(v(0, 0.3, 0), 1.6*k, c, 0.4*k)
			return
		}
		z := 1 - after
		for i := range 9 {
			s, q := math.Sincos(float64(i)*2.4 + o.Age*9)
			h := 5.5 * float64(i+1) / 9
			r := (0.9 - 0.05*float64(i)) * math.Sqrt(z)
			at.Of(Lit).Ball(s*0.35, h*math.Min(1, after*6), q*0.35, r, 0.6, r, c.Mix(d, float64(i%3)/2))
		}
		at.Light(v(0, 2, 0), 3*z, c, 0.8*z)
		return
	}
	fall := math.Max(0, 1-k) // it falls faster and faster
	high := 16 * fall * (2 - fall) * 0.75
	if k < 0.35 || after > 0.5 {
		return
	}
	q := p.Inked(ink).At(o.Pos.X, o.Pos.Y+high, o.Pos.Z)
	switch look {
	case "roofs":
		q.At(0, 0.75, 0).Pitch(o.Age).Ball(0, 0, 0, 0.62, 0.8, 0.62, 0xfff0d8)
	case "oak":
		Acorn(q.At(0, 0.8, 0), 0.8)
	case "kitchen":
		q.Of(Metal).Rod(v(0, 1.3, 0), v(0, 4, 0), 0.13, 0xdfe4ee)
		q.Of(Metal).Box(0, 1.25, 0, 0.5, 0.18, 0.1, 0xdfe4ee)
		for i := range 4 {
			q.Of(Metal).Thorn(v((float64(i)-1.5)*0.29, 1.2, 0), v((float64(i)-1.5)*0.29, 0, 0), 0.09, 0xdfe4ee)
		}
	case "laundry":
		q.At(0, 0.5, 0).Yaw(o.Pos.X).Soft(0, 0, 0, 1.05, 0.42, 0.7, 0xff9ac0)
		q.At(0, 0.5, 0).Yaw(o.Pos.X).Of(Plain).Inked(0).Soft(0, 0.05, 0, 0.7, 0.42, 0.4, 0xffc8dc)
	case "vet":
		q.Ball(0, 1.6, 0, 0.55, 0.6, 0.55, 0xffffff)
		q.Can(0, 1.3, 0, 0.55, 0.35, 0xffffff)
		q.Can(0, 0.7, 0, 0.55, 0.35, 0xe8483f)
		q.Ball(0, 0.45, 0, 0.55, 0.5, 0.55, 0xe8483f)
	default:
		q.Of(Metal).Ball(0, 0.85, 0, 0.85, 0.85, 0.85, baubles[int(math.Abs(o.Pos.X*3))%len(baubles)])
		q.Of(Metal).Can(0, 1.72, 0, 0.2, 0.12, 0xf7c23e)
	}
}

// blowColor is what flies around where it came down.
var blowColor = map[string]Color{"garden": 0x6fd0ff, "roofs": 0xffd84a, "moon": 0xb8a0ff, "oak": 0xd99a4a, "kitchen": 0xdfe4ee,
	"laundry": 0xff9ac0, "vet": 0xe8483f, "aquarium": 0xc8f0ff, "christmas": 0xf7c23e}
