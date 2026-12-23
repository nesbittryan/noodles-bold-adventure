# Noodles Bold Adventure

A first-person arena shooter, and the follow-up to Noodles Big Adventure. The Thief from the stolen parcel is back, and this time it has taken every toy in the house. Noodle goes after it through four arenas: the back garden, the rooftops, the moon and the old oak.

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
| Space | Jump, and once more in the air |
| E, right click or Shift | Pounce. Nothing can hurt you while you do |
| 1 to 4, Q or the wheel | Swap weapon |
| Esc or P | Pause, settings, and let go of the mouse |
| B | The weapon shop. The game waits while you are in it |
| M | Sound on/off |

## How it works

- Every arena has a few waves. Shoo everybody out and the next one starts. After every second wave, and at the end of an arena, you pick one of three upgrades for Noodle.
- Everybody you shoo out drops something. Spend it in the weapon shop, which opens after a wave when there is something new you can afford, or whenever you press B. What is still lying around when a wave ends is picked up for you.
- Hairballs never run out. The other weapons fill up again by themselves, but only while they are put away.
- Running out of hearts starts that arena again. You keep every upgrade, weapon and coin, and lose a quarter of your points.
- Shooing several out quickly builds a combo, which multiplies the points up to eight times. Getting hurt ends it.
- Mushrooms, fans and hot springs throw you into the air.

| Weapon | Costs | Fills up in | Good for |
| --- | --- | --- | --- |
| Hairballs | You start with it | Never runs out | Anything |
| Fluff blaster | 5 acorns, 2 feathers | 10 seconds | Up close |
| Yarn launcher | 6 acorns, 8 quills | 16 seconds | Crowds. It also throws you, without hurting |
| Laser pointer | 5 feathers, 10 batteries | 13 seconds | Keeping the dot on one of them |

Each weapon then has three upgrades. Squirrels drop acorns, pigeons feathers, hedgehogs two quills, and robot vacuums two batteries.

| Who | Does | So |
| --- | --- | --- |
| Squirrel | Lifts an acorn, then throws it where you are going | Change direction |
| Pigeon | Hangs still for a moment, then swoops | Pounce aside |
| Hedgehog | Curls up, then rolls. Hardly anything hurts it then | Let it roll into something |
| Robot vacuum | Never stops, and pulls you in | Keep away, and use the big weapons |
| The Thief | Throws fans and rings of acorns, charges, and stomps | Jump over the stomp. When it charges into something it is stunned, and hits do more |

## Change it

- `internal/game/arenas.go`: the four arenas, and who comes in each wave.
- `internal/game/game.go`: how the cat moves (the numbers at the top), the difficulties, and the weapons with how much they hold and how fast that comes back.
- `internal/game/foes.go`: how tough and fast the animals are, and what they do.
- `internal/game/shop.go`: what everybody drops, and what everything in the shop costs and does.
- `internal/game/upgrades.go`: the upgrades for Noodle.
- `internal/art`: what everything looks like. `Looks` in `arenas.go` has the sky and the light.
- `internal/art/meshes.go`: the basic shapes, and the parts of Noodle at the end.
- `internal/gl/shaders.go`: grass, wood, brick and the rest, and the sky.
- `internal/synth/synth.go`: the sounds, and the music written out in letters.
- `web/index.html`: the menus.

`internal/game` knows nothing about the browser, so all the rules can be tested without one.

## Test it

    go test ./internal/...

A bot plays the whole game three times on each of the three difficulties, to check that it can be won.

To try something out, open the page with `#debug` on the end of the address and use the browser's console: `noodles.go(2, 3)` jumps to the fourth wave on the moon with every weapon, `noodles.rich(50)` fills the purse, `noodles.shoo()` wins the wave, and `noodles.bot()` lets it play itself.

The font is Chakra Petch, under the SIL Open Font License (`web/chakra-petch-LICENSE.txt`).
