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

const heart = `<svg viewBox="0 0 32 30"><path d="M16 28 2 13 5 4l7-2 4 5 4-5 7 2 3 9Z" fill="%s" stroke="#1b1a2e" stroke-width="3"/>%s</svg>`

// Small pictures for the upgrades.
var pictures = map[string]string{
	"catnip": `<path d="M50 86V44" fill="none"/><path d="M50 60C26 62 20 44 22 32c18 0 28 10 28 28Zm0-10c0-20 12-28 28-30 2 18-8 30-28 30Z" fill="#7cc465"/>`,
	"lives":  `<path d="M50 82C24 64 16 52 16 38a18 18 0 0 1 34-9 18 18 0 0 1 34 9c0 14-8 26-34 44Z" fill="#ff6f91"/>`,
	"hop":    `<path d="M50 14 72 38H60v14H40V38H28z" fill="#8fe0ff"/><path d="M30 64h40M36 78h28" fill="none"/>`,
	"pounce": `<ellipse cx="50" cy="62" rx="21" ry="17" fill="#ff9a5a"/><ellipse cx="25" cy="42" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="42" cy="28" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="60" cy="28" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="76" cy="42" rx="8" ry="11" fill="#ff9a5a"/>`,
	"snack":  `<path d="M16 50 4 32v36zM16 50c14-26 48-28 70 0-22 28-56 26-70 0Z" fill="#ff8f7a"/><circle cx="68" cy="44" r="3" fill="#1b1a2e"/>`,
	"static": `<circle cx="50" cy="50" r="17" fill="#8fe0ff"/><path d="M50 8v16M50 76v16M8 50h16M76 50h16M21 21l11 11M68 68l11 11M79 21 68 32M32 68 21 79" fill="none"/>`,
}

// Small pictures for what is in the purse, and for the weapons.
var coins = [game.Coins]string{
	`<path d="M8 13h16l-3 11-5 5-5-5z" fill="#ffb84a"/><path d="M5 13 8 6h16l3 7z" fill="#8a5a34"/><path d="M16 6V2"/>`,
	`<path d="M25 3 12 9 7 22l6 1 10-8z" fill="#8fc4ff"/><path d="M4 29 21 8" fill="none"/>`,
	`<path d="M4 29 9 3l7 20zM15 29 27 6l-1 23z" fill="#ffa9d8"/>`,
	`<path d="M8 7h16v22H8zM12 3h8v4h-8z" fill="#7df08a"/><path d="m17 11-4 8h6l-4 7" fill="none"/>`,
}
var weapons = [game.Guns]string{
	`<path d="M6 24 88 8v32L6 40z" fill="#d9b07a"/><path d="m24 20 10-2v24H24zM50 15l10-2v28H50z" fill="#7a5bd0"/>`,
	`<path d="M34 20h20v6l8 8v14H26V34l8-8z" fill="#8fdcff"/><path d="M26 38h36v10H26z" fill="#3fa9f0"/><path d="M28 6h40v14H28z" fill="#fff"/><path d="M68 9h9v8h-9zM58 20h7l3 10h-5z" fill="#ff6f91"/><path d="M83 13h11M82 7l9-4M82 19l9 4" stroke="#3fa9f0" stroke-width="3.500"/>`,
	`<path d="M8 14h66v24H8z" fill="#5fae8f"/><path d="M66 8h14v36H66z" fill="#8fd9bb"/><path d="m80 16 10 2 5 8-5 8-10 2z" fill="#ff6f91"/>`,
	`<path d="M22 22h72v6H22z" fill="#c98a4a"/><path d="M4 14h30v24H4z" fill="#fff6e6"/><path d="M4 10h30v6H4z" fill="#e8483f"/><path d="M34 19h56l8 1-8 1H34" fill="#ffe0a0" stroke-width="2.500"/>`,
	`<path d="M6 20h30v24H6z" fill="#3f8a6f"/><path d="M36 22h48v5H36zM36 30h48v5H36zM36 38h48v5H36z" fill="#dfe4ee"/><path d="M12 6h18v14H12z" fill="#8fd9bb"/><circle cx="16" cy="7" r="5" fill="#d6f04a"/><circle cx="26" cy="6" r="5" fill="#d6f04a"/><circle cx="93" cy="32" r="5" fill="#d6f04a"/>`,
	`<path d="M6 12h38v28H6z" fill="#e8483f"/><path d="M44 20h26v12H44z" fill="#3a3f52"/><path d="M70 10l12-3v38l-12-3z" fill="#dfe4ee"/><path d="M98 14l-10 4M99 26H88M98 38l-10-4" stroke="#8d96b0"/><circle cx="24" cy="26" r="7" fill="#c9c4d8"/>`,
	`<path d="M8 46c2-14 14-18 28-16l6 16z" fill="#3a3a52"/><path d="M32 22h8v12h-8z" fill="#8d96b0"/><path d="M18 10h40v14H18z" fill="#dfe4ee"/><path d="M58 7h10v20H58z" fill="#3a3f52"/><path d="M68 17h28" stroke="#ff3a4a" stroke-width="6"/>`,
}

