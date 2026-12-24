package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

func init() {
	for name, l := range indoors {
		looks[name] = l
	}
}

// indoors is the light in the rooms of the house. The walls take the colour of the horizon, and the ceiling that of the
// zenith, see walls.
var indoors = map[string][game.Lights]Look{
	"kitchen": {
		{Zenith: 0xf4ead8, Mid: 0xf0dcb8, Horizon: 0xe8c898, Sun: v(0.45, 0.8, 0.3), Sunlight: 0xfff0d0, Bright: 1.1, Sky: 0xffe8d0, Ground: 0xb09878, Ambient: 0.6, Fog: 0xf0dcc0, Haze: 0.005, Ink: 0x2a1a20},
		{Zenith: 0x5a4a78, Mid: 0xd98a6a, Horizon: 0xe8946a, Sun: v(-0.6, 0.5, 0.35), Sunlight: 0xffb070, Bright: 1.35, Sky: 0xd0a0b0, Ground: 0xa07860, Ambient: 0.6, Fog: 0xe0a080, Haze: 0.005, Ink: 0x2a1626},
		{Zenith: 0x141a34, Mid: 0x223058, Horizon: 0x2c4470, Sun: v(0.35, 0.8, -0.4), Sunlight: 0xb8d0ff, Bright: 0.95, Sky: 0x6480b8, Ground: 0x5a5a78, Ambient: 0.62, Fog: 0x24345c, Haze: 0.007, Ink: 0x0a0e20},
	},
	"laundry": {
		{Zenith: 0xe4f0f4, Mid: 0xb8dce4, Horizon: 0x8cc4d0, Sun: v(0.4, 0.85, 0.3), Sunlight: 0xf4faff, Bright: 1.0, Sky: 0xc8e8f4, Ground: 0x88a8b0, Ambient: 0.6, Fog: 0xc0e0e8, Haze: 0.006, Ink: 0x142430},
		{Zenith: 0xf0dce8, Mid: 0xe8b8cc, Horizon: 0xd894b4, Sun: v(-0.5, 0.75, 0.35), Sunlight: 0xffe4e0, Bright: 1.05, Sky: 0xf0c8e0, Ground: 0xa8889c, Ambient: 0.6, Fog: 0xe8c4d4, Haze: 0.006, Ink: 0x2c1628},
		{Zenith: 0x1a2438, Mid: 0x24405c, Horizon: 0x2c5a70, Sun: v(0.2, 0.9, -0.3), Sunlight: 0xc8f0ff, Bright: 0.9, Sky: 0x5a90b0, Ground: 0x4a6078, Ambient: 0.62, Fog: 0x28485c, Haze: 0.01, Ink: 0x0a1420},
	},
	"vet": {
		{Zenith: 0xf0f8f4, Mid: 0xd0ece0, Horizon: 0xa8dcc8, Sun: v(0.3, 0.9, 0.25), Sunlight: 0xf8fff8, Bright: 1.0, Sky: 0xd8f4e8, Ground: 0x98b4a8, Ambient: 0.62, Fog: 0xd0ece4, Haze: 0.007, Ink: 0x14282c},
		{Zenith: 0xe0e4f8, Mid: 0xb8c4ec, Horizon: 0x94a4e0, Sun: v(-0.3, 0.9, 0.3), Sunlight: 0xf4f4ff, Bright: 1.0, Sky: 0xd0d8f8, Ground: 0x9098b8, Ambient: 0.62, Fog: 0xc4ccec, Haze: 0.007, Ink: 0x181a34},
		{Zenith: 0x10241c, Mid: 0x1c3c34, Horizon: 0x24544a, Sun: v(0.25, 0.9, -0.3), Sunlight: 0xc8ffe0, Bright: 0.85, Sky: 0x609884, Ground: 0x4a6a64, Ambient: 0.6, Fog: 0x1c4038, Haze: 0.013, Ink: 0x08160f},
	},
	"aquarium": {
		{Zenith: 0x7ee0f0, Mid: 0x38a8d8, Horizon: 0x1c78b8, Sun: v(0.25, 0.92, 0.2), Sunlight: 0xd8ffff, Bright: 0.95, Sky: 0x78d0f0, Ground: 0x6890a0, Ambient: 0.62, Fog: 0x2888c0, Haze: 0.014, Ink: 0x061c34},
		{Zenith: 0x60c8b0, Mid: 0x2a9080, Horizon: 0x186858, Sun: v(-0.3, 0.9, 0.2), Sunlight: 0xf0ffc8, Bright: 1.0, Sky: 0x70c8a8, Ground: 0x708868, Ambient: 0.62, Fog: 0x207868, Haze: 0.016, Ink: 0x04201c},
		{Zenith: 0x3a3a98, Mid: 0x242070, Horizon: 0x180f4c, Sun: v(0.2, 0.92, -0.3), Sunlight: 0xc8b8ff, Bright: 1.05, Sky: 0x6868d0, Ground: 0x504880, Ambient: 0.68, Fog: 0x20186a, Haze: 0.014, Ink: 0x08061c},
	},
	"christmas": {
		{Zenith: 0x3a1c28, Mid: 0x6a2c30, Horizon: 0x8a3c34, Sun: v(0.45, 0.75, 0.4), Sunlight: 0xffd098, Bright: 1.35, Sky: 0xd09078, Ground: 0x9a6048, Ambient: 0.6, Fog: 0x6a3430, Haze: 0.005, Ink: 0x1c0a14},
		{Zenith: 0xe8e4f0, Mid: 0xc4d8d0, Horizon: 0x5a9478, Sun: v(-0.45, 0.8, 0.3), Sunlight: 0xfff4e4, Bright: 1.3, Sky: 0xdce8f0, Ground: 0x98a088, Ambient: 0.58, Fog: 0xb8ccc0, Haze: 0.005, Ink: 0x142420},
		{Zenith: 0x141838, Mid: 0x20305c, Horizon: 0x2c4478, Sun: v(0.4, 0.8, -0.35), Sunlight: 0xc4d4ff, Bright: 1.0, Sky: 0x7088c8, Ground: 0x6a5870, Ambient: 0.62, Fog: 0x24345c, Haze: 0.007, Ink: 0x0a0e20},
	},
}

// box6 paints the long sides of a box in the direction that it goes.
func alongX(h V) bool { return h.X > h.Z }

