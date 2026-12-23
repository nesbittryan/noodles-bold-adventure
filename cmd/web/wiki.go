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

// learn remembers that something was picked, so that the wiki shows it from now on.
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

// Pictures of the animals, for the wiki.
var animals = [...]string{
	game.Squirrel: `<path d="M62 84C96 78 98 30 74 14c-14-6-24 8-14 18 10 12 4 26-4 34z" fill="#c98a4a"/><path d="M30 86h36V60L54 46H38L28 60z" fill="#a8713c"/><path d="M38 84h18V64H40z" fill="#f0d8b0"/><path d="M22 26l4-14 10 8h10l8-8 4 14-4 18-14 8-14-8z" fill="#a8713c"/><path d="M30 38h18l-9 9z" fill="#f0d8b0"/><path d="M30 30h4v5h-4zM44 30h4v5h-4z" fill="#1b1a2e"/><path d="M18 60h16v12l-8 8-8-8z" fill="#d99a4a"/><path d="M16 54h20v8H16z" fill="#6f4526"/>`,
	game.Pigeon:   `<path d="M40 40 6 18l4 26 22 16zM60 40l34-22-4 26-22 16z" fill="#9aa2c7"/><path d="M34 40h32l6 24-22 26-22-26z" fill="#8b93b8"/><path d="M36 38l4 14h20l4-14z" fill="#5fae8f"/><path d="M36 18l14-10 14 10v16L50 44 36 34z" fill="#6e769c"/><path d="M44 30h12l-6 12z" fill="#ffb03a"/><path d="M40 20h6v6h-6zM54 20h6v6h-6z" fill="#ff8a3a"/>`,
	game.Hedgehog: `<path d="M10 78l-2-16 8-2-4-14 12 0-2-14 13 4 1-14 13 8 6-12 8 13 12-6 0 14 12 2-5 12 10 7-8 18z" fill="#6e5342"/><path d="M12 84V66l22-14 22 8 6 24z" fill="#e8c79a"/><path d="M6 70h10v9H6z" fill="#1b1a2e"/><path d="M26 64h5v6h-5z" fill="#1b1a2e"/><path d="M22 84h12v7H22zM62 84h14v7H62z" fill="#d9b98a"/>`,
	game.Vacuum:   `<path d="M8 50l10-16h64l10 16v18L82 82H18L8 68z" fill="#545b75"/><path d="M18 34l12-10h40l12 10-10 10H28z" fill="#8d96b0"/><path d="M42 14h16v14H42z" fill="#3a3f52"/><path d="M22 54h20v9H22zM58 54h20v9H58z" fill="#ff5a4d"/><path d="M6 82l10-6M28 90l4-8M94 82l-10-6M72 90l-4-8M50 92v-9" fill="none"/>`,
	game.Thief:    `<path d="M60 90c36 0 40-52 22-66-12-8-20 6-12 16 6 10 0 24-12 30z" fill="#8a3418"/><path d="M22 92h46V62L56 48H34L22 62z" fill="#c4562a"/><path d="M34 90h22V66H36z" fill="#f0d0a8"/><path d="M16 22l6-18 12 10h20l12-10 6 18-6 22-22 12-22-12z" fill="#c4562a"/><path d="M18 24h52l-3 14H21z" fill="#1b1a2e"/><path d="M28 28l10 3v4H28zM60 28l-10 3v4h10z" fill="#ffd84a"/><path d="M36 42h16l-8 9z" fill="#f0d0a8"/>`,
}

func dl(facts [][2]string) string {
	s := "<dl>"
	for _, f := range facts {
		s += "<dt>" + f[0] + "</dt><dd>" + f[1] + "</dd>"
	}
	return s + "</dl>"
}

// wiki is the page that explains everything there is, as far as it was found.
func (a *app) wiki() {
	const svg = `<svg viewBox="%s" stroke="#1b1a2e" stroke-width="%s" stroke-linejoin="round" aria-hidden="true">%s</svg>`
	const secret = `<div class="secret" aria-label="Still locked"><b>???</b></div>`
	var b strings.Builder
	count := map[string][2]int{}
	for _, s := range game.Shelves() {
		c := count[s.Page]
		for _, u := range s.All {
			if c[1]++; u.Known(a.seen, a.perks) {
				c[0]++
			}
		}
		count[s.Page] = c
		if s.Page != a.tab {
			continue
		}
		if s.Page == game.Enemies {
			b.WriteString(`<section class="shelf">`)
			for i, f := range game.FoeFiles() {
				picture := fmt.Sprintf(svg, "0 0 100 100", "3", animals[i])
				if !s.All[i].Known(a.seen, a.perks) {
					fmt.Fprintf(&b, `<div class="foe secret" aria-label="Not shooed out yet">%s<b>???</b></div>`, picture)
					continue
				}
				fmt.Fprintf(&b, `<div class="foe">%s<b>%s</b>%s<span><strong>What it does</strong>%s</span><span><strong>What helps</strong>%s</span></div>`, picture, f.Name, dl(f.Facts), f.Does, f.Tip)
			}
			b.WriteString("</section>")
			continue
		}
		if s.Gun < game.Guns {
			facts := ""
			if s.All[0].Known(a.seen, a.perks) {
				facts = dl(s.Gun.Facts())
			}
			fmt.Fprintf(&b, `<section class="shelf gun" style="--n:%d"><header class="file">%s<h3>%s</h3>%s</header>`, len(s.All), fmt.Sprintf(svg, "0 0 100 50", "4", weapons[s.Gun]), s.Name, facts)
		} else {
			fmt.Fprintf(&b, `<section class="shelf"><h3>%s</h3>`, s.Name)
		}
		for _, u := range s.All {
			if u.Known(a.seen, a.perks) {
				fmt.Fprintf(&b, "<div><b>%s</b>%s</div>", u.Name, u.About)
			} else {
				b.WriteString(secret)
			}
		}
		b.WriteString("</section>")
	}
	html("shelves", b.String())
	tabs := ""
	for _, t := range []string{game.Weapons, game.Cat, game.Enemies} {
		tabs += fmt.Sprintf(`<button data-v="%s" aria-pressed="%t">%s<small>%d/%d</small></button>`, t, t == a.tab, t, count[t][0], count[t][1])
	}
	html("tabs", tabs)
	n, all := a.known()
	how := map[string]string{game.Weapons: "Pick upgrades in a run to find out what they do.", game.Cat: "Pick upgrades in a run, or buy perks in the cat basket, to find out what they do.",
		game.Enemies: "Shoo one out to read about it."}[a.tab]
	html("knowntext", fmt.Sprintf("<b>%d%%</b> unlocked, %d of %d. %s", a.percent(), n, all, how))
	set("#knownbar b", "transform", "scaleX("+strconv.FormatFloat(float64(n)/float64(all), 'f', 3, 64)+")")
	show("known", true)
	el("known").Set("scrollTop", 0)
}
