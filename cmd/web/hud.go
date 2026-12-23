//go:build js && wasm

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

const heart = `<svg viewBox="0 0 32 30"><path d="M16 27C6 20 2 15 2 9.500A7 7 0 0 1 16 7 7 7 0 0 1 30 9.500C30 15 26 20 16 27Z" fill="%s" stroke="#1b1a2e" stroke-width="3"/>%s</svg>`

// Small pictures for the upgrades.
var pictures = map[string]string{
	"quick":   `<path d="M30 62 48 20l4 24h16L48 84l-2-22z" fill="#ffd84a"/>`,
	"giant":   `<circle cx="50" cy="52" r="30" fill="#b39cf0"/><path d="M28 44q22-18 44 0M26 58q24 14 48 0M40 26q-12 26 0 52" fill="none"/>`,
	"catnip":  `<path d="M50 86V44" fill="none"/><path d="M50 60C26 62 20 44 22 32c18 0 28 10 28 28Zm0-10c0-20 12-28 28-30 2 18-8 30-28 30Z" fill="#7cc465"/>`,
	"lives":   `<path d="M50 82C24 64 16 52 16 38a18 18 0 0 1 34-9 18 18 0 0 1 34 9c0 14-8 26-34 44Z" fill="#ff6f91"/>`,
	"hop":     `<path d="M50 14 72 38H60v14H40V38H28z" fill="#8fe0ff"/><path d="M30 64h40M36 78h28" fill="none"/>`,
	"pounce":  `<ellipse cx="50" cy="62" rx="21" ry="17" fill="#ff9a5a"/><ellipse cx="25" cy="42" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="42" cy="28" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="60" cy="28" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="76" cy="42" rx="8" ry="11" fill="#ff9a5a"/>`,
	"snack":   `<path d="M16 50 4 32v36zM16 50c14-26 48-28 70 0-22 28-56 26-70 0Z" fill="#ff8f7a"/><circle cx="68" cy="44" r="3" fill="#1b1a2e"/>`,
	"static":  `<circle cx="50" cy="50" r="17" fill="#8fe0ff"/><path d="M50 8v16M50 76v16M8 50h16M76 50h16M21 21l11 11M68 68l11 11M79 21 68 32M32 68 21 79" fill="none"/>`,
	"pockets": `<path d="M20 28h60v36c0 14-12 22-30 22S20 78 20 64Z" fill="#6f9fd8"/><path d="M20 42h60" fill="none"/><circle cx="50" cy="24" r="13" fill="#ffb84a"/>`,
}

func (a *app) hud(dt float64) {
	g := a.g
	p := &g.P
	var b strings.Builder
	for i := range p.Most {
		c, shine := "#ff5a78", `<path d="M8 9q1-3 4-3" stroke="#fff" stroke-width="2.500" fill="none" stroke-linecap="round"/>`
		if i >= p.Hearts {
			c, shine = "#1b1a2e80", ""
		}
		fmt.Fprintf(&b, heart, c, shine)
	}
	html("hearts", b.String())
	class("hearts", "low", p.Hearts <= 2)
	rest := 1.15 * p.Hero.Rest * math.Pow(0.75, float64(g.Has[game.UpPounce]))
	set("#dash b", "transform", "scaleX("+strconv.FormatFloat(1-vec.Clamp(p.DashRest/rest, 0, 1), 'f', 2, 64)+")")

	b.Reset()
	for i, w := range game.Arms {
		if !p.Has[i] {
			continue
		}
		on, left := "", "&infin;"
		if i > 0 {
			left = strconv.Itoa(p.Ammo[i])
			if p.Ammo[i] == 0 {
				on = "none"
			}
		}
		if p.Gun == game.Gun(i) {
			on += " on"
		}
		fmt.Fprintf(&b, `<div class="%s"><span>%d</span><span>%s</span><b>%s</b></div>`, on, i+1, w.Name, left)
	}
	html("guns", b.String())
	left := "Get ready"
	switch {
	case g.Phase == game.Fight && g.Left() == 1:
		left = "1 left to shoo out"
	case g.Phase == game.Fight:
		left = strconv.Itoa(g.Left()) + " left to shoo out"
	case g.Phase == game.Leave:
		left = "All clear"
	}
	html("where", fmt.Sprintf(`%s<small>Wave %d of %d</small><small>%s</small>`, g.Arena.Name, g.Wave+1, len(g.Arena.Waves), left))
	a.points += (float64(g.Score) - a.points) * math.Min(1, dt*9)
	html("points", strconv.Itoa(int(math.Round(a.points))))
	combo := ""
	if g.Combo > 1 {
		combo = "Combo x" + strconv.Itoa(min(8, g.Combo))
	}
	html("combo", combo)
	set("#combo", "opacity", strconv.FormatFloat(vec.Clamp(g.ComboFor, 0.25, 1), 'f', 1, 64))

	var boss *game.Foe
	for _, f := range g.Foes {
		if f.Kind == game.Thief {
			boss = f
		}
	}
	if (boss != nil) != a.boss {
		a.boss = boss != nil
		show("boss", a.boss)
	}
	if boss != nil {
		set("#boss b", "transform", "scaleX("+num(boss.HP/boss.Full)+")")
	}

	// the crosshair opens up with every shot
	k := 5 + a.scene.Kick*7
	d := ""
	switch p.Gun {
	case game.Scatter:
		k += 4
		d = fmt.Sprintf("M%.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1fM%.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1f", -k*.7, -k*.7, k, k, k*.7, -k*.7, k*.7, k*.7, k, k, -k*.7, k*.7)
	case game.Yarn:
		d = fmt.Sprintf("M%.1f 0A%.1f %.1f 0 1 1 %.1f 0A%.1f %.1f 0 1 1 %.1f 0M0 0v.1", -k-2, k+2, k+2, k+2, k+2, k+2, -k-2)
	case game.Laser:
		d = "M0 0v.1M-7 0h2M5 0h2M0-7v2M0 5v2"
	default:
		d = fmt.Sprintf("M0 0v.1M%.1f 0h-4M%.1f 0h4M0 %.1fv-4M0 %.1fv4", -k, k, -k, k)
	}
	if shown["cross"] != d {
		shown["cross"] = d
		for i := range 2 {
			doc.Call("querySelectorAll", "#cross path").Index(i).Call("setAttribute", "d", d)
		}
	}
	fade := func(x *float64, speed float64, sel string) {
		*x = math.Max(0, *x-dt*speed)
		set(sel, "opacity", strconv.FormatFloat(*x, 'f', 2, 64))
	}
	fade(&a.mark, 7, "#mark")
	fade(&a.hurt, 1.5, "#hurt")
	fade(&a.dizzy, 3, "#dizzy")
	if a.from > 0 {
		to := a.fromAt.Sub(p.Pos)
		set("#from", "transform", "rotate("+num(vec.Turn(p.Yaw, vec.Yaw(to)))+"rad)")
	}
	fade(&a.from, 1.1, "#from")
	a.bannerFor -= dt
	set("#banner", "opacity", strconv.FormatFloat(vec.Clamp(a.bannerFor*3, 0, 1), 'f', 2, 64))
	a.tips()
	if a.frame%2 == 0 {
		a.radar()
	}
}

