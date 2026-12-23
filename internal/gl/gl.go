//go:build js && wasm

// Package gl draws the shapes from package art with WebGL 2.
package gl

import (
	"errors"
	"math"
	"syscall/js"
	"unsafe"

	"github.com/nesbittryan/noodles-bold-adventure/internal/art"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

type V = vec.V

const shadeSize = 2048

// The numbers WebGL uses for things.
const (
	cArray, cElements      = 0x8892, 0x8893
	cStatic, cDynamic      = 0x88E4, 0x88E8
	cFloat, cShort         = 0x1406, 0x1403
	cTriangles             = 4
	cDepthTest, cCull      = 0x0B71, 0x0B44
	cBlend, cOne           = 0x0BE2, 1
	cFront, cBack          = 0x0404, 0x0405
	cColorBit, cDepthBit   = 0x4000, 0x100
	cTexture, cFrame       = 0x0DE1, 0x8D40
	cReadFrame, cDrawFrame = 0x8CA8, 0x8CA9
	cDepthPart, cDepth24   = 0x8D00, 0x81A6
	cDepth, cUint          = 0x1902, 0x1405
	cLinear, cNearest      = 0x2601, 0x2600
	cPolygonOffset         = 0x8037
	cVertex, cFragment     = 0x8B31, 0x8B30
	cCompiled, cLinked     = 0x8B81, 0x8B82
	cCompareMode, cCompare = 0x884C, 0x884E
	cLequal, cEdge         = 0x0203, 0x812F
)

type program struct {
	js.Value
	at map[string]js.Value
}

// shapes is one batch, on the graphics card.
type shapes struct {
	array [art.Meshes]js.Value
	data  [art.Meshes]js.Value
	bin   [art.Meshes][]js.Value // to be thrown away with it
	size  [art.Meshes]int
	n     [art.Meshes]int
	inked [art.Meshes]int // these come first, and get an outline
	faces [art.Meshes]int
}

type Screen struct {
	gl                          js.Value
	canvas                      js.Value
	main, ink, shade, glow, sky program
	stage, world, paws          *shapes
	bare                        js.Value
	shadeStage, shadeAll        js.Value // where shadows are kept: of the arena alone, and with everybody in it
	shadeMap                    js.Value
	bytes                       js.Value
	room                        int
	fresh                       bool
	look                        art.Look
	style                       art.Style
	half                        float64
	W, H                        int
	order                       []float32
}

func Open(canvas js.Value) (*Screen, error) {
	opt := map[string]any{"antialias": true, "alpha": false, "powerPreference": "high-performance", "stencil": false}
	c := canvas.Call("getContext", "webgl2", opt)
	if !c.Truthy() {
		return nil, errors.New("this browser cannot draw in 3D (it has no WebGL 2). Turning on hardware acceleration in its settings may help")
	}
	s := &Screen{gl: c, canvas: canvas}
	var err error
	for _, p := range []struct {
		to   *program
		v, f string
	}{{&s.main, mainVertex, mainFragment}, {&s.ink, inkVertex, inkFragment}, {&s.shade, shadeVertex, shadeFragment}, {&s.glow, glowVertex, glowFragment}, {&s.sky, skyVertex, skyFragment}} {
		if *p.to, err = s.build(p.v, p.f); err != nil {
			return nil, err
		}
	}
	s.Style(art.Styles[0])
	s.bare = c.Call("createVertexArray")
	target := func(shadow bool) (js.Value, js.Value) {
		t := c.Call("createTexture")
		c.Call("bindTexture", cTexture, t)
		c.Call("texStorage2D", cTexture, 1, cDepth24, shadeSize, shadeSize)
		filter := cNearest
		if shadow {
			filter = cLinear
			c.Call("texParameteri", cTexture, cCompareMode, cCompare)
			c.Call("texParameteri", cTexture, 0x884D, cLequal)
		}
		for k, v := range map[int]int{0x2801: filter, 0x2800: filter, 0x2802: cEdge, 0x2803: cEdge} {
			c.Call("texParameteri", cTexture, k, v)
		}
		f := c.Call("createFramebuffer")
		c.Call("bindFramebuffer", cFrame, f)
		c.Call("framebufferTexture2D", cFrame, cDepthPart, cTexture, t, 0)
		return f, t
	}
	s.shadeStage, _ = target(false)
	s.shadeAll, s.shadeMap = target(true)
	c.Call("bindFramebuffer", cFrame, js.Null())
	return s, nil
}

func (s *Screen) build(vertex, fragment string) (program, error) {
	c := s.gl
	p := c.Call("createProgram")
	for kind, text := range map[int]string{cVertex: vertex, cFragment: fragment} {
		h := c.Call("createShader", kind)
		c.Call("shaderSource", h, text)
		c.Call("compileShader", h)
		if !c.Call("getShaderParameter", h, cCompiled).Bool() && !c.Call("isContextLost").Bool() {
			return program{}, errors.New("a shader would not compile: " + c.Call("getShaderInfoLog", h).String())
		}
		c.Call("attachShader", p, h)
	}
	c.Call("linkProgram", p)
	if !c.Call("getProgramParameter", p, cLinked).Bool() && !c.Call("isContextLost").Bool() {
		return program{}, errors.New("a shader would not link: " + c.Call("getProgramInfoLog", p).String())
	}
	out := program{p, map[string]js.Value{}}
	n := c.Call("getProgramParameter", p, 0x8B86).Int()
	for i := range n {
		name := c.Call("getActiveUniform", p, i).Get("name").String()
		out.at[name] = c.Call("getUniformLocation", p, name)
	}
	return out, nil
}

func raw[T any](list []T) []byte {
	if len(list) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&list[0])), len(list)*int(unsafe.Sizeof(list[0])))
}

