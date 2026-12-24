package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// Look is the sky, the light and the air of an arena.
type Look struct {
	Zenith, Mid, Horizon Color
	Sun                  V // where it is
	Sunlight             Color
	Bright               float32
	Sky, Ground          Color // the light from above and from below
	Ambient              float32
	Fog                  Color
	Haze                 float32
	Stars, Clouds        float32
	Disc                 V // the moon, or the earth
	DiscKind             float32
	Ink                  Color
}

// looks has three times of day for every kind of place.
var looks = map[string][game.Lights]Look{
	"garden": {
		{Zenith: 0x3f8fe0, Mid: 0x86c5f4, Horizon: 0xdff3fb, Sun: v(0.45, 0.8, 0.38), Sunlight: 0xfff0cf, Bright: 1.38, Sky: 0xa9d2ff, Ground: 0x7f9c68, Ambient: 0.56, Fog: 0xcfeaf5, Haze: 0.0085, Clouds: 1, Ink: 0x1b1a2e},
		{Zenith: 0x4a4f9c, Mid: 0xe08a78, Horizon: 0xffd08a, Sun: v(-0.6, 0.38, 0.45), Sunlight: 0xffc07a, Bright: 1.55, Sky: 0xb49ad0, Ground: 0xa08a58, Ambient: 0.6, Fog: 0xf0b48a, Haze: 0.0075, Clouds: 1, Ink: 0x23162e},
		{Zenith: 0x0b1a3f, Mid: 0x1f4470, Horizon: 0x4a86a0, Sun: v(0.4, 0.7, -0.5), Sunlight: 0xb4d4ff, Bright: 0.95, Sky: 0x5a86c8, Ground: 0x3f6a5a, Ambient: 0.62, Fog: 0x2f5a78, Haze: 0.0095, Stars: 0.9, Clouds: 0.2, Disc: v(0.4, 0.42, -0.75), DiscKind: 1, Ink: 0x0a1024},
	},
	"roofs": {
		{Zenith: 0x0f1238, Mid: 0x33296b, Horizon: 0xa8508c, Sun: v(-0.42, 0.62, -0.55), Sunlight: 0xaec0ff, Bright: 0.85, Sky: 0x6a72d8, Ground: 0x9a4c8a, Ambient: 0.6, Fog: 0x553472, Haze: 0.011, Stars: 0.8, Clouds: 0.25, Disc: v(-0.42, 0.42, -0.72), DiscKind: 1, Ink: 0x0c0b1e},
		{Zenith: 0x4a6ac0, Mid: 0xf0a0a8, Horizon: 0xffe0a8, Sun: v(0.6, 0.4, -0.5), Sunlight: 0xffd8a0, Bright: 1.35, Sky: 0xb0b4f0, Ground: 0xb08098, Ambient: 0.62, Fog: 0xf0b8b0, Haze: 0.009, Clouds: 1, Disc: v(0.62, 0.16, -0.75), DiscKind: 3, Ink: 0x231a38},
		{Zenith: 0x081c26, Mid: 0x0f4a50, Horizon: 0x2fa08a, Sun: v(0.3, 0.75, 0.45), Sunlight: 0xa8ffe8, Bright: 0.8, Sky: 0x4aa0a8, Ground: 0x3a6a8a, Ambient: 0.62, Fog: 0x164a52, Haze: 0.013, Stars: 0.5, Clouds: 0.5, Ink: 0x06141c},
	},
	"moon": {
		{Zenith: 0x04040f, Mid: 0x0a0b22, Horizon: 0x1d1c40, Sun: v(0.62, 0.55, 0.3), Sunlight: 0xfff6e6, Bright: 1.75, Sky: 0x6d78b8, Ground: 0x6a6a8c, Ambient: 0.42, Fog: 0x17172f, Haze: 0.004, Stars: 1, Disc: v(-0.35, 0.36, -0.8), DiscKind: 2, Ink: 0x0c0c1c},
		{Zenith: 0x12040a, Mid: 0x2a0c18, Horizon: 0x5a2420, Sun: v(-0.6, 0.45, 0.35), Sunlight: 0xffb48a, Bright: 1.65, Sky: 0x9a6078, Ground: 0x8a5048, Ambient: 0.45, Fog: 0x32141c, Haze: 0.005, Stars: 1, Disc: v(0.45, 0.3, -0.8), DiscKind: 1, Ink: 0x1a0810},
		{Zenith: 0x030c14, Mid: 0x082430, Horizon: 0x14506a, Sun: v(0.2, 0.5, -0.65), Sunlight: 0xc8f0ff, Bright: 1.5, Sky: 0x4a9ab8, Ground: 0x4a6a9a, Ambient: 0.48, Fog: 0x0c2c3c, Haze: 0.005, Stars: 1, Disc: v(0.1, 0.45, -0.8), DiscKind: 2, Ink: 0x061018},
	},
	"oak": {
		{Zenith: 0x5b3f8f, Mid: 0xd9707e, Horizon: 0xffc677, Sun: v(-0.55, 0.42, -0.6), Sunlight: 0xffc98a, Bright: 1.6, Sky: 0xc79ad0, Ground: 0xb8764a, Ambient: 0.6, Fog: 0xe8a07c, Haze: 0.0055, Clouds: 0.9, Disc: v(-0.6, 0.2, -0.75), DiscKind: 3, Ink: 0x23162a},
		{Zenith: 0x4a8ad0, Mid: 0xa8d0f0, Horizon: 0xfff0d0, Sun: v(0.5, 0.75, 0.3), Sunlight: 0xffe8b8, Bright: 1.5, Sky: 0xb8d0f0, Ground: 0xb89058, Ambient: 0.55, Fog: 0xf0dcb8, Haze: 0.006, Clouds: 1, Ink: 0x2a1a20},
		{Zenith: 0x140e2c, Mid: 0x3a2458, Horizon: 0x7a4a78, Sun: v(-0.4, 0.65, -0.45), Sunlight: 0xc8b8ff, Bright: 1.05, Sky: 0x7a68b8, Ground: 0x7a4a58, Ambient: 0.62, Fog: 0x4a305c, Haze: 0.01, Stars: 0.9, Clouds: 0.2, Disc: v(-0.45, 0.4, -0.75), DiscKind: 1, Ink: 0x120a1e},
	},
}

