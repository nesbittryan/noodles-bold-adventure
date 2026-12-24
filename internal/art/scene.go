package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// bit is a small thing that flies off and is soon gone.
type bit struct {
	pos, vel V
	size     float64
	color    Color
	age, end float64
	fall     float64
	mesh     Mesh
	mat      int
	spin     float64
}
type flash struct {
	at       V
	r        float64
	color    Color
	age, end float64
	ring     bool
}
type spark struct {
	a, b V
	age  float64
}

// Scene is everything that moves, and what is left of what just happened.
type Scene struct {
	bits    []bit
	flashes []flash
	sparks  []spark
	streaks []streak
	turned  float64
	Slash   float64 // a swipe, from 1 to 0
	hand    int
	raise   float64 // how far up the paw is for a mighty pounce, up to 1
	stamp   float64 // since it came down, from 1 to 0
	Kick    float64 // the weapon jumps back
	Kick2   float64 // and the one in the other paw
	Shake   float64
	Swap    float64 // the weapon comes up again
	gun     game.Gun
	n       int
	squish  map[V]float64
}

func (s *Scene) rnd() float64 { s.n++; return hash(s.n) }
func (s *Scene) burst(at V, n int, fast float64, size float64, end, fall float64, mat int, mesh Mesh, colors ...Color) {
	for i := range n {
		a, y := s.rnd()*2*math.Pi, s.rnd()*2-0.7
		d := v(math.Cos(a), y, math.Sin(a)).Unit().Mul(fast * (0.4 + 0.6*s.rnd()))
		s.bits = append(s.bits, bit{pos: at, vel: d, size: size * (0.6 + 0.8*s.rnd()), color: colors[i%len(colors)], end: end * (0.6 + 0.6*s.rnd()), fall: fall, mesh: mesh, mat: mat, spin: s.rnd() * 9})
	}
	if len(s.bits) > 700 {
		s.bits = s.bits[len(s.bits)-700:]
	}
}

var hairs = [game.Guns]Color{0xb39cf0, 0x8fdcff, 0xff6f91, 0xffe0a0, 0xd6f04a, 0xff4d5a}

// Tell takes in something that just happened.
func (s *Scene) Tell(e game.Event) {
	s.wild(e)
	at := e.At
	switch e.Kind {
	case game.Shoot:
		if game.Gun(e.N) == game.Shoulder {
			break
		}
		if e.Alt && game.Gun(e.N) == game.Spray {
			s.Kick, s.Shake = 1.4, math.Max(s.Shake, 0.4)
			s.splash(at, e.To.X)
			break
		}
		if e.Alt && game.Gun(e.N) == game.Rifle {
			s.Kick, s.Shake = 1.9, math.Max(s.Shake, 0.35)
			s.streaks = append(s.streaks, streak{fire: true, a: at, b: at.Add(e.To)})
			s.burst(at.Add(e.To.Unit().Mul(0.5)), 16, 5, 0.06, 0.3, -2, Lit, Ball, 0xffd84a, 0xff7a2a)
			break
		}
		if e.Alt {
			s.Kick2 = 0.45
			s.flashes = append(s.flashes, flash{at: at, r: 0.55, color: hairs[e.N], end: 0.07})
			break
		}
		s.Kick = [game.Held]float64{0.45, 0.8, 1.2, 1.7, 0.3}[e.N]
		if g := game.Gun(e.N); g == game.Spray {
			s.jet(at, e.To)
		} else if g == game.Rifle {
			s.streaks = append(s.streaks, streak{a: at, b: at.Add(e.To.Mul(70))})
			s.burst(at.Add(e.To.Mul(0.5)), 12, 4, 0.04, 0.25, 0, Lit, Ball, 0x6fe0ff, 0xffffff)
			s.Shake = math.Max(s.Shake, 0.3)
		} else {
			s.flashes = append(s.flashes, flash{at: at, r: 0.55, color: hairs[g], end: 0.07})
		}
	case game.Puff:
		if e.N < 0 && e.Missile > game.Acorn {
			c := [...]Color{game.Water: 0x8fdcff, game.Bird: 0xd4cff0, game.Feather: 0xf0e4c4, game.Fluff: 0xa9a4b8, game.Toast: 0xff7a2a, game.Flame: 0xff7a2a, game.Stinker: 0xb8f06a, game.Woof: 0xffe08a, game.Returned: 0xffffff,
				game.Tentacle: 0xffa8c4, game.Ink: 0x4a2f7a, game.Nut: 0xb07a48, game.Shell: 0x8a5a32}[e.Missile]
			s.burst(at, 7, 4, 0.08, 0.4, 6, Cloth, Ball, c, 0xffffff)
		} else if e.N < 0 {
			s.burst(at, 6, 4, 0.07, 0.4, 12, Bark, Ball, 0xd99a4a, 0x6f4526)
		} else {
			s.burst(at, 5, 3.2, 0.09, 0.35, 5, Wool, Ball, hairs[e.N], 0xffffff)
		}
	case game.Bop:
		s.burst(at, 3, 4.5, 0.07, 0.35, 9, Fur, Ball, foeFur[e.Foe], 0xffffff)
	case game.Block:
		s.burst(at, 3, 6, 0.05, 0.2, 0, Lit, Ball, 0xffe9a0)
	case game.Gone:
		big := 1.0
		if e.Foe.Boss() {
			big = 3
			s.Shake = 1
		}
		s.burst(at, int(14*big), 6*math.Sqrt(big), 0.17*math.Sqrt(big), 0.7*math.Sqrt(big), 7, Fur, Ball, foeFur[e.Foe], 0xffffff, foeFur[e.Foe].Mix(0xffffff, 0.5))
		s.burst(at, int(7*big), 8*math.Sqrt(big), 0.13, 0.7, 9, Lit, Soft, 0xffe26a, 0xff9ac0, 0x8fe8ff)
		s.flashes = append(s.flashes, flash{at: at, r: 1.7 * big, color: 0xfff0c0, end: 0.2}, flash{at: at, r: 2 * big, color: 0xffffff, end: 0.3, ring: true})
	case game.Boom:
		if e.Alt { // from a burning chopstick
			r := float64(e.N) / 10
			s.burst(at, 34, 9, 0.17, 0.6, -3, Lit, Ball, 0xffd84a, 0xff7a2a, 0xe8483f)
			s.burst(at, 12, 4, 0.2, 0.9, -2, Fur, Ball, 0x4a4458, 0x6a6478)
			s.flashes = append(s.flashes, flash{at: at, r: r, color: 0xff8a3a, end: 0.3}, flash{at: at, r: r, color: 0xffd84a, end: 0.35, ring: true})
			s.Shake = math.Max(s.Shake, 0.35)
			break
		}
		s.burst(at, 30, 11, 0.16, 0.8, 12, Wool, Ball, 0xff6f91, 0xffa9c0, 0xffffff)
		s.flashes = append(s.flashes, flash{at: at, r: float64(e.N) * 0.11, color: 0xffb070, end: 0.28}, flash{at: at, r: float64(e.N) * 0.1, color: 0xffd0e0, end: 0.35, ring: true})
		s.Shake = math.Max(s.Shake, 0.35)
	case game.Arrive:
		s.burst(at, 14, 4.5, 0.18, 0.6, -1, Fur, Ball, 0xffffff, 0xd9e8c4)
		s.flashes = append(s.flashes, flash{at: at, r: 1.6, color: 0xc4ffb0, end: 0.3})
	case game.Ouch:
		s.Shake = 0.8
	case game.Pounce:
		s.burst(at.Up(0.2), 8, 3, 0.12, 0.4, 0, Fur, Ball, 0xffffff)
	case game.Stamp:
		s.stamp, s.raise, s.Shake = 1, 0, math.Max(s.Shake, 0.55)
		s.dust(at.Add(e.To.Mul(0.12)), e.To.Mul(0.4), e.Text)
	case game.Hop:
		s.burst(at, 8, 3, 0.1, 0.35, 2, Fur, Ball, 0xffffff)
	case game.Land:
		if e.N > 9 {
			s.burst(at, 7, 2.5, 0.09, 0.35, 2, Fur, Ball, 0xeeeade)
		}
	case game.Bounce:
		s.burst(at.Up(0.3), 10, 5, 0.09, 0.5, 6, Lit, Ball, 0xffe26a, 0x8fe8ff)
	case game.Got:
		s.burst(at, 4, 3, 0.05, 0.35, 2, Lit, Ball, orbColor, 0xffffff)
	case game.Eat:
		s.burst(at.Up(0.4), 14, 4, 0.08, 0.5, 2, Lit, Ball, 0xffe26a, 0xffffff, 0x8fe8a0)
	case game.Slam:
		s.Shake = 1
		if e.N > 0 {
			s.Shake = 0.5
		}
		s.burst(at, 30, 9, 0.2, 0.7, 14, Soil, Ball, 0x8a6a48, 0xb59a6a)
	case game.Stun:
		s.burst(at, 12, 6, 0.1, 0.5, 6, Lit, Ball, 0xffe26a)
		if e.Foe.Boss() {
			s.Shake = 0.7
		}
	case game.Limb: // an arm drops off, and is gone
		s.burst(at, 26, 7, 0.22, 0.8, 9, Fur, Ball, 0xc4508a, 0xffa8c4)
		s.flashes = append(s.flashes, flash{at: at, r: 2.4, color: 0xffa8c4, end: 0.35, ring: true})
	case game.Squeak:
		s.burst(at, 10, 4, 0.08, 0.4, 5, Lit, Ball, 0xffe26a, 0xff9ac0)
		s.flashes = append(s.flashes, flash{at: at, r: 2.5, color: 0xffe26a, end: 0.4, ring: true})
	case game.Zap:
		s.sparks = append(s.sparks, spark{a: at, b: e.To})
	case game.Beaten:
		for i := range 8 {
			s.burst(at.Add(v(float64(i%3)*3-3, 2, float64(i/3)*3-3)), 40, 9, 0.12, 2.6, 5, Lit, Box, 0xff6f91, 0xffd84a, 0x5fc4e8, 0x8fd06a, 0xb39cf0)
		}
	}
}

