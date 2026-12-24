package art

import (
	"math"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

// Reloading: the weapon tips up, and the other paw keeps bringing something from below until it is full.

const scoop = 0.55 // about how long it takes to bring one handful

// loading says how far the weapon is tipped up, from 0 to 1, how full it is by now, and where the other paw is on its way:
// from 0 to 1 it comes up with something, and from 1 to 2 it goes back down for more.
func loading(g *game.Game) (tip, full, trip float64) {
	far, long, yes := g.Reloading()
	if !yes || g.P.Power == game.Feral {
		return
	}
	t := far * long
	tip = math.Min(1, math.Min(t/0.18, (long-t)/0.18))
	n := math.Max(1, math.Round(long/scoop)) // so that the last one is in when it is done
	_, trip = math.Modf(far * n)
	return tip * tip * (3 - 2*tip), far, trip * 2
}

// tilt is how the weapon is held for that.
func tilt(hand Pen, gun game.Gun, tip, trip float64) Pen {
	if tip == 0 {
		return hand
	}
	bump := 0.0 // it gets a push when something goes in
	if trip > 0.9 && trip < 1.3 {
		bump = math.Sin((trip - 0.9) / 0.4 * math.Pi)
	}
	switch gun {
	case game.Yarn: // it goes in from the front
		return hand.At(-0.1*tip, (0.02-0.03*bump)*tip, 0.1*tip).Yaw(0.35 * tip).Pitch(0.75 * tip)
	case game.Rifle: // from above, into the rack
		return hand.At(-0.12*tip, (-0.03-0.02*bump)*tip, 0.02*tip).Roll(0.4 * tip).Pitch(0.15 * tip)
	}
	return hand.At(-0.1*tip, (-0.06-0.02*bump)*tip, 0).Roll(0.25 * tip).Pitch(0.2 * tip)
}

// mouth is where the things go in, for each weapon, and where the paw comes from. Both are as the weapon sees them.
func mouth(gun game.Gun) (in, above V) {
	switch gun {
	case game.Yarn:
		return v(0, 0, -0.36), v(0, 0.03, -0.62)
	case game.Rifle:
		return v(0, 0.36, 0), v(-0.02, 0.56, 0)
	}
	return v(0, 0.32, 0.14), v(-0.02, 0.52, 0.12)
}

// handful draws what the paw brings: a ball of yarn, a bundle of chopsticks, or some tennis balls.
func handful(p Pen, gun game.Gun) {
	switch gun {
	case game.Yarn:
		p.Of(Wool).Ball(0, 0, 0, 0.09, 0.09, 0.09, 0xff6f91)
		p.Of(Wool).Pitch(0.6).Ring(0, 0, 0, 0.088, 0.25, 0xffa9c0)
	case game.Rifle:
		for i := range 5 {
			x, y := (float64(i)-2)*0.019, 0.012*float64(i%2)
			p.Of(Wood).Rod(v(x, y, 0.22), v(x, y, -0.22), 0.012, 0xffe0a0)
			p.Of(Wood).Rod(v(x, y, 0.225), v(x, y, 0.15), 0.013, 0xe8483f)
		}
	default:
		for i := range 3 {
			a := float64(i) * 2.09
			p.Of(Wool).Ball(math.Cos(a)*0.05, 0, math.Sin(a)*0.05, 0.048, 0.048, 0.048, 0xd6f04a)
		}
	}
}

// bring draws the handful on its way, and says where the paw is. Inv turns a place in the world into what the cat sees.
func bring(pen, hand Pen, gun game.Gun, tip, trip float64, inv func(V) V) V {
	in, above := mouth(gun)
	top, low := inv(hand.M.On(above)), v(-0.36, -0.75, -0.55)
	at := low
	switch {
	case trip < 0.75:
		k := trip / 0.75
		at = low.To(top, k*k*(3-2*k))
	case trip < 1:
		at = top.To(inv(hand.M.On(in)), (trip-0.75)/0.25)
	case trip < 1.2:
		at = inv(hand.M.On(in))
	default:
		at = inv(hand.M.On(in)).To(low, math.Min(1, (trip-1.2)/0.6))
	}
	at = low.To(at, tip)
	if trip < 1.05 { // it lies the same way as the weapon
		q := hand
		q.M.T = pen.M.On(at)
		handful(q, gun)
	}
	return at.Add(v(-0.03, -0.07, 0.03))
}

// stuck shows what keeps somebody where they are, and the dot that others run after.
func stuck(p Pen, f *game.Foe, t float64) {
	at := f.Pos
	if f.Icy > 0 {
		k := math.Min(1, f.Icy*5)
		q := p.Of(Lit).Inked(0.02)
		for i := range 5 {
			a := float64(i)*1.257 + f.Age
			base := v(at.X+math.Cos(a)*f.R, at.Y, at.Z+math.Sin(a)*f.R)
			q.Thorn(base, base.Add(v(math.Cos(a)*0.15, f.H*(0.6+0.35*hash(i*7+3))*k, math.Sin(a)*0.15)), 0.17*k, []Color{0xbfeeff, 0x8fdcff}[i%2])
		}
		p.Light(f.Mid(), f.R*2.4, 0x8fdcff, 0.4*k)
	}
	if f.Tied > 0 {
		for i := range 3 {
			y := at.Y + f.H*(0.25+0.25*float64(i))
			p.Of(Wool).Inked(0.01).At(at.X, y, at.Z).Yaw(float64(i)*2).Roll(0.25).Ring(0, 0, 0, f.R*1.12, 0.09, []Color{0xff6f91, 0xffa9c0, 0xff6f91}[i])
		}
	}
	if f.Chase > 0 {
		way := vec.Dir(f.Yaw, 0)
		dot := at.Add(way.Mul(f.R + 0.9 + 0.2*math.Sin(t*13))).Add(v(-way.Z, 0, way.X).Mul(0.3 * math.Sin(t*17))).Up(0.06)
		p.Of(Lit).Ball(dot.X, dot.Y, dot.Z, 0.12, 0.02, 0.12, 0xff3a4a)
		p.Light(dot.Up(0.1), 0.7, 0xff3a4a, 0.8)
	}
}

// fires are what burning chopsticks leave on the floor.
func fires(p Pen, g *game.Game, t float64) {
	for n, c := range g.Fires {
		k := math.Min(1, math.Min(c.Age*5, (c.Life-c.Age)*2))
		q := p.Of(Lit)
		for i := range 14 {
			f := float64(i) + float64(n)*5
			a, r := f*2.4, c.R*math.Sqrt((float64(i)+0.5)/14)
			at := c.Pos.Add(v(math.Cos(a)*r, 0.02, math.Sin(a)*r))
			up := (0.55 + 0.3*math.Sin(t*13+f*1.9)) * k
			lean := v(0.1*math.Sin(t*7+f), up, 0.1*math.Cos(t*6+f))
			q.Thorn(at, at.Add(lean), 0.17*k, 0xff7a2a)
			q.Thorn(at.Up(0.01), at.Add(lean.Mul(0.6)), 0.1*k, 0xffd84a)
		}
		p.Light(c.Pos.Up(0.4), c.R*1.5, 0xff8a3a, 0.45*k)
	}
}

// Handfuls is how many times the paw has put something in during this reload, for the sound of it.
func Handfuls(g *game.Game) int {
	far, long, yes := g.Reloading()
	if !yes {
		return 0
	}
	return int(far*math.Max(1, math.Round(long/scoop)) + 0.5)
}