// hand copies numbers to where the browser can see them.
func (s *Screen) hand(b []byte) js.Value {
	if len(b) > s.room {
		s.room = len(b) * 3 / 2
		s.bytes = js.Global().Get("Uint8Array").New(s.room)
	}
	js.CopyBytesToJS(s.bytes, b)
	return s.bytes.Call("subarray", 0, len(b))
}

// Style changes what every shape looks like. The arena has to be sent again afterwards.
func (s *Screen) Style(to art.Style) {
	for _, b := range []*shapes{s.stage, s.world, s.paws} {
		if b == nil {
			continue
		}
		for i := range b.array {
			s.gl.Call("deleteVertexArray", b.array[i])
			for _, k := range b.bin[i] {
				s.gl.Call("deleteBuffer", k)
			}
		}
	}
	s.style = to
	s.stage, s.world, s.paws = s.prepare(false), s.prepare(true), s.prepare(true)
}

func (s *Screen) prepare(fine bool) *shapes {
	c, b := s.gl, &shapes{}
	for i, m := range s.style.Shapes(fine) {
		b.array[i] = c.Call("createVertexArray")
		c.Call("bindVertexArray", b.array[i])
		corners, faces := c.Call("createBuffer"), c.Call("createBuffer")
		c.Call("bindBuffer", cArray, corners)
		c.Call("bufferData", cArray, s.hand(raw(m.Corners)), cStatic)
		for k := range 3 {
			c.Call("enableVertexAttribArray", k)
			c.Call("vertexAttribPointer", k, 3, cFloat, false, 36, k*12)
		}
		c.Call("bindBuffer", cElements, faces)
		c.Call("bufferData", cElements, s.hand(raw(m.Faces)), cStatic)
		b.faces[i] = len(m.Faces)
		b.data[i] = c.Call("createBuffer")
		b.bin[i] = []js.Value{corners, faces, b.data[i]}
		c.Call("bindBuffer", cArray, b.data[i])
		for k := range 5 {
			c.Call("enableVertexAttribArray", 3+k)
			c.Call("vertexAttribPointer", 3+k, 4, cFloat, false, art.Floats*4, k*16)
			c.Call("vertexAttribDivisor", 3+k, 1)
		}
	}
	c.Call("bindVertexArray", js.Null())
	return b
}

// fill sends a batch to the graphics card, with everything that has an outline in front.
func (s *Screen) fill(b *shapes, from *art.Batch) {
	const n = art.Floats
	for i, list := range from.Shapes {
		b.n[i], b.inked[i] = len(list)/n, 0
		if len(list) == 0 {
			continue
		}
		s.order = s.order[:0]
		for pass := range 2 {
			for k := 0; k < len(list); k += n {
				if (list[k+17] > 0) == (pass == 0) {
					s.order = append(s.order, list[k:k+n]...)
				}
			}
			if pass == 0 {
				b.inked[i] = len(s.order) / n
			}
		}
		s.gl.Call("bindBuffer", cArray, b.data[i])
		data := raw(s.order)
		if len(data) > b.size[i] {
			b.size[i] = len(data) * 3 / 2
			s.gl.Call("bufferData", cArray, b.size[i], cDynamic)
		}
		s.gl.Call("bufferSubData", cArray, 0, s.hand(data))
	}
}

func (s *Screen) draw(b *shapes, inked bool, skip ...art.Mesh) {
	for i := range art.Meshes {
		n := b.n[i]
		if inked {
			n = b.inked[i]
		}
		for _, k := range skip {
			if i == k {
				n = 0
			}
		}
		if n > 0 && i != art.Glow {
			s.gl.Call("bindVertexArray", b.array[i])
			s.gl.Call("drawElementsInstanced", cTriangles, b.faces[i], cShort, 0, n)
		}
	}
}

