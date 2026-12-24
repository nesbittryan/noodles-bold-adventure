//go:build js && wasm

// Command web is the game in the browser: keys, mouse, menus and the clock.
package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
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
	porch  *game.Arena
	scene  art.Scene
	world  art.Batch
	paws   art.Batch
	bot    *game.Bot

	mode       mode
	mood       int
	perks      game.Perks
	with       game.Loadout
	treats     int
	banked     int // how many of this run are already counted
	keys       map[string]bool
	in         game.Input
	yaw, pitch float64
	spin       float64
	mouse      bool // the mouse is being used to look, and not the arrows
	locked     bool
	refused    int
	button     bool
	right      bool    // the other mouse button
	tap, tap2  bool    // either was pressed since the last step, however briefly
	tab        string  // of the wiki
	start      int     // the map to start at
	reached    int     // the furthest one so far
	began      float64 // where the clock was at the start of this run
	edge       float64 // where the mouse is, when the browser will not let go of it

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
	rang, hissed   float64
	full           [game.Guns]float64 // how much longer to show that a weapon has everything again
	jet            bool               // its fuel is on the screen
	meter          bool               // the wild meter is on the screen
	sure           bool               // the button to reset everything was clicked once
	seen           map[string]bool    // what was picked in any run, see game.Unlock
	altFor         [game.Guns]float64 // how long the tip for the right mouse button was there
	stuffed        int                // how many handfuls went into the weapon that is reloading
	cheated        bool               // this run does not count as a best
	wheeled        float64
}

func main() {
	a := &app{canvas: el("game"), keys: map[string]bool{}, did: map[string]bool{}, sharp: 1, porch: game.Porch()}
	var err error
	if a.screen, err = gl.Open(a.canvas); err != nil {
		el("load").Set("textContent", "Sorry, "+err.Error()+".")
		select {}
	}
	a.debug = window.Get("location").Get("hash").String() == "#debug"
	a.sound = newSpeaker()
	a.mood = int(vec.Clamp(loadNumber("mood", 1), 0, 2))
	a.remember()
	a.recall()
	a.reached = int(loadNumber("map", 1))
	a.start = int(loadNumber("start", 1))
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
	for i, m := range game.Moods {
		list += fmt.Sprintf(`<button data-n="%d">%s<small>%s</small></button>`, i, m.Name, []string{"Take it easy", "As it should be", "Double points"}[i])
	}
	el("moods").Set("innerHTML", list)
	on(el("moods"), "click", func(e js.Value) {
		if b := e.Get("target").Call("closest", "button"); b.Truthy() {
			a.mood, _ = strconv.Atoi(b.Get("dataset").Get("n").String())
			save("mood", strconv.Itoa(a.mood))
			a.press()
			a.sound.play("pick", 1, 0)
		}
	})
	on(el("starts"), "click", func(e js.Value) {
		if b := e.Get("target").Call("closest", "button"); b.Truthy() {
			a.start, _ = strconv.Atoi(b.Get("dataset").Get("n").String())
			save("start", strconv.Itoa(a.start))
			a.press()
			a.sound.play("pick", 1, 0)
		}
	})
	click("play", a.play)
	click("settings", func() { a.sheet("Settings", false) })
	click("resume", a.resume)
	click("again", a.play)
	click("quit", a.home)
	click("home", a.home)
	click("next", a.play)
	click("open", a.basket)
	click("spend", a.basket)
	a.tab = game.Weapons
	click("unlocks", a.wiki)
	on(el("tabs"), "click", func(e js.Value) {
		if b := e.Get("target").Call("closest", "button"); b.Truthy() {
			a.tab = b.Get("dataset").Get("v").String()
			a.wiki()
			a.sound.play("pick", 1, 0)
		}
	})
	click("shutunlocks", func() { show("known", false); a.press() })
	click("shut", func() { show("basket", false); a.press() })
	on(el("perks"), "click", func(e js.Value) {
		if b := e.Get("target").Call("closest", "button"); b.Truthy() {
			i, _ := strconv.Atoi(b.Get("dataset").Get("n").String())
			a.spend(i)
		}
	})
	on(window, "pagehide", func(js.Value) { a.bank() })
	on(el("cards"), "click", func(e js.Value) {
		if b := e.Get("target").Call("closest", "button"); b.Truthy() {
			a.in.Pick, _ = strconv.Atoi(b.Get("dataset").Get("n").String())
		}
	})
	a.cheatMenu()
	a.loadoutMenu()
	a.press()
}

