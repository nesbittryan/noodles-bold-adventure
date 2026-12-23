//go:build js && wasm

// Command web is the game in the browser: keys, mouse, menus and the clock.
package main

import (
	"fmt"
	"math"
	"strconv"
	"syscall/js"

	"github.com/nesbittryan/noodles-bold-adventure/internal/art"
	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
	"github.com/nesbittryan/noodles-bold-adventure/internal/gl"
	"github.com/nesbittryan/noodles-bold-adventure/internal/vec"
)

type mode int

const (
	title mode = iota
	playing
	paused
	over // a nap, or the end
)

type app struct {
	screen *gl.Screen
	sound  *speaker
	canvas js.Value
	dish   js.Value
	g      *game.Game
	arenas []*game.Arena
	scene  art.Scene
	world  art.Batch
	paws   art.Batch
	bot    *game.Bot

	mode          mode
	hero, mood    int
	style, styled int // chosen, and the one on the screen
	keys          map[string]bool
	in            game.Input
	yaw, pitch    float64
	spin          float64
	mouse         bool // the mouse is being used to look, and not the arrows
	locked        bool
	refused       int
	button        bool
	edge          float64 // where the mouse is, when the browser will not let go of it

	last, spare, t float64
	frame          int
	slow, sharp    float64
	was            game.V // where the cat was one step ago, to draw it in between
	eye            float64
	lean, zoom     float64
	points         float64
	boss           bool
	mark           float64
	hurt, dizzy    float64
	from           float64
	fromAt         game.V
	bannerFor      float64
	did            map[string]bool
	chosen         int
	slid           float64
	turn, fov      float64
	debug, hold    bool
	stage          *game.Arena
	lamps          []art.Light
	quiet          bool
	wheeled        float64
}

func main() {
	a := &app{canvas: el("game"), keys: map[string]bool{}, did: map[string]bool{}, sharp: 1, arenas: game.Arenas()}
	var err error
	if a.screen, err = gl.Open(a.canvas); err != nil {
		el("load").Set("textContent", "Sorry, "+err.Error()+".")
		select {}
	}
	a.debug = window.Get("location").Get("hash").String() == "#debug"
	a.sound = newSpeaker()
	a.hero = int(vec.Clamp(loadNumber("hero", 0), 0, 2))
	a.mood = int(vec.Clamp(loadNumber("mood", 1), 0, 2))
	a.style = int(vec.Clamp(loadNumber("style", 0), 0, float64(len(art.Styles)-1)))
	a.restyle()
	a.settings()
	a.menus()
	a.controls()
	a.home()
	show("load", false)
	go a.sound.compose()
	if a.debug {
		a.tools()
	}
	var tick js.Func
	tick = js.FuncOf(func(_ js.Value, args []js.Value) any {
		window.Call("requestAnimationFrame", tick)
		if !a.hold {
			a.pass(args[0].Float() / 1000)
		}
		return nil
	})
	window.Call("requestAnimationFrame", tick)
	select {}
}

// wide is how much is seen from left to right, in radians.
func (a *app) wide() float64 {
	return 2 * math.Atan(a.tall()*float64(a.screen.W)/float64(max(1, a.screen.H)))
}

// tall is half of what is seen from top to bottom, as a tangent. The setting is for a screen of 16 by 9.
func (a *app) tall() float64 {
	return math.Tan(a.fov*math.Pi/360) * 9 / 16 * (1 + a.zoom*0.1)
}

