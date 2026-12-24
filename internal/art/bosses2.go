package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

func toaster(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	up := 0.0 // how far the toast sticks out
	switch f.Mode {
	case game.Rest:
		dizzy(bare, 2.9, 0.9, 0.18, t)
		p, up = p.Roll(math.Sin(t*7)*0.08), -0.3
	case game.Aim:
		p, up = p.At(math.Sin(t*70)*0.05, 0, 0), -0.35
	case game.Walk:
		p = p.Roll(math.Sin(t*6) * 0.06)
	}
	if f.Threw > 0 {
		up = 0.5
	}
	bare = p
	bare.Ink = 0
	chrome := Color(0xd8e0ec)
	p.Of(Metal).Soft(0, 1.15, 0, 1.35, 0.95, 0.85, chrome)
	p.Of(Metal).Box(0, 0.3, 0, 1.3, 0.16, 0.88, 0x2a2f3a)
	bare.Of(Metal).Box(0, 1.5, 0, 1.37, 0.09, 0.87, 0xe8483f)
	for _, s := range []float64{-1, 1} {
		for _, k := range []float64{-1, 1} {
			p.Ball(s*1, 0.12, k*0.6, 0.2, 0.14, 0.2, 0x2a2f3a)
		}
		bare.Box(0, 2.08, s*0.36, 0.95, 0.04, 0.17, 0x14121f)
		p.Of(Wood).At(0, 2.15+up, s*0.36).Soft(0, 0, 0, 0.75, 0.42, 0.13, 0xd99a4a)
		bare.Of(Wood).At(0, 2.2+up, s*0.36).Soft(0, 0, 0, 0.6, 0.32, 0.145, 0xf4d8a0)
		bare.Of(Lit).Box(0, 2.1, s*0.36, 0.9, 0.03, 0.06, 0xff7a2a)
	}
	p.Of(Metal).Box(1.42, 1.3+up*0.6, 0, 0.14, 0.1, 0.24, 0x2a2f3a) // the lever
	eyes(p.At(0, 1.32, -0.84), 0.48, 0.26, crossness(f))
	p.At(0, 0.72, -0.84).Soft(0, 0, 0, 0.62, 0.17, 0.06, 0x1b1a2e)
	for i := range 6 {
		k := float64(i) - 2.5
		bare.Thorn(v(k*0.19, 0.88, -0.9), v(k*0.19, 0.7, -0.92), 0.07, 0xffffff)
	}
	p.Light(v(0, 2.2, 0), 1.3, 0xff7a2a, 0.35)
}

var sockColors = []Color{0xe8483f, 0x3f9fd8, 0xf7c23e, 0x5fae57, 0xb06ad0, 0xff9ab8, 0x4fc0b0}

func sockMonster(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	if f.Mode == game.Rest {
		dizzy(bare, 3.4, 1, 0.2, t)
		p = p.Roll(math.Sin(t*6) * 0.1)
	}
	small := 0.78 + 0.22*f.HP/f.Full // it gets smaller with every sock
	ball := p.At(0, 1.45*small, 0).Size(small)
	if f.Mode == game.Rush {
		ball = ball.Pitch(-f.Step * 0.75)
	}
	ball.Of(Wool).Ball(0, 0, 0, 1.25, 1.25, 1.25, 0x7a6aa8)
	for i := range 34 {
		a, y := float64(i)*2.399, 1-2*(float64(i)+0.5)/34
		r := math.Sqrt(1 - y*y)
		if f.Mode != game.Rush && y < 0.45 && y > -0.35 && math.Cos(a) < -0.45 { // room for the face
			continue
		}
		wag := 0.08 * math.Sin(t*5+float64(i))
		q := ball.At(math.Sin(a)*r*1.28, y*1.28, math.Cos(a)*r*1.28).Yaw(a + math.Pi/2).Pitch(1.2*y + wag).Roll(math.Pi / 2)
		sock(q, 0.72, sockColors[i%len(sockColors)])
	}
	if f.Mode == game.Rush {
		return
	}
	eyes(p.At(0, 1.75*small, -1.28*small), 0.42, 0.3, crossness(f))
	p.At(0, 1.12*small, -1.3*small).Soft(0, 0, 0, 0.6, 0.2, 0.1, 0x1b1a2e)
	for i := range 5 {
		k := float64(i) - 2
		bare.Thorn(v(k*0.22, 1.3*small, -1.42*small), v(k*0.22, 1.08*small, -1.44*small), 0.09, 0xffffff)
	}
	for _, s := range []float64{-1, 1} { // arms: two long socks
		wave := math.Sin(t*4+s)*0.25 + 0.2
		if f.Mode == game.Aim {
			wave = 1.1
		}
		p.Of(Wool).Rod(v(s*1.1, 1.5, 0), v(s*1.9, 1.3+wave, -0.4), 0.2, 0xe8483f)
		p.Of(Wool).Ball(s*1.95, 1.35+wave, -0.45, 0.3, 0.3, 0.3, 0xffffff)
		p.Of(Wool).Soft(s*0.5, 0.12, -0.2-0.2*math.Sin(f.Step*3)*s, 0.3, 0.14, 0.5, 0x3f9fd8)
	}
}