var foeFur = []Color{0xa8713c, 0x8b93b8, 0x6e5342, 0x545b75, 0xc4562a, 0x3fa35a, 0x8b93b8, 0x545b75, 0x7a5a3e, 0xd8e0ec, 0x7a6aa8, 0xc98a4a, 0xc4508a, 0xc92f3a, 0xe8483f}

// jet is what comes out of the spray bottle.
func (s *Scene) jet(at, way V) {
	side := way.Cross(v(0, 1, 0)).Unit()
	up := side.Cross(way)
	for i := range 46 {
		a, r := s.rnd()*2*math.Pi, 0.24*math.Sqrt(s.rnd())
		d := way.Add(side.Mul(math.Cos(a) * r)).Add(up.Mul(math.Sin(a) * r)).Unit().Mul(18 + 14*s.rnd())
		s.bits = append(s.bits, bit{pos: at, vel: d, size: 0.035 + 0.06*s.rnd(), color: []Color{0x6fd0ff, 0xc8f0ff, 0xffffff}[i%3], end: 0.2 + 0.14*s.rnd(), fall: 9, mesh: Ball, mat: Lit})
	}
	for i := range 4 {
		k := float64(i + 1)
		s.flashes = append(s.flashes, flash{at: at.Add(way.Mul(k * 1.1)), r: 0.35 + k*0.3, color: 0x9fe0ff, end: 0.1 + k*0.03})
	}
}

// splash is the whole bottle at once, in a circle that is so wide.
func (s *Scene) splash(at V, wide float64) {
	const long = 0.34
	for i := range 230 {
		a := (float64(i) + s.rnd()) / 230 * 2 * math.Pi
		d := v(math.Cos(a), 0, math.Sin(a)).Mul(wide / long * (0.45 + 0.75*s.rnd())).Up(3.4 * s.rnd())
		s.bits = append(s.bits, bit{pos: at.Up(0.4*s.rnd() - 0.2), vel: d, size: 0.03 + 0.07*s.rnd(), color: []Color{0x6fd0ff, 0xc8f0ff, 0xffffff}[i%3], end: long * (0.8 + 0.5*s.rnd()), fall: 9, mesh: Ball, mat: Lit})
	}
	for i := range 3 {
		s.flashes = append(s.flashes, flash{at: at.Up(float64(i)*0.3 - 0.4), r: wide * (1 - 0.1*float64(i)), color: []Color{0x6fd0ff, 0xffffff, 0x9fe0ff}[i], end: long + 0.06*float64(i), ring: true})
	}
}