func coin(c int) string {
	return `<svg viewBox="0 0 32 32" stroke="#1b1a2e" stroke-width="2.500" stroke-linejoin="round" aria-label="` + game.CoinNames[c] + `">` + coins[c] + `</svg>`
}

func purse(p game.Purse) string {
	s := ""
	for c, n := range p {
		s += "<span>" + coin(c) + strconv.Itoa(n) + "</span>"
	}
	return s
}

// shop fills in the four weapons and what can be bought for each.
func (a *app) shop() {
	g := a.g
	var b strings.Builder
	a.wares = a.wares[:0]
	for w := range game.Guns {
		if !g.Locked(w) {
			a.wares = append(a.wares, w)
		}
	}
	class("goods", "many", len(a.wares) > 4)
	for i, w := range a.wares {
		rank := g.P.Rank[w]
		pips := ""
		for k := range game.Ranks[w] {
			pips += map[bool]string{true: "<i class=on></i>", false: "<i></i>"}[k < rank]
		}
		if more := rank - len(game.Ranks[w]); more > 0 {
			pips += "<b>+" + strconv.Itoa(more) + "</b>"
		}
		r, price, state := g.Next(w), "", "no"
		if g.Can(w) {
			state = "yes"
		}
		for c, n := range r.Price {
			if n > 0 {
				short := ""
				if g.P.Purse[c] < n {
					short = ` class="short"`
				}
				price += fmt.Sprintf("<span%s>%s%d</span>", short, coin(c), n)
			}
		}
		top := game.Arms[w].Name
		if rank == 0 {
			top = "New weapon"
		}
		fmt.Fprintf(&b, `<button data-n="%d" class="%s"><kbd>%d</kbd><small>%s</small><svg class="gun" viewBox="0 0 100 50" stroke="#1b1a2e" stroke-width="3.500" stroke-linejoin="round" aria-hidden="true">%s</svg><div class="pips">%s</div><b>%s</b><span>%s</span><div class="purse">%s</div></button>`,
			w+1, state, i+1, top, weapons[w], pips, r.Name, r.About, price)
	}
	html("goods", b.String())
	html("have", purse(g.P.Purse))
	a.point("goods")
}

func (a *app) hud(dt float64) {
	g := a.g
	p := &g.P
	var b strings.Builder
	for i := range p.Most {
		c, shine := "#ff5a78", `<path d="M7 12 8 6l4-1z" fill="#ffffffb0"/>`
		if i >= p.Hearts {
			c, shine = "#1b1a2e80", ""
		}
		fmt.Fprintf(&b, heart, c, shine)
	}
	html("hearts", b.String())
	class("hearts", "low", p.Hearts <= 2)
	rest := game.DashRest * math.Pow(0.75, float64(g.Has[game.UpPounce]))
	set("#dash b", "transform", "scaleX("+strconv.FormatFloat(1-vec.Clamp(p.DashRest/rest, 0, 1), 'f', 2, 64)+")")

	b.Reset()
	for i, w := range game.Arms {
		if p.Rank[i] == 0 {
			continue
		}
		on, left, bar := "", "&infin;", ""
		if game.Gun(i) == game.Shoulder { // it has no key
			on = "none"
			if p.Charge >= 1 || p.Zapping > 0 {
				on = ""
			}
			fmt.Fprintf(&b, `<div class="%s"><span>%s</span><b>auto</b><i style="--full:%.2f"></i></div>`, on, w.Name, p.Charge)
			continue
		}
		if i > 0 {
			left = strconv.Itoa(int(p.Ammo[i]))
			if game.Gun(i) == game.Cannon && len(p.Belly) > 0 {
				left = fmt.Sprintf("%d in the bag", len(p.Belly))
			}
			if p.Ammo[i] < 1 {
				on = "none"
			}
		}
		if i > 0 {
			bar = fmt.Sprintf(`<i style="--full:%.2f"></i>`, p.Ammo[i]/g.Arm(game.Gun(i)).Full)
		}
		if p.Gun == game.Gun(i) {
			on += " on"
		}
		name := w.Name
		if n := g.ToyIn(); game.Gun(i) == game.Yarn && n == 1 {
			name += " <em>toy next</em>"
		} else if game.Gun(i) == game.Yarn && n > 1 {
			name += fmt.Sprintf(" <em>toy in %d</em>", n-1)
		}
		fmt.Fprintf(&b, `<div class="%s"><span>%d</span><span>%s</span><b>%s</b>%s</div>`, on, i+1, name, left, bar)
	}
	html("guns", b.String())
	a.wild()
	shop := ""
	if can(g) {
		shop = "<kbd>B</kbd> Shop"
	}
	html("money", purse(p.Purse)+"<span class=gold>"+treat+strconv.Itoa(int(g.Treats))+"</span><em>"+shop+"</em>")
	left := "The flap opens in " + clock(math.Max(0, g.Opens()))
	switch {
	case g.Ready:
		left = "The flap is open"
	case g.Boss:
		left = "Shoo out the Thief"
	}
	html("where", fmt.Sprintf(`<b>%s</b>%s<small>%s</small>`, clock(g.Time), g.Arena.Name, left))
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
	case game.Spray:
		k += 4
		d = fmt.Sprintf("M%.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1fM%.1f %.1fA%.1f %.1f 0 0 1 %.1f %.1f", -k*.7, -k*.7, k, k, k*.7, -k*.7, k*.7, k*.7, k, k, -k*.7, k*.7)
	case game.Yarn:
		d = fmt.Sprintf("M%.1f 0A%.1f %.1f 0 1 1 %.1f 0A%.1f %.1f 0 1 1 %.1f 0M0 0v.1", -k-2, k+2, k+2, k+2, k+2, k+2, -k-2)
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
	if g.N == 0 && g.Time < 45 && g.Phase != game.Choose && g.Phase != game.Shop {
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
	} else if p := &g.P; p.Wild >= 1 && p.Power == game.Tame && !a.did["wild"] {
		text = "The meter is full. " + wildKeys(g)
	} else if g.N == 0 && !a.did["shop"] && can(g) {
		text = "Press <kbd>B</kbd> to spend what they dropped. The game waits"
	} else if g.N == 0 && g.P.Rank[game.Spray] > 0 && !a.did["refill"] && g.P.Gun != game.Hairball && g.P.Ammo[g.P.Gun] < 6 {
		text = "Swap weapon with the wheel or the number keys. What you put away fills up again"
	} else if g.P.Gun == game.Hairball && g.P.Rank[game.Spray] > 0 {
		a.did["refill"] = true
	}
	if shown["tip"] != text {
		shown["tip"] = text
		show("tip", text != "")
		find("#tip span").Set("innerHTML", text)
	}
}