// Darker is the same place with the light put out, all the way for 1.
func (l Look) Darker(k float64) Look {
	if k < 0.01 {
		return l
	}
	const night = 0x05060f
	for _, c := range []*Color{&l.Zenith, &l.Mid, &l.Horizon, &l.Fog} {
		*c = c.Mix(night, 0.93*k)
	}
	l.Bright *= float32(1 - 0.93*k)
	l.Ambient *= float32(1 - 0.82*k)
	l.Haze += float32(0.03 * k)
	l.Clouds *= float32(1 - k)
	return l
}

// LookOf is the sky and the light of an arena.
func LookOf(a *game.Arena) Look { return looks[a.Look][a.Light] }

// Stage draws everything in an arena that never moves.
func Stage(b *Batch, a *game.Arena) {
	seed = a.Seed
	defer func() { seed = 0 }()
	p := NewPen(b).Inked(0.03)
	for i, s := range a.Solids {
		if !s.Moves {
			solid(p, a, s, i)
		}
	}
	for i, d := range a.Pads {
		pad(p.At(d.Pos.X, d.Pos.Y, d.Pos.Z), a.Look, d.R, i)
	}
	far := p
	far.Ink = 0
	switch a.Look {
	case "garden":
		garden(far, a)
	case "roofs":
		city(far, a)
	case "moon":
		space(far, a)
	case "oak":
		woods(far, a)
	case "kitchen":
		kitchen(far, a)
	case "laundry":
		laundry(far, a)
	case "vet":
		clinic(far, a)
	case "aquarium":
		aquarium(far, a)
	case "christmas":
		livingRoom(far, a)
	}
}