func (a *app) settings() {
	for _, k := range []struct {
		id        string
		otherwise float64
		unit      string
		to        func(float64)
	}{
		{"turn", 100, "%", func(x float64) { a.turn = x / 100 }},
		{"wide", 90, "&deg;", func(x float64) { a.fov = x }},
		{"loud", 70, "%", func(x float64) { a.sound.Loud = x / 100 }},
		{"song", 50, "%", func(x float64) { a.sound.Music = x / 100 }},
	} {
		e := el(k.id)
		x := loadNumber(k.id, k.otherwise)
		e.Set("value", x)
		apply := func(x float64) {
			k.to(x)
			e.Get("parentNode").Call("querySelector", "output").Set("innerHTML", strconv.Itoa(int(x))+k.unit)
			a.sound.levels()
		}
		apply(x)
		on(e, "input", func(js.Value) {
			x, _ := strconv.ParseFloat(e.Get("value").String(), 64)
			apply(x)
			save(k.id, num(x))
		})
	}
}

func (a *app) menus() {
	list := ""
	for i, h := range game.Heroes {
		list += fmt.Sprintf(`<button data-n="%d">%s<small>%s</small></button>`, i, h.Name, h.About)
	}
	el("heroes").Set("innerHTML", list)
	list = ""
	for i, m := range game.Moods {
		list += fmt.Sprintf(`<button data-n="%d">%s<small>%s</small></button>`, i, m.Name, []string{"Take it easy", "As it should be", "Double points"}[i])
	}
	el("moods").Set("innerHTML", list)
	list = ""
	for i, s := range art.Styles {
		list += fmt.Sprintf(`<button data-n="%d">%s<small>%s</small></button>`, i, s.Name, s.About)
	}
	el("styles").Set("innerHTML", list)
	choose := func(id string, to *int) {
		on(el(id), "click", func(e js.Value) {
			b := e.Get("target").Call("closest", "button")
			if !b.Truthy() {
				return
			}
			*to, _ = strconv.Atoi(b.Get("dataset").Get("n").String())
			save(map[string]string{"heroes": "hero", "moods": "mood", "styles": "style"}[id], strconv.Itoa(*to))
			a.press()
			a.restyle()
			a.sound.play("pick", 1, 0)
		})
	}
	choose("heroes", &a.hero)
	choose("moods", &a.mood)
	choose("styles", &a.style)
	click("play", a.play)
	click("settings", func() { a.sheet("Settings", false) })
	click("resume", a.resume)
	click("again", func() { a.g.Again(); a.arrive(); a.resume() })
	click("quit", a.home)
	click("home", a.home)
	click("next", func() {
		if a.g.Phase == game.Won {
			a.play()
			return
		}
		a.g.Again()
		a.arrive()
		a.resume()
	})
	on(el("cards"), "click", func(e js.Value) {
		if b := e.Get("target").Call("closest", "button"); b.Truthy() {
			a.in.Pick, _ = strconv.Atoi(b.Get("dataset").Get("n").String())
		}
	})
	a.press()
}

// press shows which buttons are chosen.
func (a *app) press() {
	for id, n := range map[string]int{"heroes": a.hero, "moods": a.mood, "styles": a.style} {
		list := el(id).Get("children")
		for i := range list.Length() {
			list.Index(i).Call("setAttribute", "aria-pressed", i == n)
		}
	}
	best := ""
	if x := loadNumber("best"+strconv.Itoa(a.mood), 0); x > 0 {
		best = "Best score: " + strconv.Itoa(int(x))
	}
	html("best", best)
}

func (a *app) sheet(name string, inGame bool) {
	el("pausename").Set("textContent", name)
	el("resume").Set("textContent", map[bool]string{true: "Carry on", false: "Done"}[inGame])
	show("again", inGame)
	show("quit", inGame)
	show("pause", true)
	el("resume").Call("focus")
}

// home goes back to the first screen.
func (a *app) home() {
	a.mode, a.g = title, nil
	a.letGo()
	a.setStage(a.arenas[0])
	a.scene = art.Scene{}
	for _, id := range []string{"hud", "pause", "over", "offer", "boss"} {
		show(id, false)
	}
	a.boss = false
	show("title", true)
	a.press()
	a.sound.hush = false
	a.sound.levels()
	a.sound.sing("title")
}