// dust rolls away in all directions from where a paw came down. Along is how fast it is carried with the cat.
func (s *Scene) dust(at, along V, look string) {
	c := map[string]Color{"garden": 0xb59a6a, "roofs": 0xa79cc4, "moon": 0xd4d5e6, "oak": 0xb07a4a, "kitchen": 0xe4d8c8, "laundry": 0xc8dce4, "vet": 0xdce8e4, "aquarium": 0xf0dca8, "christmas": 0xc09070}[look]
	for i := range 150 {
		a := (float64(i) + s.rnd()) / 150 * 2 * math.Pi
		d := v(math.Cos(a), 0, math.Sin(a))
		b := bit{pos: at.Add(d.Mul(1.1 + 0.9*s.rnd())).Up(0.03 + 0.2*s.rnd()), vel: d.Mul(2.5 + 5*s.rnd()).Add(along).Up(0.2 + 1.3*s.rnd())}
		b.size, b.end, b.fall, b.spin = 0.025+0.06*s.rnd(), 0.45+0.5*s.rnd(), -0.3, s.rnd()*4
		b.color, b.mesh, b.mat = c.Mix(0xffffff, 0.25+0.45*s.rnd()), Ball, Cloth
		if i%3 == 0 { // the haze between the crumbs
			b.mesh, b.size, b.end, b.vel, b.fall = Glow, 0.7+0.7*s.rnd(), 0.8+0.6*s.rnd(), b.vel.Mul(0.6), -0.5
		}
		s.bits = append(s.bits, b)
	}
	s.flashes = append(s.flashes, flash{at: at.Up(0.12), r: 4.2, color: c.Mix(0xffffff, 0.6), end: 0.32, ring: true})
}

// Pass moves the small things on.
func (s *Scene) Pass(dt float64) {
	n := 0
	for _, b := range s.bits {
		if b.age += dt; b.age < b.end {
			b.vel.Y -= b.fall * dt
			b.vel = b.vel.Mul(1 - 1.6*dt)
			b.pos = b.pos.Add(b.vel.Mul(dt))
			s.bits[n] = b
			n++
		}
	}
	s.bits = s.bits[:n]
	n = 0
	for _, f := range s.flashes {
		if f.age += dt; f.age < f.end {
			s.flashes[n] = f
			n++
		}
	}
	s.flashes = s.flashes[:n]
	n = 0
	for _, k := range s.sparks {
		if k.age += dt; k.age < 0.16 {
			s.sparks[n] = k
			n++
		}
	}
	s.sparks = s.sparks[:n]
	n = 0
	for _, k := range s.streaks {
		if k.age += dt; k.age < 0.2 {
			s.streaks[n] = k
			n++
		}
	}
	s.streaks = s.streaks[:n]
	s.Slash = math.Max(0, s.Slash-5.5*dt)
	s.stamp = math.Max(0, s.stamp-2*dt)
	s.Kick = math.Max(0, s.Kick-s.Kick*13*dt-dt*0.2)
	s.Kick2 = math.Max(0, s.Kick2-s.Kick2*13*dt-dt*0.2)
	s.Shake = math.Max(0, s.Shake-1.9*dt)
	s.Swap = math.Max(0, s.Swap-4.5*dt)
}

// Draw adds everything that moves.
func (s *Scene) Draw(b *Batch, g *game.Game, t float64) {
	p := NewPen(b)
	look := g.Arena.Look
	for _, f := range g.Foes {
		Foe(p, f, look, t)
		jets(p, g, f, t)
	}
	for _, u := range g.Pickups {
		pickup(p, u, t)
	}
	for i, o := range g.Arena.Solids { // the furniture that moves
		if o.Moves {
			solid(p.Inked(0.03), g.Arena, o, i)
		}
	}
	zones(p, g, t)
	air(p, g.Arena, t)
	flap(p, g, t)
	s.company(p, g, t)
	for _, d := range g.Arena.Pads { // light rising from what throws you up
		c := map[string]Color{"garden": 0xffe28a, "oak": 0xc49aff, "roofs": 0x59f0e0, "moon": 0x6fd8ff, "kitchen": 0xffe26a, "laundry": 0x8fd8ff, "vet": 0x7fe8c8, "aquarium": 0x8ff0ff, "christmas": 0xffd84a}[look]
		for i := range 3 {
			k := math.Mod(t*0.9+float64(i)/3, 1)
			q := p.Of(Lit)
			q.Lum = 1
			q.At(d.Pos.X, d.Pos.Y+0.3+k*2.2, d.Pos.Z).Ring(0, 0, 0, d.R*(0.85-k*0.35), 0.28*(1-k)+0.02, c)
		}
		p.Light(d.Pos.Up(0.7), d.R*1.4, c, 0.16)
	}
	if g.Holds() { // who the yarn would go after
		if f := g.Prey(g.P.Pos.Up(game.Eye), vec.Dir(g.P.Yaw, g.P.Pitch), 0.45, nil); f != nil {
			m, r := f.Mid(), f.R*1.5+0.15*math.Sin(t*9)
			q := p.Of(Lit).At(m.X, m.Y, m.Z).Yaw(vec.Yaw(m.Sub(g.P.Pos))).Pitch(math.Pi / 2)
			q.Ring(0, 0, 0, r, 0.1, 0xff6f91)
			q.Yaw(t*2).Ring(0, 0, 0, r*1.18, 0.04, 0xffffff)
		}
	}
	for _, f := range g.Foes {
		for i := range 4 { // it drips
			if k := math.Mod(t*1.7+float64(i)*0.27, 1); f.Wet > 0 {
				a := float64(i)*1.6 + f.Age
				p.Of(Lit).Ball(f.Pos.X+math.Cos(a)*f.R, f.Pos.Y+f.H*(1-k), f.Pos.Z+math.Sin(a)*f.R, 0.05, 0.09, 0.05, 0x8fdcff)
			}
		}
	}
	for _, o := range g.Shots {
		s.shot(p, o, t)
	}
	for _, o := range s.bits {
		k := 1 - o.age/o.end
		if o.mesh == Glow {
			p.Light(o.pos, o.size*(1.5-0.6*k), o.color, 0.24*k)
			continue
		}
		q := p.Of(o.mat).At(o.pos.X, o.pos.Y, o.pos.Z).Yaw(o.spin * o.age * 2).Pitch(o.spin * o.age)
		z := o.size * math.Min(1, k*1.8)
		if o.mesh == Box {
			q.Box(0, 0, 0, z, z*0.6, z*0.1, o.color)
		} else {
			q.Shape(o.mesh, 0, 0, 0, z, z, z, o.color)
		}
	}
	for _, f := range s.flashes {
		k := f.age / f.end
		if f.ring {
			p.Of(Lit).At(f.at.X, f.at.Y, f.at.Z).Ring(0, 0, 0, f.r*(0.2+0.8*math.Sqrt(k)), (1-k)*0.8, f.color)
			continue
		}
		p.Light(f.at, f.r*(0.6+0.4*k), f.color, 1-k)
		if f.r > 1 && len(b.Lights) < 6 {
			c := f.color.RGB()
			for i := range c {
				c[i] *= float32(3 * (1 - k))
			}
			b.Lights = append(b.Lights, Light{At: f.at, Color: c, Far: float32(f.r * 2.6)})
		}
	}
	for _, z := range s.sparks {
		last := z.a
		for i := 1; i <= 5; i++ {
			q := z.a.To(z.b, float64(i)/5)
			if i < 5 {
				q = q.Add(v(s.rnd()-0.5, s.rnd()-0.5, s.rnd()-0.5).Mul(0.5))
			}
			p.Of(Lit).Rod(last, q, 0.03, 0xbfe8ff)
			last = q
		}
		p.Light(z.b, 0.9, 0x8fd0ff, 0.7)
	}
	if look == "oak" { // falling leaves
		for i := range 70 {
			k := math.Mod(hash(i)*20+t*(0.7+0.4*hash(i+9)), 14)
			x := (hash(i*3)*2-1)*24 + math.Sin(t+float64(i))*1.2
			z := (hash(i*5)*2-1)*24 + math.Cos(t*0.8+float64(i))*1.2
			p.Of(Leaves).At(x, 14-k, z).Yaw(t+float64(i)).Roll(math.Sin(t*2+float64(i))).Ball(0, 0, 0, 0.13, 0.012, 0.085, []Color{0xe0662f, 0xf2a83f, 0xc9432f}[i%3])
		}
	}
	if look == "garden" { // butterflies
		for i := range 7 {
			f := float64(i)
			at := v(math.Sin(t*0.23+f*2)*15, 1.6+math.Sin(t*1.3+f)*0.7, math.Cos(t*0.19+f*1.7)*15)
			q := p.At(at.X, at.Y, at.Z).Yaw(t*0.6 + f*2)
			for _, k := range []float64{-1, 1} {
				q.Of(Cloth).Roll(k*math.Abs(math.Sin(t*11+f))*1.1).Ball(k*0.12, 0, 0, 0.12, 0.01, 0.1, []Color{0xffd84a, 0xff9ac0, 0xffffff}[i%3])
			}
		}
	}
}

