// Package vec has the small amount of 3D maths the game needs. Y is up, and a yaw of zero looks along -Z.
package vec

import "math"

// V is a point or a direction.
type V struct{ X, Y, Z float64 }

func (a V) Add(b V) V           { return V{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a V) Sub(b V) V           { return V{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a V) Mul(k float64) V     { return V{a.X * k, a.Y * k, a.Z * k} }
func (a V) Dot(b V) float64     { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a V) Len() float64        { return math.Sqrt(a.Dot(a)) }
func (a V) Flat() V             { return V{a.X, 0, a.Z} }
func (a V) Up(y float64) V      { return V{a.X, a.Y + y, a.Z} }
func (a V) To(b V, k float64) V { return a.Add(b.Sub(a).Mul(k)) }
func (a V) Cross(b V) V {
	return V{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}

// Unit is a in the same direction, one long. Nothing stays nothing.
func (a V) Unit() V {
	if l := a.Len(); l > 1e-9 {
		return a.Mul(1 / l)
	}
	return V{}
}

// Dir is where somebody with this yaw and pitch is looking.
func Dir(yaw, pitch float64) V {
	return V{math.Sin(yaw) * math.Cos(pitch), math.Sin(pitch), -math.Cos(yaw) * math.Cos(pitch)}
}

// Yaw is the way to turn to look along d.
func Yaw(d V) float64 { return math.Atan2(d.X, -d.Z) }

// Turn is the shortest way round from one angle to another.
func Turn(from, to float64) float64 { return math.Remainder(to-from, 2*math.Pi) }

func Clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }
func Mix(a, b, k float64) float64     { return a + (b-a)*k }

// Ease goes smoothly from 0 to 1 as x goes from a to b.
func Ease(a, b, x float64) float64 {
	k := Clamp((x-a)/(b-a), 0, 1)
	return k * k * (3 - 2*k)
}

// Mat puts a shape somewhere: its three sides, and where its middle goes.
type Mat struct{ X, Y, Z, T V }

var Ident = Mat{X: V{1, 0, 0}, Y: V{0, 1, 0}, Z: V{0, 0, 1}}

// On is the point p of the shape, in the world.
func (m Mat) On(p V) V               { return m.Way(p).Add(m.T) }
func (m Mat) Way(p V) V              { return m.X.Mul(p.X).Add(m.Y.Mul(p.Y)).Add(m.Z.Mul(p.Z)) }
func (m Mat) Mul(n Mat) Mat          { return Mat{m.Way(n.X), m.Way(n.Y), m.Way(n.Z), m.On(n.T)} }
func (m Mat) At(x, y, z float64) Mat { m.T = m.On(V{x, y, z}); return m }
func (m Mat) Scale(x, y, z float64) Mat {
	return Mat{m.X.Mul(x), m.Y.Mul(y), m.Z.Mul(z), m.T}
}

// Yaw turns to look the way Dir says, so the front of everything is -Z.
func (m Mat) Yaw(a float64) Mat {
	s, c := math.Sincos(a)
	return m.Mul(Mat{V{c, 0, s}, V{0, 1, 0}, V{-s, 0, c}, V{}})
}

// Pitch looks up.
func (m Mat) Pitch(a float64) Mat {
	s, c := math.Sincos(a)
	return m.Mul(Mat{V{1, 0, 0}, V{0, c, s}, V{0, -s, c}, V{}})
}

// Roll leans over to the left.
func (m Mat) Roll(a float64) Mat {
	s, c := math.Sincos(a)
	return m.Mul(Mat{V{c, s, 0}, V{-s, c, 0}, V{0, 0, 1}, V{}})
}

// Along is a shape whose Y side runs from a to b, and whose others are r wide.
func Along(a, b V, r float64) Mat {
	d := b.Sub(a)
	y := d.Unit()
	side := V{1, 0, 0}
	if math.Abs(y.X) > 0.8 {
		side = V{0, 0, 1}
	}
	z := side.Cross(y).Unit()
	x := y.Cross(z)
	return Mat{x.Mul(r), d.Mul(0.5), z.Mul(r), a.To(b, 0.5)}
}