func solid(p Pen, a *game.Arena, s game.Solid, n int) {
	m, h := s.Mid(), s.Size().Mul(0.5)
	r, top := h.X, s.Max.Y
	bare := p
	bare.Ink = 0
	at := p.At(m.X, s.Min.Y, m.Z) // the middle of the bottom
	on := bare.At(m.X, top, m.Z)
	high := s.Max.Y - s.Min.Y
	switch s.Kind {
	case "hedge", "thicket":
		c, d := Color(0x4f9a48), Color(0x7cc465)
		if s.Kind == "thicket" {
			c, d = 0x8a5a34, 0xd98a3a
		}
		q := bare.Of(Leaves)
		q.Box(m.X, m.Y-0.1, m.Z, h.X-0.08, h.Y-0.1, h.Z-0.08, c)
		long, alongX := h.Z, false
		if h.X > h.Z {
			long, alongX = h.X, true
		}
		for k, t := 0, -long+0.5; t <= long-0.4; k, t = k+1, t+1.05 {
			w, g := math.Min(h.X, h.Z), hash(n*77+k)
			x, z := w*(0.3-0.6*hash(k*3+n)), t
			if alongX {
				x, z = z, x
			}
			q.At(m.X+x, top-0.35+g*0.12, m.Z+z).Yaw(g*6).Ball(0, 0, 0, 0.85, 0.5+g*0.15, 0.85, c.Mix(d, 0.35+g*0.65))
			for _, side := range []float64{-1, 1} { // and bulging out at the sides
				if y := s.Min.Y + high*(0.25+0.5*hash(k*5+n+int(side))); high > 1 {
					x, z = side*(w-0.32), t
					if alongX {
						x, z = z, x
					}
					q.At(m.X+x, y, m.Z+z).Yaw(y*9).Ball(0, 0, 0, 0.62, 0.6, 0.62, c.Mix(d, g*0.5))
				}
			}
			if s.Kind == "hedge" && k%3 == 0 {
				bare.Ball(m.X+x, top-0.3, m.Z+z*1.02, 0.13, 0.13, 0.13, []Color{0xffa9c4, 0xffffff, 0xffd84a}[k/3%3])
			}
		}
	case "stump":
		at.Of(Bark).Can(0, h.Y, 0, r, h.Y, 0x8a5a38)
		on.Can(0, 0.005, 0, r*0.93, 0.02, 0xe6bd84)
		for i := 1; i < 4; i++ {
			on.Ring(0, 0.02, 0, r*0.25*float64(i)-0.1, 0.18, 0xc4915a)
		}
		for i := range 6 {
			t := float64(i)*1.05 + float64(n)
			at.Of(Bark).Thorn(v(math.Cos(t)*r*0.8, 0.2, math.Sin(t)*r*0.8), v(math.Cos(t)*(r+0.75), -0.1, math.Sin(t)*(r+0.75)), 0.33, 0x7a4d2e)
		}
	case "bed":
		at.Of(Wood).Box(0, h.Y-0.06, 0, h.X, h.Y-0.06, h.Z, 0xb07a45)
		on.Of(Soil).Box(0, -0.07, 0, h.X-0.18, 0.07, h.Z-0.18, 0x6b4a34)
		for i := range 18 {
			x, z := -h.X+0.7+float64(i%6)*(h.X*2-1.4)/5, -h.Z+0.8+float64(i/6)*(h.Z*2-1.6)/2
			if n%2 == 0 { // carrots
				on.Thorn(v(x, 0.08, z), v(x, -0.2, z), 0.1, 0xf07a2b)
				for k := range 4 {
					t := float64(k)*1.57 + hash(i)*6
					on.Of(Leaves).Thorn(v(x, 0.05, z), v(x+math.Cos(t)*0.2, 0.55, z+math.Sin(t)*0.2), 0.05, 0x5fae57)
				}
			} else { // cabbages
				for k := range 5 {
					t := float64(k)*1.26 + hash(i)*6
					on.Of(Leaves).Ball(x+math.Cos(t)*0.16, 0.12, z+math.Sin(t)*0.16, 0.2, 0.16, 0.2, 0x5fa866)
				}
				on.Of(Leaves).Ball(x, 0.2, z, 0.19, 0.17, 0.19, 0xb5dd8a)
			}
		}
	case "shed":
		at.Of(Wood).Box(0, h.Y-0.12, 0, h.X-0.15, h.Y-0.12, h.Z-0.15, 0x6f9fb8)
		at.Of(Wood).Box(0, high-0.12, 0, h.X, 0.12, h.Z, 0x7a4a38)
		at.Box(0.6, 1.2, h.Z-0.12, 0.9, 1.2, 0.06, 0xf5efe0)
		at.Of(Wood).Box(0.6, 1.15, h.Z-0.09, 0.78, 1.1, 0.08, 0xc9583f)
		at.Of(Metal).Ball(1.15, 1.1, h.Z+0.04, 0.08, 0.08, 0.08, 0xf7d23e)
		at.Box(-2.4, 1.9, h.Z-0.12, 0.75, 0.6, 0.08, 0xf5efe0)
		at.Of(Glass).Box(-2.4, 1.9, h.Z-0.08, 0.6, 0.47, 0.08, 0x8fd0ee)
		at.Box(-h.X+0.12, 1.9, -0.4, 0.08, 0.6, 0.75, 0xf5efe0)
		at.Of(Glass).Box(-h.X+0.08, 1.9, -0.4, 0.08, 0.47, 0.6, 0x8fd0ee)
	case "crate":
		at.Of(Wood).Box(0, h.Y, 0, h.X-0.06, h.Y-0.04, h.Z-0.06, 0xc99257)
		for _, x := range []float64{-1, 1} {
			for _, z := range []float64{-1, 1} {
				at.Of(Wood).Box(x*(h.X-0.1), h.Y, z*(h.Z-0.1), 0.1, h.Y, 0.1, 0x9c6a3c)
			}
			for _, y := range []float64{0.1, high - 0.1} {
				at.Of(Wood).Box(x*(h.X-0.1), y, 0, 0.1, 0.1, h.Z, 0x9c6a3c)
				at.Of(Wood).Box(0, y, x*(h.Z-0.1), h.X, 0.1, 0.1, 0x9c6a3c)
			}
		}
	case "pot":
		c := []Color{0xd9724a, 0x5b8fc9, 0xe0a63f, 0xc9607e}[n%4]
		for i := range 5 {
			k := float64(i) / 4
			at.Can(0, (high-0.3)*(k*0.8+0.1), 0, r*(0.72+k*0.2), (high-0.3)*0.1+0.02, c)
		}
		at.Can(0, high-0.2, 0, r, 0.2, c.Mix(0xffffff, 0.2))
		on.Of(Soil).Can(0, 0.005, 0, r*0.86, 0.02, 0x5a3d2b)
		flowers(on, n, r*0.75, 7)
	case "can": // a watering can
		c := Color(0x4aa3a0)
		at.Of(Metal).Can(0, h.Y-0.1, 0, r*0.94, h.Y-0.1, c)
		at.Of(Metal).Can(0, high-0.12, 0, r, 0.12, c.Mix(0xffffff, 0.3))
		at.Of(Metal).Can(0, 0.12, 0, r, 0.12, c.Mix(0, 0.2))
		at.Of(Metal).Rod(v(-r*0.7, 0.5, 0), v(-r-1.1, high+0.35, 0), 0.2, c)
		at.Of(Metal).Thorn(v(-r-1.4, high+0.55, 0), v(-r-0.7, high+0.05, 0), 0.48, c.Mix(0xffffff, 0.3))
		at.Of(Metal).At(r*0.95, h.Y+0.2, 0).Pitch(math.Pi/2).Ring(0, 0, 0, 0.75, 0.9, c.Mix(0, 0.2))
	case "basket":
		at.Of(Cloth).Box(0, h.Y-0.1, 0, h.X, h.Y-0.1, h.Z, 0xc98f4e)
		at.Of(Cloth).Box(0, high-0.12, 0, h.X+0.06, 0.12, h.Z+0.06, 0xa86f35)
		for i := range 12 { // the cloth on top, red and white
			for k := range 6 {
				if (i+k)%2 == 0 {
					on.Box(-h.X+0.16+float64(i)*(h.X*2-0.3)/11.3, 0.005, -h.Z+0.2+float64(k)*(h.Z*2-0.4)/5, 0.16, 0.012, 0.25, 0xe0524d)
				} else {
					on.Box(-h.X+0.16+float64(i)*(h.X*2-0.3)/11.3, 0.005, -h.Z+0.2+float64(k)*(h.Z*2-0.4)/5, 0.16, 0.012, 0.25, 0xfff6ea)
				}
			}
		}
	case "roof":
		at.Of(Roof).Box(0, h.Y, 0, h.X, h.Y, h.Z, []Color{0x5b5f8f, 0x6e5a8c, 0x4f6a8f, 0x7a5a80}[n%4])
		edge := 0.12
		for _, k := range []float64{-1, 1} { // a bright edge, so that it is clear where it stops
			bare.Of(Lit).Box(m.X+k*(h.X-edge/2), top-0.08, m.Z, edge/2+0.02, 0.09, h.Z+0.02, 0xc58be8)
			bare.Of(Lit).Box(m.X, top-0.08, m.Z+k*(h.Z-edge/2), h.X+0.02, 0.09, edge/2+0.02, 0xc58be8)
		}
	case "plank":
		at.Of(Wood).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0xc9925c)
		for _, k := range []float64{-1, 1} {
			if h.X > h.Z {
				bare.Of(Lit).Box(m.X, top-0.06, m.Z+k*(h.Z-0.05), h.X, 0.07, 0.06, 0xffd27a)
			} else {
				bare.Of(Lit).Box(m.X+k*(h.X-0.05), top-0.06, m.Z, 0.06, 0.07, h.Z, 0xffd27a)
			}
		}
	case "vent":
		at.Of(Metal).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0x9fb0c9)
		q := math.Min(h.X, h.Z) * 0.72
		on.Can(0, 0.005, 0, q, 0.02, 0x2a2f4a)
		on.Of(Metal).Ring(0, 0.03, 0, q, 0.5, 0xd5deee)
		for i := range 5 {
			on.Of(Metal).At(0, 0.03, 0).Yaw(float64(i)*math.Pi/5).Box(0, 0, 0, q, 0.012, 0.035, 0xd5deee)
		}
		for i := range 4 {
			y := high * (0.25 + 0.17*float64(i))
			bare.Box(m.X, s.Min.Y+y, s.Max.Z+0.005, h.X*0.75, 0.035, 0.01, 0x4a5578)
			bare.Box(m.X, s.Min.Y+y, s.Min.Z-0.005, h.X*0.75, 0.035, 0.01, 0x4a5578)
		}
	case "chimney":
		at.Of(Brick).Box(0, h.Y-0.15, 0, h.X-0.12, h.Y-0.15, h.Z-0.12, 0xb5604f)
		at.Of(Stone).Box(0, high-0.15, 0, h.X, 0.15, h.Z, 0x8a86a8)
		on.Of(Brick).Can(-0.4, 0.3, 0, 0.25, 0.3, 0xd98a5a)
		on.Of(Brick).Can(0.4, 0.22, 0, 0.25, 0.22, 0xd98a5a)
	case "tank":
		at.Of(Wood).Can(0, h.Y, 0, r, h.Y, 0xb0714f)
		for i := range 4 {
			at.Of(Metal).Can(0, high*(0.12+0.25*float64(i)), 0, r+0.04, 0.06, 0x4a4a66)
		}
		at.Of(Metal).Cone(0, high+r*0.35, 0, r+0.25, r*0.35, 0x6a5a8c)
	case "shack":
		at.Of(Brick).Box(0, h.Y-0.12, 0, h.X-0.15, h.Y-0.12, h.Z-0.15, 0x9a5a72)
		at.Of(Stone).Box(0, high-0.12, 0, h.X, 0.12, h.Z, 0x55507a)
		at.Of(Metal).Box(h.X-0.12, 1.1, 1, 0.06, 1.1, 0.7, 0x3f7f8f)
		at.Of(Lit).Box(h.X-0.12, 1.7, -1.2, 0.06, 0.55, 0.85, 0xffd98a)
		at.Box(h.X-0.09, 1.7, -1.2, 0.07, 0.55, 0.04, 0x3a3050)
		at.Box(h.X-0.09, 1.7, -1.2, 0.07, 0.04, 0.85, 0x3a3050)
	case "mesa":
		at.Of(Regolith).Can(0, h.Y, 0, r, h.Y, 0xa3a4bf)
		on.Of(Regolith).Can(0, 0, 0, r*0.985, 0.03, 0xc4c5da)
		for i := range int(r * 4) {
			t := float64(i) * 2 * math.Pi / float64(int(r*4))
			q := 0.25 + hash(i+n)*0.3
			at.Of(Regolith).Ball(math.Cos(t)*(r+0.05), 0, math.Sin(t)*(r+0.05), q, q*0.7, q, 0x9596b3)
		}
	case "rock":
		c := Color(0x9596b3)
		if a.Look == "oak" {
			c = 0x8f8494
		} else if a.Look == "aquarium" {
			c = 0x6a88a8
		}
		at.Of(Stone).Yaw(float64(n)).Soft(0, h.Y*0.92, 0, r*1.02, h.Y*1.08, r*1.02, c)
		at.Of(Stone).Yaw(float64(n)*2).Soft(r*0.55, h.Y*0.35, r*0.35, r*0.55, h.Y*0.5, r*0.6, c.Mix(0, 0.12))
		if a.Look == "oak" {
			on.Of(Leaves).Ball(0, 0, 0, r*0.75, 0.1, r*0.7, 0x8fa34a)
		}
	case "cliff":
		long, alongX := h.Z, false
		if h.X > h.Z {
			long, alongX = h.X, true
		}
		for k, t := 0, -long; t <= long; k, t = k+1, t+2.1 {
			g := hash(k*3 + n*31)
			x, z := 0.4+g*0.8, t
			if m.X+m.Z < 0 {
				x = -x
			}
			if alongX {
				x, z = z, x
			}
			bare.Of(Regolith).At(m.X+x, 0, m.Z+z).Yaw(g*6).Soft(0, 1, 0, 1.9, 1.8+g*4.5, 1.9, Color(0x8788a6).Mix(0xb5b6cf, g))
		}
	case "lander":
		at.Of(Metal).Box(0, 1.9, 0, h.X-0.1, 1.1, h.Z-0.1, 0xe3b04a)
		at.Of(Metal).Box(0, 0.8, 0, h.X*0.7, 0.35, h.Z*0.7, 0x5a5f7a)
		at.Of(Metal).Box(0, high-0.1, 0, h.X, 0.1, h.Z, 0xe8ecf5)
		for _, x := range []float64{-1, 1} {
			for _, z := range []float64{-1, 1} {
				at.Of(Metal).Rod(v(x*(h.X-0.6), 1.2, z*(h.Z-0.6)), v(x*h.X, 0.1, z*h.Z), 0.12, 0xc4cadb)
				at.Of(Metal).Can(x*h.X, 0.08, z*h.Z, 0.45, 0.08, 0xc4cadb)
			}
		}
		at.Of(Glass).Ball(0, 2, h.Z-0.1, 0.7, 0.7, 0.2, 0x6fc4ee)
		on.Of(Metal).Rod(v(1.5, 0, 1.5), v(1.5, 2.2, 1.5), 0.05, 0xe8ecf5)
		on.Of(Metal).At(1.5, 2.2, 1.5).Pitch(0.7).Ball(0, 0, 0, 0.7, 0.12, 0.7, 0xe8ecf5)
	case "dome":
		at.Of(Metal).Can(0, 0.3, 0, r, 0.3, 0xe8ecf5)
		at.Of(Glass).Ball(0, 0.4, 0, r*0.97, high-0.4, r*0.97, 0x7fb8d8)
		for i := range 4 {
			at.Of(Metal).At(0, 0.4, 0).Yaw(float64(i)*math.Pi/4).Pitch(math.Pi/2).Shape(Ring, 0, 0, 0, r*0.98, 0.5, high-0.38, 0xe8ecf5)
		}
	case "solar":
		at.Of(Metal).Box(0, h.Y*0.5, 0, h.X*0.4, h.Y*0.5, h.Z*0.4, 0xc4cadb)
		at.Of(Glass).Box(0, h.Y+0.05, 0, h.X, h.Y-0.05, h.Z, 0x2f58a8)
		for i := range 5 {
			k := float64(i)/4*2 - 1
			if h.X > h.Z {
				at.Of(Metal).Box(k*(h.X-0.05), h.Y+0.05, 0, 0.05, h.Y-0.02, h.Z+0.05, 0xe8ecf5)
			} else {
				at.Of(Metal).Box(0, h.Y+0.05, k*(h.Z-0.05), h.X+0.05, h.Y-0.02, 0.05, 0xe8ecf5)
			}
		}
	case "trunk":
		at.Of(Bark).Can(0, h.Y, 0, r, h.Y, 0x7d5236)
		for i := range 9 {
			t := float64(i) * 0.698
			at.Of(Bark).Rod(v(math.Cos(t)*r*0.86, 3+hash(i)*3, math.Sin(t)*r*0.86), v(math.Cos(t)*(r+0.5), 0, math.Sin(t)*(r+0.5)), 0.6, 0x74492e)
			at.Of(Bark).Rod(v(math.Cos(t)*r*0.7, high-3, math.Sin(t)*r*0.7), v(math.Cos(t)*(r+7), high+1+hash(i)*3, math.Sin(t)*(r+7)), 0.7, 0x74492e)
		}
		for i := range 46 { // the leaves
			t, q := float64(i)*2.4, math.Sqrt(float64(i)/46)*13
			bare.Of(Leaves).At(m.X+math.Cos(t)*q, high+2.5+hash(i)*4-q*0.12, m.Z+math.Sin(t)*q).Yaw(t).Ball(0, 0, 0, 3.4, 2.4, 3.4, Color(0xc9582f).Mix(0xf2a83f, hash(i*3)))
		}
		// its front door, and what is behind it
		at.At(0, 2, r-0.12).Ball(0, 0, 0, 1.15, 1.7, 0.35, 0x4f301d)
		at.At(0, 2, r-0.04).Ball(0, -0.05, 0, 0.92, 1.45, 0.34, 0x1f1220)
		bare.At(m.X, 0, m.Z).Of(Lit).Ball(-0.3, 2.2, r+0.27, 0.11, 0.14, 0.04, 0xffd84a)
		bare.At(m.X, 0, m.Z).Of(Lit).Ball(0.25, 2.2, r+0.27, 0.11, 0.14, 0.04, 0xffd84a)
	case "log":
		a1, a2 := v(s.Min.X, m.Y, m.Z), v(s.Max.X, m.Y, m.Z)
		p.Of(Bark).Rod(a1, a2, h.Y*1.02, 0x8a5f40)
		for _, x := range []float64{s.Min.X, s.Max.X} {
			bare.Rod(v(x-0.02, m.Y, m.Z), v(x+0.02, m.Y, m.Z), h.Y*0.9, 0xe0b680)
			bare.Rod(v(x-0.03, m.Y, m.Z), v(x+0.03, m.Y, m.Z), h.Y*0.5, 0xc4915a)
		}
		for i := range 5 {
			toadstool(bare.At(s.Min.X+0.8+float64(i)*(h.X*2-1.6)/4, top, m.Z+hash(i)*0.4-0.2), 0.16+0.1*hash(i+n), 0xe8c79a)
		}
	default:
		inside(p, a, s, n)
	}
}