func pickup(p Pen, u *game.Pickup, t float64) {
	if u.Kind == game.Orb {
		orb(p, u, t)
		return
	}
	y := 0.55 + math.Sin(t*2.6+u.Pos.X)*0.1
	q := p.At(u.Pos.X, u.Pos.Y+y, u.Pos.Z).Yaw(t * 1.8).Inked(ink)
	fish(q, 0.42, 0xff8f7a)
	p.Light(u.Pos.Up(y), 1.1, 0xffa9b8, 0.35)
}

// orb is a bit of experience, on its way.
func orb(p Pen, u *game.Pickup, t float64) {
	r := 0.13 + 0.015*math.Sin(t*7+u.Pos.X*3)
	at := p.At(u.Pos.X, u.Pos.Y, u.Pos.Z).Yaw(t*2.5 + u.Pos.Z).Pitch(t * 1.7)
	at.Of(Lit).Inked(0.02).Ball(0, 0, 0, r, r, r, orbColor)
	p.Light(u.Pos, 0.55, orbColor, 0.45)
}

const orbColor = Color(0x7dffb0)

func (s *Scene) shot(p Pen, o *game.Shot, t float64) {
	if o.Ring {
		if o.R < 0.4 { // the second wave, which has yet to begin
			return
		}
		k := math.Min(1, (o.Life-o.Age)*2)
		p.Of(Lit).At(o.Pos.X, o.Pos.Y+0.22, o.Pos.Z).Ring(0, 0, 0, o.R, 0.16+0.5*k/math.Sqrt(o.R), 0xffb04a)
		p.Of(Lit).At(o.Pos.X, o.Pos.Y+0.12, o.Pos.Z).Ring(0, 0, 0, o.R-0.35, 0.5*k/math.Sqrt(o.R), 0xff6a3a)
		return
	}
	at := o.Pos
	if !o.Foe { // from the paw to where the eye was looking
		at = at.Add(o.Off.Mul(math.Max(0, 1-o.Age/0.16)))
	}
	q := p.At(at.X, at.Y, at.Z)
	way := o.Vel.Unit()
	if o.Foe {
		if o.What != game.Acorn {
			missile(p, o)
			return
		}
		Acorn(q.Yaw(o.Age*9).Pitch(o.Age*12).Inked(ink), 0.24)
		p.Light(at, 0.75, 0xff8a3a, 0.45)
		return
	}
	switch o.Gun {
	case game.Yarn:
		if o.Sits {
			toy(q, o, t)
			return
		}
		q = q.Yaw(o.Age * 8).Pitch(o.Age * 11).Inked(ink).Of(Wool)
		q.Ball(0, 0, 0, o.R, o.R, o.R, 0xff6f91)
		q.Ring(0, 0, 0, o.R*0.95, 0.5, 0xffa9c0)
		p.Of(Wool).Rod(at, at.Sub(way.Mul(0.9)), 0.03, 0xff6f91)
		p.Light(at, 0.9, 0xff6f91, 0.4+0.3*math.Sin(o.Age*30))
	case game.Tennis:
		q.Yaw(o.Age*14).Pitch(o.Age*9).Inked(0.015).Of(Wool).Ball(0, 0, 0, o.R, o.R, o.R, 0xd6f04a)
		q.Of(Lit).Yaw(o.Age*14).Pitch(o.Age*9).Ring(0, 0, 0, o.R*0.9, 0.12, 0xffffff)
		p.Light(at, 0.5, 0xd6f04a, 0.3)
	default:
		c := hairs[o.Gun]
		r := o.R * 0.95
		q.Of(Wool).Inked(0.015).Ball(0, 0, 0, r, r, r, c)
		for i := 1; i < 4; i++ {
			k := at.Sub(way.Mul(float64(i) * r * 1.3))
			z := r * (0.8 - float64(i)*0.2)
			p.Of(Wool).Ball(k.X, k.Y, k.Z, z, z, z, c)
		}
		p.Light(at, r*3.2, c, 0.3)
	}
}