// restyle draws everything in the style that is chosen, if it is not already.
func (a *app) restyle() {
	if a.styled == a.style {
		return
	}
	a.styled = a.style
	a.screen.Style(art.Styles[a.style])
	if now := a.stage; now != nil {
		a.stage = nil
		a.setStage(now)
	}
}

func (a *app) setStage(to *game.Arena) {
	if a.stage != nil && a.stage.Look == to.Look {
		return
	}
	a.stage = to
	var b art.Batch
	art.Stage(&b, to)
	a.screen.Stage(&b, art.Looks[to.Look], to.Half)
	a.lamps = b.Lights
}

func (a *app) play() {
	a.sound.wake()
	a.g = game.New(a.hero, a.mood, uint64(window.Get("Date").Call("now").Float()))
	a.points = 0
	a.did = map[string]bool{}
	a.arrive()
	a.resume()
}

// arrive is called whenever an arena begins.
func (a *app) arrive() {
	show("offer", false)
	a.setStage(a.g.Arena)
	a.scene = art.Scene{Swap: 1}
	a.yaw, a.pitch, a.spin = a.g.Arena.Yaw, 0, 0
	a.was, a.eye = a.g.P.Pos, a.g.P.Pos.Y
	a.hurt, a.from, a.dizzy = 0, 0, 0
	a.sound.sing(a.g.Arena.Look)
}

func (a *app) resume() {
	show("pause", false)
	if a.mode == title && a.g == nil {
		return // these were only the settings
	}
	a.mode, a.last = playing, 0
	show("title", false)
	show("over", false)
	show("hud", true)
	a.sound.hush = false
	a.sound.levels()
	a.lock()
}

func (a *app) pause() {
	if a.mode != playing {
		return
	}
	a.mode = paused
	a.letGo()
	a.sound.hush = true
	a.sound.levels()
	a.sheet("Paused", true)
}

// lock keeps hold of the mouse, so that moving it turns the head. If the browser refuses, the mouse still works, but it
// can run into the side of the window.
func (a *app) lock() {
	a.canvas.Call("focus")
	if a.locked || a.refused > 3 || !a.canvas.Get("requestPointerLock").Truthy() {
		return
	}
	defer func() {
		if recover() != nil {
			a.refused++
		}
	}()
	if p := a.canvas.Call("requestPointerLock"); p.Truthy() && p.Get("catch").Truthy() {
		p.Call("catch", js.FuncOf(func(js.Value, []js.Value) any { a.refused++; return nil }))
	}
}

func (a *app) letGo() {
	clear(a.keys)
	a.button = false
	if a.locked {
		doc.Call("exitPointerLock")
	}
}