// stray is a sock that stands on its foot, and looks.
func stray(p Pen, f *game.Foe, t float64) {
	c := sockColors[int(f.Age*3+f.Full)%len(sockColors)]
	_ = t
	p = p.Of(Wool).Pitch(-0.1 * f.Vel.Y / 5)
	p.Soft(0, 0.14, -0.12, 0.2, 0.15, 0.42, c)
	p.Soft(0, 0.5, 0.12, 0.2, 0.4, 0.2, c)
	p.Soft(0, 0.92, 0.12, 0.24, 0.09, 0.24, 0xffffff)
	p.Ball(0, 0.14, -0.5, 0.19, 0.15, 0.13, 0xffffff)
	eyes(p.At(0, 0.62, -0.1), 0.1, 0.1, 0xffffff)
}

func collar(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	leg, wag := math.Sin(f.Step*2.4)*math.Min(1, f.Vel.Flat().Len()/3), math.Sin(t*14)*0.3
	if f.Mode == game.Rest {
		dizzy(bare, 2.9, 0.9, 0.18, t)
		p = p.Roll(math.Sin(t*6) * 0.08)
	}
	fur, light := Color(0xc98a4a), Color(0xf4dcb0)
	p.Soft(0, 1.15, 0.65, 0.62, 0.6, 1.05, fur)
	p.Ball(0, 0.95, 0.4, 0.55, 0.5, 0.8, light)
	for _, x := range []float64{-1, 1} {
		for _, z := range []float64{-1, 1} {
			p.Rod(v(x*0.42, 0.9, 0.65+z*0.65), v(x*0.42, 0.1, 0.65+z*0.65+x*z*leg*0.3), 0.19, fur)
			p.Soft(x*0.42, 0.1, 0.55+z*0.65+x*z*leg*0.3, 0.2, 0.1, 0.28, light)
		}
	}
	p.Rod(v(0, 1.5, 1.55), v(wag, 2.25, 1.95), 0.13, fur)
	// the head, deep inside the cone
	h := p.At(0, 1.6, -0.55)
	hb := h
	hb.Ink = 0
	h.Ball(0, 0, 0, 0.55, 0.52, 0.5, fur)
	h.Soft(0, -0.14, -0.5, 0.3, 0.22, 0.35, light)
	hb.Ball(0, 0, -0.86, 0.13, 0.1, 0.08, 0x14121f)
	if f.Mode == game.Aim || f.Mode == game.Rush || f.Threw > 0 {
		h.Soft(0, -0.4, -0.45, 0.24, 0.12, 0.28, 0x7a2434)
		hb.Soft(0.05, -0.42, -0.75, 0.12, 0.04, 0.2, 0xff8fa0)
	}
	eyes(h.At(0, 0.2, -0.45), 0.24, 0.16, crossness(f))
	for _, s := range []float64{-1, 1} {
		h.Soft(s*0.52, -0.02, 0.05, 0.1, 0.4, 0.2, 0x8a5a30)
	}
	// and the cone itself: strips with room in between, so that one can see in
	c := Color(0xd8f0ff)
	n := 12
	for i := range n {
		a := (float64(i) + 0.5) / float64(n) * 2 * math.Pi
		s, k := math.Sincos(a)
		h.Of(Glass).Rod(v(s*0.55, k*0.55, 0.2), v(s*1.25, k*1.25, -1.1), 0.09, c)
	}
	rim := h.At(0, 0, -1.1).Pitch(math.Pi / 2)
	rim.Of(Glass).Ring(0, 0, 0, 1.27, 0.75, c)
	h.At(0, 0, -0.45).Pitch(math.Pi/2).Of(Glass).Ring(0, 0, 0, 0.92, 0.5, c)
	h.At(0, 0, 0.2).Pitch(math.Pi/2).Of(Cloth).Ring(0, 0, 0, 0.6, 1.1, 0x3f9fd8)
	if f.Mode != game.Rest { // it glitters where shots bounce off
		p.Light(v(0, 1.6, -1.7), 1.5, 0x9fdcff, 0.18)
	}
}