// inside draws the solids that only the rooms have.
func inside(p Pen, a *game.Arena, s game.Solid, n int) {
	m, h := s.Mid(), s.Size().Mul(0.5)
	r, top, high := h.X, s.Max.Y, s.Max.Y-s.Min.Y
	bare := p
	bare.Ink = 0
	at, on := p.At(m.X, s.Min.Y, m.Z), bare.At(m.X, top, m.Z)
	pick := func(c ...Color) Color { return c[n%len(c)] }
	bright := []Color{0xe8483f, 0x3f9fd8, 0xf7c23e, 0x5fae57, 0xb06ad0, 0xf08a3a}
	switch s.Kind {
	// the kitchen
	case "counter":
		at.Of(Wood).Box(0, h.Y-0.5, 0, h.X, h.Y-0.5, h.Z, 0x8a5a3a)
		bare.Of(Stone).Box(m.X, top-0.5, m.Z, h.X, 0.5, h.Z, 0xd4c4b0)
	case "tiles", "lockers", "panel", "paper":
		c := map[string]Color{"tiles": 0xf0f4f0, "lockers": 0x8ab8c8, "panel": 0xe8f0ec, "paper": 0xa83a3a}[s.Kind]
		switch s.Kind {
		case "tiles":
			at.Of(Brick).Box(0, h.Y, 0, h.X, h.Y, h.Z, c)
			at.Of(Wood).Box(0, high-0.12, 0, h.X+0.06, 0.12, h.Z+0.06, 0x9a6a44)
		case "panel":
			at.Box(0, h.Y, 0, h.X, h.Y, h.Z, c)
			at.Box(0, 0.7, 0, h.X+0.05, 0.12, h.Z+0.05, 0x4aa890)
			at.Box(0, 0.15, 0, h.X+0.06, 0.15, h.Z+0.06, 0x7a8a90)
			at.Box(0, high-0.08, 0, h.X+0.06, 0.08, h.Z+0.06, 0x7a8a90)
		default:
			at.Box(0, h.Y, 0, h.X, h.Y, h.Z, c)
			long := h.Z
			if alongX(h) {
				long = h.X
			}
			for k, t := 0, -long+1; t < long; k, t = k+1, t+2 { // doors, or stripes
				d := c.Mix(0xffffff, 0.15+0.15*float64(k%2))
				w, high := 0.88, h.Y*0.85
				if s.Kind == "paper" {
					d, w, high = 0xe8c070, 0.2, h.Y
				}
				if alongX(h) {
					bare.Box(m.X+t, m.Y, m.Z, w, high, h.Z+0.03, d)
				} else {
					bare.Box(m.X, m.Y, m.Z+t, h.X+0.03, high, w, d)
				}
			}
			at.Of(Wood).Box(0, 0.35, 0, h.X+0.08, 0.35, h.Z+0.08, c.Mix(0, 0.35))
			at.Of(Wood).Box(0, high-0.12, 0, h.X+0.08, 0.12, h.Z+0.08, c.Mix(0, 0.35))
		}
	case "tap":
		at.Of(Metal).Can(0, 0.3, 0, r, 0.3, 0xd5deee)
		at.Of(Metal).Can(0, high/2, 0, r*0.55, high/2, 0xc4cadb)
		at.Of(Metal).Rod(v(0, high-0.3, 0), v(0, high+0.3, 2.6), 0.36, 0xd5deee)
		at.Of(Metal).Rod(v(0, high+0.3, 2.6), v(0, high-0.7, 3.1), 0.36, 0xd5deee)
		at.Of(Lit).Ball(r*0.8, high*0.6, 0, 0.3, 0.3, 0.3, 0xe8483f)
		at.Of(Lit).Ball(-r*0.8, high*0.6, 0, 0.3, 0.3, 0.3, 0x3f9fd8)
	case "hob":
		at.Box(0, h.Y, 0, h.X, h.Y, h.Z, 0x26262e)
		bare.Of(Metal).Box(m.X, top-0.08, m.Z, h.X+0.06, 0.05, h.Z+0.06, 0xc4cadb)
	case "breadbox":
		at.Of(Wood).Box(0, h.Y-0.1, 0, h.X, h.Y-0.1, h.Z, 0xc98f4e)
		at.Of(Wood).Box(0, high-0.12, 0, h.X+0.06, 0.12, h.Z+0.06, 0x8a5a32)
		for i := range 6 {
			at.Of(Wood).Box(0, 0.4+float64(i)*0.3, h.Z, h.X*0.9, 0.12, 0.04, 0xe0b070)
		}
		on.Of(Wood).Ball(0, 0.0, 0, h.X*0.7, 0.12, h.Z*0.4, 0xd99a4a)
	case "sugar", "soapbox", "kennel", "present", "block":
		boxes(at, bare.At(m.X, s.Min.Y, m.Z), s.Kind, h, high, n)
	case "board":
		at.Of(Wood).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0xd9a566)
		on.Of(Leaves).Can(-h.X*0.4, 0.05, 0.2, 0.5, 0.05, 0xf07a2b)
		on.Of(Leaves).Can(0.4, 0.05, -0.5, 0.5, 0.05, 0xf07a2b)
		on.Of(Metal).At(h.X*0.3, 0.05, 0.5).Yaw(0.5).Soft(0, 0, 0, 1, 0.04, 0.2, 0xd5deee)
	case "jar", "bottle", "amphora":
		c := pick(bright...)
		if s.Kind == "amphora" {
			for i := range 5 {
				k := float64(i) / 4
				at.Can(0, high*(0.1+0.2*float64(i)), 0, r*(0.62+0.38*math.Sin(math.Pi*(k*0.8+0.15))), high*0.1+0.02, 0xc9724a)
			}
			at.Ring(0, high*0.62, 0, r*0.95, 0.4, 0xf0d9ae)
			break
		}
		if s.Kind == "jar" { // with a cork, and something in it
			at.Of(Glass).Can(0, high*0.42, 0, r, high*0.42, c.Mix(0xffffff, 0.35))
			at.Of(Wood).Can(0, high*0.92, 0, r*0.85, high*0.08, 0xc98f4e)
			at.Of(Cloth).Can(0, high*0.45, 0, r+0.03, high*0.16, 0xfff6ea)
			break
		}
		at.Can(0, high*0.36, 0, r, high*0.36, c)
		at.Cone(0, high*0.72+high*0.09, 0, r, high*0.12, c)
		at.Can(0, high*0.9, 0, r*0.5, high*0.1, 0xfff6ea)
		at.Can(0, high*0.36, 0, r+0.03, high*0.16, 0xffffff)
	case "plates", "sponge":
		if s.Kind == "sponge" {
			at.Of(Regolith).Can(0, h.Y, 0, r, h.Y, pick(0xf0a050, 0xe87a9a, 0xb08ae0))
			break
		}
		for i := range 4 {
			k := float64(i)
			at.Of(Metal).Can(0, high*(0.12+0.22*k), 0, r*(0.8+0.03*k), high*0.06, 0xd8e4f0)
			at.Of(Metal).Can(0, high*(0.22+0.22*k), 0, r, high*0.05, 0xffffff)
		}
		on.Ring(0, 0.0, 0, r*0.8, 0.2, pick(0x3f9fd8, 0xe8483f, 0x5fae57))
	case "cereal":
		c := pick(bright...)
		at.Box(0, h.Y, 0, h.X, h.Y, h.Z, c)
		x, z := h.X*0.75, h.Z*0.75
		at.Box(0, high*0.62, 0, x, high*0.2, h.Z+0.03, 0xfff6ea)
		at.Box(0, high*0.62, 0, h.X+0.03, high*0.2, z, 0xfff6ea)
		for _, k := range []float64{-1, 1} { // a fish on both sides
			if alongX(h) {
				fish(bare.At(m.X, m.Y+high*0.12, m.Z+k*(h.Z+0.05)).Yaw(math.Pi/2), 0.7, 0xf08a3a)
			} else {
				fish(bare.At(m.X+k*(h.X+0.05), m.Y+high*0.12, m.Z), 0.7, 0xf08a3a)
			}
		}
	case "mug":
		c := pick(bright...)
		at.Can(0, h.Y, 0, r, h.Y, c)
		on.Can(0, 0.0, 0, r*0.86, 0.02, 0x5a3520)
		on.Ring(0, 0.01, 0, r*0.93, 0.5, c.Mix(0xffffff, 0.3))
		at.At(r, h.Y, 0).Pitch(math.Pi/2).Ring(0, 0, 0, high*0.32, 0.8, c)
		at.Can(0, high*0.5, 0, r+0.02, high*0.1, 0xffffff)
	// the laundry room
	case "washer", "dryer":
		way := v(0, 0, 1)
		for i := range a.Zones { // a dryer looks where it blows
			if z := &a.Zones[i]; z.Kind == game.Wind && z.Pos.Sub(m.Flat()).Len() < 2.5 {
				way = z.Way
			}
		}
		at.Of(Metal).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0xf0f4f8)
		at.Of(Metal).Box(0, high-0.1, 0, h.X+0.05, 0.1, h.Z+0.05, 0xc4cadb)
		q := at.Yaw(vec.Yaw(way))
		q.Of(Metal).At(0, high*0.45, -h.Z).Pitch(math.Pi/2).Ring(0, 0, 0, 1.25, 1.1, 0xa8b4c8)
		c := Color(0x4fa8d8)
		if s.Kind == "dryer" {
			c = 0xf08a4a
		}
		q.Of(Glass).Ball(0, high*0.45, -h.Z, 1.1, 1.1, 0.25, c)
		b := q
		b.Ink = 0
		b.Box(0, high*0.87, -h.Z, h.X*0.9, 0.28, 0.04, 0x3a4458)
		b.Of(Lit).Ball(1.3, high*0.87, -h.Z-0.05, 0.14, 0.14, 0.06, 0x59e08a)
		b.Of(Metal).Ball(-1.3, high*0.87, -h.Z-0.05, 0.2, 0.2, 0.12, 0xffffff)
	case "socks":
		for i := range 26 {
			t, q := float64(i)*2.4, r*0.85*math.Sqrt(float64(i)/26)
			sock(at.At(math.Cos(t)*q, high*(1-0.6*q/r)-0.12, math.Sin(t)*q).Yaw(hash(i+n)*6).Pitch(0.3-0.6*hash(i*3+n)), 0.62, bright[(i+n)%6])
		}
		at.Of(Cloth).Ball(0, 0, 0, r, high*0.9, r, 0x8a8ab8)
	case "sheet":
		c := pick(0xffffff, 0xffd0dc, 0xc8e4ff, 0xfff0b8)
		long := h.Z
		if alongX(h) {
			long = h.X
		}
		for k, t := 0, -long+0.5; t < long; k, t = k+1, t+1 {
			w := 0.1 + 0.2*float64(k%2) // folds
			x, z := t, 0.0
			sx, sz := 0.52, h.Z-w
			if !alongX(h) {
				x, z, sx, sz = z, x, h.X-w, sx
			}
			at.Of(Cloth).Box(x, h.Y, z, sx, h.Y-0.1, sz, c)
		}
		end := v(long, high+0.1, 0)
		if !alongX(h) {
			end = v(0, high+0.1, long)
		}
		at.Of(Metal).Rod(v(-end.X, end.Y, -end.Z), end, 0.08, 0xc4cadb)
	case "towels":
		for i := range 3 {
			at.Of(Cloth).Soft(0, high*(0.17+0.33*float64(i)), 0, h.X, high*0.17, h.Z, []Color{0xff9ab8, 0x8fd8c8, 0xffe08a, 0xa8b8ff}[(n+i)%4])
		}
	// the vet
	case "door":
		at.Of(Glass).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0x8fd8d0)
		at.Of(Metal).Box(0, 0.1, 0, h.X, 0.1, h.Z+0.05, 0xc4cadb)
		at.Of(Metal).Box(0, high-0.1, 0, h.X, 0.1, h.Z+0.05, 0xc4cadb)
		q := bare.At(m.X, m.Y+0.2, m.Z)
		if !alongX(h) {
			q = q.Yaw(math.Pi / 2)
		}
		w := math.Min(h.X, h.Z) + 0.03
		q.Box(0, 0, 0, 0.18, 0.55, w, 0xffffff) // a cross
		q.Box(0, 0, 0, 0.55, 0.18, w, 0xffffff)
	case "trolley":
		at.Of(Metal).Box(0, high-0.1, 0, h.X, 0.1, h.Z, 0xd5deee)
		at.Of(Metal).Box(0, 0.45, 0, h.X*0.9, 0.05, h.Z*0.9, 0xa8b4c8)
		on.Of(Cloth).Box(0, 0.01, 0, h.X*0.8, 0.02, h.Z*0.8, 0x8fd8c8)
		for _, x := range []float64{-1, 1} {
			for _, z := range []float64{-1, 1} {
				at.Of(Metal).Rod(v(x*(h.X-0.15), 0.2, z*(h.Z-0.15)), v(x*(h.X-0.15), high-0.1, z*(h.Z-0.15)), 0.07, 0xc4cadb)
				at.Ball(x*(h.X-0.15), 0.14, z*(h.Z-0.15), 0.14, 0.14, 0.14, 0x2a2f3a)
			}
		}
	case "cabinet":
		at.Of(Metal).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0xf4f8f8)
		for _, k := range []float64{-1, 1} {
			q := bare.At(m.X, m.Y, m.Z+k*h.Z)
			q.Of(Glass).Box(-h.X*0.5, 0.35, 0, h.X*0.42, high*0.3, 0.04, 0x8fcbea)
			q.Of(Glass).Box(h.X*0.5, 0.35, 0, h.X*0.42, high*0.3, 0.04, 0x8fcbea)
			q.Box(0, -high*0.33, 0, h.X*0.9, 0.3, 0.04, 0x4aa890)
		}
		for i := range 4 {
			on.Can(-h.X*0.7+float64(i)*0.65, 0.25, 0, 0.2, 0.25, bright[(i+n)%6])
		}
	case "stool":
		at.Of(Metal).Can(0, high*0.45, 0, 0.12, high*0.45, 0xc4cadb)
		at.Of(Metal).Can(0, 0.06, 0, r*0.85, 0.06, 0xa8b4c8)
		at.Of(Cloth).Can(0, high-0.13, 0, r, 0.13, 0x3f9f8f)
	case "scales":
		at.Of(Metal).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0xa8b4c8)
		on.Box(0, 0, 0, h.X*0.9, 0.015, h.Z*0.85, 0x3a4458)
		on.Of(Lit).Box(h.X*0.6, 0.02, 0, 0.25, 0.015, 0.45, 0x59e08a)
	case "bin":
		at.Of(Metal).Can(0, h.Y-0.1, 0, r*0.94, h.Y-0.1, 0x7a8a90)
		at.Of(Metal).Can(0, high-0.1, 0, r, 0.1, 0xf0c23c)
	// the aquarium
	case "glass": // only the frame can be seen
		long := h.Z
		if alongX(h) {
			long = h.X
		}
		for t := -long; t <= long+0.1; t += long / 4 {
			x, z := 0.0, t
			if alongX(h) {
				x, z = z, x
			}
			at.Of(Metal).Box(x, high*0.65, z, 0.35, high*0.65, 0.35, 0x2c3a50)
		}
		at.Of(Metal).Box(0, 0.35, 0, h.X, 0.35, h.Z, 0x2c3a50)
		for i := range 14 {
			x, z := (hash(i+n*9)*2-1)*h.X, (hash(i*3+n*9)*2-1)*h.Z
			at.Of(Stone).Ball(x, 0.4, z, 0.9, 0.7+hash(i), 0.9, 0x5a7088)
		}
	case "castle":
		at.Of(Brick).Box(0, h.Y, 0, h.X, h.Y, h.Z, 0xd8b8c8)
		for i := range 12 {
			k := float64(i%3) - 1
			x, z := k*1.2, h.Z-0.2
			if i%4 > 1 {
				x, z = z, x
			}
			if i%2 == 0 {
				x, z = -x, -z
			}
			at.Of(Brick).Box(x, high+0.2, z, 0.3, 0.2, 0.2, 0xd8b8c8)
		}
		for _, k := range []float64{-1, 1} {
			bare.Ball(m.X, 0.6, m.Z+k*h.Z, 0.8, 1.1, 0.06, 0x3a2848)
		}
	case "tower":
		at.Of(Brick).Can(0, h.Y, 0, r, h.Y, 0xe8c8d4)
		at.Of(Brick).Can(0, high-0.15, 0, r+0.15, 0.15, 0xc898b0)
		on.Thorn(v(0, 0, 0), v(0, 2.2, 0), r*0.95, 0x6a5ad0)
		bare.Of(Lit).Ball(m.X, high*0.7, m.Z+r, 0.2, 0.35, 0.05, 0xffe08a)
	case "tube":
		at.Of(Metal).Box(0, 0.12, 0, h.X, 0.12, h.Z+0.06, 0x3a5a78)
		tunnel(at, bare.At(m.X, s.Min.Y, m.Z), h, high)
	case "tubetop":
		tunnel(at, bare.At(m.X, s.Min.Y, m.Z), h, high)
	case "chest":
		at.Of(Wood).Box(0, high*0.35, 0, h.X, high*0.35, h.Z, 0x8a5230)
		at.Of(Wood).Soft(0, high*0.8, 0, h.X, high*0.2, h.Z, 0xa0623a)
		for _, x := range []float64{-0.8, 0, 0.8} {
			at.Of(Metal).Box(x*h.X, h.Y, 0, 0.12, h.Y+0.02, h.Z+0.05, 0xf7c23e)
		}
		for i := range 14 {
			bare.Of(Lit).Ball(m.X+(hash(i+n)*2-1)*h.X, 0.1, m.Z+h.Z+0.2+hash(i*3)*0.8, 0.14, 0.07, 0.14, 0xf7d23e)
		}
	case "coral":
		c := pick(0xff6f91, 0xff9a5a, 0xb06ad0, 0xf7c23e, 0x5fd0b0)
		at.Of(Stone).Ball(0, 0, 0, r, 0.6, r, 0x7a6a80)
		for i := range 11 {
			t := float64(i) * 2.4
			q := r * 0.75 * math.Sqrt(float64(i)/11)
			tip := v(math.Cos(t)*q*1.25, high*(1-0.35*q/r)-0.1, math.Sin(t)*q*1.25)
			at.Of(Regolith).Rod(v(math.Cos(t)*q*0.5, 0, math.Sin(t)*q*0.5), tip, 0.2+0.1*hash(i+n), c)
			at.Of(Regolith).Ball(tip.X, tip.Y, tip.Z, 0.32, 0.3, 0.32, c.Mix(0xffffff, 0.25))
		}
	// the living room
	case "engine", "wagon":
		q := at
		for _, k := range a.Movers {
			if k.I < len(a.Solids) && a.Solids[k.I].Mid() == m {
				q = at.Yaw(vec.Yaw(k.Way))
			}
		}
		train(q, s.Kind == "engine", n)
	case "fir":
		at.Of(Bark).Can(0, h.Y, 0, r*0.75, h.Y, 0x7a4d2e)
		at.Of(Wood).Can(0, 0.35, 0, r, 0.35, 0xc9432f)
		for i := range 6 { // the tree is only so wide as to leave room for the way up
			y := 3.2 + float64(i)*2.2
			at.Of(Leaves).Cone(0, y+1.2, 0, 1.75-0.18*float64(i), 1.7, Color(0x2f7a48).Mix(0x4fa860, float64(i)/6))
		}
		on.Of(Lit).Rod(v(0, 0, 0), v(0, 1.2, 0), 0.1, 0xffe26a)
		for i := range 5 {
			on.Of(Lit).At(0, 1.7, 0).Roll(float64(i)*2*math.Pi/5).Thorn(v(0, 0, 0), v(0, 1.1, 0), 0.35, 0xffe26a)
		}
	case "branch":
		for i := range 9 {
			t := float64(i) * 0.698
			at.Of(Leaves).Thorn(v(math.Cos(t)*r*0.2, high*0.5, math.Sin(t)*r*0.2), v(math.Cos(t)*(r+0.4), high*0.2-0.15, math.Sin(t)*(r+0.4)), 0.55, Color(0x3a8a50).Mix(0x5fb870, hash(i+n)))
		}
		at.Of(Leaves).Can(0, h.Y, 0, r*0.9, h.Y, 0x4a9a5c)
		for i := range 4 {
			t := float64(i)*1.57 + 0.5
			at.Of(Metal).Ball(math.Cos(t)*r, -0.25, math.Sin(t)*r, 0.2, 0.2, 0.2, bright[(i+n)%6])
		}
	case "bauble":
		c := pick(0xe8483f, 0xf7c23e, 0x3f9fd8, 0xb06ad0)
		q := at.At(0, high/2, 0)
		for _, k := range a.Movers { // it rolls
			if k.I < len(a.Solids) && a.Solids[k.I].Mid() == m {
				q = q.Yaw(vec.Yaw(k.Way)).Pitch(-m.Dot(k.Way) / r)
			}
		}
		q.Of(Metal).Ball(0, 0, 0, r, high/2, r, c)
		q.Of(Metal).Ring(0, 0, 0, r*0.97, 0.7, 0xffffff)
		q.Of(Metal).Can(0, high*0.5, 0, 0.28, 0.14, 0xf7c23e)
	case "sofa", "sofaback":
		c := Color(0x3f6a9a)
		at.Of(Cloth).Soft(0, h.Y, 0, h.X, h.Y, h.Z, c)
		if s.Kind == "sofa" {
			for _, k := range []float64{-1, 1} {
				on.Of(Cloth).Soft(k*h.X*0.48, -0.08, 0, h.X*0.45, 0.14, h.Z*0.85, c.Mix(0xffffff, 0.2))
			}
			on.Of(Wool).At(h.X*0.7, 0.25, 0.4).Yaw(0.6).Soft(0, 0, 0, 0.5, 0.3, 0.4, 0xe8483f)
		}
	case "book":
		c := pick(0x9a3a4a, 0x3a5a8a, 0x4a7a4a)
		at.Of(Cloth).Box(0, 0.07, 0, h.X, 0.07, h.Z, c)
		at.Of(Cloth).Box(0, high-0.07, 0, h.X, 0.07, h.Z, c)
		at.Box(0.06, h.Y, 0, h.X-0.12, h.Y-0.1, h.Z-0.1, 0xfff6e0)
		at.Of(Cloth).Box(-h.X, h.Y, 0, 0.08, h.Y, h.Z, c)
		on.Of(Metal).Box(0, 0.0, 0, h.X*0.6, 0.012, h.Z*0.12, 0xf7c23e)
	case "walnut":
		at.Of(Bark).Ball(0, h.Y, 0, r, h.Y, r, 0xb07a48)
		at.At(0, h.Y, 0).Pitch(math.Pi/2).Ring(0, 0, 0, r*0.98, 0.5, 0x8a5a32)
	default:
		p.Of(Stone).Box(m.X, m.Y, m.Z, h.X, h.Y, h.Z, 0x9999aa)
	}
}

