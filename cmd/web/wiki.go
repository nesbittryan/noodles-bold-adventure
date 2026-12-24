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
	game.Squirrel:    `<path d="M62 84C96 78 98 30 74 14c-14-6-24 8-14 18 10 12 4 26-4 34z" fill="#c98a4a"/><path d="M30 86h36V60L54 46H38L28 60z" fill="#a8713c"/><path d="M38 84h18V64H40z" fill="#f0d8b0"/><path d="M22 26l4-14 10 8h10l8-8 4 14-4 18-14 8-14-8z" fill="#a8713c"/><path d="M30 38h18l-9 9z" fill="#f0d8b0"/><path d="M30 30h4v5h-4zM44 30h4v5h-4z" fill="#1b1a2e"/><path d="M18 60h16v12l-8 8-8-8z" fill="#d99a4a"/><path d="M16 54h20v8H16z" fill="#6f4526"/>`,
	game.Pigeon:      `<path d="M40 40 6 18l4 26 22 16zM60 40l34-22-4 26-22 16z" fill="#9aa2c7"/><path d="M34 40h32l6 24-22 26-22-26z" fill="#8b93b8"/><path d="M36 38l4 14h20l4-14z" fill="#5fae8f"/><path d="M36 18l14-10 14 10v16L50 44 36 34z" fill="#6e769c"/><path d="M44 30h12l-6 12z" fill="#ffb03a"/><path d="M40 20h6v6h-6zM54 20h6v6h-6z" fill="#ff8a3a"/>`,
	game.Hedgehog:    `<path d="M10 78l-2-16 8-2-4-14 12 0-2-14 13 4 1-14 13 8 6-12 8 13 12-6 0 14 12 2-5 12 10 7-8 18z" fill="#6e5342"/><path d="M12 84V66l22-14 22 8 6 24z" fill="#e8c79a"/><path d="M6 70h10v9H6z" fill="#1b1a2e"/><path d="M26 64h5v6h-5z" fill="#1b1a2e"/><path d="M22 84h12v7H22zM62 84h14v7H62z" fill="#d9b98a"/>`,
	game.Vacuum:      `<path d="M8 50l10-16h64l10 16v18L82 82H18L8 68z" fill="#545b75"/><path d="M18 34l12-10h40l12 10-10 10H28z" fill="#8d96b0"/><path d="M42 14h16v14H42z" fill="#3a3f52"/><path d="M22 54h20v9H22zM58 54h20v9H58z" fill="#ff5a4d"/><path d="M6 82l10-6M28 90l4-8M94 82l-10-6M72 90l-4-8M50 92v-9" fill="none"/>`,
	game.Thief:       `<path d="M60 90c36 0 40-52 22-66-12-8-20 6-12 16 6 10 0 24-12 30z" fill="#8a3418"/><path d="M22 92h46V62L56 48H34L22 62z" fill="#c4562a"/><path d="M34 90h22V66H36z" fill="#f0d0a8"/><path d="M16 22l6-18 12 10h20l12-10 6 18-6 22-22 12-22-12z" fill="#c4562a"/><path d="M18 24h52l-3 14H21z" fill="#1b1a2e"/><path d="M28 28l10 3v4H28zM60 28l-10 3v4h10z" fill="#ffd84a"/><path d="M36 42h16l-8 9z" fill="#f0d0a8"/>`,
	game.Sprinkler:   `<path d="M14 92c4-12 20-8 24-12h24c6 4 22 0 24 12z" fill="#6b4a34"/><path d="M34 36h32v48H34z" fill="#3fa35a"/><path d="M30 30h40v8H30zM32 76h36v7H32z" fill="#f7c23e"/><path d="M44 30v-8H16v10M56 30v-8h28v10" fill="none" stroke-width="5"/><path d="M12 34L2 50M88 34l10 16" fill="none" stroke="#6fd0ff" stroke-width="5"/><path d="M36 20l3-14 7 7 4-11 4 11 7-7 3 14z" fill="#f7c23e"/><path d="M38 46l10 4v6H38zM62 46l-10 4v6h10z" fill="#fff"/><path d="M41 66h18v5H41z" fill="#1b1a2e"/>`,
	game.Queen:       `<path d="M38 46 4 22l4 28 24 16zM62 46l34-24-4 28-24 16z" fill="#c4cbe6"/><path d="M32 46h36l6 24-24 24-24-24z" fill="#8b93b8"/><path d="M30 46h40l-6 12H36z" fill="#c92f4a"/><path d="M35 26l15-6 15 6v16L50 52 35 42z" fill="#5a6aa8"/><path d="M36 22l3-14 7 7 4-11 4 11 7-7 3 14z" fill="#f7c23e"/><path d="M40 30l8 3v4h-8zM60 30l-8 3v4h8z" fill="#ff7a2a"/><path d="M45 42h10l-5 12z" fill="#f5b04a"/>`,
	game.Mothership:  `<path d="M30 40c0-26 40-26 40 0z" fill="#7fb8d8"/><path d="M4 56l18-18h56l18 18-14 12H18z" fill="#e8ebf4"/><path d="M4 56h92L80 72H20z" fill="#3a3f52"/><path d="M34 72h32l8 22H26z" fill="#6fe0ff" stroke="none" opacity=".6"/><path d="M34 60h32v7H34z" fill="#1b1a2e"/><path d="M30 44l14 5v6H30zM70 44l-14 5v6h14z" fill="#ff5a4d"/><path d="M38 22 28 6M62 22 72 6" fill="none"/>`,
	game.Owl:         `<path d="M28 44 6 60l6 24 20-4zM72 44l22 16-6 24-20-4z" fill="#4a3424"/><path d="M28 44h44l4 32-14 16H38L24 76z" fill="#7a5a3e"/><path d="M36 58h28l2 18-16 12-16-12z" fill="#e8d4a8"/><path d="M20 6l16 12h28L80 6l-4 34-26 14-26-14z" fill="#7a5a3e"/><path d="M27 24h21v20H27zM52 24h21v20H52z" fill="#ffd84a"/><path d="M36 30h7v9h-7zM57 30h7v9h-7z" fill="#1b1a2e"/><path d="M22 18l24 7-2 6-22-6zM78 18l-24 7 2 6 22-6z" fill="#f0ece4"/><path d="M45 42h10l-5 11z" fill="#f0b04a"/>`,
	game.Toaster:     `<path d="M26 40V14h20v26zM54 40V14h20v26z" fill="#d99a4a"/><path d="M12 34h76l6 12v36H6V46z" fill="#d8e0ec"/><path d="M8 82h84v9H8z" fill="#2a2f3a"/><path d="M92 46h7v10h-7z" fill="#2a2f3a"/><path d="M24 50l20 6v10H24zM76 50l-20 6v10h20z" fill="#fff"/><path d="M36 58h7v8h-7zM57 58h7v8h-7z" fill="#1b1a2e"/><path d="M28 72h44v8H28z" fill="#1b1a2e"/>`,
	game.SockMonster: `<path d="M50 8l20 6 18 16 4 24-10 24-22 14H40L18 78 8 54l4-24 18-16z" fill="#7a6aa8"/><path d="M12 30l22-18 10 14-20 16zM66 10l22 20-12 12-18-16z" fill="#e8483f"/><path d="M8 56l14-6 12 22-14 8zM92 56l-14-6-12 22 14 8z" fill="#3f9fd8"/><path d="M38 80h24l4 12H34z" fill="#f7c23e"/><path d="M28 40l18 6v12H28zM72 40l-18 6v12h18z" fill="#fff"/><path d="M38 48h7v8h-7zM55 48h7v8h-7z" fill="#1b1a2e"/><path d="M34 64h32v10H34z" fill="#1b1a2e"/>`,
	game.Collar:      `<path d="M50 4l30 12 14 32-14 32-30 12-30-12L6 48l14-32z" fill="#d8f0ff"/><path d="M50 20l20 8 9 20-9 20-20 8-20-8-9-20 9-20z" fill="#a8d0e8"/><path d="M28 34l10-6h24l10 6 2 22-12 14H38L26 56z" fill="#c98a4a"/><path d="M26 32l-8 24 10 8zM74 32l8 24-10 8z" fill="#8a5a30"/><path d="M38 52h24l4 12-10 8H44l-10-8z" fill="#f4dcb0"/><path d="M44 50h12l-6 9z" fill="#1b1a2e"/><path d="M34 38l12 4v7H34zM66 38l-12 4v7h12z" fill="#fff"/><path d="M40 42h5v6h-5zM55 42h5v6h-5z" fill="#1b1a2e"/>`,
	game.Octopus:     `<path d="M22 58L4 74l6 16 10-4-4-8 16-10zM78 58l18 16-6 16-10-4 4-8-16-10zM34 66L24 92h12l8-22zM66 66l10 26H64l-8-22zM44 68h12v26H44z" fill="#a83a70"/><path d="M50 6l24 10 10 22-6 24-16 10H38L22 62l-6-24 10-22z" fill="#c4508a"/><path d="M26 34l20 7v12H26zM74 34l-20 7v12h20z" fill="#fff"/><path d="M37 42h8v10h-8zM55 42h8v10h-8z" fill="#1b1a2e"/><path d="M45 58h10v8H45z" fill="#7a2450"/>`,
	game.Nutcracker:  `<path d="M30 74h14v20H28zM56 74h14l2 20H56z" fill="#1b1a2e"/><path d="M28 54h44v22H28z" fill="#c92f3a"/><path d="M16 54h10v22H16zM74 54h10v22H74z" fill="#c92f3a"/><path d="M32 4h36v20H32z" fill="#2a3f7a"/><path d="M28 22h44v6H28z" fill="#f7c23e"/><path d="M32 28h36v22H32z" fill="#f0c8a0"/><path d="M34 44h32L50 66z" fill="#f4f4f8"/><path d="M38 43h24v5H38z" fill="#1b1a2e"/><path d="M36 32l12 3v6H36zM64 32l-12 3v6h12z" fill="#fff"/><path d="M42 35h5v5h-5zM53 35h5v5h-5z" fill="#1b1a2e"/>`,
	game.Sock:        `<path d="M34 8h30v50l26 14v16H48L34 74z" fill="#e8483f"/><path d="M32 6h34v14H32z" fill="#fff"/><path d="M76 66l14 8v14H74z" fill="#fff"/><path d="M38 30l9 4v7h-9zM60 30l-9 4v7h9z" fill="#fff"/><path d="M42 34h4v6h-4zM52 34h4v6h-4z" fill="#1b1a2e"/>`,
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
			var common, bosses strings.Builder
			var found, there [2]int // the common ones, and the bosses
			for i, f := range game.FoeFiles() {
				to, n := &common, 0
				if f.Kind.Boss() {
					to, n = &bosses, 1
				}
				there[n]++
				picture := fmt.Sprintf(svg, "0 0 100 100", "3", animals[i])
				if !s.All[i].Known(a.seen, a.perks) {
					fmt.Fprintf(to, `<div class="foe secret" aria-label="Not shooed out yet">%s<b>???</b></div>`, picture)
					continue
				}
				found[n]++
				fmt.Fprintf(to, `<div class="foe">%s<b>%s</b>%s<span><strong>What it does</strong>%s</span><span><strong>What helps</strong>%s</span></div>`, picture, f.Name, dl(f.Facts), f.Does, f.Tip)
			}
			const group = `<section class="shelf foes"><h3>%s<small>%d/%d</small></h3>%s</section>`
			fmt.Fprintf(&b, group, "Common enemies", found[0], there[0], common.String())
			fmt.Fprintf(&b, group, "Bosses", found[1], there[1], bosses.String())
			continue
		}
		one := func(u game.Unlock) {
			if u.Known(a.seen, a.perks) {
				fmt.Fprintf(&b, "<div><b>%s</b>%s</div>", u.Name, u.About)
			} else {
				b.WriteString(secret)
			}
		}
		if s.Gun < game.Guns {
			facts := ""
			if s.All[0].Known(a.seen, a.perks) {
				facts = dl(s.Gun.Facts())
			}
			fmt.Fprintf(&b, `<section class="shelf gun"><header class="file">%s<h3>%s</h3>%s</header>`, fmt.Sprintf(svg, "0 0 100 50", "4", weapons[s.Gun]), s.Name, facts)
			at := 0
			for i, u := range s.All { // the basic steps, and then a row for each path
				if u.Path != at {
					at = u.Path
					p := game.Paths[s.Gun][at-1]
					fmt.Fprintf(&b, `<h4>%s<small>%s</small></h4>`, p.Name, p.About)
				}
				if one(u); u.Path > 0 && len(game.Paths[s.Gun][0].Steps) == 2 && (i == len(s.All)-1 || s.All[i+1].Path != at) {
					b.WriteString("<i></i>")
				}
			}
			b.WriteString("</section>")
			continue
		}
		fmt.Fprintf(&b, `<section class="shelf"><h3>%s</h3>`, s.Name)
		for _, u := range s.All {
			one(u)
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