// press shows which buttons are chosen.
func (a *app) press() {
	list := el("moods").Get("children")
	for i := range list.Length() {
		list.Index(i).Call("setAttribute", "aria-pressed", i == a.mood)
	}
	a.showStarts()
	a.with = a.with.Fit(a.perks)
	a.showSlots()
	n := strconv.Itoa(a.treats)
	html("open", "Cat basket "+treat+n)
	html("spend", "Cat basket "+treat+n)
	html("unlocks", "Wiki "+strconv.Itoa(a.percent())+"%")
	a.showBest()
}

// showBest has the high scores for every difficulty, with the chosen one lit up.
func (a *app) showBest() {
	list := ""
	for i, m := range game.Moods {
		n, on := strconv.Itoa(i), ""
		if i == a.mood {
			on = ` class="on"`
		}
		long, points := "-:--", "No runs yet"
		if x := loadNumber("long"+n, 0); x > 0 {
			long, points = clock(x), thousands(int(loadNumber("run"+n, 0)))+" points"
		}
		list += fmt.Sprintf("<li%s><span>%s</span><b>%s</b>%s</li>", on, m.Name, long, points)
	}
	far := ""
	if a.reached > 1 {
		far = fmt.Sprintf("<span>Furthest: <b>map %d</b></span>", a.reached)
	}
	html("best", "<header><h2>High scores</h2>"+far+"</header><ol>"+list+"</ol>")
}

// thousands writes a big number with commas in it.
func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func (a *app) sheet(name string, inGame bool) {
	el("pausename").Set("textContent", name)
	el("resume").Set("textContent", map[bool]string{true: "Carry on", false: "Done"}[inGame])
	show("again", inGame)
	show("cheat2", inGame)
	show("quit", inGame)
	show("pause", true)
	el("resume").Call("focus")
}

// clock writes seconds the way people do.
func clock(s float64) string { return fmt.Sprintf("%d:%02d", int(s)/60, int(s)%60) }

// home goes back to the first screen.
func (a *app) home() {
	a.mode = title
	a.letGo()
	a.bank()
	a.g = nil
	a.setStage(a.porch)
	a.scene = art.Scene{}
	for _, id := range []string{"hud", "pause", "cheats", "basket", "known", "loadout", "over", "offer", "boss"} {
		show(id, false)
	}
	a.boss = false
	show("title", true)
	a.press()
	a.sound.hush = false
	a.sound.levels()
	a.sound.sing("title")
}

func (a *app) setStage(to *game.Arena) {
	if a.stage == to {
		return
	}
	a.stage = to
	var b art.Batch
	art.Stage(&b, to)
	a.screen.Stage(&b, art.LookOf(to), to.Half)
	a.lamps = b.Lights
}

func (a *app) play() {
	if a.start <= 1 {
		a.begin(nil, false)
		return
	}
	skip := game.StartAt(a.start)
	a.begin(&skip, false)
}

// showStarts has a button for every map that a run can start at, which is where a world begins, and one for what comes next.
func (a *app) showStarts() {
	all := game.Starts(a.reached)
	if !slices.Contains(all, a.start) {
		a.start = 1
	}
	list := ""
	for _, n := range all {
		small := ""
		if n > 1 {
			small = fmt.Sprintf("<small>Level %d</small>", game.LevelAt(game.After(n-1)))
		}
		list += fmt.Sprintf(`<button data-n="%d" aria-pressed="%t">Map %d%s</button>`, n, a.start == n, n, small)
	}
	if len(all) < 4 { // after that there is no room for it
		list += fmt.Sprintf(`<button disabled>Beat the boss of map %d for more</button>`, all[len(all)-1]+game.WorldLong-1)
	}
	html("starts", list)
}

// reach remembers the furthest map.
func (a *app) reach() {
	if n := a.g.N + 1; n > a.reached && !a.cheated {
		a.reached = n
		save("map", strconv.Itoa(n))
	}
}

// begin starts a run, from somewhere in the middle if skip says so.
func (a *app) begin(skip *game.Skip, cheated bool) {
	a.sound.wake()
	a.bank()
	a.with = a.with.Fit(a.perks) // there may be something new since the last run
	a.g, a.banked = game.New(a.mood, uint64(window.Get("Date").Call("now").Float()), a.perks, a.with), 0
	for _, id := range a.g.Known() {
		a.learn(id)
	}
	if a.cheated = cheated; skip != nil {
		a.g.Skip(*skip)
	}
	a.began = a.g.Time
	a.points = 0
	a.did, a.altFor = map[string]bool{}, [game.Guns]float64{}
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
	a.full = [game.Guns]float64{}
	a.sound.sing(a.g.Arena.Look)
}

