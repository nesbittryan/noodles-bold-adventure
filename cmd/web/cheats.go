//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"

	"github.com/nesbittryan/noodles-bold-adventure/internal/game"
)

const (
	forgetText = "Lock everything"
	unlockText = "Unlock everything"
)

const giveTreats = 1000

// cheats is the menu for getting things for nothing, and for starting in the middle of a run.
func (a *app) cheats() {
	show("givelevel", a.g != nil)
	html("treatcount", treat+strconv.Itoa(a.treats))
	a.levelCount()
	a.sure = false
	html("forget", forgetText)
	html("unlockall", unlockText)
	show("cheats", true)
}

func (a *app) levelCount() {
	if a.g != nil {
		html("levelcount", "Level "+strconv.Itoa(a.g.Level))
	}
	show("levelcount", a.g != nil)
}

func value(id string) int {
	x, _ := strconv.Atoi(el(id).Get("value").String())
	return x
}

func (a *app) cheatMenu() {
	click("cheat", a.cheats)
	click("cheat2", a.cheats)
	click("uncheat", func() { show("cheats", false); a.press() })
	click("givelevel", func() {
		a.g.Give(1)
		a.cheated = true
		a.levelCount()
		a.sound.play("buy", 1, 0)
	})
	click("givetreats", func() {
		a.treats += giveTreats
		save("treats", strconv.Itoa(a.treats))
		html("treatcount", treat+strconv.Itoa(a.treats))
		a.sound.play("buy", 1, 0)
	})
	click("forget", func() { // it cannot be taken back, so it asks once
		if a.sure = !a.sure; a.sure {
			html("forget", "Really? Click again")
			return
		}
		a.lockAll()
		html("unlockall", unlockText)
		html("forget", "All locked")
		a.levelCount()
		a.sound.play("calm", 1, 0)
	})
	click("unlockall", func() {
		a.unlockAll()
		a.sure = false
		html("forget", forgetText)
		html("unlockall", "All unlocked")
		a.sound.play("buy", 1, 0)
	})
	tell := func(id, text string) { find("#"+id+" + output").Set("textContent", text) }
	fresh := func() {
		n, boss := value("skipmap"), ""
		if game.Hides(n - 1) {
			boss = ", boss"
		}
		if game.Raided(n - 1) {
			boss = ", the Thief"
		}
		tell("skipmap", strconv.Itoa(n)+boss)
		tell("skiptime", clock(float64(value("skiptime"))))
		tell("skippicks", strconv.Itoa(value("skippicks")))
	}
	on(el("skipmap"), "input", func(js.Value) { // the time goes with it, and can still be changed
		el("skiptime").Set("value", game.After(value("skipmap")-1))
		fresh()
	})
	on(el("skiptime"), "input", func(js.Value) { fresh() })
	on(el("skippicks"), "input", func(js.Value) { fresh() })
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
		a.begin(&game.Skip{N: value("skipmap") - 1, Time: float64(value("skiptime")), Look: chosen("skiplook"), Picks: value("skippicks"), Ups: chosen("skipups") == "yes"}, true)
	})
	fresh()
}
