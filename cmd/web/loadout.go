//go:build js && wasm

package main

import (
	"fmt"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

// drawing is the picture of a weapon.
func drawing(w game.Gun) string {
	return `<svg viewBox="0 0 100 50" stroke="#1b1a2e" stroke-width="4" stroke-linejoin="round" aria-hidden="true">` + weapons[w] + `</svg>`
}

// recall reads what was taken along the last time. They are saved under the numbers that the wiki uses, which stay the same.
func (a *app) recall() {
	for i, s := range strings.Fields(load("loadout")) {
		n, err := strconv.Atoi(s)
		w, ok := game.Remembered(n)
		if err != nil || !ok {
			w = -1
		}
		if i < 2 {
			a.with.Paws[i] = w
		} else {
			a.with.Shoulder = w
		}
	}
	a.with = a.with.Fit(a.perks)
}

// take changes what comes along.
func (a *app) take(l game.Loadout) {
	a.with = l.Fit(a.perks)
	save("loadout", fmt.Sprint(a.with.Paws[0].Number(), a.with.Paws[1].Number(), a.with.Shoulder.Number()))
	a.showSlots()
}

// showSlots has what comes along on the first screen.
func (a *app) showSlots() {
	slot := func(tag string, w game.Gun, empty bool) string {
		if empty {
			return fmt.Sprintf(`<button class="none"><small>%s</small><b>Empty</b></button>`, tag)
		}
		return fmt.Sprintf(`<button><small>%s</small>%s<b>%s</b></button>`, tag, drawing(w), game.Arms[w].Name)
	}
	l := a.with
	html("slots", slot("Paws, 1", l.Paws[0], false)+slot("Paws, 2", l.Paws[1], l.Paws[0] == l.Paws[1])+slot("Shoulder", l.Shoulder, l.Shoulder < game.Held))
}

// loadout is the page to choose it.
func (a *app) loadout() {
	var b strings.Builder
	card := func(w game.Gun) {
		state, tag, foot := "", "", "Take it along"
		slot := 0
		for i, o := range a.with.Paws {
			if slot == 0 && o == w {
				slot = i + 1
			}
		}
		switch {
		case !a.perks.Open(w):
			state, foot = "shut", "Unlock for "+treat+strconv.Itoa(a.perks.Price(w.Key()))
			if a.perks.Price(w.Key()) > a.treats {
				state = "shut poor"
			}
		case a.with.Has(w):
			state, foot = "on", "Comes along"
			if w < game.Held {
				tag = "<kbd>" + strconv.Itoa(slot) + "</kbd>"
			}
		}
		about := game.Ranks[w][0].About
		if w == game.Hairball {
			about = "Good for anything, and they never run out"
		}
		paths := ""
		for i, p := range game.Paths[w] {
			lock := ""
			if !a.perks.OpenPath(w, i+1) {
				lock = ` class="no"`
			}
			paths += fmt.Sprintf(`<li%s><strong>%s</strong> %s</li>`, lock, p.Name, p.About)
		}
		fmt.Fprintf(&b, `<button data-n="%d" class="%s" aria-pressed="%t">%s%s<b>%s</b><span>%s</span><ul>%s</ul><em>%s</em></button>`, w, state, state == "on", tag, drawing(w), game.Arms[w].Name, about, paths, foot)
	}
	b.WriteString("<h3>In your paws: pick two</h3>")
	for w := game.Hairball; w < game.Held; w++ {
		card(w)
	}
	b.WriteString("<h3>On your shoulder: pick one</h3>")
	for w := game.Held; w < game.Guns; w++ {
		card(w)
	}
	html("arms", b.String())
	html("purse", treat+strconv.Itoa(a.treats))
	show("loadout", true)
}

func (a *app) loadoutMenu() {
	on(el("slots"), "click", func(e js.Value) {
		if e.Get("target").Call("closest", "button").Truthy() {
			a.loadout()
		}
	})
	click("change", a.loadout)
	click("shutloadout", func() { show("loadout", false); a.press() })
	on(el("arms"), "click", func(e js.Value) {
		t := e.Get("target").Call("closest", "button")
		if !t.Truthy() {
			return
		}
		n, _ := strconv.Atoi(t.Get("dataset").Get("n").String())
		w := game.Gun(n)
		if !a.perks.Open(w) { // it can be bought right here
			if !a.buy(w.Key()) {
				return
			}
		} else {
			a.sound.play("pick", 1, 0)
		}
		a.take(a.with.Put(w))
		a.loadout()
	})
}