// tunnel is a frame of ribs. The glass between them is so clean that it cannot be seen.
func tunnel(at, bare Pen, h V, high float64) {
	long := h.Z
	if alongX(h) {
		long = h.X
	}
	for t := -long; t <= long+0.01; t += long / 3 {
		if alongX(h) {
			at.Of(Metal).Box(t, high/2, 0, 0.14, high/2, h.Z, 0x4a7a98)
		} else {
			at.Of(Metal).Box(0, high/2, t, h.X, high/2, 0.14, 0x4a7a98)
		}
	}
	for i := range 8 { // what glitters on it
		k := (hash(i*5)*2 - 1) * long * 0.9
		x, z := k, h.Z
		if !alongX(h) {
			x, z = h.X, k
		}
		bare.Of(Lit).At(x, high*(0.35+0.4*hash(i)), z).Roll(0.6).Box(0, 0, 0, 0.03, high*0.12, 0.03, 0xc8f0ff)
	}
}

// boxes are all the things that are stacked like crates.
func boxes(at, bare Pen, kind string, h V, high float64, n int) {
	bright := []Color{0xe8483f, 0x3f9fd8, 0x5fae57, 0xb06ad0, 0xf08a3a}
	c := bright[n%5]
	switch kind {
	case "sugar":
		at.Of(Stone).Box(0, h.Y, 0, h.X-0.04, h.Y, h.Z-0.04, 0xfffaf0)
	case "soapbox":
		at.Box(0, h.Y, 0, h.X, h.Y, h.Z, c.Mix(0xffffff, 0.15))
		at.Box(0, high*0.55, 0, h.X+0.02, high*0.2, h.Z+0.02, 0xffffff)
		for i := range 6 {
			bare.Of(Lit).Ball((hash(i+n)*2-1)*h.X*0.7, high*(0.45+0.25*hash(i*3+n)), h.Z+0.03, 0.14, 0.14, 0.03, 0x8fdcff)
			bare.Of(Lit).Ball(h.X+0.03, high*(0.45+0.25*hash(i*7+n)), (hash(i*5+n)*2-1)*h.Z*0.7, 0.03, 0.14, 0.14, 0x8fdcff)
		}
	case "kennel":
		at.Box(0, h.Y, 0, h.X, h.Y, h.Z, c.Mix(0xffffff, 0.35))
		at.Box(0, high-0.08, 0, h.X+0.05, 0.08, h.Z+0.05, 0x5a6470)
		for _, k := range []float64{-1, 1} {
			bare.Box(0, h.Y, k*h.Z, h.X*0.75, h.Y*0.7, 0.02, 0x20242c)
			bare.Box(k*h.X, h.Y, 0, 0.02, h.Y*0.7, h.Z*0.75, 0x20242c)
			for i := range 6 {
				t := -0.7 + 0.28*float64(i)
				bare.Of(Metal).Box(t*h.X, h.Y, k*h.Z, 0.03, h.Y*0.7, 0.05, 0xd5deee)
				bare.Of(Metal).Box(k*h.X, h.Y, t*h.Z, 0.05, h.Y*0.7, 0.03, 0xd5deee)
			}
			if n%3 == 0 { // somebody is in there
				for _, s := range []float64{-1, 1} {
					bare.Of(Lit).Ball(s*0.2, h.Y*0.9, k*(h.Z+0.02), 0.09, 0.12, 0.03, 0xffd84a)
				}
			}
		}
	case "present":
		d := bright[(n+2)%5].Mix(0xffffff, 0.55)
		at.Of(Cloth).Box(0, h.Y-0.02, 0, h.X-0.03, h.Y-0.02, h.Z-0.03, c)
		at.Box(0, h.Y, 0, 0.2, h.Y+0.015, h.Z, d)
		at.Box(0, h.Y, 0, h.X, h.Y+0.015, 0.2, d)
		if n%2 == 0 { // a bow
			for _, k := range []float64{-1, 1} {
				at.At(0, high, 0).Yaw(0.7).Roll(k*0.5).Soft(k*0.32, 0.08, 0, 0.3, 0.07, 0.16, d)
			}
		}
	case "block":
		at.Of(Wood).Box(0, h.Y, 0, h.X-0.03, h.Y-0.02, h.Z-0.03, 0xf0d8a8)
		for _, k := range []float64{-1, 1} {
			bare.Box(0, h.Y, k*h.Z, h.X*0.72, h.Y*0.72, 0.03, c)
			bare.Box(k*h.X, h.Y, 0, 0.03, h.Y*0.72, h.Z*0.72, c)
			// a paw on every side
			for _, side := range []bool{false, true} {
				q := bare.At(0, h.Y, k*(h.Z+0.03))
				if side {
					q = bare.At(k*(h.X+0.03), h.Y, 0).Yaw(math.Pi / 2)
				}
				q.Ball(0, -0.12, 0, 0.26, 0.2, 0.03, 0xffffff)
				for i := range 4 {
					j := float64(i) - 1.5
					q.Ball(j*0.2, 0.22-math.Abs(j)*0.08, 0, 0.09, 0.12, 0.03, 0xffffff)
				}
			}
		}
	}
}