func (s *Screen) glows(b *shapes) {
	if n := b.n[art.Glow]; n > 0 {
		s.gl.Call("bindVertexArray", b.array[art.Glow])
		s.gl.Call("drawElementsInstanced", cTriangles, b.faces[art.Glow], cShort, 0, n)
	}
}

// Stage changes to another arena.
func (s *Screen) Stage(b *art.Batch, look art.Look, half float64) {
	s.fill(s.stage, b)
	s.look, s.half, s.fresh = look, half, true
}

func (s *Screen) f1(p program, name string, x float64) { s.gl.Call("uniform1f", p.at[name], x) }
func (s *Screen) f3(p program, name string, x, y, z float64) {
	s.gl.Call("uniform3f", p.at[name], x, y, z)
}
func (s *Screen) v3(p program, name string, a V) { s.f3(p, name, a.X, a.Y, a.Z) }
func (s *Screen) color(p program, name string, c art.Color, k float32) {
	q := c.RGB()
	s.f3(p, name, float64(q[0]*k), float64(q[1]*k), float64(q[2]*k))
}
func (s *Screen) m4(p program, name string, m [16]float64) {
	list := make([]any, 16)
	for i, x := range m {
		list[i] = x
	}
	s.gl.Call("uniformMatrix4fv", p.at[name], false, list)
}

// lens is the matrix for looking from m along -Z.
func lens(m vec.Mat, tanY, wide, near, far float64) [16]float64 {
	fx, fy := 1/(tanY*wide), 1/tanY
	a, b := (far+near)/(near-far), 2*far*near/(near-far)
	tx, ty, tz := -m.X.Dot(m.T), -m.Y.Dot(m.T), -m.Z.Dot(m.T)
	return [16]float64{
		fx * m.X.X, fy * m.Y.X, a * m.Z.X, -m.Z.X,
		fx * m.X.Y, fy * m.Y.Y, a * m.Z.Y, -m.Z.Y,
		fx * m.X.Z, fy * m.Y.Z, a * m.Z.Z, -m.Z.Z,
		fx * tx, fy * ty, a*tz + b, -tz,
	}
}

func (s *Screen) sunView() [16]float64 {
	z := s.look.Sun.Unit()
	x := V{Y: 1}.Cross(z).Unit()
	y := z.Cross(x)
	r, d := s.half*1.42+1, 70.0
	return [16]float64{
		x.X / r, y.X / r, -z.X / d, 0,
		x.Y / r, y.Y / r, -z.Y / d, 0,
		x.Z / r, y.Z / r, -z.Z / d, 0,
		0, 0, 0, 1,
	}
}

// Size makes the picture as sharp as asked for.
func (s *Screen) Size(w, h int) {
	if w != s.W || h != s.H {
		s.W, s.H = w, h
		s.canvas.Set("width", w)
		s.canvas.Set("height", h)
	}
}

// View is where the camera is, and how much it can see.
type View struct {
	At    vec.Mat
	Tall  float64 // half of how much it sees from top to bottom, as a tangent
	Time  float64
	World *art.Batch
	Paws  *art.Batch // drawn on top of the rest, and may be nil
}

