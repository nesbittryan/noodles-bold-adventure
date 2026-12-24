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
// powers has a picture for every power of the cat basket.
var powers = map[int]string{
	game.PerkZoom:   `<path d="M58 6 22 56h22l-8 38 42-54H54z" fill="#ffd84a"/><path d="M6 30h20M2 48h14M8 70h18" fill="none"/>`,
	game.PerkFeral:  `<path d="M18 10c16 22 20 48 14 80-10-24-16-50-14-80zM44 6c16 24 20 54 12 88-10-28-16-56-12-88zM72 10c14 22 16 48 8 80-8-24-12-50-8-80z" fill="#ff5a3a"/>`,
	game.PerkCatnip: `<path d="M20 70c-16-4-14-26 4-26 0-20 28-26 36-10 18-6 32 12 20 26 6 14-10 22-22 16-10 10-30 8-38-6z" fill="#b8f0a0"/><path d="M50 82V46M50 62c-14 0-18-8-18-16 12 0 18 6 18 16zm0-6c0-12 8-18 18-18 0 12-6 18-18 18z" fill="#5fae57"/>`,
	game.PerkKitten: `<path d="M22 40 18 10l20 14h24l20-14-4 30-10 18H32z" fill="#ffb870"/><path d="M32 58h36l8 34H24z" fill="#ffb870"/><path d="M42 66h16l4 26H38z" fill="#fff"/><path d="M32 34h12v10H32zM56 34h12v10H56z" fill="#fff"/><path d="M37 37h5v7h-5zM58 37h5v7h-5z" fill="#1b1a2e"/><path d="M45 48h10l-5 6z" fill="#ff8fa0"/>`,
	game.PerkBlast:  `<path d="M50 4l10 22 22-12-8 24 24 10-24 10 10 24-24-8-10 22-10-22-24 8 10-24L2 48l24-10-8-24 22 12z" fill="#ff9ac0"/><path d="M50 32l16 8 4 14-20 16-20-16 4-14z" fill="#fff6e6"/>`,
}

var pictures = map[string]string{
	"catnip": `<path d="M50 86V44" fill="none"/><path d="M50 60C26 62 20 44 22 32c18 0 28 10 28 28Zm0-10c0-20 12-28 28-30 2 18-8 30-28 30Z" fill="#7cc465"/>`,
	"hop":    `<path d="M50 14 72 38H60v14H40V38H28z" fill="#8fe0ff"/><path d="M30 64h40M36 78h28" fill="none"/>`,
	"lives":  `<path d="M50 82C24 64 16 52 16 38a18 18 0 0 1 34-9 18 18 0 0 1 34 9c0 14-8 26-34 44Z" fill="#ff6f91"/>`,
	"jet":    `<path d="M22 24q10-14 20 0v40H22zM58 24q10-14 20 0v40H58z" fill="#dfe4ee"/><path d="M42 32h16v20H42z" fill="#ff6f91"/><path d="M24 66h16l-8 24zM60 66h16l-8 24z" fill="#ffb03a"/>`,
	"pounce": `<ellipse cx="50" cy="62" rx="21" ry="17" fill="#ff9a5a"/><ellipse cx="25" cy="42" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="42" cy="28" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="60" cy="28" rx="8" ry="11" fill="#ff9a5a"/><ellipse cx="76" cy="42" rx="8" ry="11" fill="#ff9a5a"/>`,
	"snack":  `<path d="M16 50 4 32v36zM16 50c14-26 48-28 70 0-22 28-56 26-70 0Z" fill="#ff8f7a"/><circle cx="68" cy="44" r="3" fill="#1b1a2e"/>`,
	"dinner": `<path d="M12 52h76l-10 30H22z" fill="#8fe0ff"/><path d="M20 52c6-22 54-22 60 0z" fill="#c98a4a"/><path d="M62 30l12-10M62 30l-2-14" fill="none"/>`,
	"static": `<circle cx="50" cy="50" r="17" fill="#8fe0ff"/><path d="M50 8v16M50 76v16M8 50h16M76 50h16M21 21l11 11M68 68l11 11M79 21 68 32M32 68 21 79" fill="none"/>`,
}