// sock lies on its side: a leg, a heel and a foot.
func sock(p Pen, r float64, c Color) {
	p = p.Of(Wool)
	p.Soft(0, 0, -r*0.3, r*0.32, r*0.16, r*0.75, c)
	p.Soft(r*0.35, 0, r*0.55, r*0.62, r*0.16, r*0.32, c)
	p.Soft(0, 0, -r*0.95, r*0.36, r*0.18, r*0.16, 0xffffff)
	p.Ball(r*0.9, 0, r*0.55, r*0.22, r*0.18, r*0.33, 0xffffff)
}

func train(p Pen, first bool, n int) {
	for _, x := range []float64{-1, 1} {
		for _, z := range []float64{-0.5, 0.5} {
			p.Of(Wood).Rod(v(x*0.72, 0.28, z), v(x*0.88, 0.28, z), 0.28, 0x2a2f3a)
		}
	}
	if !first {
		c := []Color{0x3f9fd8, 0xf7c23e, 0x5fae57}[n%3]
		p.Of(Wood).Box(0, 0.7, 0, 0.75, 0.4, 0.85, c)
		p.Of(Wood).Box(0, 1.1, 0, 0.8, 0.09, 0.9, c.Mix(0, 0.25))
		p.Of(Metal).Rod(v(0, 0.4, -0.8), v(0, 0.4, -1.3), 0.07, 0x3a3f52)
		return
	}
	p.Of(Wood).Box(0, 0.45, 0, 0.75, 0.16, 0.9, 0x2a2f3a)
	p.Of(Metal).Rod(v(0, 0.95, 0.2), v(0, 0.95, -0.85), 0.5, 0xc9432f)
	p.Of(Metal).Rod(v(0, 0.95, -0.85), v(0, 0.95, -0.95), 0.54, 0xf7c23e)
	p.Of(Wood).Box(0, 1.1, 0.5, 0.7, 0.55, 0.38, 0x3f8f5a)
	p.Of(Wood).Box(0, 1.68, 0.5, 0.82, 0.08, 0.5, 0xc9432f)
	p.Of(Metal).Can(0, 1.6, -0.5, 0.17, 0.25, 0x2a2f3a)
	p.Of(Metal).Can(0, 1.85, -0.5, 0.26, 0.08, 0xf7c23e)
	eyes(p.At(0, 1.0, -0.97), 0.2, 0.14, 0xffffff)
	p.Of(Metal).Thorn(v(0, 0.35, -0.7), v(0, 0.1, -1.15), 0.5, 0xf7c23e)
	p.Light(v(0, 1, -1.2), 1.2, 0xffe08a, 0.4)
}