func flowers(p Pen, seed int, wide float64, n int) {
	for i := range n {
		t, q := float64(i)*2.4+float64(seed), wide*math.Sqrt((float64(i)+0.3)/float64(n))
		x, z, h := math.Cos(t)*q, math.Sin(t)*q, 0.32+0.3*hash(i+seed*9)
		p.Rod(v(x, 0, z), v(x, h, z), 0.025, 0x4f9a48)
		p.Of(Leaves).Ball(x+0.1, h*0.4, z, 0.12, 0.03, 0.06, 0x5fae57)
		c := []Color{0xff8fb3, 0xffffff, 0xb39cf0, 0xff9a5a, 0xffe05a}[(i+seed)%5]
		for k := range 5 {
			a := float64(k) * 1.257
			p.Ball(x+math.Cos(a)*0.1, h, z+math.Sin(a)*0.1, 0.085, 0.04, 0.085, c)
		}
		p.Ball(x, h+0.03, z, 0.06, 0.05, 0.06, 0xf7c23e)
	}
}

func toadstool(p Pen, r float64, c Color) {
	p.Can(0, r*0.7, 0, r*0.35, r*0.7, 0xfff4e0)
	p.Ball(0, r*1.35, 0, r, r*0.7, r, c)
}

// pad is what throws you into the air: a mushroom, a fan or a hot spring.
func pad(p Pen, look string, r float64, n int) {
	bare := p
	bare.Ink = 0
	switch look {
	case "garden", "oak":
		c := Color(0xe8483f)
		if look == "oak" {
			c = 0x9a5fd0
		}
		p.Can(0, 0.12, 0, r*0.55, 0.12, 0xfff0d8)
		p.Ball(0, 0.16, 0, r*1.08, 0.26, r*1.08, c)
		for i := range 8 {
			t, q := float64(i)*2.4, r*0.28*math.Sqrt(float64(i)*1.5)
			y := 0.16 + 0.26*math.Sqrt(math.Max(0, 1-q*q/(r*r*1.17)))
			bare.Ball(math.Cos(t)*q, y, math.Sin(t)*q, 0.16, 0.05, 0.16, 0xffffff)
		}
	case "roofs":
		p.Of(Metal).Can(0, 0.08, 0, r*1.05, 0.08, 0x3b4470)
		bare.Of(Lit).Ring(0, 0.17, 0, r*0.92, 0.5, 0x59f0e0)
	case "kitchen": // a sponge
		p.Of(Regolith).Soft(0, 0.12, 0, r*1.05, 0.16, r*0.8, 0xffd84a)
		p.Of(Regolith).Soft(0, 0.02, 0, r*1.06, 0.06, r*0.81, 0x4fae6a)
	case "laundry", "vet": // a trampoline
		p.Of(Metal).Ring(0, 0.12, 0, r, 0.9, 0x3f9fd8)
		bare.Of(Cloth).Can(0, 0.1, 0, r*0.9, 0.03, 0x2a3448)
	case "christmas": // a drum
		p.Of(Wood).Can(0, 0.1, 0, r, 0.1, 0xc9432f)
		p.Of(Metal).Ring(0, 0.2, 0, r*0.97, 0.4, 0xf7c23e)
		bare.Can(0, 0.2, 0, r*0.9, 0.02, 0xfff6ea)
	default:
		p.Of(Regolith).Ring(0, 0.05, 0, r, 2.4, 0xb5b6cf)
		bare.Of(Lit).Can(0, 0.04, 0, r*0.86, 0.03, 0x6fd8ff)
	}
	_ = n
}