func (a *app) banner(big, small string, long float64) {
	if small != "" {
		small = "<small>" + small + "</small>"
	}
	html("banner", big+small)
	a.bannerFor = long
}

// tips says what to press, the first time round.
func (a *app) tips() {
	g, text := a.g, ""
	if g.N == 0 && g.Wave == 0 && g.Phase != game.Choose {
		switch {
		case !a.did["run"]:
			text = "<kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> to run, mouse or arrows to look"
		case !a.did["shoot"]:
			text = "Hold the mouse button or <kbd>F</kbd> to shoot"
		case !a.did["hop"]:
			text = "<kbd>Space</kbd> to jump. Press it again in the air"
		case !a.did["pounce"]:
			text = "<kbd>E</kbd> or right click to pounce. Nothing can hurt you while you do"
		}
	} else if g.N == 0 && !g.P.Has[game.Scatter] && g.Phase == game.Ready {
		text = "Something is waiting on the tree stump in the middle"
	}
	if shown["tip"] != text {
		shown["tip"] = text
		show("tip", text != "")
		find("#tip span").Set("innerHTML", text)
	}
}

// radar shows who is around, with ahead at the top.
func (a *app) radar() {
	if !a.dish.Truthy() {
		a.dish = el("radar").Call("getContext", "2d")
	}
	c, g := a.dish, a.g
	const r, far = 118.0, 26.0
	c.Call("clearRect", 0, 0, 2*r, 2*r)
	dot := func(x, y, size float64, color string) {
		c.Set("fillStyle", color)
		c.Call("beginPath")
		c.Call("arc", x, y, size, 0, 7)
		c.Call("fill")
	}
	dot(r, r, r-2, "#1b1a2e8c")
	c.Set("fillStyle", "#ffffff1c")
	c.Call("beginPath")
	c.Call("moveTo", r, r)
	c.Call("arc", r, r, r-4, -math.Pi/2-a.wide()/2, -math.Pi/2+a.wide()/2)
	c.Call("fill")
	put := func(at vec.V, size float64, color string) {
		d := at.Sub(g.P.Pos)
		t, l := vec.Turn(g.P.Yaw, vec.Yaw(d)), math.Min(1, d.Flat().Len()/far)*(r-14)
		dot(r+math.Sin(t)*l, r-math.Cos(t)*l, size, color)
	}
	for _, u := range g.Pickups {
		put(u.Pos, 6, []string{"#ff9ab0", "#ffd84a", "#8fe0ff"}[u.Kind])
	}
	for _, f := range g.Foes {
		size := 8.0
		if f.Kind == game.Thief {
			size = 14
		}
		if f.Mode == game.Aim || f.Mode == game.Rush {
			put(f.Pos, size+4, "#ffffff")
		}
		put(f.Pos, size, "#ff5a4d")
	}
	dot(r, r, 6, "#ffffff")
}

func (a *app) offer() {
	var b strings.Builder
	for i, u := range a.g.Offer {
		k := game.Upgrades[u]
		has := ""
		if n := a.g.Has[u]; n > 0 {
			has = fmt.Sprintf("You have %d", n)
		}
		fmt.Fprintf(&b, `<button data-n="%d"><svg viewBox="0 0 100 100" stroke="#1b1a2e" stroke-width="5" stroke-linejoin="round" stroke-linecap="round" aria-hidden="true">%s</svg><b>%s</b><span>%s</span><em>%s</em></button>`, i+1, pictures[k.ID], k.Name, k.About, has)
	}
	html("cards", b.String())
	a.chosen, a.slid = 1, 0
	a.point()
	show("offer", true)
}

func (a *app) point() {
	list := el("cards").Get("children")
	for i := range list.Length() {
		list.Index(i).Get("classList").Call("toggle", "on", i == a.chosen)
	}
}
