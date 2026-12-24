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
| Right click or G | Alternate fire, once a weapon has it: the left paw for the hairballs, mice for the yarn launcher, fire for the rail gun, and a huge serve for the tennis ball machine |
| Space | Jump, and once more in the air, or twice with the triple jump. With the jetpack, which comes after that, hold it to fly |
| E or Shift | Pounce. Nothing can hurt you while you do. With Mighty pounce, a paw slams down where you land |
| 1 and 2, or the wheel | Swap weapon |
| Esc or P | Pause, settings, and let go of the mouse |
| Q, R | Zoomies and Feral, once they are unlocked |
| M | Sound on/off |

The same list is in the game, under Settings and in the pause menu.

## How it works

- **Your loadout**, on the first screen, is what you take along: two weapons for your paws, and one for your shoulder. It stays the same for the whole run. You start with the hairballs, and the others are unlocked with golden treats, either there or in the cat basket.
- They keep coming, and more of them, and tougher ones, the longer you last. A run ends when the hearts run out.
- Every place is made up on the spot. Its cat flap opens once you have shooed enough of them out: 12 on the first map, four more on each of the next few, and later seven more on every map, but never more than 120. The count is on the screen, and the open flap is blue on the radar. Going through brings you somewhere new, and you pick an upgrade on the way. Or stay a little longer.
- You stay in one **world** for five maps, and it gets later in the day on the way. Its boss hides on the fifth map, and there the flap opens as soon as the boss has been shooed out, however many others there are. Then the next world begins. The trail under the name of the map shows how far you are.
- Every world has three kinds of animals that live nowhere else. On the second and the fourth map one of them is a ringleader: a big one with a crown, who is worth more treats and orbs.
- A boss gets angry twice in a fight. For a moment nothing hurts it, then it is faster, and things come down all over the place: keep out of the rings on the floor. The Thief raids the third map of every second world.
- Everybody you shoo out leaves orbs of experience, which slowly drift to you from anywhere. Every level lets you pick one of three things: the next step for one of your weapons, or something for Noodle.
- Every weapon has two steps, and then it splits into two paths. You pick one, and the other one closes for that run. The first path comes with the weapon, and the second one is unlocked in the cat basket.
- The game waits while you pick, and what is still on its way when you leave a place is not lost.
- Golden treats are for keeps. You get one for every 20 seconds, four for every new place, three for a ringleader and twenty for beating a boss (fewer on Cosy, more on Wild). Between runs they buy perks in the cat basket, and those last. The browser remembers them, for the address the game was opened at.
- **Every boss leaves a toy.** Pick one of three that you do not have yet: a weapon, a power or a second path for a weapon. It is yours for good, and costs nothing. Once you have them all, there are more golden treats instead.
- **Start where?** Once you have reached map 6, 11, 16 and so on, where a new world begins, a run can start there, with the level and upgrades that are usual by then. The upgrades are picked at random.
- A weapon that is empty reloads in your paw, and the circle around the crosshair shows how far it is. When it is put away it fills up by itself too, but that takes three times as long.
- **Wiki**, on the first screen, has pages for the weapons, for Noodle and for the enemies, and shows how much of it you have found. Something stays secret until you pick it in a run, buy it or shoo it out.
- **Cheats**, on the first screen and in the pause menu, gives you levels and golden treats, unlocks or locks everything, and starts a run at any map and any time. Such a run does not count as your best.
- Hairballs never run out. A picture flashes when a weapon that was put away is full. How much is left is on the weapon itself: a wheel, or the chopsticks in the rack.
- The spray bottle and the laser need no paw: they sit on your shoulder and fire by themselves. There is room for one. The laser fires at a steady pace at whoever is closest in front of you, up to 14 metres away. The bottle soaks everybody within 6.5 metres, on all sides, six squirts in a row. Once it is empty, it has to fill up all the way.
- Shooing several out quickly builds a combo, which multiplies the points up to eight times. Getting hurt ends it.
- Mushrooms, fans, hot springs, sponges, trampolines and drums throw you into the air.
- The rooms have things of their own. In the kitchen, keep off the stove rings while they glow, mind the butter, and stay out of the sink. In the laundry room, soap bubbles lift you up, dryers blow, and socks are soft to land on. At the vet, doors slide open for anybody, and the tables roll. In the aquarium, everything floats. At Christmas there is a golden treat at the top of the tree, and the train runs over whoever is on the tracks. You can also ride on it.