// walls are those of the big room that everything stands in. They shine by themselves, or they would keep out the light.
func walls(p Pen, a *game.Arena, floor, high, away float64) float64 {
	l := LookOf(a)
	q := p.Of(Lit)
	w := a.Half + away
	for _, k := range []float64{-1, 1} {
		q.Box(k*(w+1), floor+high/2, 0, 1, high/2, w, l.Horizon)
		q.Box(0, floor+high/2, k*(w+1), w, high/2, 1, l.Horizon.Mix(0, 0.08))
		q.Box(k*(w-0.2), floor+1.5, 0, 0.4, 1.5, w, l.Horizon.Mix(0xffffff, 0.35))
		q.Box(0, floor+1.5, k*(w-0.2), w, 1.5, 0.4, l.Horizon.Mix(0xffffff, 0.3))
	}
	q.Box(0, floor+high+1, 0, w, 1, w, l.Zenith)
	return w
}

// window has the sky of the time of day behind it.
func window(p Pen, wide, high float64, sky, low Color) {
	p.Box(0, 0, 0, wide+0.6, high+0.6, 0.3, 0xfff6ea)
	q := p.Of(Lit)
	for i := range 5 {
		k := float64(i)
		q.Box(0, high*(-0.8+0.4*k), -0.3, wide, high*0.2, 0.1, low.Mix(sky, k/4))
	}
	p.Box(0, 0, -0.45, 0.25, high, 0.15, 0xfff6ea)
	p.Box(0, 0, -0.45, wide, 0.25, 0.15, 0xfff6ea)
}

var outdoors = [game.Lights][2]Color{{0x5aa8f0, 0xd8f0ff}, {0x6a5ac0, 0xffb070}, {0x0c1440, 0x3a5a98}}