func (a *app) resume() {
	show("pause", false)
	show("cheats", false)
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
	a.g.P.Heat = 0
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
	a.button, a.right, a.tap, a.tap2 = false, false, false, false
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
			if code == "Escape" && !el("cheats").Get("hidden").Bool() {
				show("cheats", false)
				a.press()
				return
			}
			if (code == "Escape" || code == "KeyP") && a.mode == paused && !e.Get("repeat").Bool() {
				a.resume()
			}
			if (code == "Escape") && a.mode == title {
				show("pause", false)
				show("basket", false)
				show("known", false)
				show("loadout", false)
				a.press()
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
		case "Digit1", "Digit2":
			a.in.Swap = int(code[5] - '0')
		case "KeyQ":
			a.in.Zoom = true
		case "KeyR":
			a.in.Feral = true
		case "Escape", "KeyP":
			a.pause()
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
			if a.g.Clock > game.PickAfter {
				a.in.Pick = a.chosen + 1
			}
			return
		}
		if e.Get("button").Int() == 2 {
			a.right, a.tap2 = true, true
			return
		}
		a.button, a.tap = true, true
	})
	on(window, "mouseup", func(e js.Value) {
		if e.Get("button").Int() == 2 {
			a.right = false
		} else {
			a.button = false
		}
	})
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
				a.point("cards")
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
			a.in.Swap = 3 - a.g.P.Slot(a.g.P.Gun) // there are only two
		}
		return nil
	}), opt)
	on(a.canvas, "webglcontextlost", func(e js.Value) {
		el("load").Set("innerHTML", "The browser took the graphics away.<br>Reload the page to carry on.")
		show("load", true)
		a.pause()
	})
}