// toy is a wind-up mouse. It gets more nervous towards the end.
func toy(q Pen, o *game.Shot, t float64) {
	left := 1 - o.Age/o.Life
	q.Light(q.M.T.Up(0.2), 1.6, 0xffe26a, 0.25+0.2*math.Sin(t*(10+30*(1-left))))
	glow := q.Of(Lit)
	for i := range 2 { // it calls them
		k := math.Mod(o.Age*1.4+float64(i)/2, 1)
		glow.Ring(0, 0, 0, 0.5+k*2.6, 0.12*(1-k)+0.01, 0xffe26a)
	}
	z := 1.5 + 0.5*math.Max(0, 1-left*4)*(1+math.Sin(t*40)*0.3)
	q = q.Yaw(o.Age*4).At(0, 0.05*math.Abs(math.Sin(t*18)), 0.25).Size(z).Inked(ink).Of(Wool)
	q.Soft(0, 0.14, 0, 0.19, 0.16, 0.28, 0xff6f91)
	q.Thorn(v(0, 0.12, -0.2), v(0, 0.1, -0.44), 0.12, 0xffa9c0)
	bare := q
	bare.Ink = 0
	bare.Ball(0, 0.1, -0.44, 0.035, 0.035, 0.035, 0x2a1f33)
	for _, s := range []float64{-1, 1} {
		q.Ball(s*0.12, 0.3, -0.12, 0.09, 0.09, 0.03, 0xffa9c0)
		bare.Ball(s*0.08, 0.18, -0.29, 0.025, 0.03, 0.025, 0x2a1f33)
	}
	q.Rod(v(0, 0.1, 0.25), v(math.Sin(t*20)*0.12, 0.16, 0.6), 0.02, 0xffa9c0)
	key := q.Of(Metal).At(0, 0.3, 0.08).Yaw(t * 9)
	key.Rod(v(0, 0, 0), v(0, 0.12, 0), 0.02, 0xffd84a)
	key.Box(0, 0.18, 0, 0.11, 0.06, 0.02, 0xffd84a)
}

// flap is the way to the next place: a little door that stands in the open.
func flap(p Pen, g *game.Game, t float64) {
	a := g.Arena
	q := p.At(a.Flap.X, a.Flap.Y, a.Flap.Z).Yaw(vec.Yaw(a.Flap.Sub(a.Start))).Inked(ink * 1.3)
	for _, s := range []float64{-1, 1} {
		q.Of(Wood).Box(s*0.95, 1.05, 0, 0.17, 1.05, 0.2, 0xf5efe0)
		q.Of(Stone).Box(s*1.05, 0.12, 0, 0.32, 0.12, 0.4, 0x8a86a8)
	}
	q.Of(Wood).Box(0, 2.2, 0, 1.25, 0.18, 0.24, 0xf5efe0)
	for _, s := range []float64{-1, 1} { // it has ears
		q.Thorn(v(s*0.8, 2.3, 0), v(s*0.95, 2.95, 0), 0.24, noodleFur)
	}
	if !g.Ready {
		q.Of(Wood).Box(0, 1.02, 0, 0.78, 1, 0.07, 0x5b6a9c)
		q.Of(Metal).Box(0, 0.95, 0, 0.16, 0.2, 0.12, 0xf7d23e)
		return
	}
	k := 0.5 + 0.5*math.Sin(t*3)
	glow := q.Of(Lit)
	glow.Ink = 0
	glow.Box(0, 1.02, 0, 0.78, 1, 0.03, Color(0x2f9ae0).Mix(0x9af0ff, k*0.5))
	for i := range 4 {
		z := math.Mod(t*0.6+float64(i)/4, 1)
		glow.Box(0, 1.02, 0, 0.78*z, z, 0.045+0.01*(1-z), Color(0x2f9ae0).Mix(0xffffff, 0.3+0.4*(1-z)))
	}
	for i := range 9 { // light that can be seen from far away
		p.Light(a.Flap.Up(1.2+float64(i)*1.9), 1.9, 0x6fe0ff, 0.22)
	}
	if len(p.B.Lights) < 5 {
		p.B.Lights = append(p.B.Lights, Light{At: a.Flap.Up(1.5), Color: [3]float32{0.6, 1.8, 2.4}, Far: 9})
	}
}

// gauge is a wheel that shows how much a weapon has left, one mark for every shot if there are not too many. It faces +Z.
func gauge(p Pen, r float64, marks int, left float64) {
	p.Of(Metal).Rod(v(0, 0, -0.03), v(0, 0, 0), r, 0x23253a)
	p = p.Of(Lit)
	p.Ink = 0
	c := Color(0x6fe0ff)
	if left <= 0.5 {
		c = 0xffd84a
	}
	if left <= 0.25 {
		c = 0xff5a4d
	}
	n := left * float64(marks)
	for i := range marks { // the last ones to go are the first on the clock
		k := c
		if float64(i) >= n-0.01 {
			k = 0x3a3f5c
		}
		p.Roll(-(float64(i)+0.5)/float64(marks)*2*math.Pi).Box(0, r*0.72, 0.004, r*0.72*math.Pi/float64(marks)*0.74, r*0.19, 0.004, k)
	}
	p.Rod(v(0, 0, 0), v(0, 0, 0.004), r*0.3, c)
}

// mouse is the face of a toy, or only a dark shape when it is gone. It looks at +Z.
func mouse(p Pen, there bool) {
	c, ear := Color(0xff6f91), Color(0xffc2d4)
	if !there {
		c, ear = 0x3a3f5c, 0x2b2e47
	}
	for _, s := range []float64{-1, 1} {
		p.Of(Wool).Rod(v(s*0.07, 0.07, -0.01), v(s*0.07, 0.07, 0.01), 0.045, c)
		p.Of(Wool).Inked(0).Rod(v(s*0.07, 0.07, 0.01), v(s*0.07, 0.07, 0.014), 0.028, ear)
	}
	p.Of(Wool).Ball(0, 0, 0.01, 0.08, 0.07, 0.04, c)
	if !there {
		return
	}
	face := p.Of(Lit).Inked(0)
	for _, s := range []float64{-1, 1} {
		face.Ball(s*0.03, 0.016, 0.048, 0.013, 0.017, 0.008, 0x1b1a2e)
	}
	face.Ball(0, -0.016, 0.053, 0.012, 0.009, 0.009, 0xffe26a)
}

