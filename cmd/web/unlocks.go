//go:build js && wasm

package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

// learn remembers that something was picked, so that the page with all unlocks shows it from now on.
func (a *app) learn(id string) {
	if id == "" || a.seen[id] {
		return
	}
	a.seen[id] = true
	save("seen", strings.Join(slices.Sorted(maps.Keys(a.seen)), " "))
}

// known counts what is no longer a secret, and how much there is.
func (a *app) known() (n, all int) {
	for _, s := range game.Shelves() {
		for _, u := range s.All {
			if all++; u.Known(a.seen, a.perks) {
				n++
			}
		}
	}
	return
}

func (a *app) percent() int {
	n, all := a.known()
	return n * 100 / all
}

// unlocks is the page that shows everything there is, as far as it was found.
func (a *app) unlocks() {
	var b strings.Builder
	for _, s := range game.Shelves() {
		picture := ""
		if s.Gun < game.Guns {
			picture = `<svg viewBox="0 0 100 50" stroke="#1b1a2e" stroke-width="4" stroke-linejoin="round" aria-hidden="true">` + weapons[s.Gun] + `</svg>`
		}
		fmt.Fprintf(&b, `<section class="shelf" style="--rows:%d"><h3>%s%s</h3>`, (len(s.All)+4)/5, picture, s.Name)
		for _, u := range s.All {
			if u.Known(a.seen, a.perks) {
				fmt.Fprintf(&b, "<div><b>%s</b>%s</div>", u.Name, u.About)
			} else {
				b.WriteString(`<div class="secret" aria-label="Still locked"><b>???</b></div>`)
			}
		}
		b.WriteString("</section>")
	}
	html("shelves", b.String())
	n, all := a.known()
	html("knowntext", fmt.Sprintf("<b>%d%%</b> unlocked, %d of %d. Pick upgrades in a run, or buy them in the cat basket, to find out what they do.", a.percent(), n, all))
	set("#knownbar b", "transform", "scaleX("+strconv.FormatFloat(float64(n)/float64(all), 'f', 3, 64)+")")
	show("known", true)
	el("known").Set("scrollTop", 0)
}
