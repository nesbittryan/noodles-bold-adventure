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
	game.Wasp:        `<path d="M40 44C20 14 4 20 14 38c6 10 16 12 26 8zM60 44c20-30 36-24 26-6-6 10-16 12-26 8z" fill="#d8f0ff"/><path d="M36 40h28l6 18-8 18-12 18-12-18-8-18z" fill="#ffc832"/><path d="M32 54h36l2 8H30zM36 70h28l-5 9H41z" fill="#1b1a2e"/><path d="M34 18h32l4 14-10 12H40L30 32z" fill="#ffc832"/><path d="M36 26l11 4v7h-9zM64 26l-11 4v7h9z" fill="#fff"/><path d="M42 31h4v5h-4zM54 31h4v5h-4z" fill="#1b1a2e"/><path d="M40 18 32 6M60 18 68 6" fill="none"/>`,
	game.Mole:        `<path d="M10 92c4-16 18-12 24-18h32c6 6 20 2 24 18z" fill="#6b4a34"/><path d="M28 82V44l10-22h24l10 22v38z" fill="#4a4258"/><path d="M42 44h16l-8 16z" fill="#f09aa8"/><path d="M26 32h20v12H30zM54 32h20l-4 12H54z" fill="#1b1a2e"/><path d="M46 36h8" fill="none"/><path d="M8 66l4-16 6 8 4-10 5 9 7-5-2 20-14 6zM92 66l-4-16-6 8-4-10-5 9-7-5 2 20 14 6z" fill="#f09aa8"/>`,
	game.Rat:         `<path d="M78 74c18 2 20-18 8-20" fill="none" stroke="#f09aa8" stroke-width="5"/><path d="M34 82l4-30 22-8 20 14 4 24z" fill="#6a6474"/><path d="M6 60l24-18 20 4 2 24-22 6z" fill="#6a6474"/><path d="M26 42l2-18 16 2 2 18z" fill="#f09aa8"/><path d="M4 56h9v9H4z" fill="#f09aa8"/><path d="M24 48l12 4v7H24z" fill="#fff"/><path d="M26 53h5v5h-5z" fill="#1b1a2e"/><path d="M38 82h12v7H38zM66 82h12v7H66z" fill="#f09aa8"/>`,
	game.Raccoon:     `<path d="M66 88c30 0 32-32 20-46l-12 8c4 12 0 24-12 28z" fill="#7c7a8c"/><path d="M78 80l10 6M84 66l12 2M82 52l10-6" fill="none" stroke-width="6"/><path d="M26 92V62l10-10h26l10 10v30z" fill="#7c7a8c"/><path d="M36 92V68h26v24z" fill="#d8d4dc"/><path d="M18 14l14 6h34l14-6v24L64 56H34L18 38z" fill="#7c7a8c"/><path d="M20 30h58l-8 14H54l-5-6-5 6H28z" fill="#24223a"/><path d="M30 32l10 3v5H31zM68 32l-10 3v5h9z" fill="#fff"/><path d="M43 46h12l-6 7z" fill="#1b1a2e"/>`,
	game.SpaceMouse:  `<path d="M32 92V62h36v30z" fill="#e8ebf4"/><path d="M42 70h16v9H42z" fill="#6fe0ff"/><path d="M50 8l26 12 6 20-12 20H30L18 40l6-20z" fill="#bfe4ff"/><path d="M26 18l14-2 2 14-10 6zM74 18l-14-2-2 14 10 6z" fill="#f0a8b8"/><path d="M34 28h32l4 14-20 14-20-14z" fill="#9a94a8"/><path d="M37 34l10 3v6h-9zM63 34l-10 3v6h9z" fill="#fff"/><path d="M42 38h4v5h-4zM54 38h4v5h-4z" fill="#1b1a2e"/><path d="M68 66h22v9H76v8h-8z" fill="#e8483f"/>`,
	game.Toad:        `<path d="M8 86l8-28 18-10h32l18 10 8 28z" fill="#7a8fc8"/><path d="M26 86l8-20h32l8 20z" fill="#c8d4f4"/><path d="M20 48l4-20 18-4 6 20zM80 48l-4-20-18-4-6 20z" fill="#7a8fc8"/><path d="M26 32l14 5v7H26zM74 32l-14 5v7h14z" fill="#fff"/><path d="M33 38h5v6h-5zM62 38h5v6h-5z" fill="#1b1a2e"/><path d="M30 60h40" fill="none"/><path d="M4 86h26v7H4zM70 86h26v7H70z" fill="#c8d4f4"/>`,
	game.Spider:      `<path d="M34 50 14 28 6 50M34 56 10 50 4 76M36 62 18 66 14 90M66 50l20-22 8 22M66 56l24-6 6 26M64 62l18 4 4 24" fill="none" stroke-width="5"/><path d="M34 24l16-8 16 8 6 18-22 12-22-12z" fill="#4a3a5c"/><path d="M44 24h12l-6 14z" fill="#ff8a3a"/><path d="M32 52l18-8 18 8-2 20-16 10-16-10z" fill="#4a3a5c"/><path d="M36 56l12 4v8H38zM64 56l-12 4v8h10z" fill="#fff"/><path d="M42 62h4v5h-4zM54 62h4v5h-4z" fill="#1b1a2e"/><path d="M44 78l3 9 2-7zM56 78l-3 9-2-7z" fill="#fff"/>`,
	game.Beetle:      `<path d="M20 60 6 54M20 72 4 76M26 84 14 94M80 60l14-6M80 72l16 4M74 84l12 10" fill="none" stroke-width="5"/><path d="M22 46h56l6 24-16 22H32L16 70z" fill="#2f6a5a"/><path d="M50 48v44" fill="none"/><path d="M30 32h40l6 16H24z" fill="#3f8a72"/><path d="M38 32C10 26 14 8 30 4c-6 10 4 14 18 24zM62 32c28-6 24-24 8-28 6 10-4 14-18 24z" fill="#7a3a24"/><path d="M34 36l12 4v6H34zM66 36l-12 4v6h12z" fill="#fff"/><path d="M40 41h4v5h-4zM56 41h4v5h-4z" fill="#1b1a2e"/>`,
	game.Ant:         `<path d="M44 60 30 88M52 60v28M60 60l14 28M34 28 22 10M28 30 8 20" fill="none" stroke-width="4"/><path d="M64 40l18 0 14 14-8 16H70L58 58z" fill="#8a2f1c"/><path d="M44 48l14-4 8 10-6 10H46z" fill="#a83a22"/><path d="M14 36l14-12 18 6 4 18-14 14-18-6z" fill="#8a2f1c"/><path d="M18 38l12 3v7H20z" fill="#fff"/><path d="M22 42h5v5h-5z" fill="#1b1a2e"/>`,
	game.Chili:       `<path d="M48 18 58 4" fill="none" stroke="#3f8a3a" stroke-width="6"/><path d="M30 26l12-8h18l12 8-10 8H40z" fill="#4fa348"/><path d="M28 28h46l4 24-10 22-22 16-22 4 14-16-8-26z" fill="#e03a2a"/><path d="M34 40l14 5v8H36zM70 40l-14 5v8h12z" fill="#fff"/><path d="M42 47h5v6h-5zM57 47h5v6h-5z" fill="#1b1a2e"/><path d="M42 60h20l-4 10H46z" fill="#ffb03a"/>`,
	game.Popcorn:     `<path d="M34 80h12v10H34zM56 80h12v10H56z" fill="#b06a2a"/><path d="M26 46l10-22 14-18 14 18 10 22 2 24-14 14H38L24 70z" fill="#ffc832"/><path d="M14 38l10-12 14 2 6 12-10 14-16-4zM86 38 76 26l-14 2-6 12 10 14 16-4z" fill="#fffaf0"/><path d="M34 54l13 5v8H36zM66 54l-13 5v8h11z" fill="#fff"/><path d="M41 60h5v6h-5zM54 60h5v6h-5z" fill="#1b1a2e"/>`,
	game.DustBunny:   `<path d="M32 42 24 6l14 0 8 32zM68 42 76 6l-14 0-8 32z" fill="#b4aec2"/><path d="M50 34l20 6 18 14 2 22-16 14H26L10 76l2-22 18-14z" fill="#b4aec2"/><path d="M12 60l10-4 4 14-12 8zM88 60l-10-4-4 14 12 8z" fill="#c4bed0"/><path d="M30 50l15 5v9H32zM70 50l-15 5v9h13z" fill="#fff"/><path d="M38 57h5v6h-5zM57 57h5v6h-5z" fill="#1b1a2e"/><path d="M45 68h10l-5 6z" fill="#f0a8b8"/>`,
	game.Iron:        `<path d="M34 40V18h48v22" fill="none" stroke-width="9"/><path d="M4 74l24-34h60v34z" fill="#3f7fd8"/><path d="M2 74h88v12H2z" fill="#ff8a5a"/><path d="M28 50l15 5v9H30zM68 50l-15 5v9h13z" fill="#fff"/><path d="M36 57h5v6h-5zM55 57h5v6h-5z" fill="#1b1a2e"/><path d="M88 46c12-2 10-16 4-22" fill="none" stroke-width="4"/>`,
	game.Flea:        `<path d="M62 60 86 34 90 90M54 66l16 24M38 66 28 90" fill="none" stroke="#4a2014" stroke-width="6"/><path d="M34 30l22-6 18 14 2 22-16 12-20-6z" fill="#5a2a1c"/><path d="M52 26l-4 38M64 32l-2 38" fill="none" stroke-width="2"/><path d="M12 42l14-14 16 6 2 18-14 12-14-6z" fill="#7a3c26"/><path d="M16 42l13 4v8H18z" fill="#fff"/><path d="M21 47h5v6h-5z" fill="#1b1a2e"/>`,
	game.PillBottle:  `<path d="M22 6h56v16H22z" fill="#fffaf0"/><path d="M26 22h48v64H26z" fill="#f08a2a"/><path d="M24 54h52v24H24z" fill="#fffaf0"/><path d="M46 57h8v6h6v7h-6v6h-8v-6h-6v-7h6z" fill="#e8483f" stroke-width="2"/><path d="M32 32l14 5v9H34zM68 32l-14 5v9h12z" fill="#fff"/><path d="M39 39h5v6h-5zM56 39h5v6h-5z" fill="#1b1a2e"/><path d="M34 86h10v8H34zM56 86h10v8H56z" fill="#fff"/>`,
	game.Syringe:     `<path d="M40 40 26 14l16 6 10 18zM52 34 58 6l10 14-4 20z" fill="#d8f0ff"/><path d="M2 52h20" fill="none" stroke="#8d96b0" stroke-width="4"/><path d="M20 44h8v16h-8z" fill="#8d96b0"/><path d="M28 38h46v28H28z" fill="#6fe88a"/><path d="M62 38h12v28H62z" fill="#d8f0ff"/><path d="M74 32h5v40h-5zM79 48h12v8H79zM90 40h6v24h-6z" fill="#f4f4f8"/><path d="M32 44l12 4v8H33z" fill="#fff"/><path d="M36 49h5v6h-5z" fill="#1b1a2e"/>`,
	game.Piranha:     `<path d="M70 48l24-18v44L70 58z" fill="#2f6a7a"/><path d="M40 26 58 8l10 24z" fill="#2f6a7a"/><path d="M6 44l28-20 30 4 14 24-14 26-30 6-14-10 16-14z" fill="#3f8a9a"/><path d="M36 60l28-6 6 12-12 14-24 4-12-8z" fill="#ff6a4a"/><path d="M8 46l6 12 4-10 5 11 4-11 5 9 3-8zM22 76l2-11 6 8 2-10 5 8" fill="#fff" stroke-width="2"/><path d="M34 32l14 4v8H36z" fill="#ffe26a"/><path d="M40 37h5v6h-5z" fill="#1b1a2e"/>`,
	game.Puffer:      `<path d="M50 4l6 14 14-8 0 16 16-2-6 14 16 6-13 10 11 12-16 4 4 16-16-3-3 15-13-10-13 10-3-15-16 3 4-16-16-4 11-12L4 44l16-6-6-14 16 2 0-16 14 8z" fill="#b0702a"/><path d="M50 18l22 10 10 22-10 24-22 10-22-10-10-24 10-22z" fill="#f7c23e"/><path d="M28 62h44l-8 14-14 6-14-6z" fill="#fff6e0"/><path d="M28 38l17 6v10H30zM72 38l-17 6v10h15z" fill="#fff"/><path d="M37 46h6v7h-6zM57 46h6v7h-6z" fill="#1b1a2e"/><path d="M45 62h10v8H45z" fill="#f08a6a"/>`,
	game.Jellyfish:   `<path d="M26 50c-8 14 6 22-4 42M38 52c-6 16 6 20 0 42M50 52v42M62 52c6 16-6 20 0 42M74 50c8 14-6 22 4 42" fill="none" stroke="#e8b8ff" stroke-width="5"/><path d="M14 52c0-60 72-60 72 0l-12 6-12-5-12 6-12-6-12 5z" fill="#c88af0"/><path d="M28 32l16 6v9H30zM72 32l-16 6v9h14z" fill="#fff"/><path d="M36 39h6v7h-6zM58 39h6v7h-6z" fill="#1b1a2e"/>`,
	game.Gingerbread: `<path d="M34 42 10 46v14l26 0v12L24 92h18l8-14 8 14h18L64 72V60l26 0V46L66 42z" fill="#b0702f"/><path d="M34 8h32l8 18-10 18H36L26 26z" fill="#b0702f"/><path d="M34 18l13 5v8H36zM66 18l-13 5v8h11z" fill="#fff"/><path d="M41 24h5v6h-5zM54 24h5v6h-5z" fill="#1b1a2e"/><path d="M40 36q10 6 20 0" fill="none" stroke="#fffaf0"/><path d="M46 50h8v7h-8z" fill="#e8483f"/><path d="M46 63h8v7h-8z" fill="#3fa35a"/><path d="M14 47v12M86 47v12M28 85l12 4M72 85l-12 4" fill="none" stroke="#fffaf0"/>`,
	game.Snowman:     `<path d="M22 56 4 36M78 56l18-20" fill="none" stroke="#6b4a34" stroke-width="5"/><path d="M34 62h32l14 14-6 18H26l-6-18z" fill="#f4f8ff"/><path d="M34 40h32l8 12-8 14H34l-8-14z" fill="#f4f8ff"/><path d="M36 18h28l6 12-8 12H38l-8-12z" fill="#f4f8ff"/><path d="M34 2h32v14H34zM24 15h52v6H24z" fill="#24223a"/><path d="M32 40h36v7H32z" fill="#e8483f"/><path d="M37 25h8v7h-8zM55 25h8v7h-8z" fill="#1b1a2e"/><path d="M50 31l-18 6 18 2z" fill="#f08a2a"/><path d="M47 52h6v5h-6zM47 70h6v5h-6z" fill="#1b1a2e"/>`,
	game.Bauble:      `<path d="M42 14V4h16v10" fill="none"/><path d="M40 12h20v10H40z" fill="#f7c23e"/><path d="M50 20l24 9 12 24-10 26-26 13-26-13-10-26 12-24z" fill="#e8483f"/><path d="M15 60h70l-7 14H22z" fill="#fff"/><path d="M28 40l16 6v9H30zM72 40l-16 6v9h14z" fill="#fff"/><path d="M36 47h6v7h-6zM58 47h6v7h-6z" fill="#1b1a2e"/>`,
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
			const group = `<section class="shelf foes"><h3>%s<small>%d/%d</small></h3>%s</section>`
			some := func(name string, in func(game.FoeKind) bool) {
				var to strings.Builder
				found, there := 0, 0
				for i, f := range game.FoeFiles() {
					if !in(f.Kind) {
						continue
					}
					there++
					picture := fmt.Sprintf(svg, "0 0 100 100", "3", animals[i])
					if !s.All[i].Known(a.seen, a.perks) {
						fmt.Fprintf(&to, `<div class="foe secret" aria-label="Not shooed out yet">%s<b>???</b></div>`, picture)
						continue
					}
					found++
					fmt.Fprintf(&to, `<div class="foe">%s<b>%s</b>%s<span><strong>What it does</strong>%s</span><span><strong>What helps</strong>%s</span></div>`, picture, f.Name, dl(f.Facts), f.Does, f.Tip)
				}
				fmt.Fprintf(&b, group, name, found, there, to.String())
			}
			for _, look := range game.Worlds() {
				some(game.WorldName[look], func(k game.FoeKind) bool { return !k.Boss() && game.Home(k) == look })
			}
			some("Bosses", game.FoeKind.Boss)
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