// free says whether there is nothing but ground at a spot.
func free(a *game.Arena, x, z, r float64) bool {
	if math.Abs(x) > a.Half-0.4 || math.Abs(z) > a.Half-0.4 {
		return false
	}
	for _, o := range [5][2]float64{{0, 0}, {r, 0}, {-r, 0}, {0, r}, {0, -r}} {
		if a.Height(x+o[0], z+o[1]) != 0 {
			return false
		}
	}
	for _, d := range a.Pads {
		if d.Pos.Sub(v(x, 0, z)).Len() < d.R+r {
			return false
		}
	}
	return true
}

func grass(p Pen, a *game.Arena, n int, c, d Color) {
	p.Sway = 1
	for i := range n {
		x, z := (hash(i*2)*2-1)*a.Half, (hash(i*2+1)*2-1)*a.Half
		patch := math.Sin(x*0.5+3)*math.Cos(z*0.43) + 0.6*math.Sin(x*0.21-z*0.3)
		if patch < -0.25+hash(i*7)*0.6 || !free(a, x, z, 0.15) {
			continue
		}
		h := 0.16 + 0.22*hash(i*5)*(1+patch*0.3)
		p.At(x, 0, z).Yaw(hash(i*3)*6.3).Shape(Blade, 0, 0, 0, 0.045+0.02*hash(i), h, 0.12, c.Mix(d, hash(i*11)))
	}
}

