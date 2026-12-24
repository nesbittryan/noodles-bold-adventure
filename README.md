# Noodles Bold Adventure

An endless first-person survival shooter, and the follow-up to Noodles Big Adventure. The Thief from the stolen parcel is back, and this time it has taken every toy in the house. Noodle goes after it, and lasts as long as possible in places that are made up anew every time: gardens, rooftops, moons, old woods, kitchens, laundry rooms, vets, aquariums and living rooms at Christmas.

The game is written in Go, compiled to WebAssembly, and draws real 3D in the browser with WebGL 2. It uses nothing outside Go's standard library, and there are no picture or sound files: every shape, sound and song is made by the code.

## Run it

With [Go](https://go.dev/dl/) 1.24 or newer, in this folder:

    go run ./cmd/play

It builds the game and opens it at http://localhost:8080. If that port is taken, add `-port 8090`.

Or with Docker Desktop, the same way as the first game:

    docker compose up --build -d

Or make one file that needs nothing at all, and can be sent to somebody and double-clicked:

    go run ./cmd/build

That writes `dist/noodles-bold-adventure.html`.

## Controls

| Key | Does |
| --- | --- |
| W, A, S, D | Run |
| Mouse, or the arrows | Look around. With the arrows, aiming is more forgiving |
| Click, or F | Shoot (hold it) |
| Right click or G | Alternate fire, once a weapon has it: the left paw for the hairballs, mice for the yarn launcher, and fire for the rail gun |
| Space | Jump, and once more in the air, or twice with the triple jump. With the jetpack, which comes after that, hold it to fly |
| E or Shift | Pounce. Nothing can hurt you while you do. With Mighty pounce, a paw slams down where you land |
| 1 to 4, or the wheel | Swap weapon |
| 5 | Change between the spray bottle and the laser on your shoulder, once you have both |
| Esc or P | Pause, settings, and let go of the mouse |
| Q, R | Zoomies and Feral, once they are unlocked |
| M | Sound on/off |

The same list is in the game, under Settings and in the pause menu.

## How it works

- They keep coming, and more of them, and tougher ones, the longer you last. A run ends when the hearts run out.
- Every place is made up on the spot. Its cat flap opens once you have shooed enough of them out: 15 on the first map, five more on every map after that, and never more than 80. The count is on the screen, and the open flap is blue on the radar. Going through brings you somewhere new, and you pick an upgrade on the way. Or stay a little longer.
- A boss hides in every third place, and there the flap opens as soon as it has been shooed out, however many others there are. Every kind of place has its own, and the Thief takes over every twelfth place, wherever that is.
- Everybody you shoo out leaves orbs of experience, which slowly drift to you from anywhere. Every level lets you pick one of three things: a new weapon, the next step for one you have, or something for Noodle. The game waits while you pick, and what is still on its way when you leave a place is not lost.
- Golden treats are for keeps. You get one for every 20 seconds, three for every new place and ten for beating a boss (fewer on Cosy, more on Wild). Between runs they buy perks in the cat basket, and those last. The browser remembers them, for the address the game was opened at.
- **Start where?** Once you have reached map 5, 10, 15 and so on, a run can start there, with the level and upgrades that are usual by then. The upgrades are picked at random.
- A weapon that is empty makes way for the next one that has something in it, and for the hairballs when none do.
- **Wiki**, on the first screen, has pages for the weapons, for Noodle and for the enemies, and shows how much of it you have found. Something stays secret until you pick it in a run, buy it or shoo it out.
- **Cheats**, on the first screen and in the pause menu, gives you levels and golden treats, unlocks or locks everything, and starts a run at any map and any time. Such a run does not count as your best.
- Hairballs never run out. The other weapons fill up again by themselves, but only while they are put away. A picture flashes when one is full. How much is left is on the weapon itself: a wheel, or the chopsticks in the rack.
- The spray bottle and the laser need no paw: they sit on your shoulder and fire by themselves. There is room for one at a time, and the other one waits as it is. The laser fires at a steady pace at whoever is closest in front of you, up to 14 metres away. The bottle soaks everybody within 6.5 metres, on all sides, six squirts in a row. Once it is empty, it has to fill up all the way.
- Shooing several out quickly builds a combo, which multiplies the points up to eight times. Getting hurt ends it.
- Mushrooms, fans, hot springs, sponges, trampolines and drums throw you into the air.
- The rooms have things of their own. In the kitchen, keep off the stove rings while they glow, mind the butter, and stay out of the sink. In the laundry room, soap bubbles lift you up, dryers blow, and socks are soft to land on. At the vet, doors slide open for anybody, and the tables roll. In the aquarium, everything floats. At Christmas there is a golden treat at the top of the tree, and the train runs over whoever is on the tracks. You can also ride on it.

| Weapon | Fills up in | Good for |
| --- | --- | --- |
| Hairballs | Never runs out | Anything. You start with it |
| Yarn launcher * | 13 seconds | Crowds. It goes after whoever has the ring around them, and it also throws you, without hurting. It holds eight. With the Squeaky mouse, right click launches a toy that they all run to. It holds two of those, apart from the yarn |
| Chopstick rail gun * | 12 seconds | Everyone in a line. One slow, very hard shot. Hold right click until a chopstick burns and let go: it stops at the first thing it hits, and explodes |
| Tennis ball machine * | 48 seconds, all at once, and only when it is empty | Crowds. It takes a moment to get going, and the balls bounce from one to the next |
| Spray bottle * | 7 seconds | On your shoulder. Crowds that come too close |
| Shoulder laser * | 6 seconds | On your shoulder. One at a time, from further away |

Everything but the hairballs (the ones with a star) has to be unlocked with golden treats in the cat basket first. Each weapon then has three or four more steps to pick. A hedgehog leaves two orbs, a robot vacuum three, a boss twenty, and the Thief thirty.

The cat basket has powers too, which get stronger with every step:

| Power | What it does |
| --- | --- |
| Zoomies | Shooing them out fills the wild meter. When it is full, Q gives triple damage and a lot of speed, and whoever is in the way goes flying |
| Feral | R spends the same meter on claws. Nothing can hurt you until it is over |
| Catnip cloud | A pounce leaves a cloud behind, and whoever breathes it goes for the others. Bosses do not care for it |
| Kitten helper | Up to three kittens come along and shoot |
| Combo blast | Every eighth one in a row sets off a shockwave |

| Who | Does | So |
| --- | --- | --- |
| Squirrel | Lifts an acorn, then throws it where you are going | Change direction |
| Pigeon | Hangs still for a moment, then swoops | Pounce aside |
| Hedgehog | Curls up, then rolls. Hardly anything hurts it then | Let it roll into something |
| Robot vacuum | Never stops, and pulls you in | Keep away, and use the big weapons |
| The Thief | Throws fans and rings of acorns, charges, and stomps | Jump over the stomp. When it charges into something it is stunned, and hits do more |
| The Sprinkler King (gardens) | Sweeps jets of water round itself, rains on you, and goes under to come up somewhere else | Jump over the jets. Just after it has come up it is dizzy |
| The Pigeon Queen (rooftops) | Circles, sends pigeons in formation, and dives | Pounce aside when she dives: her beak gets stuck |
| The Mothership (moons) | Pulls you in, swallows your shots, and blows out fluff | Run from the pull. A yarn ball or a mouse makes it choke |
| Grandfather Owl (old woods) | Puts out the light and swoops down without a sound | Look for his eyes. A burning chopstick dazzles him |
| The Toaster (kitchens) | Lobs toast that goes on burning where it lands, and slams down for two waves | Jump twice after the slam. Then its lever is stuck, and hits do more |
| The Sock Monster (laundry rooms) | Rolls at you and throws stinky socks. When it is hit, socks come off and hop after you | One hit is enough for a stray sock |
| The Cone (vets) | A dog in a plastic cone: shots from the front bounce back at you. Barks and charges | Get behind it, or wait until it is dizzy |
| The Octopus (aquariums) | Slaps the floor with its arms, and squirts ink over the screen | Leave the shadow before the arm comes down. It loses its arms one by one |
| The Nutcracker (Christmas) | Fires walnuts that burst into shells, and marches at you | Run when it marches. After that its jaw is stuck |

## Change it

- `internal/game/arenas.go`: how places are made up, and what has to be true of every one of them (`flaw`).
- `internal/game/perks.go`: the cat basket.
- `internal/game/guns.go` and `powers.go`: the weapons and powers that it unlocks.
- `internal/game/game.go`: how the cat moves (the numbers at the top), who comes when and how fast it gets worse (`comers` and `arrive`), the difficulties, and the weapons with how much they hold and how fast that comes back.
- `internal/game/foes.go`: how tough and fast the animals are, and what they do.
- `internal/game/ranks.go`: what every step does for each weapon.
- `internal/game/orbs.go`: how much experience everybody leaves, how it drifts, and how much a level takes (`need`).
- `internal/game/upgrades.go`: the upgrades for Noodle, and what is offered when.
- `internal/art`: what everything looks like. `looks` in `arenas.go` has the sky and the light, three for every kind of place.
- `internal/art/meshes.go`: the basic shapes, and the parts of Noodle at the end.
- `internal/gl/shaders.go`: grass, wood, brick and the rest, and the sky.
- `internal/synth/synth.go`: the sounds, and the music written out in letters.
- `web/index.html`: the menus.

`internal/game` knows nothing about the browser, so all the rules can be tested without one.

## Test it

    go test ./internal/...

A bot plays runs on all three difficulties, with and without perks, to check how long they last. Hundreds of made-up places are checked for anything out of reach.

To try something out, open the page with `#debug` on the end of the address and use the browser's console: `noodles.go("moon", 2, 5, 7)` jumps to the third place of a run, a moon, five minutes in, with every weapon (7 is its seed), `noodles.level(5)` gives five levels, `noodles.shoo()` sends everybody home, `noodles.open()` opens the flap, and `noodles.bot()` lets it play itself.

The font is Chakra Petch, under the SIL Open Font License (`web/chakra-petch-LICENSE.txt`).
