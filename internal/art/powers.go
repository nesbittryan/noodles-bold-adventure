package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// streak is where a chopstick went.
type streak struct {
	a, b V
	age  float64
}

const (
	zoomColor  Color = 0xffd84a
	feralColor Color = 0xff5a3a
	nipColor   Color = 0x9be86a
)

// wild takes in what the powers do.
func (s *Scene) wild(e game.Event) {
	at := e.At
	switch e.Kind {
	case game.Wilder:
		c := zoomColor
		if game.Power(e.N) == game.Feral {
			c = feralColor
		}
		s.burst(at.Up(0.6), 40, 11, 0.12, 0.7, 4, Lit, Ball, c, 0xffffff)
		s.flashes = append(s.flashes, flash{at: at.Up(0.3), r: 6, color: c, end: 0.5, ring: true})
		s.Shake, s.Swap = 0.6, 1
	case game.Calm:
		s.Swap = 1
	case game.Swipe:
		s.Slash, s.hand = 1, e.N
	case game.Whiff:
		s.burst(at, 26, 3.5, 0.12, 0.9, 1, Leaves, Ball, nipColor, 0x5fae4a, 0xd8ffb0)
	case game.Blast:
		r := float64(e.N) / 10
		for i, c := range []Color{0xffffff, 0xff9ac0, 0xffd84a} {
			s.flashes = append(s.flashes, flash{at: at.Up(float64(i) * 0.35), r: r * (1 - 0.12*float64(i)), color: c, end: 0.45 + 0.08*float64(i), ring: true})
		}
		s.burst(at, 60, 16, 0.13, 0.7, 5, Lit, Ball, 0xff9ac0, 0xffd84a, 0xffffff)
		s.Shake = math.Max(s.Shake, 0.7)
	case game.Gulp:
		s.burst(at, 10, 3, 0.09, 0.3, 0, Fur, Ball, 0xc9c4d8, 0xffffff)
		s.Kick = 0.6
	case game.Splinters:
		s.burst(at, 34, 13, 0.1, 0.5, 8, Wood, Box, 0xe8c07a, 0xb98a4a, 0xfff0c8)
		s.flashes = append(s.flashes, flash{at: at, r: 4, color: 0xffe0a0, end: 0.25, ring: true})
	}
}

// company draws the clouds and the kittens, and shows who has lost their head.
func (s *Scene) company(p Pen, g *game.Game, t float64) {
	for n, c := range g.Clouds {
		k := math.Min(1, math.Min(c.Age*4, (c.Life-c.Age)*2))
		for i := range 16 {
			f := float64(i) + float64(n)*7
			a, r := f*2.4+t*(0.5+0.03*f), c.R*math.Sqrt((float64(i)+0.5)/16)
			at := c.Pos.Add(v(math.Cos(a)*r, math.Sin(t*1.3+f)*0.35+0.1, math.Sin(a)*r))
			p.Light(at, 1.1*k, nipColor, 0.2)
			p.Of(Leaves).At(at.X, at.Y, at.Z).Yaw(t*2+f).Roll(math.Sin(t*3+f)).Ball(0, 0, 0, 0.13*k, 0.02, 0.08*k, []Color{nipColor, 0x5fae4a, 0xd8ffb0}[i%3])
		}
		p.Of(Lit).At(c.Pos.X, c.Pos.Y-0.6, c.Pos.Z).Ring(0, 0, 0, c.R*k, 0.02, nipColor)
	}
	for _, f := range g.Foes {
		if f.Mad > 0 {
			for i := range 3 {
				a := t*5 + float64(i)*2.09
				p.Of(Leaves).Ball(f.Pos.X+math.Cos(a)*0.5, f.Pos.Y+f.H+0.35, f.Pos.Z+math.Sin(a)*0.5, 0.09, 0.09, 0.09, nipColor)
			}
		}
	}
	for i, k := range g.Kittens {
		q := p.At(k.Pos.X, k.Pos.Y+k.Hop+math.Abs(math.Sin(k.Step*4))*0.09, k.Pos.Z).Yaw(k.Yaw).Pitch(0.1 * math.Sin(k.Step*4)).Size(0.34)
		Cat(q, t+float64(i)*1.7, 0)
		c := []Color{0xff6f91, 0x6fd3e0, 0xffd84a}[i%3]
		q.Of(Cloth).Can(0, 0.83, -0.05, 0.19, 0.045, c)
		if k.Threw > 0 {
			p.Light(k.Pos.Up(0.55+k.Hop), 0.5, c, k.Threw*4)
		}
	}
	for _, z := range s.streaks {
		k := 1 - z.age/0.2
		p.Of(Lit).Rod(z.a, z.b, 0.022*k, 0xfff0c8)
		p.Light(z.a.To(z.b, 0.02), 0.5, 0xffe0a0, k)
	}
	if at := g.P; at.Sucks { // everything goes in
		eye, way := at.Pos.Up(game.Eye-0.25), vec.Dir(at.Yaw, at.Pitch)
		side := way.Cross(v(0, 1, 0)).Unit()
		up := side.Cross(way)
		far := g.Arm(game.Cannon).Wide
		for i := range 34 {
			f := float64(i)
			k := 1 - math.Mod(t*1.9+hash(i), 1)
			a, r := f*2.4+t*4, far*k*0.3*math.Sqrt(hash(i+50))+0.05
			q := eye.Add(way.Mul(0.9 + far*k)).Add(side.Mul(math.Cos(a) * r)).Add(up.Mul(math.Sin(a) * r))
			p.Of(Lit).Rod(q, q.Sub(way.Mul(0.35)), 0.012, 0xdfe8ff)
		}
	}
}

// claws are what is left of the paws when the cat goes feral.
func (s *Scene) claws(pen Pen, g *game.Game, bob, drop, t float64) {
	for i, side := range []float64{-1, 1} {
		k := 0.0
		if i == s.hand {
			k = s.Slash
		}
		hit := math.Sin(math.Min(1, (1-k)*1.6) * math.Pi) // out and back
		if k == 0 {
			hit = 0
		}
		to := v(side*(0.36-0.42*hit), -0.3+0.22*hit+bob*side*0.012+drop, -0.62-0.22*hit)
		q := pen.Of(Fur).Inked(0.0055)
		q.Rod(v(side*0.5, -0.66, -0.05), to, 0.062, noodleFur)
		q.Shape(Foot, to.X, to.Y, to.Z, 0.08, 0.06, 0.1, noodlePaw)
		for j := range 4 {
			x := to.X + (float64(j)-1.5)*0.042
			q.Of(Metal).Thorn(v(x, to.Y+0.02, to.Z-0.07), v(x-side*0.03*hit, to.Y-0.015, to.Z-0.23), 0.017, 0xfff6e6)
		}
		if k > 0.25 { // three cuts in the air
			w := pen.Of(Lit)
			w.Ink = 0
			for j := range 3 {
				o := float64(j)*0.085 - 0.08
				a, b := v(side*0.42, 0.2+o, -0.95), v(-side*0.34, -0.16+o, -0.95)
				a = a.To(b, math.Max(0, 1-k*1.3))
				w.Rod(a, a.To(b, 0.5), 0.004, 0xffffff)
				w.Rod(a.To(b, 0.45), b, 0.009*k, 0xffb0a0)
			}
		}
	}
}