// weapon draws the one in the paw, pointing to -Z, with how much it has left. Heat is how recently it was used.
func weapon(p Pen, g *game.Game, heat, t float64) {
	bare := p
	bare.Ink = 0
	gun := g.P.Gun
	full := math.Max(1, g.Arm(gun).Full)
	left := vec.Clamp(math.Floor(g.P.Ammo[gun])/full, 0, 1)
	switch gun {
	case game.Hairball: // a cardboard tube with a fluffy end
		p.Rod(v(0, 0, 0.2), v(0, 0, -0.34), 0.085, 0xd9b07a)
		for i := range 3 {
			z := 0.1 - float64(i)*0.17
			p.Rod(v(0, 0, z), v(0, 0, z-0.045), 0.092, 0x7a5bd0)
		}
		bare.Rod(v(0, 0, -0.33), v(0, 0, -0.345), 0.068, 0x2a1f33)
		bare.Of(Wool).Ball(0, 0, -0.3+heat*0.05, 0.06, 0.06, 0.06, 0xb39cf0)
	case game.Spray: // the one thing that every cat is afraid of
		p = p.At(-0.02, 0.17, 0)
		bare.M = p.M
		p.Of(Plain).Rod(v(0, -0.36, 0.06), v(0, -0.1, 0.06), 0.125, 0xeaf6ff)
		if left > 0 { // the water goes down with every squirt
			top := -0.355 + 0.25*left
			bare.Of(Lit).Rod(v(0, -0.355, 0.06), v(0, top, 0.06), 0.129, 0x2f9af0)
			bare.Of(Lit).Rod(v(0, top-0.012, 0.06), v(0, top, 0.06), 0.131, 0xa8e6ff)
		}
		for i := range 3 { // marks on the glass
			y := -0.355 + 0.0625*float64(i+1)
			bare.Of(Plain).Roll(0).Box(-0.02, y, 0.187, 0.03, 0.004, 0.006, 0x1b1a2e)
		}
		p.Of(Plain).Rod(v(0, -0.1, 0.06), v(0, -0.02, 0.05), 0.07, 0xcfeeff)
		p.Box(0, 0.05, -0.02, 0.07, 0.065, 0.2, 0xffffff)
		p.Box(0, 0.125, 0.03, 0.055, 0.02, 0.13, 0xff6f91)
		p.Rod(v(0, 0.05, -0.2), v(0, 0.05, -0.27), 0.04, 0xff6f91)
		bare.Rod(v(0, 0.05, -0.268), v(0, 0.05, -0.275), 0.018, 0x2a1f33)
		p.Rod(v(0, 0, -0.12), v(0, -0.13, -0.13+heat*0.05), 0.022, 0xff6f91)
	case game.Yarn: // a drainpipe with a ball of yarn in it
		p.Of(Metal).Rod(v(0, 0, 0.2), v(0, 0, -0.3), 0.115, 0x5fae8f)
		p.Of(Metal).Rod(v(0, 0, -0.26), v(0, 0, -0.34), 0.145, 0x8fd9bb)
		p.Of(Metal).Rod(v(0, 0, 0.22), v(0, 0, 0.14), 0.135, 0x3f8a6f)
		bare.Rod(v(0, 0, -0.335), v(0, 0, -0.345), 0.118, 0x1f2a2a)
		if heat < 0.4 {
			p.Of(Wool).Ball(0, 0, -0.33, 0.105, 0.105, 0.105, 0xff6f91)
		}
		p.Of(Metal).Rod(v(0, 0.08, 0.1), v(-0.02, 0.2, 0.1), 0.03, 0x3f8a6f)
		dial := p.At(-0.02, 0.21, 0.13).Yaw(-0.3).Pitch(-0.3)
		gauge(dial, 0.12, int(full), left)
		if g.Arm(gun).Toy { // one face for each mouse that is left, on a shelf next to the wheel
			p.Of(Metal).Rod(v(-0.02, 0.1, 0.1), v(-0.2, 0.1, 0.1), 0.02, 0x3f8a6f)
			for i := range game.MostMice {
				up := g.P.Mice >= float64(i+1)
				face := p.At(-0.2, 0.15+0.15*float64(i), 0.13).Yaw(-0.2).Pitch(-0.2).Size(0.8)
				if up {
					face = face.Roll(math.Sin(t*5+float64(i)*2) * 0.12)
				}
				mouse(face, up)
			}
		}
	case game.Rifle: // two rails with magnets along them, and a rack on top that the chopsticks fall out of
		wait := vec.Clamp(g.P.Wait/g.Arm(gun).Wait, 0, 1)
		fell := vec.Clamp((0.8-wait)/0.35, 0, 1) // how far the next one has come down
		fell *= fell
		p.Of(Metal).Box(0, -0.045, 0.13, 0.07, 0.05, 0.19, 0x3a3f52)
		p.Of(Metal).Box(0, -0.03, -0.42, 0.028, 0.02, 0.4, 0x545b75)
		for _, s := range []float64{-1, 1} {
			p.Of(Metal).Box(s*0.043, 0.012, -0.3, 0.012, 0.02, 0.52, 0xdfe4ee)
		}
		for i := range 5 { // they light up one after the other
			z := -0.24 - float64(i)*0.135
			c := Color(0x2b4a66)
			if (1-wait)*5 > float64(i)+0.4 {
				c = 0x6fe0ff
			}
			c = c.Mix(0xffffff, math.Min(1, heat*0.6)).Mix(0xff7a2a, g.P.Heat)
			p.Of(Metal).Box(0, -0.035, z, 0.075, 0.018, 0.024, 0x3a3f52)
			for _, s := range []float64{-1, 1} {
				p.Of(Lit).Box(s*0.07, 0.015, z, 0.014, 0.04, 0.024, c)
			}
		}
		slot := func(i int) V { // the first one is on the rails, and the others are above it, from side to side
			if i == 0 {
				return v(0, 0.018, 0)
			}
			return v([]float64{-0.017, 0.017}[i%2], 0.07+0.0165*float64(i), 0)
		}
		for i := range int(g.P.Ammo[gun]) {
			o := slot(i+1).To(slot(i), fell)
			q := p.At(o.X, o.Y, 0).Inked(0.003)
			q.Of(Wood).Rod(v(0, 0, 0.24), v(0, 0, -0.26), 0.0135, 0xffe0a0)
			q.Rod(v(0, 0, 0.245), v(0, 0, 0.17), 0.0145, 0xe8483f)
		}
		if k := g.P.Heat; k > 0 { // the one on the rails burns, from the tip back
			fire := bare.Of(Lit)
			for i := range 9 {
				f := float64(i)
				z := -0.62 + 0.085*f*k
				up := (0.13 + 0.07*math.Sin(t*23+f*2.1)) * (0.4 + 0.9*k)
				x := 0.012 * math.Sin(t*17+f*1.7)
				fire.Thorn(v(x, 0.01, z), v(x*2.5, 0.02+up*1.5, z+0.05), 0.035*(0.5+0.7*k), 0xff7a2a)
				fire.Thorn(v(x, 0.012, z-0.004), v(x*2, 0.02+up*0.9, z+0.03), 0.02*(0.5+0.7*k), 0xffe26a)
			}
			fire.Rod(v(0, 0.018, 0.2), v(0, 0.018, -0.66), 0.014, Color(0xffe0a0).Mix(0xff5a2a, k))
			p.Light(v(0, 0.06, -0.5), 0.25+0.25*k, 0xff8a3a, 0.7*k)
		}
		p.Of(Plain).Box(0.05, 0.2, -0.01, 0.006, 0.15, 0.2, 0xfff6e6) // the rack is open on this side, to see them drop
		p.Of(Plain).Box(0, 0.2, -0.21, 0.056, 0.15, 0.008, 0xfff6e6)
		p.Of(Plain).Box(-0.05, 0.2, 0.17, 0.007, 0.15, 0.01, 0xe8483f)
		p.Of(Plain).Box(-0.05, 0.075, -0.01, 0.007, 0.018, 0.2, 0xe8483f)
		p.Of(Plain).Box(-0.05, 0.345, -0.01, 0.007, 0.01, 0.2, 0xe8483f)
		p.Of(Plain).Box(0.05, 0.345, -0.01, 0.009, 0.01, 0.2, 0xe8483f)
	case game.Tennis: // the machine itself. The barrels are drawn with the paws, since they turn
		p.Of(Metal).Box(0, 0, 0.14, 0.12, 0.12, 0.14, 0x3f8a6f)
		p.Of(Metal).Rod(v(0, 0.12, 0.14), v(0, 0.27, 0.14), 0.1, 0x8fd9bb)
		gauge(p.At(-0.03, 0.17, 0.26).Yaw(-0.3).Pitch(-0.3), 0.11, 15, left)
		for i := range int(math.Ceil(left * 5)) {
			a := float64(i)*1.257 + heat
			p.Of(Wool).Ball(math.Cos(a)*0.055, 0.29, 0.14+math.Sin(a)*0.055, 0.05, 0.05, 0.05, 0xd6f04a)
		}
	}
}