func kitchen(p Pen, a *game.Arena) {
	l := LookOf(a)
	const floor = -24
	w := walls(p, a, floor, 66, 26)
	q := p.Of(Lit)
	q.Box(0, floor-1, 0, w, 1, w, l.Horizon.Mix(0x40302a, 0.6))
	for i := range 144 { // the floor, far below
		x, z := float64(i%12)-5.5, float64(i/12)-5.5
		if (i+i/12)%2 == 0 {
			q.Box(x*w/6, floor+0.02, z*w/6, w/12, 0.03, w/12, l.Horizon.Mix(0xffffff, 0.2))
		}
	}
	for i := range 6 { // cupboards on the wall
		x := -40 + float64(i)*16
		c := l.Horizon.Mix(0x3f8f8f, 0.55)
		q.Box(x, 28, -w+4, 7.6, 9, 4, c)
		q.Box(x, 28, -w+8.1, 6.4, 7.8, 0.15, c.Mix(0xffffff, 0.18))
		q.Ball(x+5, 22, -w+8.6, 0.7, 0.7, 0.5, 0xf7d23e)
	}
	q.Box(w-9, 8, -14, 9, 32, 12, l.Horizon.Mix(0xe8f0f4, 0.75)) // the fridge
	q.Box(w-18.2, 20, -14, 0.2, 0.3, 12, l.Horizon.Mix(0, 0.4))
	q.Box(w-18.8, 26, -5, 0.5, 4, 0.5, 0xc4cadb)
	q.Box(w-18.8, 8, -5, 0.5, 8, 0.5, 0xc4cadb)
	for i := range 5 { // magnets, and a drawing
		fish(q.At(w-18.3, 12+float64(i%3)*3.5, -22+float64(i)*2.6), 1, []Color{0xff6f91, 0xf7c23e, 0x5fc4e8, 0x8fd06a, 0xb06ad0}[i])
	}
	sky := outdoors[a.Light]
	window(p.At(-w+0.6, 18, 6).Yaw(math.Pi/2), 14, 11, sky[0], sky[1])
	window(p.At(4, 18, w-0.6), 18, 11, sky[0], sky[1])
	for i := range 3 { // lamps
		x := -18 + float64(i)*18
		p.Of(Metal).Rod(v(x, 24, 0), v(x, 42, 0), 0.12, 0x2a2f3a)
		q.Cone(x, 23.5, 0, 4, 2, 0xe8a03a)
		q.Ball(x, 21.8, 0, 1.4, 1.2, 1.4, 0xfff0c0)
	}
	for _, s := range a.Solids { // the plug hole
		if s.Kind == "tap" {
			c := s.Mid()
			p.Of(Metal).Box(c.X, -10, c.Z+4.5, 7, 1, 6, 0x9fb0c9)
			q.Box(c.X, -8.6, c.Z+4.5, 7, 0.3, 6, 0x6fd0ff)
			for i := range 30 {
				q.Ball(c.X+(hash(i)*2-1)*5.5, -8.3, c.Z+4.5+(hash(i*3)*2-1)*4.5, 0.6+hash(i*5), 0.4, 0.6+hash(i*5), 0xf4fcff)
			}
		}
	}
	for i := range 160 { // crumbs
		x, z := (hash(i*2+40)*2-1)*(a.Half-1), (hash(i*2+41)*2-1)*(a.Half-1)
		if free(a, x, z, 0.3) {
			p.Of(Wood).Yaw(0).Ball(x, 0.04, z, 0.09+0.1*hash(i), 0.06, 0.12, 0xc98f4e)
		}
	}
}

func laundry(p Pen, a *game.Arena) {
	l := LookOf(a)
	w := walls(p, a, 0, 34, 14)
	p.Of(Roof).Box(0, -0.5, 0, 90, 0.5, 90, l.Horizon.Mix(0xc4d0d8, 0.7))
	q := p.Of(Lit)
	for i := range 11 { // machines all along the walls
		x := -40 + float64(i)*8
		for _, k := range []float64{-1, 1} {
			c := Color(0xf0f4f8).Mix(l.Horizon, 0.35)
			q.Box(x, 5, k*(w-4), 3.7, 5, 3.6, c)
			q.At(x, 5, k*(w-7.7)).Pitch(math.Pi/2).Ring(0, 0, 0, 2.4, 1, l.Horizon.Mix(0, 0.35))
			q.Ball(x, 5, k*(w-7.7), 2.1, 2.1, 0.4, []Color{0x4fa8d8, 0x3f88b8, 0xff9ab8}[(i+int(k)+1)%3])
			q.Box(x, 11.5, k*(w-2), 4, 0.3, 2, l.Horizon.Mix(0, 0.3)) // and a shelf with bottles above them
			for j := range 4 {
				q.Can(x-2.6+float64(j)*1.7, 13, k*(w-2), 0.6, 1.3, []Color{0xe8483f, 0xf7c23e, 0x5fae57, 0xb06ad0, 0x3f9fd8}[(i*3+j)%5].Mix(l.Horizon, 0.25))
			}
		}
	}
	for i := range 5 { // pipes
		y := 20 + float64(i)*1.6
		q.Rod(v(-w, y, -w+1.5), v(w, y, -w+1.5), 0.5, []Color{0xc98a5a, 0x8fa8b8}[i%2].Mix(l.Horizon, 0.3))
	}
	sky := outdoors[a.Light]
	window(p.At(-w+0.6, 17, 0).Yaw(math.Pi/2), 11, 7, sky[0], sky[1])
	window(p.At(w-0.6, 17, 0).Yaw(-math.Pi/2), 11, 7, sky[0], sky[1])
	for i := range 4 {
		q.Box(-24+float64(i)*16, 33.4, 0, 1, 0.3, 12, 0xffffff)
	}
	for i := range 34 { // single socks, as always
		x, z := (hash(i*2+140)*2-1)*(a.Half-1.5), (hash(i*2+141)*2-1)*(a.Half-1.5)
		if free(a, x, z, 0.6) {
			sock(p.At(x, 0.08, z).Yaw(hash(i)*6), 0.5, []Color{0xe8483f, 0x3f9fd8, 0xf7c23e, 0x5fae57, 0xb06ad0}[i%5])
		}
	}
}

func clinic(p Pen, a *game.Arena) {
	l := LookOf(a)
	w := walls(p, a, 0, 18, 6)
	p.Of(Roof).Box(0, -0.5, 0, 90, 0.5, 90, l.Horizon.Mix(0xc4d0d0, 0.75))
	q := p.Of(Lit)
	for i := range 25 { // the lights on the ceiling
		q.Box(float64(i%5-2)*13, 17.8, float64(i/5-2)*13, 3.6, 0.2, 0.7, 0xffffff)
	}
	for i := range 12 { // posters: bones, fish and paws
		x := -33 + float64(i/2)*13
		k := float64(i%2)*2 - 1
		q.Box(x, 9.5, k*(w-0.4), 2.6, 3.2, 0.2, 0xffffff)
		c := []Color{0xff6f91, 0x3f9fd8, 0xf7c23e, 0x5fae57}[i%4]
		b := q.At(x, 9.5, k*(w-0.75))
		if i%3 == 0 {
			fish(b.Yaw(math.Pi/2), 1.2, c)
		} else {
			b.Ball(0, -0.5, 0, 1, 0.8, 0.1, c)
			for j := range 4 {
				t := float64(j) - 1.5
				b.Ball(t*0.75, 0.75-math.Abs(t)*0.3, 0, 0.32, 0.45, 0.1, c)
			}
		}
	}
	c := q.At(w-0.5, 11, 0).Yaw(math.Pi / 2) // the clock on the wall has stopped
	c.Pitch(math.Pi/2).Can(0, 0, 0, 2.8, 0.2, 0x2a2f3a)
	c.Pitch(math.Pi/2).Can(0, 0.05, 0, 2.5, 0.25, 0xffffff)
	c.Box(0, 0.9, 0.35, 0.12, 1, 0.05, 0x2a2f3a)
	c.Box(0.6, 0, 0.35, 0.7, 0.12, 0.05, 0x2a2f3a)
	for i := range 40 { // paw prints on the floor
		x, z := (hash(i*2+240)*2-1)*(a.Half-1.5), (hash(i*2+241)*2-1)*(a.Half-1.5)
		if free(a, x, z, 0.4) {
			b := p.At(x, 0.01, z).Yaw(hash(i) * 6)
			b.Ball(0, 0, 0.05, 0.16, 0.012, 0.13, 0x9ab8b4)
			for j := range 4 {
				t := float64(j) - 1.5
				b.Ball(t*0.12, 0, -0.17+math.Abs(t)*0.05, 0.05, 0.012, 0.07, 0x9ab8b4)
			}
		}
	}
}