func wildKeys(g *game.Game) string {
	var keys []string
	if g.Perks[game.PerkZoom] > 0 {
		keys = append(keys, "<kbd>Q</kbd> Zoomies")
	}
	if g.Perks[game.PerkFeral] > 0 {
		keys = append(keys, "<kbd>R</kbd> Feral")
	}
	return strings.Join(keys, " &nbsp; ")
}

// wild shows the meter for the powers, once there are any.
func (a *app) wild() {
	g, p := a.g, &a.g.P
	if on := g.CanGoWild(); on != a.meter {
		a.meter = on
		show("wild", on)
	}
	much, text, color := p.Wild, "Wild", ""
	switch {
	case p.Power == game.Zoomies:
		much, text, color = p.PowerFor/p.PowerAll, "Zoomies!", "zoom"
	case p.Power == game.Feral:
		much, text, color = p.PowerFor/p.PowerAll, "Feral!", "feral"
	case p.Wild >= 1:
		text, color = wildKeys(g), "full"
	}
	html("wildname", text)
	set("#wild b", "transform", "scaleX("+strconv.FormatFloat(much, 'f', 2, 64)+")")
	for _, c := range []string{"zoom", "feral", "full"} {
		class("wild", c, c == color)
		class("power", c, c == color)
	}
}

// can says whether there is anything to buy.
func can(g *game.Game) bool {
	for w := range game.Guns {
		if g.Can(w) {
			return true
		}
	}
	return false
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
		c := "#ff7a8f"
		if u.Kind == game.Money {
			c = [game.Coins]string{"#ffb84a", "#8fc4ff", "#ff9ad0", "#7df08a"}[u.Coin]
		}
		put(u.Pos, 6, c)
	}
	if g.Ready {
		put(g.Arena.Flap, 13, "#1b1a2e")
		put(g.Arena.Flap, 10, "#6fe0ff")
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
		fmt.Fprintf(&b, `<button data-n="%d"><svg viewBox="0 0 100 100" stroke="#1b1a2e" stroke-width="5" stroke-linejoin="round" aria-hidden="true">%s</svg><b>%s</b><span>%s</span><em>%s</em></button>`, i+1, pictures[k.ID], k.Name, k.About, has)
	}
	html("cards", b.String())
	a.chosen, a.slid = 1, 0
	a.point("cards")
	show("offer", true)
}

func (a *app) point(id string) {
	list := el(id).Get("children")
	for i := range list.Length() {
		list.Index(i).Get("classList").Call("toggle", "on", i == a.chosen)
	}
}