func (a *app) controls() {
	on(window, "keydown", func(e js.Value) {
		if e.Get("ctrlKey").Bool() && a.mode != playing || e.Get("metaKey").Bool() || e.Get("altKey").Bool() {
			return
		}
		code := e.Get("code").String()
		a.sound.wake()
		if a.mode != playing {
			if (code == "Escape" || code == "KeyP") && a.mode == paused && !e.Get("repeat").Bool() {
				a.resume()
			}
			if (code == "Escape") && a.mode == title {
				show("pause", false)
			}
			return
		}
		switch code {
		case "F5", "F11", "F12":
			return
		}
		e.Call("preventDefault")
		if e.Get("repeat").Bool() {
			return
		}
		a.keys[code] = true
		if a.g.Phase == game.Choose {
			a.choosing(code)
			return
		}
		switch code {
		case "Space":
			a.in.Jump = true
			a.did["hop"] = true
		case "KeyE", "ShiftLeft", "ShiftRight": // tapping Shift five times opens a Windows setting, so E is the one on the screen
			a.in.Dash = true
			a.did["pounce"] = true
		case "Digit1", "Digit2", "Digit3", "Digit4":
			a.in.Swap = int(code[5] - '0')
		case "KeyQ":
			a.swap(1)
		case "Escape", "KeyP":
			a.pause()
		case "KeyV": // the next style, to compare them on the spot
			a.style = (a.style + 1) % len(art.Styles)
			save("style", strconv.Itoa(a.style))
			a.restyle()
			a.press()
			a.banner(art.Styles[a.style].Name, "", 1.2)
		case "KeyM":
			a.sound.Music, a.sound.Loud = 0, 0
			for id, x := range map[string]*float64{"loud": &a.sound.Loud, "song": &a.sound.Music} {
				if !a.quiet {
					break
				}
				*x = loadNumber(id, map[string]float64{"loud": 70, "song": 50}[id]) / 100
			}
			a.quiet = !a.quiet
			a.sound.levels()
		}
	})
	on(window, "keyup", func(e js.Value) { delete(a.keys, e.Get("code").String()) })
	on(window, "blur", func(js.Value) {
		if !a.debug {
			a.pause()
		}
	})
	on(doc, "pointerlockchange", func(js.Value) {
		was := a.locked
		a.locked = doc.Get("pointerLockElement").Equal(a.canvas)
		if a.locked {
			a.refused = 0
		} else if was {
			a.pause() // Esc lets go of the mouse
		}
	})
	on(a.canvas, "mousedown", func(e js.Value) {
		a.sound.wake()
		if a.mode != playing {
			return
		}
		e.Call("preventDefault")
		if !a.locked {
			a.lock()
		}
		if a.g.Phase == game.Choose {
			if a.g.Clock > 0.35 {
				a.in.Pick = a.chosen + 1
			}
			return
		}
		if e.Get("button").Int() == 2 {
			a.in.Dash = true
			a.did["pounce"] = true
			return
		}
		a.button = true
	})
	on(window, "mouseup", func(js.Value) { a.button = false })
	on(window, "contextmenu", func(e js.Value) { e.Call("preventDefault") })
	on(window, "mousemove", func(e js.Value) {
		if a.mode != playing {
			return
		}
		dx, dy := e.Get("movementX").Float(), e.Get("movementY").Float()
		if math.Abs(dx) > 400 || math.Abs(dy) > 400 { // some browsers jump now and then
			return
		}
		if a.g.Phase == game.Choose {
			if a.slid += dx; a.locked && math.Abs(a.slid) > 110 {
				a.chosen = int(vec.Clamp(float64(a.chosen)+math.Copysign(1, a.slid), 0, float64(len(a.g.Offer)-1)))
				a.slid = 0
				a.point()
				a.sound.play("pick", 0.6, 0)
			}
			return
		}
		a.mouse = true
		k := 0.0022 * a.turn
		a.yaw += dx * k
		a.pitch = vec.Clamp(a.pitch-dy*k, -1.5, 1.5)
		a.edge = 0
		if x := e.Get("clientX").Float() / window.Get("innerWidth").Float(); !a.locked && (x < 0.06 || x > 0.94) {
			a.edge = math.Copysign(1, x-0.5)
		}
	})
	opt := map[string]any{"passive": false}
	a.canvas.Call("addEventListener", "wheel", js.FuncOf(func(_ js.Value, args []js.Value) any {
		args[0].Call("preventDefault")
		if a.mode == playing && a.t-a.wheeled > 0.09 {
			a.wheeled = a.t
			a.swap(int(math.Copysign(1, args[0].Get("deltaY").Float())))
		}
		return nil
	}), opt)
	on(a.canvas, "webglcontextlost", func(e js.Value) {
		el("load").Set("innerHTML", "The browser took the graphics away.<br>Reload the page to carry on.")
		show("load", true)
		a.pause()
	})
}

func (a *app) swap(by int) {
	p := &a.g.P
	for i := 1; i <= int(game.Guns); i++ {
		k := (int(p.Gun) + by*i + 4*int(game.Guns)) % int(game.Guns)
		if p.Has[k] && (k == 0 || p.Ammo[k] > 0) {
			a.in.Swap = k + 1
			return
		}
	}
}