func (a *app) choosing(code string) {
	n := len(a.g.Offer)
	switch code {
	case "Digit1", "Digit2", "Digit3", "Digit4":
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
	a.point("cards")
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
	if a.g == nil {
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
	in.Fire = a.button || a.tap || a.keys["KeyF"] || a.keys["Enter"]
	in.Alt = a.right || a.tap2 || a.keys["KeyG"]
	in.Yaw, in.Pitch = a.yaw, a.pitch
	in.Kind = 0.012
	if g.P.Jet && a.t-a.hissed > 0.1 {
		a.hissed = a.t
		a.sound.play("jet", 0.6, 0)
	}
	if g.P.Power != game.Tame { // everything looks faster
		a.zoom = math.Max(a.zoom, 1.4)
	}
	if !a.mouse {
		in.Kind = 0.1
	}
	if in.Ahead != 0 || in.Side != 0 {
		a.did["run"] = true
	}
	if in.Fire {
		a.did["shoot"] = true
	}
	if n := art.Handfuls(g); n != a.stuffed {
		if a.stuffed = n; n > 0 {
			a.sound.play("stuff", 0.6, 0)
		}
	}
	if in.Alt && g.HasAlt() {
		a.did["alt"+strconv.Itoa(int(g.P.Gun))] = true
	}
	for a.spare += dt; a.spare >= game.Tick; a.spare -= game.Tick {
		a.was = g.P.Pos
		if a.bot != nil {
			*in = a.bot.Play(g)
			a.yaw, a.pitch = in.Yaw, in.Pitch
		}
		g.Step(*in)
		in.Jump, in.Dash, in.Swap, in.Pick = false, false, 0, 0
		in.Zoom, in.Feral = false, false
		a.tap, a.tap2 = false, false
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
		if e.Alt && e.N == int(game.Tennis) {
			here("shoot1")
			break
		}
		if e.Alt && e.N == int(game.Rifle) {
			here("burn")
			break
		}
		a.sound.play("shoot"+strconv.Itoa(e.N), []float64{0.5, 0.9, 1, 0.45, 0.45, 0.6}[e.N], 0)
	case game.Warm:
		a.sound.play("warm", 0.7, 0)
	case game.Hot:
		here("hot")
	case game.Dry:
		here("dry")
	case game.Bop:
		a.mark = 1
		a.sound.play("bop", 0.7, side)
	case game.Block:
		there("block")
	case game.Gone:
		there("gone")
		if e.N > 0 { // by the cat, and not because the place is empty now
			a.learn(game.FoeID(e.Foe))
		}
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
		if a.t-a.rang > 0.05 { // they often come all at once
			a.rang = a.t
			a.sound.play("coin", 0.55, 0)
		}
	case game.Throw:
		there("throw")
	case game.Warn:
		there("warn" + strconv.Itoa(int(min(e.Foe, game.Thief))))
	case game.Roll:
		there("roll")
	case game.Arrive:
		there("arrive")
		if name := game.FoeName(e.Foe); !a.did[name] {
			a.did[name] = !e.Foe.Boss()
			if e.Foe > game.Sock {
				a.banner(name+"!", game.TipFor(e.Foe), 2.6)
			} else if e.Foe != game.Squirrel {
				a.banner(name+"!", [...]string{game.Pigeon: "It hangs still before it swoops. Pounce aside", game.Hedgehog: "It curls up before it rolls. Get out of the way",
					game.Vacuum: "It never stops, and it pulls you in. Keep away", game.Thief: "When it runs into something, it needs a moment. So do not stand still",
					game.Sprinkler: "Jump over the water, and hit him when he has just come up", game.Queen: "Pounce aside when she dives. Her beak gets stuck",
					game.Mothership: "Run from the pull, or feed it some yarn", game.Owl: "Look for his eyes in the dark. A burning chopstick dazzles him",
					game.Toaster: "Keep off the burning toast. After a slam its lever is stuck", game.SockMonster: "Get out of the way when it rolls. It loses socks, and those hop",
					game.Collar: "Shots from the front bounce off. Get behind it", game.Octopus: "Get out of the shadow before the arm comes down",
					game.Nutcracker: "Run when it marches. After that its jaw is stuck", game.Sock: "It is what the monster is made of. One hit will do"}[e.Foe], 3)
			}
		}
	case game.Open:
		here("clear")
		a.banner("The cat flap is open!", "Go through for a new place and an upgrade, or stay a little longer", 3.4)
	case game.Beaten:
		here("win")
		a.bank()
		a.banner(game.FoeName(e.Foe)+" runs off!", "It drops golden treats, and one of the toys it took", 3.4)
	case game.Unwrap:
		p := game.PerkList[e.N]
		a.perks[e.N] = max(a.perks[e.N], g.Perks[e.N])
		save("perk"+strconv.Itoa(game.Kept(e.N)), strconv.Itoa(a.perks[e.N]))
		a.banner(p.Name+"!", "Yours to keep. "+unwrapped(e.N), 3.4)
	case game.Again:
		here("got")
		a.banner("Spare life!", "", 2)
	case game.Offer:
		here("offer")
		a.button, a.right, a.tap, a.tap2, a.bannerFor = false, false, false, false, 0
		a.offer(e.N)
	case game.Picked:
		here("picked")
		a.learn(e.Text)
		show("offer", false)
		a.last = 0
		a.welcome()
	case game.Enter:
		a.reach()
		a.arrive()
		a.bank()
		a.welcome()
	case game.Stamp:
		here("stamp")
		a.lean = 0.14
	case game.Slam:
		there("slam")
	case game.Crash:
		a.sound.play("slam", 0.45*loud, side)
	case game.Pop:
		a.sound.play("boom", 0.6*loud, side)
	case game.Leader:
		here("call")
		a.banner("A big one!", "It has a crown, and golden treats", 2.4)
	case game.Call:
		here("call")
	case game.Stun:
		there("stun")
	case game.Limb:
		there("limb")
	case game.Squeak:
		there("squeak")
	case game.Zap:
		there("zap")
	case game.Ready:
		here("ready")
	case game.Wilder:
		here("wild" + strconv.Itoa(e.N))
		a.did["wild"] = true
		if game.Power(e.N) == game.Feral {
			a.banner("Feral!", "Nothing can hurt you. Swipe!", 1.6)
		} else {
			a.banner("Zoomies!", "Triple damage. Run them over!", 1.6)
		}
	case game.Calm:
		here("calm")
	case game.Swipe:
		a.sound.play("swipe", 0.8, float64(e.N)-0.5)
	case game.Whiff:
		here("whiff")
	case game.Blast:
		here("blast")
	case game.Mew:
		a.sound.play("mew", 0.35, side)
	case game.Reload:
		a.sound.play("reload", 0.8, 0)
	case game.Reloaded:
		a.sound.play("loaded", 0.8, 0)
	case game.Freeze:
		there("freeze")
	case game.Wave:
		here("splash")
	case game.Burst:
		there("splint")
	case game.Rebound:
		there("block")
	case game.Filled:
		a.full[e.N] = 1.6
		a.sound.play("full", 0.6, 0)
	case game.Splinters:
		there("splint")
	case game.Nap:
		here("nap")
		a.end()
	}
}

// unwrapped says when a new toy can be used.
func unwrapped(perk int) string {
	switch perk {
	case game.PerkZoom:
		return "Shoo them out to fill the meter, then press Q"
	case game.PerkFeral:
		return "Shoo them out to fill the meter, then press R"
	case game.PerkCatnip, game.PerkKitten, game.PerkBlast:
		return "It works from now on"
	}
	for w := range game.Guns {
		if w != game.Hairball && w.Key() == perk {
			return "Take it along in your loadout, from the next run on"
		}
	}
	return "You can pick this path from now on"
}

// bossName is for in the middle of a sentence.
func bossName(k game.FoeKind) string { return strings.Replace(game.FoeName(k), "The ", "the ", 1) }

// welcome says where this is, just after arriving.
func (a *app) welcome() {
	if a.g.Here > 0.5 {
		return
	}
	line := map[string]string{"garden": "They are after the treats. Shoo them out!", "roofs": "Mind the gaps. Falling costs a heart",
		"moon": "Everything falls slowly up here. Aim where they will be", "oak": "They all live here, and they do not like visitors",
		"kitchen": "Stay off the rings when they glow, and do not fall into the sink", "laundry": "Bubbles carry you up, socks are soft, and dryers blow",
		"vet": "Every door opens by itself. You never know who is behind it", "aquarium": "Everything floats down here. Jump as high as you like",
		"christmas": "Climb the tree for a snack, and keep off the tracks"}[a.g.Arena.Look]
	name, n := a.g.Arena.Name, a.g.N
	switch {
	case a.g.Boss && a.g.Who == game.Thief:
		line = "The Thief is here. Shoo it out to open the flap"
	case a.g.Boss:
		line = "The last map of this world. Shoo out " + bossName(a.g.Who) + " to open the flap"
	case game.Stage(n) == 0:
		name = fmt.Sprintf("World %d: %s", game.World(n)+1, game.WorldName[a.g.Arena.Look])
	default:
		line = fmt.Sprintf("Map %d of %d in this world. %s waits in the last one", game.Stage(n)+1, game.WorldLong, game.FoeName(game.BossOf(a.g.Arena.Look)))
	}
	a.banner(name, line, 3.6)
}

// end shows how it went.
func (a *app) end() {
	a.mode = over
	a.letGo()
	show("hud", false)
	g, n := a.g, strconv.Itoa(a.mood)
	small := "Everything starts over, but the golden treats are yours to keep. Spend them in the cat basket."
	if a.cheated {
		small = "Cheats were on, so this does not count as your best. The golden treats are yours to keep."
	} else if g.Time-a.began > loadNumber("long"+n, 0) {
		save("long"+n, num(g.Time-a.began))
		small = "That is the longest you have ever lasted! " + small
	}
	if !a.cheated && float64(g.Score) > loadNumber("run"+n, 0) {
		save("run"+n, strconv.Itoa(g.Score))
	}
	a.bank()
	find("#over h2").Set("textContent", "Time for a nap!")
	find("#over p").Set("textContent", small)
	fact := func(k, v string) string { return "<div><b>" + v + "</b>" + k + "</div>" }
	find("#over .facts").Set("innerHTML", fact("Survived", clock(g.Time-a.began))+fact("Golden treats", "+"+strconv.Itoa(int(g.Treats)))+fact("Points", strconv.Itoa(g.Score))+
		fact("Shooed out", strconv.Itoa(g.Shooed))+fact("Map", strconv.Itoa(g.N+1))+fact("Best combo", strconv.Itoa(g.Best)))
	a.press()
	show("over", true)
}

// drawHome shows Noodle on the tree stump.
func (a *app) drawHome() {
	a.world.Clear()
	art.Cat(art.NewPen(&a.world).At(0.25, 1, 1.35).Yaw(math.Pi+0.3+math.Sin(a.t*0.4)*0.06).Size(1.42), a.t, 0)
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
	a.scene.Beam(&a.world, g, cam, a.t)
	a.scene.Paws(&a.paws, g, cam, a.t)
	a.screen.Draw(gl.View{At: cam, Tall: a.tall(), Time: a.t, Dark: g.Dark, World: &a.world, Paws: &a.paws})
}