func aquarium(p Pen, a *game.Arena) {
	l := LookOf(a)
	p.Of(Regolith).Box(0, -0.5, 0, 90, 0.5, 90, Color(0xe0c890).Mix(l.Mid, 0.12))
	q := p.Of(Lit)
	weeds := p.Of(Leaves)
	weeds.Sway = 0.5
	for i := range 230 {
		x, z := (hash(i*2)*2-1)*a.Half, (hash(i*2+1)*2-1)*a.Half
		if math.Sin(x*0.4)*math.Cos(z*0.37) < 0.1 || !free(a, x, z, 0.3) {
			continue
		}
		for k := range 5 {
			weeds.At(x+hash(i+k)*0.7, 0, z+hash(i*3+k)*0.7).Yaw(hash(i*k+3)*6).Shape(Blade, 0, 0, 0, 0.1, 0.9+1.1*hash(i+k*7), 0.2, Color(0x2f8a5a).Mix(0x8fd06a, hash(i+k)))
		}
	}
	for i := range 130 { // gravel and shells
		x, z := (hash(i*2+400)*2-1)*(a.Half-1), (hash(i*2+401)*2-1)*(a.Half-1)
		if free(a, x, z, 0.3) {
			r := 0.1 + 0.14*hash(i)
			p.Of(Stone).Ball(x, r*0.3, z, r, r*0.7, r*1.2, []Color{0xff9ab8, 0x8fd8e8, 0xffffff, 0xb09ae0, 0xf0b070}[i%5])
		}
	}
	w := a.Half + 24
	q.Box(0, 34, 0, w+20, 0.5, w+20, l.Zenith.Mix(0xffffff, 0.2)) // the surface
	for i := range 60 {
		t := float64(i) * 2.4
		d := math.Sqrt(float64(i)) * 6.4
		q.Ball(math.Cos(t)*d, 33.5, math.Sin(t)*d, 2.5+2*hash(i), 0.2, 1.4+hash(i*3), l.Zenith.Mix(0xffffff, 0.6))
	}
	// somebody is looking in
	c := q.At(0, 0, -w).Yaw(math.Pi)
	fur, nose := l.Horizon.Mix(0xf0a050, 0.5), l.Horizon.Mix(0xff8fa8, 0.7)
	c.Ball(0, 14, 5, 22, 17, 8, fur)
	for _, s := range []float64{-1, 1} {
		c.Thorn(v(s*13, 24, 4), v(s*18, 43, 4), 7, fur)
		c.Ball(s*8, 18, -2.6, 4.6, 5, 1.6, l.Horizon.Mix(0xd8f06a, 0.8))
		c.Ball(s*8-s*0.6, 17.6, -4.1, 1.6, 4, 0.6, 0x0c1420)
		c.Ball(s*3.4, 8.5, -2.6, 4.2, 3, 2, l.Horizon.Mix(0xfff0d8, 0.6))
		for i := range 3 {
			c.Rod(v(s*6, 9-float64(i), -4), v(s*24, 11.5-float64(i)*3.4, -5), 0.12, l.Horizon.Mix(0xffffff, 0.7))
		}
	}
	c.Ball(0, 11.4, -4.2, 1.6, 1.1, 0.8, nose)
	for i := range 26 { // rocks outside the glass, and weeds
		t := float64(i) / 26 * 2 * math.Pi
		d := a.Half*1.25 + 8*hash(i)
		p.Of(Stone).Soft(math.Cos(t)*d, 0, math.Sin(t)*d, 3+2*hash(i), 2+5*hash(i*3), 3, l.Horizon.Mix(0x5a7088, 0.4))
	}
}

func livingRoom(p Pen, a *game.Arena) {
	l := LookOf(a)
	w := walls(p, a, 0, 44, 16)
	p.Of(Wood).Box(0, -0.5, 0, 90, 0.5, 90, 0xa86a42)
	rug := a.Half - 6
	p.Of(Cloth).Box(0, 0.005, 0, rug, 0.01, rug, 0x8a2f3a)
	p.Of(Cloth).Box(0, 0.008, 0, rug-1.2, 0.012, rug-1.2, 0xe8d0a0)
	p.Of(Cloth).Box(0, 0.011, 0, rug-1.8, 0.014, rug-1.8, 0x7c3a44)
	for i := range 40 { // flakes, woven in
		x, z := (hash(i*2+20)*2-1)*(rug-3), (hash(i*2+21)*2-1)*(rug-3)
		if free(a, x, z, 0.8) {
			for k := range 3 {
				p.Of(Cloth).At(x, 0.028, z).Yaw(float64(k)*math.Pi/3).Box(0, 0, 0, 0.7, 0.006, 0.07, 0xf0e0c0)
			}
		}
	}
	track(p, a)
	q := p.Of(Lit)
	f := q.At(0, 0, -w) // the fire
	brick := l.Horizon.Mix(0x6a5a64, 0.6)
	f.Box(0, 22, 3, 11, 22, 3, brick)
	f.Box(0, 13.5, 5, 13, 0.8, 5, l.Horizon.Mix(0xf0e8e0, 0.6))
	f.Box(0, 6, 6.2, 7.5, 6, 0.3, 0x1c0c10)
	for i := range 9 {
		x := float64(i-4) * 1.5
		y := 5.5 + 3*hash(i) - math.Abs(x)*0.3
		f.Thorn(v(x, 0.5, 7), v(x*0.8, y+3, 7), 1.5, 0xff7a2a)
		f.Thorn(v(x, 0.5, 7.6), v(x*0.8, y, 7.6), 1, 0xffd84a)
	}
	for i := range 4 { // stockings
		sock(f.At(-9+float64(i)*6, 10.6, 10.4).Pitch(math.Pi/2).Yaw(0), 2, []Color{0xe8483f, 0x3f8f5a, 0xe8483f, 0x3f8f5a}[i])
	}
	p.B.Lights = append(p.B.Lights, Light{At: v(0, 5, -w+10), Color: Color(0xff8a3a).RGB(), Far: 40})
	sky := outdoors[a.Light]
	for _, k := range []float64{-1, 1} {
		window(p.At(k*(w-0.6), 20, 4).Yaw(-k*math.Pi/2), 12, 12, sky[0], sky[1])
		q.Box(k*(w-1.2), 20, 4-15, 0.6, 15, 3, 0xa83a3a)
		q.Box(k*(w-1.2), 20, 4+15, 0.6, 15, 3, 0xa83a3a)
	}
	chair := l.Horizon.Mix(0x3f7a5a, 0.6)
	q.Soft(-18, 6, w-9, 11, 6, 8, chair)
	q.Soft(-18, 15, w-4, 11, 13, 4, chair.Mix(0, 0.1))
	q.Box(18, 14, w-3, 10, 14, 3, l.Horizon.Mix(0x5a3a28, 0.7)) // a book case
	for i := range 36 {
		q.Box(9.5+float64(i%12)*1.5, 5+float64(i/12)*8, w-6.3, 0.6, 2.6+hash(i), 0.4, []Color{0xc9583f, 0x3f88a8, 0xe0a63f, 0x5f9f6a, 0x9a6ab0}[i%5].Mix(l.Horizon, 0.3))
	}
	for i := range 72 { // a string of lights along the walls
		s := float64(i%18)/18*2 - 1
		x, z := s*w, w-1.0
		y := 33 - 3*math.Abs(math.Sin(s*9))
		if i/18%2 == 1 {
			x, z = z, x
		}
		if i/36 == 1 {
			x, z = -x, -z
		}
		q.Ball(x, y, z, 0.6, 0.8, 0.6, []Color{0xff5a4a, 0xffd84a, 0x59e08a, 0x5fc4ff}[i%4])
	}
}