func (a *app) choosing(code string) {
	n := len(a.g.Offer)
	switch code {
	case "Digit1", "Digit2", "Digit3":
		a.in.Pick = int(code[5] - '0')
	case "ArrowLeft", "KeyA":
		a.chosen = max(0, a.chosen-1)
	case "ArrowRight", "KeyD":
		a.chosen = min(n-1, a.chosen+1)
	case "Space", "Enter":
		a.in.Pick = a.chosen + 1
	case "Escape", "KeyP":
		a.pause()
	}
	a.point()
}

func (a *app) down(codes ...string) float64 {
	for _, c := range codes {
		if a.keys[c] {
			return 1
		}
	}
	return 0
}

// pass is called for every picture, with the time in seconds.
func (a *app) pass(now float64) {
	dt := vec.Clamp(now-a.last, 0, 0.1)
	if a.last == 0 {
		dt = 1.0 / 60
	}
	a.last = now
	a.t += dt
	a.frame++
	a.fit(dt)
	switch a.mode {
	case playing:
		a.advance(dt)
		a.scene.Pass(dt)
		if a.g != nil {
			a.hud(dt)
		}
	case over, title:
		a.scene.Pass(dt)
	}
	if a.g == nil || (a.mode == over && a.g.Phase == game.Won) {
		a.drawHome()
		return
	}
	a.drawGame(dt)
}

// fit keeps the picture as sharp as the screen, or less so when the computer cannot keep up.
func (a *app) fit(dt float64) {
	if a.frame%30 == 0 && !a.debug {
		if a.slow > 1.0/42 && a.sharp > 0.45 && a.t > 3 {
			a.sharp *= 0.85
			a.slow = 1.0 / 60
		}
	}
	a.slow += (dt - a.slow) * 0.05
	k := math.Min(2, window.Get("devicePixelRatio").Float()) * a.sharp
	w, h := window.Get("innerWidth").Float()*k, window.Get("innerHeight").Float()*k
	if big := w * h / 5.2e6; big > 1 { // no more than about 3000 by 1700
		w, h = w/math.Sqrt(big), h/math.Sqrt(big)
	}
	a.screen.Size(max(1, int(w)), max(1, int(h)))
}

func (a *app) advance(dt float64) {
	g := a.g
	turn := a.down("ArrowRight") - a.down("ArrowLeft")
	tilt := a.down("ArrowUp") - a.down("ArrowDown")
	if turn != 0 || tilt != 0 {
		a.mouse = false
	}
	if a.edge != 0 {
		turn += a.edge
	}
	if g.Phase != game.Choose {
		a.spin += (turn - a.spin) * math.Min(1, dt*10)
		a.yaw += a.spin * 2.9 * dt
		a.pitch = vec.Clamp(a.pitch+tilt*1.7*dt, -1.5, 1.5)
	}
	in := &a.in
	in.Ahead = a.down("KeyW") - a.down("KeyS")
	in.Side = a.down("KeyD") - a.down("KeyA")
	in.Hold = a.keys["Space"]
	in.Fire = a.button || a.keys["KeyF"] || a.keys["Enter"]
	in.Yaw, in.Pitch = a.yaw, a.pitch
	in.Kind = 0.012
	if !a.mouse {
		in.Kind = 0.1
	}
	if in.Ahead != 0 || in.Side != 0 {
		a.did["run"] = true
	}
	if in.Fire {
		a.did["shoot"] = true
	}
	for a.spare += dt; a.spare >= game.Tick; a.spare -= game.Tick {
		a.was = g.P.Pos
		if a.bot != nil {
			*in = a.bot.Play(g)
			a.yaw, a.pitch = in.Yaw, in.Pitch
		}
		g.Step(*in)
		in.Jump, in.Dash, in.Swap, in.Pick = false, false, 0, 0
		for _, e := range g.Take() {
			a.tell(e)
		}
	}
}