// Small pictures for the weapons.
var weapons = [game.Guns]string{
	`<path d="M6 24 88 8v32L6 40z" fill="#d9b07a"/><path d="m24 20 10-2v24H24zM50 15l10-2v28H50z" fill="#7a5bd0"/>`,
	`<path d="M8 14h66v24H8z" fill="#5fae8f"/><path d="M66 8h14v36H66z" fill="#8fd9bb"/><path d="m80 16 10 2 5 8-5 8-10 2z" fill="#ff6f91"/>`,
	`<path d="M8 32h36v12H8z" fill="#3a3f52"/><path d="M30 30h66v5H30zM30 40h66v5H30z" fill="#dfe4ee"/><path d="M52 27h6v21h-6zM66 27h6v21h-6zM80 27h6v21h-6z" fill="#6fe0ff"/><path d="M12 4h32v26H12z" fill="#fff6e6"/><path d="M8 9h40M8 16h40M8 23h40" stroke="#c98a4a"/>`,
	`<path d="M6 20h30v24H6z" fill="#3f8a6f"/><path d="M36 22h48v5H36zM36 30h48v5H36zM36 38h48v5H36z" fill="#dfe4ee"/><path d="M12 6h18v14H12z" fill="#8fd9bb"/><circle cx="16" cy="7" r="5" fill="#d6f04a"/><circle cx="26" cy="6" r="5" fill="#d6f04a"/><circle cx="93" cy="32" r="5" fill="#d6f04a"/>`,
	`<path d="M34 20h20v6l8 8v14H26V34l8-8z" fill="#8fdcff"/><path d="M26 38h36v10H26z" fill="#3fa9f0"/><path d="M28 6h40v14H28z" fill="#fff"/><path d="M68 9h9v8h-9zM58 20h7l3 10h-5z" fill="#ff6f91"/><path d="M83 13h11M82 7l9-4M82 19l9 4" stroke="#3fa9f0" stroke-width="3.500"/>`,
	`<path d="M8 46c2-14 14-18 28-16l6 16z" fill="#3a3a52"/><path d="M32 22h8v12h-8z" fill="#8d96b0"/><path d="M18 10h40v14H18z" fill="#dfe4ee"/><path d="M58 7h10v20H58z" fill="#3a3f52"/><path d="M68 17h28" stroke="#ff3a4a" stroke-width="6"/>`,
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

	if tank := g.Tank(); tank > 0 {
		set("#jet b", "transform", "scaleX("+strconv.FormatFloat(p.Fuel/tank, 'f', 2, 64)+")")
	}
	if on := g.Tank() > 0; on != a.jet {
		a.jet = on
		show("jet", on)
	}
	full := ""
	for i, w := range game.Arms {
		if a.full[i] -= dt; a.full[i] > 0 && int(p.Gun) != i {
			full += fmt.Sprintf(`<div>%s<kbd>%d</kbd> %s</div>`, drawing(game.Gun(i)), p.Slot(game.Gun(i)), w.Name)
		}
	}
	html("full", full)

	b.Reset()
	line := func(key, on string, w game.Gun, much float64) {
		bar := ""
		if much >= 0 {
			bar = fmt.Sprintf(`<i style="--full:%.2f"></i>`, much)
		}
		fmt.Fprintf(&b, `<div class="%s">%s<span>%s</span>%s</div>`, on, key, game.Arms[w].Name, bar)
	}
	for i, w := range p.Paws { // how much is left is on the weapon in the paw. This has the one that is put away
		if i > 0 && w == p.Paws[0] {
			break
		}
		on, much, k := "", -1.0, g.Arm(w)
		if w == p.Gun {
			on = "on"
			if far, _, yes := g.Reloading(); yes {
				on, much = "on load", far
			}
		} else if w != game.Hairball {
			if much = p.Ammo[w] / k.Full; !p.Loaded(w) {
				on = "none"
				if k.Once {
					much, on = p.Load[w], "none load"
				}
			}
		}
		line("<span>"+strconv.Itoa(i+1)+"</span>", on, w, much)
	}
	switch p.Mount {
	case game.Laser:
		line("", "on shoulder", p.Mount, p.Charge)
	case game.Spray:
		on := "on shoulder"
		if p.Dry {
			on += " load"
		}
		line("", on, p.Mount, p.Ammo[game.Spray]/g.Arm(game.Spray).Full)
	}
	html("guns", b.String())
	a.wild()
	html("level", "Level "+strconv.Itoa(g.Level))
	set("#xp b", "transform", "scaleX("+strconv.FormatFloat(float64(g.XP)/float64(g.Need()), 'f', 2, 64)+")")
	html("money", treat+strconv.Itoa(int(g.Treats)))
	left := fmt.Sprintf("Shoo out %d more to open the flap", g.Left())
	switch {
	case g.Ready:
		left = "The flap is open"
	case g.Boss:
		left = "Shoo out " + bossName(g.Who)
	}
	trail := "" // how far through this world, with the boss at the end
	for i := range game.WorldLong {
		on := ""
		if i <= game.Stage(g.N) {
			on = "on"
		}
		if i == game.WorldLong-1 {
			on += " last"
		}
		trail += fmt.Sprintf(`<i class="%s"></i>`, on)
	}
	html("where", fmt.Sprintf(`<b>%s</b>Map %d: %s<div class="trail">%s</div><small>%s</small>`, clock(g.Time), g.N+1, g.Arena.Name, trail, left))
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
		if f.Kind.Boss() {
			boss = f
		}
	}
	if (boss != nil) != a.boss {
		a.boss = boss != nil
		show("boss", a.boss)
	}
	if boss != nil {
		html("bossname", game.FoeName(boss.Kind))
		set("#boss b", "transform", "scaleX("+num(boss.HP/boss.Full)+")")
		class("boss", "fury", boss.Fury > 0)
	}

	// the crosshair opens up with every shot
	k := 5 + math.Max(a.scene.Kick, a.scene.Kick2)*7
	d := ""
	switch p.Gun {
	case game.Yarn:
		d = fmt.Sprintf("M%.1f 0A%.1f %.1f 0 1 1 %.1f 0A%.1f %.1f 0 1 1 %.1f 0M0 0v.1", -k-2, k+2, k+2, k+2, k+2, k+2, -k-2)
	default:
		d = fmt.Sprintf("M0 0v.1M%.1f 0h-4M%.1f 0h4M0 %.1fv-4M0 %.1fv4", -k, k, -k, k)
	}
	h := p.Heat
	if far, _, yes := g.Reloading(); yes {
		h = far
	}
	if h > 0 { // a circle closes around it while the chopstick heats up, or while the weapon reloads
		turn := math.Min(h, 0.999) * 2 * math.Pi
		big := 0
		if h > 0.5 {
			big = 1
		}
		d += fmt.Sprintf("M0 -13A13 13 0 %d 1 %.1f %.1f", big, 13*math.Sin(turn), -13*math.Cos(turn))
	}
	class("cross", "hot", p.Heat >= 1)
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
	a.tips(dt)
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
func (a *app) tips(dt float64) {
	g, text := a.g, ""
	gun := g.P.Gun
	if g.HasAlt() && !a.did["alt"+strconv.Itoa(int(gun))] && a.altFor[gun] < 12 && g.Phase != game.Choose {
		a.altFor[gun] += dt
		text = "Right click or <kbd>G</kbd> to throw with the other paw"
		switch gun {
		case game.Yarn:
			text = "Right click or <kbd>G</kbd> to launch a mouse"
		case game.Tennis:
			text = "Right click or <kbd>G</kbd> for a huge serve. It takes 40 balls"
		case game.Rifle:
			text = "Hold right click or <kbd>G</kbd> until the chopstick burns, then let go"
		}
	} else if g.N == 0 && g.Time < 45 && g.Phase != game.Choose {
		switch {
		case !a.did["run"]:
			text = "<kbd>W</kbd> <kbd>A</kbd> <kbd>S</kbd> <kbd>D</kbd> to run, mouse or arrows to look"
		case !a.did["shoot"]:
			text = "Hold the mouse button or <kbd>F</kbd> to shoot"
		case !a.did["hop"]:
			text = "<kbd>Space</kbd> to jump. Press it again in the air"
		case !a.did["pounce"]:
			text = "<kbd>E</kbd> to pounce. Nothing can hurt you while you do"
		}
	} else if _, long, yes := g.Reloading(); yes && long > 6 && g.P.Paws[0] != g.P.Paws[1] && g.Phase != game.Choose {
		text = "This takes a while. Swap with the wheel or <kbd>1</kbd> and <kbd>2</kbd>, and it goes on more slowly"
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
		keys = append(keys, "<span><kbd>Q</kbd> Zoomies</span>")
	}
	if g.Perks[game.PerkFeral] > 0 {
		keys = append(keys, `<span class="r"><kbd>R</kbd> Feral</span>`)
	}
	return strings.Join(keys, " ")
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
		if u.Kind == game.Fish { // the orbs come by themselves
			put(u.Pos, 7, "#ff9ab0")
		}
	}
	if g.Ready {
		put(g.Arena.Flap, 13, "#1b1a2e")
		put(g.Arena.Flap, 10, "#6fe0ff")
	}
	for _, f := range g.Foes {
		size := 8.0
		if f.Kind.Boss() {
			size = 14
		}
		if f.Mode == game.Under {
			continue
		}
		if f.Mode == game.Aim || f.Mode == game.Rush {
			put(f.Pos, size+4, "#ffffff")
		}
		put(f.Pos, size, "#ff5a4d")
	}
	dot(r, r, 6, "#ffffff")
}