| Weapon | Reloads in your paw, or put away | Good for |
| --- | --- | --- |
| Hairballs | Never runs out | Anything. You start with it |
| Yarn launcher * | 3 seconds, or 9 | Crowds. It goes after whoever has the ring around them, and it also throws you, without hurting. It holds eight. On the Mouse house path, right click launches a toy that they all run to. It holds two of those, apart from the yarn, and another one comes back every 14 seconds |
| Chopstick rail gun * | 2.7 seconds, or 8 | Everyone in a line. One slow, very hard shot. Hold right click until a chopstick burns and let go: it stops at the first thing it hits, and explodes |
| Tennis ball machine * | 16 seconds, or 48, all at once, and only when it is empty | Crowds. It takes a moment to get going, and the balls bounce from one to the next |
| Spray bottle * | 7 seconds | On your shoulder. Crowds that come too close |
| Shoulder laser * | 6 seconds | On your shoulder. One at a time, from further away |

Everything but the hairballs (the ones with a star) has to be unlocked with golden treats first. The paths:

| Weapon | Path | Its steps |
| --- | --- | --- |
| Hairballs | One in each paw | Right click throws with the left paw. Then throws get faster while you keep hitting, and both paws together throw a third one that goes through everyone |
| | The big one | One big hairball that bursts into small ones. Then those slow them down, and burst once more |
| Yarn launcher | Mouse house | The squeaky mouse. Then it drives to the biggest group, and pulls everyone together before it goes off |
| | Tangle | Two at once. Then the bang leaves them stuck in yarn, and hurting one hurts the others |
| Chopstick rail gun | Straight through | Splinters. Then it hits harder for everyone it has gone through, and bounces off the first wall |
| | Kindling | Bigger explosions. Then they leave a fire on the floor, which spreads |
| Tennis ball machine | Full court | More bounces. Then some balls split in two, and every bounce is harder than the last |
| | Hard serve | Straight, hard balls. Then hitting the same one adds up, and right click serves a huge one for 40 balls |
| Spray bottle | Soaker | Water slows them down. Then it freezes them for a moment |
| | Pressure washer | Twice as hard from close by. Then the last squirt is a wave |
| Shoulder laser | Two dots | Two at the same time. Then they run after the dot |
| | Hot dot | Stays on one and gets hotter. Then the beam goes on to the next, just as hot |
A hedgehog leaves two orbs, a robot vacuum three, a boss twenty, and the Thief thirty.

The cat basket has powers too, which get stronger with every step:

| Power | What it does |
| --- | --- |
| Zoomies | Shooing them out fills the wild meter. When it is full, Q gives triple damage and a lot of speed, and whoever is in the way goes flying |
| Feral | R spends the same meter on claws. Nothing can hurt you until it is over |
| Catnip cloud | A pounce leaves a cloud behind, and whoever breathes it goes for the others. Bosses do not care for it |
| Kitten helper | Up to three kittens come along and shoot |
| Combo blast | Every eighth one in a row sets off a shockwave |