// Paws draws what the cat itself can see of the cat. The camera is where m is, looking along -Z.
func (s *Scene) Paws(b *Batch, g *game.Game, m vec.Mat, t float64) {
	p := &g.P
	if p.Gun != s.gun {
		s.gun, s.Swap = p.Gun, 1
	}
	pen := NewPen(b)
	pen.M = m
	fast := math.Min(1, p.Vel.Flat().Len()/9)
	if !p.Ground {
		fast = 0
	}
	bob, sway := math.Sin(p.Walked*1.5)*fast, math.Cos(p.Walked*0.75)*fast
	drop := vec.Clamp(p.Vel.Y*-0.006, -0.05, 0.05)
	dash := vec.Clamp(p.Dash*6, 0, 1)
	high := -0.28
	if p.Gun == game.Spray { // held up, so that the water can be seen
		high = -0.17
	}
	hand := pen.At(0.3+sway*0.014, high+bob*0.011+drop-s.Swap*0.35-dash*0.08, -0.72+s.Kick*0.1).Yaw(0.05).Pitch(s.Kick*0.16 - s.Swap*0.7 + dash*0.4).Size([game.Held]float64{0.8, 0.62, 0.66, 0.6, 0.56}[p.Gun]).Inked(0.005)
	if p.Power == game.Feral {
		s.claws(pen, g, bob, drop, t)
		s.shoulder(b, pen, g, m, t)
		return
	}
	if p.Jet { // sparks from the jetpack, on both sides
		at, down := v(0, 0, 0), v(0, -5, 0).Add(p.Vel.Mul(0.6))
		for _, side := range []float64{-1, 1} {
			at = m.On(v(side*0.62, -0.42, -1.05))
			s.bits = append(s.bits, bit{pos: at, vel: down.Add(v(s.rnd()-0.5, -s.rnd(), s.rnd()-0.5)), size: 0.05 + 0.05*s.rnd(), color: []Color{0xffd84a, 0xff8a3a, 0xffffff}[s.n%3], end: 0.25, mesh: Ball, mat: Lit})
		}
	}
	weapon(hand, g, s.Kick, t)
	if p.Gun == game.Tennis { // the drum goes round
		s.turned += p.Spin * 0.5
		drum := hand.Of(Metal).At(0, 0.02, -0.12).Roll(s.turned)
		for i := range 5 {
			a := float64(i) * 1.257
			x, y := math.Cos(a)*0.075, math.Sin(a)*0.075
			drum.Rod(v(x, y, 0.05), v(x, y, -0.32), 0.036, 0xdfe4ee)
		}
		drum.Rod(v(0, 0, -0.2), v(0, 0, -0.24), 0.125, 0x3f8a6f)
	}
	arm := func(from, to V) {
		q := pen.Of(Fur).Inked(0.0055)
		q.Rod(from, to.To(from, 0.1), 0.058, noodleFur)
		q.Rod(to.To(from, 0.2), to.To(from, 0.06), 0.066, noodlePaw)
		q.Shape(Foot, to.X, to.Y, to.Z, 0.068, 0.055, 0.09, noodlePaw)
		for i := range 3 { // toes
			q.Shape(Foot, to.X-0.044+float64(i)*0.044, to.Y-0.012, to.Z-0.09, 0.021, 0.034, 0.03, noodlePaw)
		}
	}
	grip := hand.M.On(v(0.02, -0.1, 0.12))
	if p.Gun == game.Spray { // by the neck, and not in front of the water
		grip = hand.M.On(v(0.12, 0.12, 0.1))
	}
	inv := func(w V) V { d := w.Sub(m.T); return v(d.Dot(m.X), d.Dot(m.Y), d.Dot(m.Z)) }
	arm(v(0.48, -0.62, -0.05), inv(grip))
	off := v(-0.33-sway*0.014, -0.35-bob*0.013+drop+dash*0.16, -0.62-dash*0.2)
	if p.Gun != game.Hairball && p.Gun != game.Spray {
		off = inv(hand.M.On(v(-0.09, -0.1, -0.14)))
	}
	dual := p.Gun == game.Hairball && g.HasAlt()
	if p.Slam {
		s.raise = math.Min(1, s.raise+0.16)
	} else if s.stamp <= 0 {
		s.raise = 0
	}
	if s.raise > 0 || s.stamp > 0 { // one big paw goes up, and comes down hard
		up, down := v(-0.2, 0.2, -0.85), v(-0.1, -0.29, -1)
		to, tilt := v(-0.4, -0.55, -0.6).To(up, s.raise*(2-s.raise)), 0.9*s.raise
		if s.stamp > 0 {
			k := 1 - s.stamp
			to, tilt = up.To(down, math.Min(1, k*9)), 0.9-0.8*math.Min(1, k*9)
			if k > 0.55 {
				to = down.To(v(-0.45, -0.75, -0.6), (k-0.55)/0.45)
			}
		}
		from := v(-0.62, -0.72, -0.1)
		q := pen.Of(Fur).Inked(0.0055)
		q.Rod(from, to.To(from, 0.1), 0.066, noodleFur)
		q.Rod(to.To(from, 0.24), to.To(from, 0.06), 0.076, noodlePaw)
		q = q.At(to.X, to.Y, to.Z).Pitch(tilt)
		q.Shape(Foot, 0, 0, 0, 0.15, 0.085, 0.16, noodlePaw)
		for i := range 4 {
			x := (float64(i) - 1.5) * 0.074
			q.Shape(Foot, x, -0.01, -0.155, 0.04, 0.055, 0.055, noodlePaw)
			q.Of(Metal).Thorn(v(x, 0, -0.2), v(x, -0.035, -0.28), 0.014, 0xfff6e6)
		}
	} else {
		if dual { // the other tube, for the other paw
			left := pen.At(-0.3+sway*0.014, high-bob*0.011+drop-s.Swap*0.35-dash*0.08, -0.72+s.Kick2*0.1).Yaw(-0.05).Pitch(s.Kick2*0.16 - s.Swap*0.7 + dash*0.4).Size(0.8).Inked(0.005)
			weapon(left, g, s.Kick2, t)
			off = inv(left.M.On(v(-0.02, -0.1, 0.12)))
		}
		arm(v(-0.5, -0.66, -0.05), off)
	}
	s.shoulder(b, pen, g, m, t)
}

