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
	Path        int   // which path of a weapon it belongs to, or 0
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

// kept is the number that each weapon is remembered under. It stays the same when they are put in another order.
var kept = [Guns]int{Hairball: 0, Spray: 1, Yarn: 2, Rifle: 3, Tennis: 4, Laser: 5}

func rankID(w Gun, r *Rank) string { return fmt.Sprintf("gun%d.%s", kept[w], r.ID) }

func catID(i, has int) string {
	if i == UpJet && has > 0 {
		return "tank"
	}
	return Upgrades[i].ID
}

// ID is what a choice is remembered under, when it is picked now.
func (g *Game) ID(c Choice) string {
	if c.Path > 0 {
		return rankID(Gun(c.N), &Paths[c.N][c.Path-1].Steps[0])
	}
	if c.Weapon {
		return rankID(Gun(c.N), g.Next(Gun(c.N)))
	}
	return catID(c.N, g.Has[c.N])
}

// Shelves is everything in the wiki, in order.
func Shelves() []Shelf {
	var out []Shelf
	for w, ranks := range Ranks {
		s := Shelf{Page: Weapons, Name: Arms[w].Name, Gun: Gun(w)}
		for n, r := range ranks {
			u := Unlock{ID: rankID(Gun(w), &r), Name: r.Name, About: r.About}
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
		for i, path := range Paths[w] {
			for n, r := range path.Steps {
				u := Unlock{ID: rankID(Gun(w), &r), Name: r.Name, About: r.About, Path: i + 1}
				if i == 1 && n == 0 {
					u.Perks = []int{wider[w]}
				}
				s.All = append(s.All, u)
			}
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
	for _, group := range Groups[2:] { // the first two are for the weapons, and those are here already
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
	Squirrel:    {"Lifts an acorn over its head, then throws it at where you are going.", "Change direction when the acorn goes up."},
	Pigeon:      {"Hangs still in the air for a moment, then swoops down at you.", "Pounce aside when it stops moving."},
	Hedgehog:    {"Curls up, then rolls at you. Curled up, it takes 65% less damage.", "Let it roll into something, and hit it while it rests."},
	Vacuum:      {"Never stops, and pulls you in when you are close.", "Keep away, and use the big weapons."},
	Thief:       {"Throws fans and rings of acorns, charges, and stomps on the ground.", "Jump over the wave of a stomp. When it charges into something it is stunned, and takes 60% more damage."},
	Sprinkler:   {"Sweeps jets of water round itself, and rains on you from above. Then it goes under, and comes up somewhere else.", "Jump over the jets. When it has just come up it is dizzy, and takes 60% more damage. Do not stand where the ground shakes."},
	Queen:       {"Circles above you, sends her pigeons in formation, and dives.", "Pounce aside when she dives. Her beak gets stuck, and then she takes 60% more damage."},
	Mothership:  {"Pulls you in, and swallows your shots. While it does, it takes 50% less damage. It also blows out balls of fluff.", "Run away from the pull. Feed it a yarn ball or a mouse while it sucks, and it chokes for four seconds and takes 60% more damage."},
	Owl:         {"Puts out the light, so that you only see his eyes, and swoops down without a sound.", "Look for the eyes, and pounce aside. A burning chopstick dazzles him, and then he takes 60% more damage."},
	Toaster:     {"Hops about, and throws burning toast that goes on burning on the floor. Slams its lever, which sends a wave along the counter.", "Jump over the wave. After a slam its lever is stuck, and it takes 60% more damage."},
	SockMonster: {"Rolls from wall to wall and throws socks. It loses a sock for every bit of health, and those hop after you.", "Pounce out of its way while it rolls. When it stops it is dizzy, and takes 60% more damage."},
	Collar:      {"A dog in a plastic cone. Shots from the front bounce off, and some of them come back at you. Barks, and runs at you.", "Get behind it: it is slow to turn round. Or let it run into something, and hit it from any side while it is stuck."},
	Octopus:     {"Slaps the ground with one arm after the other, and squirts ink that makes everything dark.", "Get out of the shadow before the arm comes down. After the last slap its arms are tired, and it takes 60% more damage. It loses all eight, one by one."},
	Nutcracker:  {"Marches at you with its jaws going, and fires walnuts that crack when they hit something.", "Run while it marches. Then its jaw gets stuck, and it takes 60% more damage."},
	Sock:        {"Hops after you, and jumps when it is close.", "One hit or two will do. The Sock Monster makes more of them."},
}

// places is where that is, in words.
var places = map[string]string{"garden": "in a garden", "roofs": "on the rooftops", "moon": "on the moon", "oak": "in the woods",
	"kitchen": "in the kitchen", "laundry": "in the laundry room", "vet": "at the vet", "aquarium": "in the aquarium", "christmas": "in the living room"}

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
		from := "On every twelfth map, wherever that is"
		if look := Lair(k); look != "" {
			from = "On every third map, " + places[look]
		}
		if k == Sock {
			from = "With the Sock Monster"
		} else if !k.Boss() {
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
	switch w {
	case Spray:
		return [][2]string{{"Damage", round(k.Hurt) + " a squirt, to everyone close"}, {"Fires", round(k.Full) + " squirts in a row, by itself"}, {"Refills", "in " + round(k.Fill) + " s"}, {"Reach", round(k.Wide) + " m, all around"}}
	case Laser:
		return [][2]string{{"Damage", fmt.Sprintf("%.0f, %.0f times in a row", k.Hurt, zapTime/zapEach)}, {"Fires", "every " + round(k.Wait) + " s, by itself"}, {"Reach", round(zapFar) + " m"}}
	}
	out := [][2]string{{"Damage", round(k.Hurt)}, {"Speed", round(1/k.Wait) + " shots a second"}}
	switch {
	case w == Hairball:
		out = append(out, [2]string{"Ammo", "never runs out"})
	case k.Once:
		out = append(out, [2]string{"Ammo", fmt.Sprintf("%.0f, reloads in %s s, or %s s put away", k.Full, round(k.Fill/inHand), round(k.Fill))})
	default:
		out = append(out, [2]string{"Ammo", fmt.Sprintf("%.0f, reloads in %s s, or %s s put away", k.Full, round(k.Fill/inHand), round(k.Fill))})
	}
	if k.Wide > 0 {
		out = append(out, [2]string{"Reach", round(k.Wide) + " m"})
	}
	if s := [Guns]string{Hairball: "left paw, on the first path", Yarn: "mouse, on the first path", Rifle: "hold it for a burning chopstick", Tennis: "huge serve, at the end of the second path"}[w]; s != "" {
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
