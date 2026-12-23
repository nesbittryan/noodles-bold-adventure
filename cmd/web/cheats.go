//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

const (
	giveCoins  = 25
	giveTreats = 50
)

// cheats is the menu for getting things for nothing, and for starting in the middle of a run.
func (a *app) cheats() {
	show("givecoins", a.g != nil)
	html("treatcount", treat+strconv.Itoa(a.treats))
	a.purseCount()
	show("cheats", true)
}

func (a *app) purseCount() {
	if a.g != nil {
		html("purse", purse(a.g.P.Purse))
	}
	show("purse", a.g != nil)
}

func value(id string) int {
	x, _ := strconv.Atoi(el(id).Get("value").String())
	return x
}

func (a *app) cheatMenu() {
	click("cheat", a.cheats)
	click("cheat2", a.cheats)
	click("uncheat", func() { show("cheats", false); a.press() })
	click("givecoins", func() {
		a.g.Give(giveCoins)
		a.cheated = true
		a.purseCount()
		a.sound.play("buy", 1, 0)
	})
	click("givetreats", func() {
		a.treats += giveTreats
		save("treats", strconv.Itoa(a.treats))
		html("treatcount", treat+strconv.Itoa(a.treats))
		a.sound.play("buy", 1, 0)
	})
	tell := func(id, text string) { find("#"+id+" + output").Set("textContent", text) }
	fresh := func() {
		n, boss := value("skipmap"), ""
		if game.Hides(n - 1) {
			boss = ", Thief"
		}
		tell("skipmap", strconv.Itoa(n)+boss)
		tell("skiptime", clock(float64(value("skiptime"))))
		tell("skipcoins", strconv.Itoa(value("skipcoins"))+" of each")
	}
	on(el("skipmap"), "input", func(js.Value) { // the time goes with it, and can still be changed
		el("skiptime").Set("value", game.After(value("skipmap")-1))
		fresh()
	})
	on(el("skiptime"), "input", func(js.Value) { fresh() })
	on(el("skipcoins"), "input", func(js.Value) { fresh() })
	for _, id := range []string{"skiplook", "skipups"} {
		list := el(id)
		on(list, "click", func(e js.Value) {
			b := e.Get("target").Call("closest", "button")
			if !b.Truthy() {
				return
			}
			all := list.Get("children")
			for i := range all.Length() {
				all.Index(i).Call("setAttribute", "aria-pressed", all.Index(i).Equal(b))
			}
			a.sound.play("pick", 1, 0)
		})
	}
	chosen := func(id string) string {
		return find("#" + id + " [aria-pressed=true]").Get("dataset").Get("v").String()
	}
	click("skip", func() {
		a.begin(&game.Skip{N: value("skipmap") - 1, Time: float64(value("skiptime")), Look: chosen("skiplook"), Coins: value("skipcoins"), Ups: chosen("skipups") == "yes"})
	})
	fresh()
}