func tree(p Pen, x, z, h float64, n int, c, d Color) {
	p = p.At(x, 0, z).Yaw(float64(n) * 1.3)
	p.Of(Bark).Rod(v(0, -1, 0), v(0, h*0.6, 0), h*0.05, 0x7a5238)
	for i := range 9 {
		t := float64(i) * 2.4
		q := h * 0.2 * math.Sqrt(float64(i)/5)
		p.Of(Leaves).At(math.Cos(t)*q, h*(0.62+0.3*hash(i+n)), math.Sin(t)*q).Yaw(t).Ball(0, 0, 0, h*0.21, h*0.17, h*0.21, c.Mix(d, hash(i*3+n)))
	}
}

func garden(p Pen, a *game.Arena) {
	p.Of(Grass).Box(0, -0.5, 0, 90, 0.5, 90, 0x5f9f4c)
	grass(p, a, int(25*a.Half*a.Half), 0x47893c, 0x86bd58)
	for i := range 90 {
		x, z := (hash(i*2+900)*2-1)*(a.Half-1), (hash(i*2+901)*2-1)*(a.Half-1)
		if free(a, x, z, 0.6) {
			if i%4 == 0 {
				p.Of(Stone).Ball(x, 0.02, z, 0.2+0.15*hash(i), 0.12, 0.2, 0xb9b9c4)
			} else {
				flowers(p.At(x, 0, z), i, 0.4, 3)
			}
		}
	}
	// home
	h := p.Inked(0.05).At(6, 0, a.Half+15)
	h.Of(Brick).Box(0, 8, 4, 19, 9, 5, 0xe9cfa6)
	h.Of(Wood).At(0, 17, 2).Pitch(0.6).Box(0, 2.6, 0, 20.5, 0.35, 5.4, 0xb5523f)
	for i := range 4 {
		x := -14 + float64(i)*9.3
		for _, y := range []float64{4.5, 12} {
			if i == 2 && y < 5 {
				continue
			}
			h.Box(x, y, -1.05, 2, 2, 0.15, 0xffffff)
			h.Of(Glass).Box(x, y, -1.12, 1.7, 1.7, 0.15, 0x8fcbea)
			h.Box(x, y, -1.2, 0.09, 1.7, 0.15, 0xffffff)
			h.Box(x, y, -1.2, 1.7, 0.09, 0.15, 0xffffff)
			h.Box(x, y-2.2, -1.4, 2.2, 0.2, 0.45, 0xc9603f)
		}
	}
	h.Box(4.6, 3.6, -1.05, 1.9, 3.8, 0.15, 0xffffff)
	h.Of(Wood).Box(4.6, 3.5, -1.15, 1.6, 3.5, 0.15, 0x3f88d8)
	h.Of(Metal).Ball(5.8, 3.4, -1.4, 0.16, 0.16, 0.16, 0xf7d23e)
	for i := range 40 { // the fence next door, and the trees behind it
		x := -40 + float64(i)*2
		p.Of(Wood).Box(x, 3.2, -a.Half-6, 0.85, 3.2, 0.15, 0xf0e2c4)
		p.Of(Wood).Cone(x, 6.8, -a.Half-6, 0.85, 0.45, 0xf0e2c4)
	}
	for i := range 34 {
		t := float64(i) / 34 * 2 * math.Pi
		q := a.Half + 16 + 16*hash(i)
		if x, z := math.Sin(t)*q, -math.Cos(t)*q; z < a.Half+4 {
			tree(p, x, z, 11+7*hash(i*3), i, 0x3f8a42, 0x86c95a)
		}
	}
	for i := range 14 {
		t := float64(i) / 14 * 2 * math.Pi
		p.Of(Leaves).Ball(math.Sin(t)*86, -6, -math.Cos(t)*86, 26, 13+8*hash(i), 26, 0x6fae78)
	}
}

