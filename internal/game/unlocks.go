package game

import "fmt"

// Unlock is one thing on the page that shows everything there is. It is known once it was picked in a run or bought.
type Unlock struct {
	ID          string // it is remembered under this
	Name, About string
	Perks       []int // owning any of these is enough as well
	Free        bool  // it is there from the start
}

// Shelf is a row of them that belong together.
type Shelf struct {
	Name string
	Gun  Gun // whose they are, or Guns when they are not for a weapon
	All  []Unlock
}

func rankID(w Gun, n int) string { return fmt.Sprintf("gun%d.%d", w, n) }

func catID(i, has int) string {
	if i == UpJet && has > 0 {
		return "tank"
	}
	return Upgrades[i].ID
}

// ID is what a choice is remembered under, when it is picked now.
func (g *Game) ID(c Choice) string {
	if c.Weapon {
		return rankID(Gun(c.N), g.P.Rank[c.N])
	}
	return catID(c.N, g.Has[c.N])
}

// Shelves is everything that can be picked in a run or bought, in the order of the page.
func Shelves() []Shelf {
	var out []Shelf
	for w, ranks := range Ranks {
		s := Shelf{Name: Arms[w].Name, Gun: Gun(w)}
		for n, r := range ranks {
			u := Unlock{ID: rankID(Gun(w), n), Name: r.Name, About: r.About}
			if n == 0 && Gun(w) == Hairball {
				u.About, u.Free = "You always have these, and they never run out", true
			} else if n == 0 {
				u.Perks = []int{keys[w]}
				if Gun(w) == Spray {
					u.Perks = append(u.Perks, PerkToy)
				}
			}
			s.All = append(s.All, u)
		}
		out = append(out, s)
	}
	cat := Shelf{Name: "Noodle", Gun: Guns}
	for i := range Upgrades {
		steps := 1
		if i == UpJet { // the second step has a name of its own
			steps = 2
		}
		for has := range steps {
			name, about := upgrade(i, has)
			cat.All = append(cat.All, Unlock{ID: catID(i, has), Name: name, About: about})
		}
	}
	out = append(out, cat)
	for _, group := range Groups[1:] { // the first one unlocks the weapons, and they are here already
		s := Shelf{Name: group.Name, Gun: Guns}
		if s.Name == cat.Name {
			s.Name = "Perks"
		}
		for _, i := range group.All {
			s.All = append(s.All, Unlock{ID: fmt.Sprintf("perk%d", Kept(i)), Name: PerkList[i].Name, About: PerkList[i].About, Perks: []int{i}})
		}
		out = append(out, s)
	}
	return out
}

// Known says whether something is no longer a secret. Seen has the IDs of what was picked in any run.
func (u Unlock) Known(seen map[string]bool, perks Perks) bool {
	for _, i := range u.Perks {
		if perks[i] > 0 {
			return true
		}
	}
	return u.Free || seen[u.ID]
}

// AllPerks is every step of everything in the basket.
func AllPerks() (p Perks) {
	for i := range p {
		p[i] = len(PerkList[i].Price)
	}
	return
}