// offer shows what there is to pick from, for a new level or, if that is 0, for a new place.
func (a *app) offer(level int) {
	g := a.g
	var b strings.Builder
	for i, c := range g.Offer {
		tag, kind, name, about, box, picture, has, most := "Noodle", "", "", "", "0 0 100 100", "", 0, 0
		if c.Toy {
			tag, kind = "New toy", "toy"
			name, about = game.PerkList[c.N].Name, game.PerkList[c.N].About
			if box, picture = "0 0 100 100", powers[c.N]; picture == "" {
				box = "0 0 100 50"
				for w := range game.Guns {
					if w != game.Hairball && w.Key() == c.N {
						tag, picture = "New weapon", weapons[w]
					} else if w.Wider() == c.N {
						tag, picture = "New path", weapons[w]
					}
				}
			} else {
				tag = "New power"
			}
		} else if c.Weapon {
			w := game.Gun(c.N)
			tag, box, picture = game.Arms[w].Name, "0 0 100 50", weapons[w]
			has, most = g.P.Rank[w]-1, w.Steps()-1
			two := game.Paths[w]
			switch {
			case c.Path > 0:
				path := two[c.Path-1]
				tag, name, about = path.About, path.Name, ""
				for i, r := range path.Steps {
					about += fmt.Sprintf("<li><strong>%d. %s</strong> %s</li>", i+1, r.Name, r.About)
				}
				about, kind = "<ol>"+about+"</ol>", "path"
				if g.Shut(c) {
					kind = "path shut"
					about += "<em>Unlock it in the cat basket for " + treat + strconv.Itoa(g.Perks.Price(w.Wider())) + "</em>"
				}
			case g.Fork(w):
				name, kind = "Choose a path", "fork"
				about = "<strong>" + two[0].Name + "</strong> or <strong>" + two[1].Name + "</strong>. The other one closes for this run"
			default:
				r := g.Next(w)
				name, about = r.Name, r.About
			}
		} else {
			u := game.Upgrades[c.N]
			name, about = g.Up(c.N)
			picture, has, most = pictures[u.ID], g.Has[c.N], u.Most
		}
		pips := ""
		if most < 10 {
			for k := range most {
				pips += map[bool]string{true: "<i class=on></i>", false: "<i></i>"}[k < has]
			}
		}
		fmt.Fprintf(&b, `<button data-n="%d" class="%s"><small>%s</small><svg viewBox="%s" stroke="#1b1a2e" stroke-width="4" stroke-linejoin="round" aria-hidden="true">%s</svg><b>%s</b><span>%s</span><div class="pips">%s</div></button>`, i+1, kind, tag, box, picture, name, about, pips)
	}
	html("cards", b.String())
	el("cards").Get("style").Call("setProperty", "--n", len(g.Offer))
	title, keys := "A new place! Pick an upgrade", ""
	if level > 0 {
		title = "Level " + strconv.Itoa(level) + "! Pick an upgrade"
	}
	class("cards", "two", level == game.PathOffer)
	if level == game.BoxOffer {
		title = "It dropped a toy! Pick one to keep"
	}
	if level == game.PathOffer {
		title = game.Arms[g.Offer[0].N].Name + ": choose a path"
	}
	html("offername", title)
	for i := range g.Offer {
		keys += " <kbd>" + strconv.Itoa(i+1) + "</kbd>"
	}
	html("offerkeys", "Move the mouse and click, or press"+keys)
	a.chosen, a.slid = len(g.Offer)/2, 0
	if level == game.PathOffer {
		a.chosen = 0
	}
	a.point("cards")
	show("offer", true)
}

func (a *app) point(id string) {
	list := el(id).Get("children")
	for i := range list.Length() {
		list.Index(i).Get("classList").Call("toggle", "on", i == a.chosen)
	}
}
