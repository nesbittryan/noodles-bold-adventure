package game

// Arena is one place to fight in. Everything is measured in cat heights, more or less.
type Arena struct {
	Name, Line string  // its name, and what is said on the way in
	Look       string  // how it is painted, see art/arenas.go
	Half       float64 // it reaches this far from the middle, both ways
	Void       bool    // there is nothing under the solids: falling costs a heart
	Gravity    float64
	Start      V
	Yaw        float64
	Prize      V   // where the weapon waits
	Gives      Gun // which one
	Waves      []string
	Solids     []Solid
	Pads       []Pad
	Spawns     []V
}

func box(kind string, x0, y0, z0, x1, y1, z1 float64) Solid {
	return Solid{Kind: kind, Min: V{X: x0, Y: y0, Z: z0}, Max: V{X: x1, Y: y1, Z: z1}}
}
func can(kind string, x, z, r, y0, y1 float64) Solid {
	return Solid{Kind: kind, Min: V{X: x - r, Y: y0, Z: z - r}, Max: V{X: x + r, Y: y1, Z: z + r}, Round: true}
}
func around(kind string, half, high float64) []Solid {
	const t = 2
	return []Solid{
		box(kind, -half-t, 0, -half-t, half+t, high, -half), box(kind, -half-t, 0, half, half+t, high, half+t),
		box(kind, -half-t, 0, -half, -half, high, half), box(kind, half, 0, -half, half+t, high, half),
	}
}
func at(x, y, z float64) V { return V{X: x, Y: y, Z: z} }