func octopus(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	c, light := Color(0xc4508a), Color(0xffa8c4)
	if f.Mode == game.Rest {
		dizzy(bare, 3.4, 1, 0.2, t)
		p, c = p.Roll(math.Sin(t*5)*0.1), 0xb06a9a
	}
	puff := 1 + 0.04*math.Sin(t*3)
	if f.Mode == game.Aim {
		puff = 1.12 + 0.04*math.Sin(t*40)
	}
	p.Ball(0, 1.75, 0.25, 1.15*puff, 1.2*puff, 1.2*puff, c)
	p.Ball(0, 0.95, -0.05, 0.95, 0.6, 0.9, c)
	for i := range 7 {
		s, k := math.Sincos(float64(i)*0.9 + 1)
		bare.Ball(s*0.8, 2.1+0.35*hash(i), 0.25+k*0.8, 0.18, 0.14, 0.18, light)
	}
	eyes(p.At(0, 1.45, -0.95), 0.44, 0.31, crossness(f))
	p.At(0, 0.9, -0.95).Pitch(math.Pi/2).Ring(0, 0, 0, 0.18, 1.5, 0x7a2450) // it blows through this
	for i := range game.AllArms {
		if i >= f.Limbs() {
			break
		}
		a := (float64(i) + 0.5) / game.AllArms * 2 * math.Pi
		s, k := math.Sincos(a)
		lift := 0.0
		if f.Mode == game.Rush && i%2 == 0 {
			lift = 1.2
		}
		last := v(s*0.55, 0.75, k*0.55)
		for j := 1; j <= 6; j++ {
			d := float64(j) / 6
			r := 0.6 + 1.75*d
			w := 0.35 * math.Sin(t*3+float64(i)*1.7+d*4) * d
			q := v(s*r+k*w, math.Max(0.14, 0.75-1.5*d+0.9*d*d)+lift*d+0.25*d*(1+math.Sin(t*2.4+float64(i)))*d, k*r-s*w)
			p.Rod(last, q, 0.27-0.18*d, c.Mix(light, d*0.4))
			p.Ball(q.X, q.Y, q.Z, 0.27-0.18*d, 0.27-0.18*d, 0.27-0.18*d, c.Mix(light, d*0.4))
			last = q
		}
	}
}