// tell shows and plays something that happened.
func (a *app) tell(e game.Event) {
	g := a.g
	a.scene.Tell(e)
	d := e.At.Sub(g.P.Pos)
	loud := 1 / (1 + d.Len()*0.07)
	side := math.Sin(vec.Turn(g.P.Yaw, vec.Yaw(d))) * math.Min(0.8, d.Flat().Len()*0.1)
	there := func(name string) { a.sound.play(name, loud, side) }
	here := func(name string) { a.sound.play(name, 1, 0) }
	switch e.Kind {
	case game.Shoot:
		a.sound.play("shoot"+strconv.Itoa(e.N), []float64{0.5, 0.9, 0.9, 0.6}[e.N], 0)
	case game.Dry:
		here("dry")
	case game.Bop:
		a.mark = 1
		a.sound.play("bop", 0.7, side)
	case game.Block:
		there("block")
	case game.Gone:
		there("gone")
		if n := g.Combo; n == 3 || n == 5 || n == 8 {
			a.banner(map[int]string{3: "Triple!", 5: "Purrfect!", 8: "Cat-astrophe!"}[n], "", 1.1)
		}
	case game.Puff:
		there("puff")
	case game.Boom:
		there("boom")
	case game.Ouch:
		here("ouch")
		a.hurt, a.from, a.fromAt = 1, 1, e.At
	case game.Jump:
		a.sound.play("jump", 0.8, side)
	case game.Hop:
		here("hop")
	case game.Land:
		if e.N > 7 {
			a.sound.play("land", math.Min(1, float64(e.N)/16), side)
			a.lean = math.Min(0.2, float64(e.N)*0.011)
		}
	case game.Pounce:
		here("pounce")
		a.zoom = 1
	case game.Bounce:
		here("bounce")
	case game.Fell:
		here("fell")
		a.dizzy, a.was, a.eye = 1, g.P.Pos, g.P.Pos.Y
	case game.Eat:
		here("eat")
	case game.Got:
		here("got")
		if e.N >= 0 {
			a.banner(e.Text+"!", [...]string{"", "Best up close", "It bounces, then it goes off. Aim at their feet, or your own", "Keep the dot on them"}[e.N], 2.6)
		}
	case game.Throw:
		there("throw")
	case game.Warn:
		there("warn" + strconv.Itoa(int(e.Foe)))
	case game.Roll:
		there("roll")
	case game.Arrive:
		there("arrive")
	case game.Wave:
		here("wave")
		if g.N == len(g.Arenas)-1 && g.LastWave() {
			a.banner("The Thief!", "When it runs into something, it needs a moment. So do not stand still", 3.4)
		} else {
			a.banner("Wave "+strconv.Itoa(e.N), "", 1.5)
		}
	case game.Clear:
		here("clear")
		a.banner("All clear!", "", 1.6)
	case game.Offer:
		here("offer")
		a.button = false
		a.offer()
	case game.Picked:
		here("picked")
		show("offer", false)
		a.last = 0
	case game.Enter:
		a.arrive()
		a.banner(e.Text, g.Arena.Line, 3.6)
	case game.Slam:
		there("slam")
	case game.Call:
		here("call")
	case game.Stun:
		there("stun")
	case game.Zap:
		there("zap")
	case game.Nap:
		here("nap")
		a.end("Time for a nap!", "You keep every upgrade you found. The arena starts over, and it costs a quarter of your points.", "Try again")
	case game.Win:
		here("win")
		a.end("You got it all back!", "Every toy, every treat, and the good laser pointer. The Thief says it is not upset about it. It is VERY upset about it.", "Play again")
		a.setStage(a.arenas[0])
		a.sound.sing("title")
	}
}

