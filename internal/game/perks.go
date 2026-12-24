package game

// Perks are what golden treats buy. They last: every run starts with them.
type Perks [perks]int

const (
	PerkFur = iota
	PerkClaws
	PerkCharge
	PerkLegs
	PerkLunch
	PerkNose
	PerkToy
	PerkLuck
	PerkLives
	PerkRifle
	PerkTennis
	PerkZoom
	PerkFeral
	PerkCatnip
	PerkKitten
	PerkBlast
	PerkSpray
	PerkYarn
	PerkLaser
	PerkBigHair // from here on, the second paths
	PerkTangle
	PerkKindling
	PerkServe
	PerkWasher
	PerkHotDot
	perks
)

// Kept is the number that a perk is saved under. New perks go at the end of the list, so that these stay the same.
func Kept(i int) int {
	if i >= PerkZoom { // 11 was a weapon that is gone
		return i + 1
	}
	return i
}

// PerkList says what there is, and what each step costs.
var PerkList = [perks]struct {
	Name, About string
	Price       []int
}{
	PerkFur:    {"Thick fur", "One more heart", []int{10, 25, 50, 90}},
	PerkClaws:  {"Sharp claws", "Every hit does a little more", []int{8, 16, 28, 44, 65, 90}},
	PerkCharge: {"Busy paws", "Weapons fill up sooner", []int{8, 18, 32, 50}},
	PerkLegs:   {"Long legs", "Run a little faster", []int{10, 24, 45}},
	PerkLunch:  {"Packed lunch", "Start one level up. Each step adds another", []int{12, 28, 55}},
	PerkNose:   {"Keen nose", "Experience comes to you faster, and fish from further away", []int{6, 14, 26}},
	PerkToy:    {"Favourite toy", "What is on your shoulder starts one upgrade up. Comes with the spray bottle", []int{35}},
	PerkLuck:   {"Pick of the litter", "One more upgrade to choose from", []int{45}},
	PerkLives:  {"Spare life", "Get up again once in every run", []int{60, 150}},

	PerkSpray:  {"Spray bottle", "For your shoulder. Soaks everyone close to you, all by itself", []int{10}},
	PerkYarn:   {"Yarn launcher", "Goes after them, and then goes off in the middle of them", []int{20}},
	PerkLaser:  {"Shoulder laser", "For your shoulder. Fires by itself at whoever is closest in front of you", []int{25}},
	PerkRifle:  {"Chopstick rail gun", "One slow, very hard shot, through everyone in line", []int{30}},
	PerkTennis: {"Tennis ball machine", "Very many balls, which bounce from one to the next", []int{40}},
	PerkZoom:   {"Zoomies", "Fill the meter, then Q: triple damage, and run them over", []int{45, 80, 130}},
	PerkFeral:  {"Feral", "Fill the meter, then R: nothing hurts you, and claws come out", []int{55, 95, 150}},
	PerkCatnip: {"Catnip cloud", "Pouncing leaves a cloud that makes them fight each other", []int{35, 60, 100}},
	PerkKitten: {"Kitten helper", "A kitten comes along and shoots. Each step adds another", []int{45, 90, 160}},
	PerkBlast:  {"Combo blast", "Every eighth one in a row sets off a shockwave", []int{35, 65, 110}},

	PerkBigHair:  {"The big one", "Hairballs: throw one big one that bursts", []int{15}},
	PerkTangle:   {"Tangle", "Yarn launcher: leave them stuck in yarn", []int{25}},
	PerkKindling: {"Kindling", "Chopstick rail gun: bigger fires that spread", []int{35}},
	PerkServe:    {"Hard serve", "Tennis ball machine: straight, hard balls for bosses", []int{45}},
	PerkWasher:   {"Pressure washer", "Spray bottle: soak them hard from close by", []int{15}},
	PerkHotDot:   {"Hot dot", "Shoulder laser: burn one of them hotter and hotter", []int{30}},
}

// Groups is how they are laid out in the basket.
var Groups = []struct {
	Name string
	All  []int
}{
	{"Weapons for your loadout", []int{PerkYarn, PerkRifle, PerkTennis, PerkSpray, PerkLaser}},
	{"Second paths for your weapons", []int{PerkBigHair, PerkTangle, PerkKindling, PerkServe, PerkWasher, PerkHotDot}},
	{"Powers", []int{PerkZoom, PerkFeral, PerkCatnip, PerkKitten, PerkBlast}},
	{"Noodle", []int{PerkFur, PerkClaws, PerkCharge, PerkLegs, PerkLunch, PerkNose, PerkToy, PerkLuck, PerkLives}},
}

// Price is what the next step of a perk costs, or 0 when there is none.
func (p Perks) Price(i int) int {
	if p[i] < len(PerkList[i].Price) {
		return PerkList[i].Price[p[i]]
	}
	return 0
}