// track is what the train runs on.
func track(p Pen, a *game.Arena) {
	for _, m := range a.Movers {
		if !m.Runs {
			continue
		}
		for i, from := range m.Path {
			to := m.Path[(i+1)%len(m.Path)]
			d := to.Sub(from)
			side := d.Unit().Cross(v(0, 1, 0)).Mul(0.72)
			for _, k := range []float64{-1, 1} {
				p.Of(Metal).Rod(from.Add(side.Mul(k)).Up(0.06), to.Add(side.Mul(k)).Up(0.06), 0.06, 0xc4cadb)
			}
			for t := 0.0; t < d.Len(); t += 1.1 {
				c := from.Add(d.Unit().Mul(t))
				p.Of(Wood).At(c.X, 0.03, c.Z).Yaw(vec.Yaw(d)).Box(0, 0, 0, 1, 0.03, 0.16, 0x6a4228)
			}
		}
	}
}

// zones is what lies on the floor, and changes all the time.
func zones(p Pen, g *game.Game, t float64) {
	bare := p
	bare.Ink = 0
	glow := bare.Of(Lit)
	for i := range g.Arena.Zones {
		z := &g.Arena.Zones[i]
		k := z.Power(g.Here)
		q := p.At(z.Pos.X, z.Pos.Y, z.Pos.Z)
		switch z.Kind {
		case game.Stove:
			c := Color(0x3a3640).Mix(0xff5a2a, k)
			if k >= 1 {
				c = Color(0xff5a2a).Mix(0xffb04a, 0.5+0.5*math.Sin(t*9))
			}
			b := glow.At(z.Pos.X, z.Pos.Y+0.03, z.Pos.Z)
			for r := 1; r <= 4; r++ {
				b.Ring(0, 0, 0, z.R*0.245*float64(r), 0.42/float64(r), c)
			}
			if k > 0 {
				p.Light(z.Pos.Up(0.3), z.R*1.3, 0xff5a2a, 0.5*k)
			}
			for j := range 8 { // flames, only when it hurts
				if a := float64(j)*math.Pi/4 + t*0.6; k >= 1 {
					b.Thorn(v(math.Cos(a)*z.R*0.75, 0, math.Sin(a)*z.R*0.75), v(math.Cos(a)*z.R*0.7, 0.5+0.25*math.Sin(t*17+float64(j)*2), math.Sin(a)*z.R*0.7), 0.16, 0xffc04a)
				}
			}
		case game.Butter:
			q.Of(Glass).Can(0, 0.02, 0, z.R, 0.03, 0xffe27a)
			q.Of(Glass).Soft(z.R*0.2, 0.05, 0, z.R*0.5, 0.05, z.R*0.35, 0xfff0a8)
		case game.Lift:
			q.Of(Lit).Ring(0, 0.04, 0, z.R, 0.3, 0xb8ecff)
			bare.Of(Lit).Can(z.Pos.X, z.Pos.Y+0.02, z.Pos.Z, z.R*0.9, 0.02, 0xe8f8ff)
			for j := range 16 {
				f := math.Mod(t*0.45+hash(j*3+i*50), 1)
				a, r := float64(j)*2.4+t*0.8, z.R*0.85*math.Sqrt(hash(j+i*9))
				bubbly(bare, z.Pos.Add(v(math.Cos(a)*r, f*z.Long, math.Sin(a)*r)), 0.16+0.24*hash(j*7))
			}
		case game.Wind:
			side := v(-z.Way.Z, 0, z.Way.X)
			for j := range 14 {
				if k < 0.1 {
					break
				}
				f := math.Mod(t*1.5+hash(j*3+i*50), 1)
				at := z.Pos.Add(z.Way.Mul(f * z.Long)).Add(side.Mul((hash(j*5)*2 - 1) * z.R * 0.9)).Up(0.2 + 2*hash(j*7))
				glow.Rod(at, at.Add(z.Way.Mul(0.9*k)), 0.03, 0xffe0c0)
			}
			p.Light(z.Pos.Up(1.8), 1.6, 0xff9a4a, 0.5*k)
		}
	}
}

// bubbly is a soap bubble. It is nearly all glow.
func bubbly(p Pen, at V, r float64) {
	p.Light(at, r*1.35, 0x8fd8ff, 0.35)
	p.Of(Lit).Ball(at.X+r*0.4, at.Y+r*0.45, at.Z, r*0.16, r*0.2, r*0.16, 0xffffff)
	p.Of(Lit).Ball(at.X-r*0.4, at.Y-r*0.4, at.Z, r*0.1, r*0.1, r*0.1, 0xffb0e0)
}

// air is what drifts about in a room.
func air(p Pen, a *game.Arena, t float64) {
	bare := p
	bare.Ink = 0
	switch a.Look {
	case "aquarium":
		for i := range 16 {
			f := float64(i)
			w := 6 + 1.4*f
			s := 0.13 + 0.05*hash(i)
			at := v(math.Sin(t*s+f*2)*w, 3+6*hash(i*3)+math.Sin(t*0.7+f)*0.5, math.Cos(t*s+f*2)*w)
			fish(p.At(at.X, at.Y, at.Z).Yaw(math.Pi/2+t*s+f*2+math.Pi), 0.3+0.35*hash(i*7), []Color{0xff9a4a, 0x5fd0f0, 0xffd84a, 0xff6f91}[i%4])
		}
		for i := range 40 {
			f := math.Mod(t*0.12+hash(i*3), 1)
			bubbly(bare, v((hash(i*2)*2-1)*a.Half+0.4*math.Sin(t*2+float64(i)), f*18, (hash(i*2+1)*2-1)*a.Half), 0.08+0.13*hash(i*5))
		}
	case "laundry":
		for i := range 26 {
			f := math.Mod(t*0.06+hash(i*3), 1)
			bubbly(bare, v((hash(i*2)*2-1)*a.Half+math.Sin(t*0.7+float64(i)), 0.5+f*11, (hash(i*2+1)*2-1)*a.Half+math.Cos(t*0.6+float64(i))), 0.14+0.22*hash(i*5))
		}
	case "christmas":
		for _, s := range a.Solids {
			if s.Kind != "fir" {
				continue
			}
			for i := range 40 { // the lights on the tree go on and off
				f := float64(i) / 40
				k, an := 0.5+0.5*math.Sin(t*2.4+float64(i)*1.9), float64(i)*0.9
				at := s.Mid().Flat().Add(v(math.Cos(an)*(1.9-1.2*f), 3+f*11.5, math.Sin(an)*(1.9-1.2*f)))
				c := []Color{0xff5a4a, 0xffd84a, 0x59e08a, 0x5fc4ff}[i%4]
				bare.Of(Lit).Ball(at.X, at.Y, at.Z, 0.13, 0.13, 0.13, c.Mix(0x3a3040, 0.7*(1-k)))
				p.Light(at, 0.7, c, 0.35*k)
			}
		}
	case "kitchen": // steam from the mugs
		for i, s := range a.Solids {
			if s.Kind != "mug" {
				continue
			}
			for j := range 3 {
				f := math.Mod(t*0.4+float64(j)/3+hash(i), 1)
				p.Light(s.Mid().Flat().Add(v(0.3*math.Sin(t+f*5), s.Max.Y+0.2+f*1.8, 0)), 0.4+0.5*f, 0xffffff, 0.12*(1-f))
			}
		}
	}
}