| World | Who | Does | So |
| --- | --- | --- | --- |
| The garden | Wasp | Buzzes around you, and darts in to sting | It stops in the air just before. Step aside, or swat it first |
| | Mole | Digs towards you, and comes up right under your paws | Run from the heap of earth. Once it is up it cannot see, so hit it then |
| | Hedgehog | Curls up, then rolls at you. Curled up, it takes 65% less damage | Let it roll into something, and hit it while it rests |
| The rooftops | Alley rat | Runs at you with its friends, and lunges when it is close | Keep moving, and shoo them out before they are all around you |
| | Pigeon | Hangs still in the air for a moment, then swoops down at you | Pounce aside when it stops moving |
| | Raccoon | Lobs three bits of rubbish at once | Run in one direction. All of it comes down where you were going to be, or close to it |
| The moon | Space mouse | Fires three quick bolts, straight at you | Strafe. They do not follow you |
| | Moon toad | Jumps on you from far away, and shakes the ground where it lands | Keep away from where it comes down, or jump over the little wave. Then it has to rest |
| | Robot vacuum | Never stops, and pulls you in when you are close | Keep away, and use the big weapons |
| The old woods | Spider | Leaps at you from further away than you think | It crouches first. Pounce aside, and hit it while it gets up |
| | Squirrel | Lifts an acorn over its head, then throws it at where you are going | Change direction when the acorn goes up |
| | Stag beetle | Its horns stop 85% of the damage from the front. It charges | Get behind it, or let it run into something. A bang works from any side |
| The kitchen | Ant | Marches at you, in a row of five | They are tiny. One shot each, or one bang for all of them |
| | Chili | Spits two bits of fire that go on burning on the floor | Watch where you step |
| | Popcorn | Runs up to you, swells up, and pops | Hit it in the middle of a crowd: the pop hurts the others |
| The laundry room | Stray sock | Hops after you, and jumps when it is close | One hit or two will do. The Sock Monster makes more of them |
| | Dust bunny | Hops after you. When it is hit enough, it falls apart into three small ones | Finish the small ones quickly |
| | Iron | Slides at you, and leaves a burning trail | Step aside, and not on the trail. When it hits a wall it is stunned |
| The vet | Flea | Comes in fours, and hops higher than you are tall | Hit them when they come down, or walk underneath |
| | Pill bottle | Shoots three pills next to each other | Stand between two of them, or jump |
| | Syringe | Takes aim from above, and flies in a straight line | Step aside at the last moment. It gets stuck in whatever it hits |
| The aquarium | Piranha | Swims around you with two others, and snaps | It stops for a moment before it does. Do not let them get behind you |
| | Pufferfish | Puffs itself up, and shoots spikes to all sides | Stay back, and slip between two spikes |
| | Jellyfish | Drifts up to you, and stings everything close to it | Back off when it starts to glow |
| Christmas | Gingerbread man | Runs, runs, as fast as it can, and jumps at you | It never comes in a straight line. Wait until it is close |
| | Snowman | Throws two big snowballs, and aims ahead of you | Change direction after the first one |
| | Bauble | Rolls at you, and comes back off the walls | Pounce past it. After the last wall it is dizzy |

And the bosses:

| Who | Does | So |
| --- | --- | --- |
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
- `internal/game/game.go`: how the cat moves (the numbers at the top), how fast it gets worse (`arrive`), the difficulties, and the weapons with how much they hold and how fast that comes back.
- `internal/game/worlds.go`: how long a world is, who lives where (`casts`), and when there is a boss or a ringleader.
- `internal/game/critters.go` and `bosses.go`: what the small animals and the bosses do.
- `internal/game/foes.go`: how tough and fast the animals are, and what they do.
- `internal/game/ranks.go`: what every step does for each weapon, and the two paths.
- `internal/game/loadout.go`: what the cat takes along.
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

To try something out, open the page with `#debug` on the end of the address and use the browser's console: `noodles.go("moon", 2, 5, 7)` jumps to the third map of a run, on the moon, five minutes in, with your loadout (7 is its seed), `noodles.level(5)` gives five levels, `noodles.path(1, 1, 3)` takes the yarn launcher to the end of its first path, `noodles.shoo()` sends everybody home, `noodles.open()` opens the flap, and `noodles.bot()` lets it play itself.

The font is Chakra Petch, under the SIL Open Font License (`web/chakra-petch-LICENSE.txt`).