func (a *app) end(big, small, button string) {
	a.mode = over
	a.letGo()
	show("hud", false)
	g := a.g
	find("#over h2").Set("textContent", big)
	key := "best" + strconv.Itoa(a.mood)
	if g.Phase == game.Won {
		if float64(g.Score) > loadNumber(key, 0) {
			save(key, strconv.Itoa(g.Score))
			small += " That is your best score yet!"
		}
	}
	find("#over p").Set("textContent", small)
	fact := func(k, v string) string { return "<div><b>" + v + "</b>" + k + "</div>" }
	find("#over .facts").Set("innerHTML", fact("Points", strconv.Itoa(g.Score))+fact("Shooed out", strconv.Itoa(g.Shooed))+
		fact("Best combo", strconv.Itoa(g.Best))+fact("Naps", strconv.Itoa(g.Naps))+fact("Time", fmt.Sprintf("%d:%02d", int(g.Time)/60, int(g.Time)%60)))
	el("next").Set("textContent", button)
	class("over", "win", g.Phase == game.Won)
	show("over", true)
}

// drawHome shows the three of them on the tree stump.
func (a *app) drawHome() {
	a.world.Clear()
	won := a.g != nil
	p := art.NewPen(&a.world)
	for i, h := range game.Heroes {
		x, z, glee := float64(i-1)*1.3, 0.7, 0.0
		if i == a.hero {
			z = 1.5
			glee = 0.35
		}
		if won {
			glee = 0.9
		}
		art.Cat(p.At(x, 1, z).Yaw(math.Pi-x*0.16), h.ID, a.t+float64(i)*1.7, glee)
	}
	if won {
		if a.frame%70 == 0 {
			a.scene.Tell(game.Event{Kind: game.Win, At: game.V{Y: 2, Z: 0.5}})
		}
		quiet := *a.g
		quiet.Foes, quiet.Shots, quiet.Pickups, quiet.Arena = nil, nil, nil, a.stage
		a.scene.Draw(&a.world, &quiet, a.t)
	}
	wide := float64(a.screen.W) / float64(a.screen.H)
	aside := -1.55 * vec.Clamp(wide-0.9, 0, 0.9) / 0.9
	at := vec.Ident.At(aside+math.Sin(a.t*0.23)*0.18, 2.05+math.Sin(a.t*0.31)*0.06, 5.9).Yaw(0.0).Pitch(-0.09)
	a.screen.Draw(gl.View{At: at, Tall: 0.5, Time: a.t, World: &a.world})
}

func (a *app) drawGame(dt float64) {
	g := a.g
	p := &g.P
	k := a.spare / game.Tick
	pos := a.was.To(p.Pos, k)
	if d := pos.Y - a.eye; math.Abs(d) > 0.7 || !p.Ground { // smooth, when going up steps
		a.eye = pos.Y
	} else {
		a.eye += d * math.Min(1, dt*18)
	}
	a.lean = math.Max(0, a.lean-dt*0.9)
	a.zoom = math.Max(0, a.zoom-dt*4)
	bob := 0.0
	if p.Ground {
		bob = math.Sin(p.Walked*1.5) * 0.028 * math.Min(1, p.Vel.Flat().Len()/9)
	}
	q := a.scene.Shake * a.scene.Shake
	cam := vec.Ident.At(pos.X, a.eye+game.Eye+bob-a.lean, pos.Z).Yaw(a.yaw + q*0.03*math.Sin(a.t*71)).Pitch(a.pitch + q*0.03*math.Sin(a.t*57) + a.scene.Kick*0.006).
		Roll(-p.Vel.Dot(vec.Dir(a.yaw+math.Pi/2, 0))*0.0016 + q*0.03*math.Sin(a.t*63))
	a.world.Clear()
	a.paws.Clear()
	a.world.Lights = append(a.world.Lights, a.lamps...)
	a.scene.Draw(&a.world, g, a.t)
	a.scene.Beam(&a.world, g, cam)
	a.scene.Paws(&a.paws, g, cam, a.t)
	a.screen.Draw(gl.View{At: cam, Tall: a.tall(), Time: a.t, World: &a.world, Paws: &a.paws})
}