func (s *Screen) Draw(v View) {
	c := s.gl
	wide := float64(s.W) / float64(max(1, s.H))
	s.fill(s.world, v.World)
	sun := s.sunView()

	// shadows. Those of the arena itself never change, so they are only drawn once
	c.Call("enable", cDepthTest)
	c.Call("enable", cCull)
	c.Call("cullFace", cBack)
	c.Call("viewport", 0, 0, shadeSize, shadeSize)
	c.Call("useProgram", s.shade.Value)
	s.m4(s.shade, "uView", sun)
	s.f1(s.shade, "uTime", v.Time)
	c.Call("enable", cPolygonOffset)
	c.Call("polygonOffset", 1.5, 2)
	if s.fresh {
		s.fresh = false
		c.Call("bindFramebuffer", cFrame, s.shadeStage)
		c.Call("clear", cDepthBit)
		s.draw(s.stage, false, art.Blade)
	}
	c.Call("bindFramebuffer", cReadFrame, s.shadeStage)
	c.Call("bindFramebuffer", cDrawFrame, s.shadeAll)
	c.Call("blitFramebuffer", 0, 0, shadeSize, shadeSize, 0, 0, shadeSize, shadeSize, cDepthBit, cNearest)
	c.Call("bindFramebuffer", cFrame, s.shadeAll)
	s.draw(s.world, false)
	c.Call("disable", cPolygonOffset)
	c.Call("bindFramebuffer", cFrame, js.Null())

	c.Call("viewport", 0, 0, s.W, s.H)
	c.Call("clear", cDepthBit)
	l := s.look
	c.Call("disable", cDepthTest)
	c.Call("useProgram", s.sky.Value)
	c.Call("bindVertexArray", s.bare)
	s.v3(s.sky, "uRight", v.At.X)
	s.v3(s.sky, "uUp", v.At.Y)
	s.v3(s.sky, "uAhead", v.At.Z.Mul(-1))
	c.Call("uniform2f", s.sky.at["uWide"], v.Tall*wide, v.Tall)
	s.color(s.sky, "uZenith", l.Zenith, 1)
	s.color(s.sky, "uMid", l.Mid, 1)
	s.color(s.sky, "uHorizon", l.Horizon, 1)
	s.color(s.sky, "uSunlight", l.Sunlight, 1)
	s.v3(s.sky, "uSun", l.Sun.Unit())
	s.v3(s.sky, "uDisc", l.Disc.Unit())
	s.f1(s.sky, "uDiscKind", float64(l.DiscKind))
	s.f1(s.sky, "uStars", float64(l.Stars))
	s.f1(s.sky, "uClouds", float64(l.Clouds))
	s.f1(s.sky, "uTime", v.Time)
	c.Call("drawArrays", cTriangles, 0, 3)
	c.Call("enable", cDepthTest)

	see := lens(v.At, v.Tall, wide, 0.08, 260)
	c.Call("useProgram", s.main.Value)
	s.m4(s.main, "uView", see)
	s.m4(s.main, "uShade", sun)
	s.v3(s.main, "uEye", v.At.T)
	s.v3(s.main, "uSun", l.Sun.Unit())
	s.color(s.main, "uSunlight", l.Sunlight, l.Bright*float32(s.style.Sun))
	s.color(s.main, "uSky", l.Sky, l.Ambient)
	s.color(s.main, "uGround", l.Ground, l.Ambient)
	s.color(s.main, "uFog", l.Fog, 1)
	s.f1(s.main, "uHaze", float64(l.Haze))
	s.f1(s.main, "uTime", v.Time)
	flat := 0.0
	if s.style.Flat {
		flat = 1
	}
	s.f1(s.main, "uFlat", flat)
	c.Call("bindTexture", cTexture, s.shadeMap)
	c.Call("uniform1i", s.main.at["uShadow"], 0)
	n := min(6, len(v.World.Lights))
	c.Call("uniform1i", s.main.at["uLights"], n)
	if n > 0 {
		at, col := make([]any, 0, 24), make([]any, 0, 18)
		for _, k := range v.World.Lights[:n] {
			at = append(at, k.At.X, k.At.Y, k.At.Z, k.Far)
			col = append(col, k.Color[0], k.Color[1], k.Color[2])
		}
		c.Call("uniform4fv", s.main.at["uLightAt[0]"], at)
		c.Call("uniform3fv", s.main.at["uLightColor[0]"], col)
	}
	s.draw(s.world, false)
	c.Call("disable", cCull) // grass has two sides
	s.draw(s.stage, false, art.Ball, art.Soft, art.Box, art.Can, art.Cone, art.Ring)
	c.Call("enable", cCull)
	s.draw(s.stage, false, art.Blade)

	outline := func(b *shapes, see [16]float64) {
		if s.style.Ink == 0 {
			return
		}
		c.Call("useProgram", s.ink.Value)
		s.m4(s.ink, "uView", see)
		s.v3(s.ink, "uEye", v.At.T)
		s.f1(s.ink, "uTime", v.Time)
		s.f1(s.ink, "uThick", s.style.Ink)
		s.f1(s.ink, "uHaze", float64(l.Haze))
		s.color(s.ink, "uInk", l.Ink, 1)
		s.color(s.ink, "uFog", l.Fog, 1)
		c.Call("cullFace", cFront)
		s.draw(b, true)
		c.Call("cullFace", cBack)
	}
	outline(s.world, see)
	outline(s.stage, see)

	light := func(b *shapes, see [16]float64) {
		c.Call("useProgram", s.glow.Value)
		s.m4(s.glow, "uView", see)
		s.v3(s.glow, "uRight", v.At.X)
		s.v3(s.glow, "uUp", v.At.Y)
		c.Call("enable", cBlend)
		c.Call("blendFunc", cOne, cOne)
		c.Call("depthMask", false)
		s.glows(b)
		c.Call("depthMask", true)
		c.Call("disable", cBlend)
	}
	light(s.world, see)

	if v.Paws != nil {
		c.Call("clear", cDepthBit)
		s.fill(s.paws, v.Paws)
		see = lens(v.At, math.Tan(0.5), wide, 0.02, 20)
		c.Call("useProgram", s.main.Value)
		s.m4(s.main, "uView", see)
		s.draw(s.paws, false)
		outline(s.paws, see)
		light(s.paws, see)
	}
	c.Call("bindVertexArray", js.Null())
}