func city(p Pen, a *game.Arena) {
	for i := range 130 {
		t, q := float64(i)*2.4, a.Half+17+math.Sqrt(float64(i))*8.5
		w, d, h := 4+4*hash(i), 4+4*hash(i+500), -16+34*hash(i*3)*math.Min(1, q/80)
		x, z := math.Cos(t)*q, math.Sin(t)*q
		c := Color(0x2c2a5c).Mix(0x5a3f7a, hash(i*7))
		p.Of(City).Box(x, h/2-25, z, w, h/2+25, d, c)
		if i%3 == 0 {
			p.Of(Metal).Rod(v(x, h, z), v(x, h+4, z), 0.12, 0x6a608c)
			p.Of(Lit).Ball(x, h+4.1, z, 0.25, 0.25, 0.25, 0xff5a5a)
		}
	}
	// signs on the tall ones nearby
	sign := func(x, y, z, yaw float64, c Color, fish bool) {
		q := p.At(x, y, z).Yaw(yaw)
		q.Of(City).Box(0, -23, 4.5, 6, 32, 4, 0x34305f)
		q.Box(0, 0, 0.2, 4.4, 2.6, 0.2, 0x17152f)
		q = q.Of(Lit)
		if fish {
			q.Ball(0.5, 0, 0, 1.7, 0.95, 0.12, c)
			q.Thorn(v(-2.9, 0, 0), v(-0.6, 0, 0), 1.0, c)
			q.Ball(1.3, 0.25, -0.1, 0.2, 0.2, 0.1, 0x17152f)
		} else { // a paw
			q.Ball(0, -0.6, 0, 1.15, 0.9, 0.12, c)
			for i := range 4 {
				k := float64(i) - 1.5
				q.Ball(k*0.85, 0.85-math.Abs(k)*0.32, 0, 0.36, 0.5, 0.12, c)
			}
		}
		for _, s := range []float64{-1, 1} {
			q.Box(s*4.2, 0, -0.05, 0.08, 2.4, 0.06, 0x59f0e0)
			q.Box(0, s*2.4, -0.05, 4.2, 0.08, 0.06, 0x59f0e0)
		}
		p.B.Lights = append(p.B.Lights, Light{At: q.M.On(v(0, 0, -4)), Color: c.RGB(), Far: 26})
	}
	sign(-6, 9, -a.Half-12, math.Pi, 0xff6fa8, true)
	sign(a.Half+13, 8, 4, -math.Pi/2, 0xffb04a, false)
	sign(-a.Half-13, 10, -6, math.Pi/2, 0x7a9cff, true)
	// a line of washing
	var on game.Solid
	for _, s := range a.Solids {
		if s.Kind == "roof" {
			on = s
		}
	}
	from, to := v(on.Min.X+0.3, on.Max.Y+4.6, on.Max.Z-0.3), v(on.Max.X-0.3, on.Max.Y+4.6, on.Max.Z-0.3)
	for _, e := range []V{from, to} {
		p.Of(Metal).Rod(v(e.X, on.Max.Y, e.Z), e, 0.07, 0x8a86a8)
	}
	for i := range 20 {
		k := func(i int) V { t := float64(i) / 20; return from.To(to, t).Up(-2 * t * (1 - t)) }
		p.Rod(k(i), k(i+1), 0.02, 0xe8e4f5)
		if i%3 == 1 {
			q := k(i)
			c := []Color{0xff9ab8, 0x9ad8ff, 0xffe08a, 0xc4b0ff}[i/3%4]
			p.Of(Cloth).Box(q.X, q.Y-0.65, q.Z, 0.5, 0.62, 0.04, c)
		}
	}
}

