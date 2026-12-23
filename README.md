# Noodles Bold Adventure

A first-person arena shooter, and the follow-up to Noodles Big Adventure. The Thief from the stolen parcel is back, and this time it has taken every toy in the house. Noodle, Lil Tagoh or f-boy pup goes after it through four arenas: the back garden, the rooftops, the moon and the old oak.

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
| V | Next visual style: Round, Cut, Crisp or Blocks. Also in the settings |
| M | Sound on/off |

## How it works

- Every arena has a few waves. Shoo everybody out and the next one starts. After every second wave, and at the end of an arena, you pick one of three upgrades.
- Running out of hearts starts that arena again. You keep every upgrade and lose a quarter of your points.
- Shooing several out quickly builds a combo, which multiplies the points up to eight times. Getting hurt ends it.
- Mushrooms, fans and hot springs throw you into the air.

| Weapon | Found in | Good for |
| --- | --- | --- |
| Hairballs | You start with it | Anything. They never run out |
| Fluff blaster | The back garden | Up close |
| Yarn launcher | The rooftops | Crowds. It also throws you, without hurting |
| Laser pointer | The moon | Keeping the dot on one of them |

| Who | Does | So |
| --- | --- | --- |
| Squirrel | Lifts an acorn, then throws it where you are going | Change direction |
| Pigeon | Hangs still for a moment, then swoops | Pounce aside |
| Hedgehog | Curls up, then rolls. Hardly anything hurts it then | Let it roll into something |
| Robot vacuum | Never stops, and pulls you in | Keep away, and use the big weapons |
| The Thief | Throws fans and rings of acorns, charges, and stomps | Jump over the stomp. When it charges into something it is stunned, and hits do more |

## Change it

- `internal/game/arenas.go`: the four arenas, and who comes in each wave.
- `internal/game/game.go`: how the cat moves (the numbers at the top), the three characters, the difficulties and the weapons.
- `internal/game/foes.go`: how tough and fast the animals are, and what they do.
- `internal/game/upgrades.go`: the upgrades.
- `internal/art`: what everything looks like. `Looks` in `arenas.go` has the sky and the light.
- `internal/art/meshes.go`: the visual styles. `Styles` lists them, and each has its own set of basic shapes.
- `internal/gl/shaders.go`: grass, wood, brick and the rest, and the sky.
- `internal/synth/synth.go`: the sounds, and the music written out in letters.
- `web/index.html`: the menus.

`internal/game` knows nothing about the browser, so all the rules can be tested without one.

## Test it

    go test ./internal/...

A bot plays the whole game with all three characters on all three difficulties, to check that it can be won.

To try something out, open the page with `#debug` on the end of the address and use the browser's console: `noodles.go(2, 3)` jumps to the fourth wave on the moon with every weapon, `noodles.shoo()` wins the wave, and `noodles.bot()` lets it play itself.

The font is Fredoka, under the SIL Open Font License (`web/fredoka-LICENSE.txt`).
