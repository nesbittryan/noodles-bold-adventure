package game

import (
	"fmt"
	"math"
	"strconv"
)

// Unlock is one thing in the wiki. It is known once it was picked in a run, bought, or shooed out.
type Unlock struct {
	ID          string // it is remembered under this
	Name, About string
	Perks       []int // owning any of these is enough as well
	Free        bool  // it is there from the start
}

// The pages of the wiki.
const (
	Weapons = "Weapons"
	Cat     = "Noodle"
	Enemies = "Enemies"
)

// Shelf is some of them that belong together.
type Shelf struct {
	Page string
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

// Shelves is everything in the wiki, in order.
func Shelves() []Shelf {
	var out []Shelf
	for w, ranks := range Ranks {
		s := Shelf{Page: Weapons, Name: Arms[w].Name, Gun: Gun(w)}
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
	cat := Shelf{Page: Cat, Name: "Upgrades to pick in a run", Gun: Guns}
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
		s := Shelf{Page: Cat, Name: "Perks from the cat basket", Gun: Guns}
		if group.All[0] == PerkZoom {
			s.Name = "Powers from the cat basket"
		}
		for _, i := range group.All {
			s.All = append(s.All, Unlock{ID: fmt.Sprintf("perk%d", Kept(i)), Name: PerkList[i].Name, About: PerkList[i].About, Perks: []int{i}})
		}
		out = append(out, s)
	}
	foes := Shelf{Page: Enemies, Gun: Guns}
	for i, f := range facts {
		foes.All = append(foes.All, Unlock{ID: FoeID(FoeKind(i)), Name: f.Name, About: habits[i].Does})
	}
	return append(out, foes)
}

// FoeID is what an animal is remembered under, once it was shooed out.
func FoeID(k FoeKind) string { return fmt.Sprintf("foe%d", k) }

// habits is what is good to know about each of them.
var habits = [...]struct{ Does, Tip string }{
	Squirrel: {"Lifts an acorn over its head, then throws it at where you are going.", "Change direction when the acorn goes up."},
	Pigeon:   {"Hangs still in the air for a moment, then swoops down at you.", "Pounce aside when it stops moving."},
	Hedgehog: {"Curls up, then rolls at you. Curled up, it takes 65% less damage.", "Let it roll into something, and hit it while it rests."},
	Vacuum:   {"Never stops, and pulls you in when you are close.", "Keep away, and use the big weapons."},
	Thief:    {"Throws fans and rings of acorns, charges, and stomps on the ground.", "Jump over the wave of a stomp. When it charges into something it is stunned, and takes 60% more damage."},
}

// FoeFile is what the wiki has to say about an animal.
type FoeFile struct {
	Kind      FoeKind
	Name      string
	Does, Tip string
	Facts     [][2]string
}

func FoeFiles() (out []FoeFile) {
	for i, f := range facts {
		k := FoeKind(i)
		from := "On every third map"
		if k != Thief {
			from = "From the start"
			if s := int(math.Round(comers[k].from * threatFor)); s > 0 {
				from = fmt.Sprintf("After %d:%02d", s/60, s%60)
			}
		}
		out = append(out, FoeFile{k, f.Name, habits[i].Does, habits[i].Tip, [][2]string{
			{"Health", fmt.Sprintf("%.0f, and more as time goes by", f.HP)}, {"Shows up", from},
			{"Experience", fmt.Sprintf("%d", worth[k])}, {"Points", fmt.Sprintf("%d", f.Points)}}})
	}
	return
}

// Facts is what a weapon can do before any upgrades.
func (w Gun) Facts() [][2]string {
	k := Arms[w]
	round := func(x float64) string { return strconv.FormatFloat(math.Round(x*10)/10, 'f', -1, 64) }
	if w == Shoulder {
		return [][2]string{{"Damage", fmt.Sprintf("%.0f, %.0f times in a row", k.Hurt, zapTime/zapEach)}, {"Fires", "every " + round(k.Wait) + " s, by itself"}, {"Reach", round(zapFar) + " m"}}
	}
	out := [][2]string{{"Damage", round(k.Hurt)}, {"Speed", round(1/k.Wait) + " shots a second"}}
	switch {
	case w == Hairball:
		out = append(out, [2]string{"Ammo", "never runs out"})
	case k.Once:
		out = append(out, [2]string{"Ammo", fmt.Sprintf("%.0f, all back %s s after it is empty", k.Full, round(k.Fill))})
	default:
		out = append(out, [2]string{"Ammo", fmt.Sprintf("%.0f, refills in %s s", k.Full, round(k.Fill))})
	}
	if k.Wide > 0 {
		out = append(out, [2]string{"Reach", round(k.Wide) + " m"})
	}
	if s := [Guns]string{Hairball: "left paw, with the last upgrade", Spray: "full circle, with the last upgrade", Yarn: "mouse, with an upgrade", Rifle: "hold it for a burning chopstick"}[w]; s != "" {
		out = append(out, [2]string{"Right click", s})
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
