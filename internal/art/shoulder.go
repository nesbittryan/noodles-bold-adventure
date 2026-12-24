package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// perch is where the thing on the shoulder turns, as the cat sees it: next to the eye, and too far to the side for what
// holds it to be seen.
var perch = v(-0.84, 0.02, -0.8)

// pod says how the thing on the shoulder stands, and where the end of it is.
func (s *Scene) pod(g *game.Game, m vec.Mat, t float64) (at, way, tip V) {
	at = perch.Add(v(-0.3*s.mounted, -0.25*s.mounted, 0))
	way = v(math.Sin(t*0.9)*0.1+0.12, math.Sin(t*1.3)*0.05, -1).Unit()
	if f := g.P.Marks[0]; f != nil {
		d := f.Mid().Sub(m.On(at))
		way = v(d.Dot(m.X), d.Dot(m.Y), d.Dot(m.Z)).Unit()
		// it does not turn into the face of the cat when somebody is behind it
		way = vec.Dir(vec.Clamp(vec.Yaw(way), -0.4, 0.9), vec.Clamp(math.Asin(way.Y), -0.6, 0.7))
	}
	long := 0.41
	if g.P.Mount == game.Spray {
		long = 0.32
		at.X += 0.07 // so that all of the bottle can be seen
	}
	at = at.Sub(way.Mul(0.03 * s.Kick3))
	return at, way, at.Add(way.Mul(long))
}

// shoulder is the laser or the spray bottle, whichever sits there. It comes in from behind, high above the paws.
func (s *Scene) shoulder(pen Pen, g *game.Game, m vec.Mat, t float64) {
	p := &g.P
	if p.Mount == game.Hairball {
		return
	}
	at, way, tip := s.pod(g, m, t)
	s.muzzle = m.On(tip)
	q := pen.Inked(0.005).Of(Metal)
	d := q.At(at.X, at.Y, at.Z).Yaw(vec.Yaw(way)).Pitch(math.Asin(way.Y))
	lit := d.Of(Lit).Inked(0)
	d.Rod(v(0, 0, 0.6), v(0, 0, -0.02), 0.085, 0x7a5bd0) // what holds it is the same for both
	d.Rod(v(0, 0, 0.02), v(0, 0, -0.05), 0.1, 0xffd84a)
	if p.Mount == game.Spray {
		s.bottle(q.At(at.X+way.X*0.13, at.Y, at.Z+way.Z*0.13), d, g)
		return
	}
	d.Rod(v(0, 0, -0.02), v(0, 0, -0.1), 0.085, 0x7a5bd0)
	d.Rod(v(0, 0, -0.1), v(0, 0, -0.34), 0.05, 0xdfe4ee)
	d.Rod(v(0, 0, -0.32), v(0, 0, -0.4), 0.068, 0x3a3f52)
	d.Box(0, 0.1, -0.02, 0.02, 0.03, 0.14, 0x3a3f52)
	const rings = 4 // they light up one after the other while it charges
	for i := range rings {
		c := Color(0x3a3f5c)
		if p.Charge*rings >= float64(i+1) || p.Zapping > 0 {
			c = 0xff3a4a
		}
		z := -0.13 - float64(i)*0.045
		lit.Rod(v(0, 0, z), v(0, 0, z-0.02), 0.055, c)
	}
	lit.Ball(0, 0, -0.4, 0.045, 0.045, 0.045, Color(0x4a1520).Mix(0xff3a4a, vec.Clamp(math.Max(p.Charge*p.Charge, p.Zapping*3), 0, 1)))
	if p.Zapping > 0 || p.Charge >= 1 {
		pen.Light(tip, 0.1+math.Max(0, p.Zapping)*0.3, 0xff3a4a, 0.9)
	}
}

// bottle is the spray bottle. It hangs upright below its nozzle, so that the water in it can be seen going down.
func (s *Scene) bottle(up, nozzle Pen, g *game.Game) {
	const top, bottom, r = -0.09, -0.32, 0.088
	up.Of(Plain).Rod(v(0, bottom, 0), v(0, top, 0), r, 0xeaf6ff)
	up.Of(Plain).Rod(v(0, top, 0), v(0, -0.02, 0), 0.05, 0xff6f91)
	bare := up.Inked(0)
	if left := vec.Clamp(g.P.Ammo[game.Spray]/g.Arm(game.Spray).Full, 0, 1); left > 0.02 {
		c := Color(0x2f9af0)
		if g.P.Dry { // it does nothing until it is full
			c = 0x8d96b0
		}
		y := bottom + 0.004 + (top-bottom-0.03)*left
		bare.Of(Lit).Rod(v(0, bottom+0.004, 0), v(0, y, 0), r+0.003, c)
		bare.Of(Lit).Rod(v(0, y-0.01, 0), v(0, y, 0), r+0.005, c.Mix(0xffffff, 0.6))
	}
	n := nozzle.Of(Plain)
	n.Box(0, 0.01, -0.14, 0.06, 0.055, 0.12, 0xffffff)
	n.Box(0, 0.075, -0.12, 0.045, 0.016, 0.09, 0xff6f91)
	n.Rod(v(0, 0.01, -0.25), v(0, 0.01, -0.31), 0.038, 0xff6f91)
	n.Inked(0).Rod(v(0, 0.01, -0.309), v(0, 0.01, -0.315), 0.018, 0x2a1f33)
	n.Rod(v(0, -0.03, -0.21), v(0, -0.13, -0.22+0.05*s.Kick3), 0.018, 0xff6f91)
}

// Beam is what the shoulder laser fires, drawn with the rest of the world so that things can be in front of it.
func (s *Scene) Beam(b *Batch, g *game.Game, m vec.Mat, t float64) {
	p := &g.P
	if p.Mount != game.Laser || p.Zapping <= 0 {
		return
	}
	_, _, tip := s.pod(g, m, t)
	pen, from := NewPen(b), m.On(tip)
	for _, f := range p.Marks {
		if f == nil {
			continue
		}
		to := f.Mid()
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