// Arenas makes all of them, in the order they are played. In a wave s is a squirrel, p a pigeon, h a hedgehog, v a
// robot vacuum and T the thief. They arrive one after another, and the next wave waits until all of them are gone.
func Arenas() []*Arena {
	garden := &Arena{
		Name: "The Back Garden", Line: "They are after the treats. Shoo them out!", Look: "garden", Half: 22, Gravity: 24,
		Start: at(0, 0, 18), Prize: at(0, 1, 0), Gives: Scatter,
		Waves: []string{"sss", "sssspp", "hhsssp", "vhhsssspp", "vvhhssssspppp"},
		Solids: append(around("hedge", 22, 4),
			can("stump", 0, 0, 2.6, 0, 1),
			box("bed", -14, 0, -13, -7, 0.9, -8), box("bed", -14, 0, -5, -7, 0.9, 0), // vegetables
			box("shed", 13, 0, -20, 21, 3.4, -13), box("crate", 11, 0, -17, 13, 2.3, -15), box("crate", 11, 0, -15, 13, 1.15, -13),
			box("hedge", -4, 0, 9, 4, 1.9, 10.6), box("hedge", 7, 0, -6, 8.6, 1.9, 1), box("hedge", -10, 0, 12, -8.4, 1.9, 18),
			can("pot", 10, 8, 1.3, 0, 1.7), can("pot", 12.2, 8.8, 1.1, 0, 1.4), can("pot", -3, -11, 1.3, 0, 1.7), can("pot", 2.5, -14, 1.1, 0, 1.4),
			can("can", 16, 2, 1.5, 0, 2.2), box("basket", 14, 0, 14, 18, 1.8, 17), box("crate", -19, 0, 5, -17, 1.15, 7), box("crate", -19, 0, 7, -17, 2.3, 9),
			can("pot", -16, 14, 1.3, 0, 1.7), box("crate", 4, 0, -20, 6, 1.15, -18)),
		Pads:   []Pad{{Pos: at(-3, 0, -19), R: 1.3, Push: at(0, 15, 0)}, {Pos: at(17, 0, -8), R: 1.3, Push: at(0, 14.5, -4)}, {Pos: at(-18, 0, -17), R: 1.3, Push: at(5, 15, 5)}, {Pos: at(9, 0, 17), R: 1.3, Push: at(0, 15, 0)}},
		Spawns: []V{at(-19, 0, -9), at(0, 0, -17), at(19, 0, -5), at(-19, 0, 18), at(19, 0, 10), at(8, 0, -11), at(-13, 0, 3), at(19, 0, 19)},
	}
	roofs := &Arena{
		Name: "The Rooftops", Line: "Mind the gaps. Cats always land on their feet, but it stings.", Look: "roofs", Half: 24, Void: true, Gravity: 24,
		Start: at(0, 0, 19), Prize: at(0, 1.2, 0), Gives: Yarn,
		Waves: []string{"pppss", "vvsss", "ppppvvs", "hhhsssspp", "vvvsssssppppp"},
		Solids: []Solid{
			box("roof", -9, -20, -9, 9, 0, 9), box("roof", -14, -20, -24, 14, 1, -13), box("roof", 13, -20, -9, 24, 0, 13), box("roof", -24, -20, -9, -13, 1, 11), box("roof", -12, -20, 13, 12, 0, 24),
			box("plank", -2, -0.3, -13, 2, 0, -9), box("plank", -2, -0.3, 9, 2, 0, 13), box("plank", 9, -0.3, -2, 13, 0, 2), box("plank", -13, -0.3, -2, -9, 0, 2), box("plank", 14, -0.3, -13, 18, 0, -9),
			box("roof", 14, -20, -22, 24, 0, -13), box("plank", 12, -0.3, 14, 17, 0, 18), box("roof", 17, -20, 13, 24, 0, 24),
			box("vent", -1.6, 0, -1.6, 1.6, 1.2, 1.6), box("vent", -7, 0, -7, -4, 1.6, -5), box("vent", 4, 0, 5, 7, 1.6, 7),
			box("chimney", 5, 0, -7, 7, 3, -5), box("chimney", -7, 0, 5, -5, 3, 7), box("chimney", -10, 1, -22, -8, 4, -20), box("chimney", 19, 0, -20, 21, 3, -18),
			can("tank", 19.5, 5, 2.6, 0, 5), box("vent", 15, 0, -6, 18, 1.2, -3), box("shack", -23, 1, 3, -18, 4, 9), box("vent", -18, 1, 6, -16, 2.2, 9), box("vent", 7, 1, -21, 11, 2.2, -19),
			box("vent", -9, 0, 17, -6, 1.4, 20), can("tank", 8, 20, 1.7, 0, 3), box("vent", -19, 1, -6, -16, 2.2, -4),
		},
		Pads:   []Pad{{Pos: at(-6, 0, 1), R: 1.2, Push: at(-9, 13, 0)}, {Pos: at(6.5, 0, 0), R: 1.2, Push: at(9, 13, 0)}, {Pos: at(0, 1, -18), R: 1.2, Push: at(0, 14, 10)}, {Pos: at(16, 0, 9.5), R: 1.2, Push: at(3, 15, -4)}},
		Spawns: []V{at(0, 1, -21), at(-20, 1, 0), at(20, 0, -1), at(-5, 1, -16), at(12, 1, -16), at(5, 0, 16), at(20, 0, 19), at(-20, 1, -7)},
	}
	moon := &Arena{
		Name: "The Moon", Line: "Everything falls slowly up here. Aim where they will be.", Look: "moon", Half: 25, Gravity: 9.5,
		Start: at(0, 0, 21), Prize: at(0, 2.4, 0), Gives: Laser,
		Waves: []string{"sshh", "ppppsss", "hhhvvss", "ppppppsssss", "hhhvvvvssssspppp"},
		Solids: append(around("cliff", 25, 7),
			can("mesa", 0, 0, 5.4, 0, 1.2), can("mesa", 0, 0, 3, 1.2, 2.4),
			can("rock", -11, -7, 2.4, 0, 2.6), can("rock", -13.5, -4.5, 1.6, 0, 1.6), can("rock", 12, 8, 2.6, 0, 3), can("rock", 9, 10.5, 1.5, 0, 1.5), can("rock", -8, 12, 1.8, 0, 2), can("rock", 6, -14, 2, 0, 2.2), can("rock", 21, -8, 2, 0, 2.4), can("rock", -21, 10, 2.2, 0, 2.6),
			box("lander", 13, 0, -20, 19, 3, -14), box("crate", 11, 0, -18, 13, 1.4, -16), can("dome", -17, 18, 3.2, 0, 3.2), can("dome", -18, -17, 3.6, 0, 3.6), box("solar", 18, 0, 0, 20, 1.6, 6), box("solar", -6, 0, -21, 0, 1.6, -19), box("crate", 16, 0, 17, 18.5, 2, 19.5)),
		Pads:   []Pad{{Pos: at(-9, 0, 2), R: 1.4, Push: at(7, 11, -1)}, {Pos: at(10, 0, -4), R: 1.4, Push: at(3, 11, -6)}, {Pos: at(3, 0, 13), R: 1.4, Push: at(0, 12, 0)}, {Pos: at(-14, 0, -12), R: 1.4, Push: at(0, 12, 0)}},
		Spawns: []V{at(-22, 0, 0), at(0, 0, -16), at(22, 0, -13), at(22, 0, 12), at(-12, 0, -21), at(-22, 0, -8), at(9, 0, -21), at(8, 0, 19)},
	}
	oak := &Arena{
		Name: "The Old Oak", Line: "This is where it keeps everything it takes. There it is!", Look: "oak", Half: 24, Gravity: 24,
		Start: at(0, 0, 20), Prize: at(0, 0, 14), Gives: Hairball,
		Waves: []string{"hhssspp", "vvvhhhsssspp", "T"},
		Solids: append(around("thicket", 24, 5),
			can("trunk", 0, -2, 3.4, 0, 16), can("stump", -11, 6, 2, 0, 1.1), can("stump", 11, 6, 2, 0, 1.1), can("stump", -12, -10, 2.2, 0, 1.1), can("stump", 12, -10, 2.2, 0, 1.1),
			can("rock", -18, -2, 1.8, 0, 2), can("rock", 18, -2, 1.8, 0, 2), can("rock", 0, -18, 2.2, 0, 2.4), can("rock", -7, 15, 1.6, 0, 1.8), can("rock", 7, 15, 1.6, 0, 1.8),
			box("log", -21, 0, 12, -14, 1.5, 13.5), box("log", 14, 0, 12, 21, 1.5, 13.5), box("log", -20, 0, -18.5, -14, 1.5, -17), box("log", 14, 0, -18.5, 20, 1.5, -17)),
		Pads:   []Pad{{Pos: at(-6, 0, 3), R: 1.4, Push: at(0, 15, 0)}, {Pos: at(6, 0, 3), R: 1.4, Push: at(0, 15, 0)}, {Pos: at(0, 0, -11), R: 1.4, Push: at(0, 15, 0)}, {Pos: at(-19, 0, 6), R: 1.4, Push: at(0, 15, 0)}, {Pos: at(19, 0, 6), R: 1.4, Push: at(0, 15, 0)}},
		Spawns: []V{at(0, 0, -14), at(-21, 0, -9), at(21, 0, -9), at(-9, 0, -20), at(9, 0, -20), at(-21, 0, 18), at(21, 0, 18)},
	}
	return []*Arena{garden, roofs, moon, oak}
}
