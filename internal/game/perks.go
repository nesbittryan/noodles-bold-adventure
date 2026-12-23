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
	perks
)

// PerkList says what there is, and what each step costs.
var PerkList = [perks]struct {
	Name, About string
	Price       []int
}{
	PerkFur:    {"Thick fur", "One more heart", []int{10, 25, 50, 90}},
	PerkClaws:  {"Sharp claws", "Every hit does a little more", []int{8, 16, 28, 44, 65, 90}},
	PerkCharge: {"Busy paws", "Weapons fill up sooner", []int{8, 18, 32, 50}},
	PerkLegs:   {"Long legs", "Run a little faster", []int{10, 24, 45}},
	PerkLunch:  {"Packed lunch", "Start with three more of everything", []int{12, 28, 55}},
	PerkNose:   {"Keen nose", "Things on the ground come to you from further away", []int{6, 14, 26}},
	PerkToy:    {"Favourite toy", "Start with the fluff blaster", []int{35}},
	PerkLuck:   {"Pick of the litter", "One more upgrade to choose from", []int{45}},
	PerkLives:  {"Spare life", "Get up again once in every run", []int{60, 150}},
}

// Price is what the next step of a perk costs, or 0 when there is none.
func (p Perks) Price(i int) int {
	if p[i] < len(PerkList[i].Price) {
		return PerkList[i].Price[p[i]]
	}
	return 0
}
