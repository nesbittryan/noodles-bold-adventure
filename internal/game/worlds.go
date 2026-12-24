package game

import "math"

// A run goes from one world to the next. Each is five places that look alike, with animals that live nowhere else, and
// its boss hides in the last of them.
const WorldLong = 5

// World says how many worlds came before the place after n others, and Stage how many places of the same world did.
func World(n int) int { return n / WorldLong }
func Stage(n int) int { return n % WorldLong }

// Raided says whether the Thief is in the place after n others: in the middle of every second world.
func Raided(n int) bool { return World(n)%2 == 1 && Stage(n) == 2 }

// Hides says whether there is a boss in the place that comes after n others.
func Hides(n int) bool { return Stage(n) == WorldLong-1 || Raided(n) }

// BossIn is who that is.
func BossIn(n int, look string) FoeKind {
	if who, ok := lairs[look]; ok && !Raided(n) {
		return who
	}
	return Thief
}

// guest is somebody who may turn up in a world.
type guest struct {
	Kind  FoeKind
	Cost  float64 // how much a pack of them counts
	Often float64 // how likely they are
	Pack  int     // how many come at once
}

// casts is who lives where: the smallest first, and the last one comes later than the others in the first world.
var casts = map[string][3]guest{
	"garden":    {{Wasp, 2, 5, 3}, {Mole, 1.7, 3.5, 1}, {Hedgehog, 2.1, 3, 1}},
	"roofs":     {{Rat, 2.2, 4.5, 3}, {Pigeon, 1.2, 4.5, 1}, {Raccoon, 2.4, 2.5, 1}},
	"moon":      {{SpaceMouse, 1.2, 5, 1}, {Toad, 1.8, 3, 1}, {Vacuum, 3, 2, 1}},
	"oak":       {{Spider, 1.9, 4, 2}, {Squirrel, 1, 5, 1}, {Beetle, 2.4, 2.5, 1}},
	"kitchen":   {{Ant, 2.6, 4.5, 5}, {Chili, 1.4, 3.5, 1}, {Popcorn, 1.9, 3.5, 2}},
	"laundry":   {{Sock, 2.1, 4.5, 3}, {DustBunny, 2.1, 3, 1}, {Iron, 2.4, 2.5, 1}},
	"vet":       {{Flea, 2.2, 4, 4}, {PillBottle, 1.4, 4, 1}, {Syringe, 1.5, 3.5, 1}},
	"aquarium":  {{Piranha, 2.1, 4.5, 3}, {Puffer, 1.7, 3.5, 1}, {Jellyfish, 1.7, 3, 1}},
	"christmas": {{Gingerbread, 2.1, 4.5, 2}, {Snowman, 1.9, 3.5, 1}, {Bauble, 1.5, 3, 1}},
}

// Home is the world that somebody lives in, or empty for whoever has none.
func Home(k FoeKind) string {
	for look, cast := range casts {
		for _, c := range cast {
			if c.Kind == k {
				return look
			}
		}
	}
	return Lair(k)
}

// Worlds is every world, in order.
func Worlds() []string { return looks }

// WorldName is what to call one of them.
var WorldName = map[string]string{"garden": "The Garden", "roofs": "The Rooftops", "moon": "The Moon", "oak": "The Old Woods", "kitchen": "The Kitchen",
	"laundry": "The Laundry Room", "vet": "The Vet", "aquarium": "The Aquarium", "christmas": "Christmas"}

// guests is who may turn up here. The first world lets them in one after the other.
func (g *Game) guests() []guest {
	cast, ok := casts[g.Arena.Look]
	if !ok {
		return nil
	}
	if g.N == 0 {
		return cast[:2]
	}
	return cast[:]
}

// lights is what time of day it is in each place of a world, so that it gets late on the way to the boss.
var lights = [WorldLong]int{0, 0, 1, 1, 2}

// Some places have a ringleader: one of the crowd, but a big one with a crown. It turns up when half of them are gone.
const (
	bigger    = 1.7
	bigHealth = 180.0 // at least
	bigTreats = 3.0
	bigOrbs   = 8
)

// Led says whether there is one in the place after n others.
func Led(n int) bool { return Stage(n) == 1 || Stage(n) == 3 }

func (g *Game) ringleader() {
	all := g.guests()
	if !Led(g.N) || g.led || g.Out*2 < Quota(g.N) || len(all) == 0 {
		return
	}
	g.led = true
	kind := all[g.rnd.IntN(len(all))].Kind
	f := g.addFoe(kind, g.away())
	f.Big = true
	f.HP = math.Max(f.HP*3.5, bigHealth*g.Mood.Tough*g.tough())
	f.Full, f.R, f.H = f.HP, f.R*bigger, f.H*bigger
	g.say(Event{Kind: Leader, At: f.Mid(), Foe: kind})
}

// Size is how much bigger or smaller somebody is than the others of its kind.
func (f *Foe) Size() float64 {
	switch {
	case f.Big:
		return bigger
	case f.Bit:
		return 0.55
	}
	return 1
}

// TipFor is what helps against somebody, and BossOf who the boss of a world is.
func TipFor(k FoeKind) string    { return habits[k].Tip }
func BossOf(look string) FoeKind { return lairs[look] }
