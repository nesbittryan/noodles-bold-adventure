// Package art builds everything there is to see out of a few simple shapes. It only makes lists of shapes. Package gl
// is what draws them.
package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

type V = vec.V

type Mesh int

const (
	Ball Mesh = iota // a cut stone, one across from the middle, like most of them
	Soft             // a box with its edges cut off
	Box
	Can  // an upright pillar
	Cone // a spike that points up
	Ring // lies flat
	Blade
	// The parts of Noodle, and what is painted on them.
	Head
	Blaze
	Iris
	Slit
	Glint
	Chest
	Bib
	Haunch
	Foot
	Glow // always faces you, and adds light. Only in Batch.Glows
	Meshes
)

// What something is made of. The shader has a pattern for each.
const (
	Plain = iota
	Grass
	Leaves
	Wood
	Brick
	Soil
	Roof
	City
	Regolith
	Bark
	Metal
	Fur
	Lit // shines by itself
	Wool
	Stone
	Cloth
	Glass
)

const Floats = 20 // for each shape: three sides and a place, colour and glow, and material, outline, sway and flash

type Batch struct {
	Shapes [Meshes][]float32
	Lights []Light
}

type Light struct {
	At    V
	Color [3]float32
	Far   float32
}

func (b *Batch) Clear() {
	for i := range b.Shapes {
		b.Shapes[i] = b.Shapes[i][:0]
	}
	b.Lights = b.Lights[:0]
}

// Color is written like on the web, 0xff8000.
type Color uint32

var linear = func() (t [256]float32) {
	for i := range t {
		t[i] = float32(math.Pow(float64(i)/255, 2.2))
	}
	return
}()

func (c Color) RGB() [3]float32 {
	return [3]float32{linear[c>>16&255], linear[c>>8&255], linear[c&255]}
}

// Mix is a colour in between.
func (c Color) Mix(d Color, k float64) Color {
	f := func(s uint) Color {
		return Color(vec.Mix(float64(c>>s&255), float64(d>>s&255), k)) << s
	}
	return f(16) | f(8) | f(0)
}

// Pen adds shapes to a batch. It is small and copied freely: the With functions leave the original as it was.
type Pen struct {
	B     *Batch
	M     vec.Mat
	Mat   float32
	Ink   float32 // how thick the outline is
	Lum   float32 // how much it shines by itself
	Sway  float32
	Flash float32
}

func NewPen(b *Batch) Pen { return Pen{B: b, M: vec.Ident} }

func (p Pen) At(x, y, z float64) Pen { p.M = p.M.At(x, y, z); return p }
func (p Pen) Yaw(a float64) Pen      { p.M = p.M.Yaw(a); return p }
func (p Pen) Pitch(a float64) Pen    { p.M = p.M.Pitch(a); return p }
func (p Pen) Roll(a float64) Pen     { p.M = p.M.Roll(a); return p }
func (p Pen) Size(k float64) Pen     { p.M = p.M.Scale(k, k, k); return p }
func (p Pen) Of(mat int) Pen         { p.Mat = float32(mat); return p }
func (p Pen) Inked(w float64) Pen    { p.Ink = float32(w); return p }
func (p Pen) Shine(k float64) Pen    { p.Lum = float32(k); return p }

func (p Pen) put(mesh Mesh, m vec.Mat, c Color) {
	k := c.RGB()
	p.B.Shapes[mesh] = append(p.B.Shapes[mesh],
		float32(m.X.X), float32(m.X.Y), float32(m.X.Z), float32(m.T.X),
		float32(m.Y.X), float32(m.Y.Y), float32(m.Y.Z), float32(m.T.Y),
		float32(m.Z.X), float32(m.Z.Y), float32(m.Z.Z), float32(m.T.Z),
		k[0], k[1], k[2], p.Lum, p.Mat, p.Ink, p.Sway, p.Flash)
}

// Shape puts one down with its middle at x, y, z, reaching sx, sy and sz from there.
func (p Pen) Shape(mesh Mesh, x, y, z, sx, sy, sz float64, c Color) {
	p.put(mesh, p.M.At(x, y, z).Scale(sx, sy, sz), c)
}
func (p Pen) Ball(x, y, z, sx, sy, sz float64, c Color) { p.Shape(Ball, x, y, z, sx, sy, sz, c) }
func (p Pen) Soft(x, y, z, sx, sy, sz float64, c Color) { p.Shape(Soft, x, y, z, sx, sy, sz, c) }
func (p Pen) Box(x, y, z, sx, sy, sz float64, c Color)  { p.Shape(Box, x, y, z, sx, sy, sz, c) }
func (p Pen) Can(x, y, z, r, h float64, c Color)        { p.Shape(Can, x, y, z, r, h, r, c) }
func (p Pen) Cone(x, y, z, r, h float64, c Color)       { p.Shape(Cone, x, y, z, r, h, r, c) }
func (p Pen) Ring(x, y, z, r, thick float64, c Color)   { p.Shape(Ring, x, y, z, r, thick, r, c) }

// Span fills a box from corner to corner.
func (p Pen) Span(mesh Mesh, a, b V, c Color) {
	m, s := a.To(b, 0.5), b.Sub(a).Mul(0.5)
	p.Shape(mesh, m.X, m.Y, m.Z, s.X, s.Y, s.Z, c)
}

// Rod runs from a to b. Thorn does as well, and ends in a point.
func (p Pen) Rod(a, b V, r float64, c Color)   { p.put(Can, p.M.Mul(vec.Along(a, b, r)), c) }
func (p Pen) Thorn(a, b V, r float64, c Color) { p.put(Cone, p.M.Mul(vec.Along(a, b, r)), c) }

// Light adds a soft glow in the air, r across.
func (p Pen) Light(at V, r float64, c Color, much float64) {
	q := p
	q.Lum = float32(much)
	q.M = vec.Mat{X: V{X: r}, Y: V{Y: r}, Z: V{Z: r}, T: p.M.On(at)}
	q.put(Glow, q.M, c)
}

func v(x, y, z float64) V { return V{X: x, Y: y, Z: z} }

// seed makes every place look a little different.
var seed int

// hash is a number from 0 to 1 that is always the same for the same i.
func hash(i int) float64 {
	i += seed
	x := math.Sin(float64(i)*127.1+311.7) * 43758.5453
	return x - math.Floor(x)
}
