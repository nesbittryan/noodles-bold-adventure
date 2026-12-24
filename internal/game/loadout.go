package game

import "slices"

// Loadout is what the cat takes along. It stays the same for the whole run. Two times the same weapon counts as one, and
// Hairball on the shoulder means that there is nothing.
type Loadout struct {
	Paws     [2]Gun
	Shoulder Gun
}

// Open says whether a weapon can be taken along. Only the hairballs are there from the start.
func (p Perks) Open(w Gun) bool {
	if w == Spray && p[PerkToy] > 0 { // it came with that before there were loadouts
		return true
	}
	return w == Hairball || p[keys[w]] > 0
}

// OpenPath says whether one of the paths of a weapon, 1 or 2, can be picked at the fork.
func (p Perks) OpenPath(w Gun, path int) bool { return path == 1 || p[wider[w]] > 0 }

// Fit takes out whatever is still locked, or in the wrong place, and puts something in the places that are free, if there
// is anything.
func (l Loadout) Fit(perks Perks) Loadout {
	var paws []Gun
	for _, w := range l.Paws {
		if w >= 0 && w < Held && perks.Open(w) && !slices.Contains(paws, w) {
			paws = append(paws, w)
		}
	}
	for w := Hairball; w < Held && len(paws) < 2; w++ {
		if perks.Open(w) && !slices.Contains(paws, w) {
			paws = append(paws, w)
		}
	}
	l.Paws = [2]Gun{paws[0], paws[len(paws)-1]}
	if l.Shoulder < Held || l.Shoulder >= Guns || !perks.Open(l.Shoulder) {
		l.Shoulder = Hairball
		for w := Held; w < Guns && l.Shoulder == Hairball; w++ {
			if perks.Open(w) {
				l.Shoulder = w
			}
		}
	}
	return l
}

// Put has one more weapon in it. In the paws, the one that was picked first makes way.
func (l Loadout) Put(w Gun) Loadout {
	switch {
	case w >= Held:
		l.Shoulder = w
	case w != l.Paws[0] && w != l.Paws[1]:
		l.Paws = [2]Gun{l.Paws[1], w}
	}
	return l
}

// Has says whether a weapon is in it.
func (l Loadout) Has(w Gun) bool {
	return w == l.Paws[0] || w == l.Paws[1] || w >= Held && w == l.Shoulder
}

// equip gives the cat what it takes along.
func (g *Game) equip(l Loadout) {
	p := &g.P
	p.Paws, p.Gun, p.Mount = l.Paws, l.Paws[0], l.Shoulder
	for w := range Guns {
		if l.Has(w) {
			p.Rank[w] = 1
			g.Refill(w)
		}
	}
	if p.Mount != Hairball && g.Perks[PerkToy] > 0 {
		p.Rank[p.Mount]++
		g.Refill(p.Mount)
	}
}

// Slot is where a weapon is in the paws: 1 or 2, or 0 when the cat does not have it there.
func (p *Player) Slot(w Gun) int { return slices.Index(p.Paws[:], w) + 1 }

// Known is what everything is remembered under that the cat has for its weapons by now.
func (g *Game) Known() (ids []string) {
	for w := range Guns {
		for _, r := range g.P.picked(w) {
			ids = append(ids, rankID(w, &r))
		}
	}
	return
}

// Number is what a weapon is remembered under, and Remembered finds it again.
func (w Gun) Number() int { return kept[w] }
func Remembered(n int) (Gun, bool) {
	w := Gun(slices.Index(kept[:], n))
	return w, w >= 0
}