func nutcracker(p Pen, f *game.Foe, t float64) {
	bare := p
	bare.Ink = 0
	step := math.Sin(f.Step*1.7) * math.Min(1, f.Vel.Flat().Len()/2)
	jaw := 0.0
	switch {
	case f.Mode == game.Rest:
		dizzy(bare, 4.4, 0.9, 0.2, t)
		p, jaw = p.Roll(math.Sin(t*5)*0.06), 0.42
	case f.Mode == game.Aim:
		jaw = 0.25 + 0.15*math.Sin(t*45)
	case f.Mode == game.Rush && f.Plan == game.March:
		jaw = 0.21 + 0.21*math.Sin(t*20)
	case f.Threw > 0:
		jaw = 0.42
	}
	red, blue, gold := Color(0xc92f3a), Color(0x2a3f7a), Color(0xf7c23e)
	for _, s := range []float64{-1, 1} { // stiff legs
		q := p.At(s*0.33, 1.3, 0).Pitch(s * step * 0.55)
		q.Of(Wood).Box(0, -0.6, 0, 0.25, 0.6, 0.27, 0xf4f0e8)
		q.Of(Wood).Box(0, -1.08, -0.08, 0.28, 0.22, 0.38, 0x1b1a2e)
	}
	p = p.At(0, math.Abs(step)*0.1, 0)
	bare = p
	bare.Ink = 0
	p.Of(Wood).Box(0, 1.85, 0, 0.72, 0.6, 0.5, red)
	p.Of(Wood).Box(0, 1.38, 0, 0.76, 0.12, 0.54, blue)
	bare.Of(Metal).Box(0, 1.38, -0.55, 0.17, 0.12, 0.04, gold)
	for i := range 3 {
		for _, s := range []float64{-1, 1} {
			bare.Of(Metal).Ball(s*0.28, 1.65+float64(i)*0.3, -0.52, 0.08, 0.08, 0.05, gold)
		}
		bare.Of(Metal).Box(0, 1.65+float64(i)*0.3, -0.51, 0.28, 0.025, 0.02, gold)
	}
	for _, s := range []float64{-1, 1} {
		p.Of(Metal).Can(s*0.85, 2.42, 0, 0.32, 0.09, gold)
		q := p.At(s*0.9, 2.3, 0).Pitch(-s * step * 0.8)
		if f.Mode == game.Aim {
			q = p.At(s*0.9, 2.3, 0).Pitch(1.3)
		}
		q.Of(Wood).Box(0, -0.5, 0, 0.2, 0.55, 0.22, red)
		q.Of(Wood).Ball(0, -1.12, 0, 0.21, 0.21, 0.21, 0xf0c8a0)
	}
	h := p.At(0, 2.95, 0)
	hb := h
	hb.Ink = 0
	h.Of(Wood).Box(0, 0.1, 0, 0.55, 0.42, 0.45, 0xf0c8a0)
	eyes(h.At(0, 0.2, -0.45), 0.24, 0.15, crossness(f))
	h.Thorn(v(0, 0.12, -0.4), v(0, 0, -0.75), 0.11, 0xe8a888)
	hb.Box(0, -0.3, -0.47, 0.42, 0.12, 0.02, 0x3a1420)
	for i := range 5 {
		hb.Box(-0.32+float64(i)*0.16, -0.2, -0.49, 0.065, 0.07, 0.02, 0xffffff)
	}
	j := h.At(0, -0.38-jaw, -0.12) // the jaw, with a beard on it
	j.Of(Wood).Box(0, 0, 0, 0.44, 0.14, 0.4, 0xf0c8a0)
	j.Of(Wool).Thorn(v(0, 0, -0.4), v(0, -0.85, -0.5), 0.34, 0xf4f4f8)
	for _, s := range []float64{-1, 1} {
		h.Of(Wool).Thorn(v(s*0.08, -0.08, -0.5), v(s*0.55, 0.02, -0.52), 0.11, 0xf4f4f8)
		h.Of(Wool).Soft(s*0.55, 0, 0.08, 0.1, 0.42, 0.36, 0xf4f4f8)
	}
	h.Of(Wood).Can(0, 0.95, 0, 0.55, 0.45, blue)
	h.Of(Metal).Can(0, 0.55, 0, 0.6, 0.09, gold)
	h.Of(Metal).Can(0, 1.38, 0, 0.6, 0.07, gold)
	hb.Of(Metal).Ball(0, 0.98, -0.55, 0.2, 0.24, 0.05, gold)
	h.Thorn(v(0, 1.35, -0.4), v(0, 2.0, -0.35), 0.16, red)
}

// tentacle is an arm of the octopus: a shadow first, and then it comes down.
func tentacle(p Pen, o *game.Shot) {
	bare := p.At(o.Pos.X, o.Pos.Y, o.Pos.Z)
	k := math.Min(1, o.Age/game.SlapWait)
	down := math.Max(0, o.Age-game.SlapWait) / 0.12
	bare.Of(Lit).Ring(0, 0.06, 0, o.R, 0.22, Color(0xffb0c8).Mix(0xff3a5a, k))
	bare.Of(Lit).Ring(0, 0.05, 0, o.R*k, 0.5, 0xff3a5a)
	if o.Age < game.SlapWait*0.35 {
		return
	}
	high := 0.3
	if down < 1 {
		high = 0.3 + (5.5-math.Max(0, k-0.75)*2)*(1-down)
	}
	q := p.Inked(ink)
	away := o.Off.Flat().Unit()
	last := o.Pos.Up(high)
	q.Ball(last.X, last.Y, last.Z, 0.55, 0.34, 0.55, 0xffa8c4)
	for i := 1; i <= 7; i++ { // it comes over from where the octopus is
		d := float64(i) / 7
		to := o.Pos.Add(away.Mul(d * math.Min(9, o.Off.Flat().Len()))).Up(high*(1-d) + 3.2*math.Sin(d*math.Pi)*math.Max(0.15, high/5) + 0.6*d)
		q.Rod(last, to, 0.3+0.12*d, Color(0xe880a8).Mix(0xc4508a, d))
		last = to
	}
}