// shoulder is the laser that sits there, if there is one.
func (s *Scene) shoulder(b *Batch, pen Pen, g *game.Game, m vec.Mat, t float64) {
	p := &g.P
	if p.Rank[game.Shoulder] > 0 {
		at, way := podAt, v(math.Sin(t*0.9)*0.25, math.Sin(t*1.3)*0.08, -1)
		if f := p.Marks[0]; f != nil {
			d := f.Mid().Sub(m.On(at))
			way = v(d.Dot(m.X), d.Dot(m.Y), d.Dot(m.Z)).Unit()
		}
		q := pen.Inked(0.005).Of(Metal)
		q.Of(Fur).Soft(at.X-0.06, at.Y-0.42, at.Z+0.05, 0.3, 0.26, 0.24, noodleFur)
		q.Rod(at.Add(v(-0.02, -0.2, 0.02)), at.Add(v(-0.02, -0.14, 0.02)), 0.1, 0x7a5bd0)
		q.Rod(at.Add(v(-0.02, -0.16, 0.02)), at, 0.035, 0x3a3f52)
		q.Ball(at.X, at.Y, at.Z, 0.062, 0.062, 0.062, 0x8d96b0)
		q.Rod(at.Sub(way.Mul(0.09)), at.Add(way.Mul(0.13)), 0.05, 0xdfe4ee)
		q.Rod(at.Add(way.Mul(0.11)), at.Add(way.Mul(0.17)), 0.06, 0x3a3f52)
		tip := q.Of(Lit)
		tip.Ink = 0
		tip.Ball(at.X+way.X*0.17, at.Y+way.Y*0.17, at.Z+way.Z*0.17, 0.036, 0.036, 0.036, Color(0x4a1520).Mix(0xff3a4a, math.Max(p.Charge*p.Charge, p.Zapping*3)))
		if p.Zapping > 0 || p.Charge >= 1 {
			NewPen(b).Light(m.On(at.Add(way.Mul(0.18))), 0.1+math.Max(0, p.Zapping)*0.3, 0xff3a4a, 0.9)
		}
	}
}

// podAt is where the shoulder laser sits, as the cat sees it.
var podAt = v(-0.9, -0.27, -1.35)

// Beam is what the shoulder laser fires, drawn with the rest of the world so that things can be in front of it.
func (s *Scene) Beam(b *Batch, g *game.Game, m vec.Mat) {
	p := &g.P
	if p.Zapping <= 0 {
		return
	}
	pen := NewPen(b)
	for _, f := range p.Marks {
		if f == nil {
			continue
		}
		from, to := m.On(podAt.Add(v(0.03, 0, -0.2))), f.Mid()
		far := to.Sub(from).Len()
		pen.Of(Lit).Rod(from, to, 0.018+0.012*math.Sin(p.Zapping*90), 0xff8a94)
		n := int(math.Min(24, far*1.2)) + 1
		for i := range n {
			pen.Light(from.To(to, (float64(i)+0.5)/float64(n)), 0.4, 0xff2a3a, 0.4)
		}
		pen.Light(to, 1.1, 0xff3a4a, 0.9)
		b.Lights = append(b.Lights, Light{At: to.Up(f.R + 0.3), Color: [3]float32{3, 0.3, 0.4}, Far: 5})
	}
}