func space(p Pen, a *game.Arena) {
	p.Of(Regolith).Box(0, -0.5, 0, 140, 0.5, 140, 0xb0b1c9)
	for i := range 26 { // craters
		x, z, r := (hash(i*2+40)*2-1)*(a.Half-3), (hash(i*2+41)*2-1)*(a.Half-3), 0.7+1.6*hash(i*3)
		if free(a, x, z, r) {
			p.Of(Regolith).Ring(x, -0.04, z, r, 1.9, 0xb9bace)
			p.Of(Regolith).Can(x, 0.004, z, r*0.93, 0.008, 0x86879f)
		}
	}
	for i := range 120 {
		x, z := (hash(i*2+300)*2-1)*(a.Half-1), (hash(i*2+301)*2-1)*(a.Half-1)
		if free(a, x, z, 0.3) {
			q := 0.08 + 0.2*hash(i)*hash(i+3)
			p.Of(Stone).Yaw(float64(i)).Soft(x*math.Cos(float64(i))+z*math.Sin(float64(i)), q*0.4, -x*math.Sin(float64(i))+z*math.Cos(float64(i)), q, q*0.7, q*1.2, 0x9a9bb5)
		}
	}
	for i := range 40 {
		t := float64(i) / 40 * 2 * math.Pi
		q := 60 + 50*hash(i)
		p.Of(Regolith).Soft(math.Cos(t)*q, -2, math.Sin(t)*q, 14, 6+13*hash(i*5), 12, 0x8a8ba8)
	}
	// somebody was here before
	f := p.Inked(0.03).At(a.Middle.X+1.5, a.Middle.Y, a.Middle.Z)
	f.Of(Metal).Rod(v(0, 0, 0), v(0, 3.2, 0), 0.045, 0xe8ecf5)
	f.Of(Cloth).Box(0.85, 2.6, 0, 0.8, 0.5, 0.03, 0xff7f9f)
	for i := range 4 {
		k := float64(i) - 1.5
		f.Ball(0.85+k*0.17, 2.75-math.Abs(k)*0.07, 0, 0.065, 0.09, 0.06, 0xffffff)
	}
	f.Ball(0.85, 2.48, 0, 0.21, 0.16, 0.06, 0xffffff)
}

func woods(p Pen, a *game.Arena) {
	p.Of(Grass).Box(0, -0.5, 0, 90, 0.5, 90, 0xb59a48)
	grass(p, a, int(16*a.Half*a.Half), 0x9a8a3a, 0xe0b04f)
	for i := range 700 { // leaves on the ground
		x, z := (hash(i*2+70)*2-1)*(a.Half-1), (hash(i*2+71)*2-1)*(a.Half-1)
		if free(a, x, z, 0.1) {
			p.Of(Leaves).At(x, 0.03+0.03*hash(i), z).Yaw(hash(i)*6).Roll(hash(i+1)*0.6-0.3).Ball(0, 0, 0, 0.14, 0.012, 0.09, []Color{0xe0662f, 0xf2a83f, 0xc9432f, 0xf7d060}[i%4])
		}
	}
	for i := range 40 {
		x, z := (hash(i*2+170)*2-1)*(a.Half-2), (hash(i*2+171)*2-1)*(a.Half-2)
		if free(a, x, z, 0.4) {
			for k := range 3 {
				toadstool(p.At(x+hash(i+k)*0.6, 0, z+hash(i*3+k)*0.6), 0.12+0.14*hash(i*5+k), []Color{0xe8483f, 0xe8c79a}[i%2])
			}
		}
	}
	for i := range 60 {
		t := float64(i) / 60 * 2 * math.Pi
		q := a.Half + 8 + 26*hash(i)
		tree(p, math.Sin(t)*q, -math.Cos(t)*q, 13+10*hash(i*3), i, 0xa8442f, 0xf0a040)
	}
	// everything it has taken, in heaps by the door
	h := p.Inked(0.025)
	for _, s := range a.Solids {
		if s.Kind == "trunk" {
			h = h.At(s.Mid().X, 0, s.Mid().Z+2)
		}
	}
	for i := range 26 {
		s := 1.0
		if i%2 == 0 {
			s = -1
		}
		k := float64(i / 2)
		x, y, z := s*(2.9+hash(i)*1.7), 0.25+0.3*math.Floor(k/5), 2.1+hash(i*3)*1.6
		c := []Color{0xff6f91, 0x5fc4e8, 0xffd84a, 0x8fd06a, 0xb39cf0}[i%5]
		switch i % 3 {
		case 0:
			h.Of(Wool).Ball(x, y, z, 0.3, 0.3, 0.3, c)
		case 1:
			fish(h.At(x, y, z).Yaw(hash(i)*6), 0.36, c)
		default:
			h.Of(Metal).Ball(x, y, z, 0.2, 0.2, 0.2, 0xf7d23e)
		}
	}
	_ = vec.Ident
}

func fish(p Pen, r float64, c Color) {
	p.Ball(0, 0, 0, r*0.35, r*0.55, r, c)
	p.Thorn(v(0, 0, r*1.55), v(0, 0, r*0.6), r*0.5, c)
	b := p
	b.Ink = 0
	for _, s := range []float64{-1, 1} {
		b.Ball(s*r*0.27, r*0.12, -r*0.55, r*0.08, r*0.12, r*0.12, 0x14121f)
	}
}
