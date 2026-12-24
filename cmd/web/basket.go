//go:build js && wasm

package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

const treat = `<svg class="treat" viewBox="0 0 32 32" stroke="#1b1a2e" stroke-width="2.500" stroke-linejoin="round" aria-hidden="true"><path d="M3 9l7 5 8-7h5l7 9-7 9h-5l-8-7-7 5 3-7z" fill="#ffd84a"/><path d="M23 13v3"/></svg>`

// remember reads what was kept from earlier runs. The browser keeps it, for this address only.
func (a *app) remember() {
	a.treats = int(loadNumber("treats", 0))
	if loadNumber("perk11", 0) > 0 { // the vacuum cannon is gone, so what it cost comes back
		a.treats += 50
		save("treats", strconv.Itoa(a.treats))
		save("perk11", "0")
	}
	a.seen = map[string]bool{}
	for _, id := range strings.Fields(load("seen")) {
		a.seen[id] = true
	}
	for i := range a.perks {
		a.perks[i] = min(max(0, int(loadNumber("perk"+strconv.Itoa(game.Kept(i)), 0))), len(game.PerkList[i].Price))
	}
}

// bank keeps the golden treats of this run. It is called often, so that closing the page loses nothing.
func (a *app) bank() {
	if a.g == nil {
		return
	}
	if n := int(a.g.Treats) - a.banked; n > 0 {
		a.banked += n
		a.treats += n
		save("treats", strconv.Itoa(a.treats))
	}
}

// basket is where golden treats become perks.
func (a *app) basket() {
	var b strings.Builder
	for _, group := range game.Groups {
		b.WriteString("<h3>" + group.Name + "</h3>")
		for _, i := range group.All {
			p := game.PerkList[i]
			pips := ""
			for k := range p.Price {
				pips += map[bool]string{true: "<i class=on></i>", false: "<i></i>"}[k < a.perks[i]]
			}
			state, price := "done", "All yours"
			if n := a.perks.Price(i); n > 0 {
				state, price = "yes", treat+strconv.Itoa(n)
				if n > a.treats {
					state = "no"
				}
			}
			fmt.Fprintf(&b, `<button data-n="%d" class="%s"><b>%s</b><span>%s</span><div class="pips">%s</div><em>%s</em></button>`, i, state, p.Name, p.About, pips, price)
		}
	}
	html("perks", b.String())
	html("saved", treat+strconv.Itoa(a.treats))
	show("basket", true)
}

func (a *app) spend(i int) {
	if a.buy(i) {
		a.basket()
		a.press()
	}
}

// buy takes the next step of a perk, if there are enough golden treats for it.
func (a *app) buy(i int) bool {
	n := a.perks.Price(i)
	if n == 0 || n > a.treats {
		a.sound.play("dry", 1, 0)
		return false
	}
	a.treats -= n
	a.perks[i]++
	save("treats", strconv.Itoa(a.treats))
	save("perk"+strconv.Itoa(game.Kept(i)), strconv.Itoa(a.perks[i]))
	a.sound.play("buy", 1, 0)
	return true
}

// lockAll takes back every perk, and makes the wiki a secret again. The golden treats that are left stay.
func (a *app) lockAll() {
	a.seen = map[string]bool{}
	save("seen", "")
	a.setPerks(game.Perks{})
	a.setReached(1)
	if a.g != nil {
		a.g.Forget()
		a.cheated = true
		show("offer", false)
	}
}

// unlockAll buys every perk for nothing, and shows everything there is.
func (a *app) unlockAll() {
	for _, s := range game.Shelves() {
		for _, u := range s.All {
			a.learn(u.ID)
		}
	}
	a.setPerks(game.AllPerks())
	a.setReached(max(a.reached, 30))
	if a.g != nil {
		a.g.Perks = a.perks
		a.cheated = true
	}
}

func (a *app) setReached(n int) {
	a.reached = n
	save("map", strconv.Itoa(n))
}

func (a *app) setPerks(to game.Perks) {
	a.perks = to
	for i, n := range to {
		save("perk"+strconv.Itoa(game.Kept(i)), strconv.Itoa(n))
	}
}
