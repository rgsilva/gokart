# GoKart

A kart racing game for the PlayStation 2, written in Go and compiled with TinyGo. The road is
pseudo-3D (projected segments and scaled sprites), and the drivers are gophers. It is a hobby
project, made for fun.

## The game

* Modes: Campaign (every course in order, points for each place, one or two players), Single Race,
  Versus (two players, split screen) and Local Network (up to eight players on a server). The Online
  entry of the menu does nothing yet.
* Courses: Sunny Loop, Hill Climb and Neon City (at night).
* Classes from 50cc to 200cc, bots from Easy to Crazy, races of 3 to 10 laps.
* Eight colours for the kart and eight for the gopher, and a name of up to eight characters.
* Items from the boxes on the road: boost, missile, rear missile, oil, shield, lightning, star,
  bomb, ink, ghost (steals an item), fake box, coin, gopher rocket, and triples of boost, oil and
  missile.

In a race:

| Button | Action |
| --- | --- |
| Left, Right | steer |
| Cross | accelerate |
| Square | brake |
| Circle | use the item |
| Triangle | back to the menu |
| Select | autopilot (one player, local race) |
| L1, R1 | previous, next course (local race) |

There is no sound.

## Building

You need:

* the [tinygo-ps2](https://github.com/rgsilva/tinygo-ps2) fork of TinyGo;
* a copy of the ps2sdk from the Docker image `ps2dev/ps2dev:v2.0.0` (its `/usr/local/ps2dev`);
* Docker, for the ps2sdk gcc, or a native ps2dev toolchain on `PATH`;
* Go and Python 3.

The console packages, the shared Makefile settings and the emulator harness come from
[ps2go](https://github.com/rgsilva/ps2go), at the version in `go.mod`. Go downloads it on the
first build.

Put the paths in a `config.mk` file next to the Makefile (gitignored), or on the command line:

```make
PS2DEV = /path/to/ps2dev
TINYGO = /path/to/tinygo-ps2/build/tinygo
```

Then:

* `make gokart`: the game, `build/gokart.elf`
* `make iso`: a bootable disc image, `build/gokart.iso`
* `make strip-gokart`: the ELF without debug information, `build/gokart.strip.elf`
* `make gokart-server`: the server for this computer, `build/gokart-server`
* `make netping`: a console program that measures what talking to the server costs a frame

`make` builds all but the disc image and the stripped ELF. The textures (`assets/*.raw`) are made
from the PNGs next to them. `mkassets.sh` makes those PNGs from the source art, which is not in
this repository.

## Running

In [PCSX2](https://pcsx2.net), open the ELF or the disc image. On a console, start the ELF with a
launcher (uLaunchELF, ps2link), or boot the disc image where the console can.

For a race on the local network, run `build/gokart-server` on a computer in the same network as the
consoles, then choose Local Network on each console. The console gets its address with DHCP and
finds the server by its broadcast (UDP port 7778); the game uses UDP port 7777. The race starts when
every player is ready, and bots fill the grid. A page for the audience is on
`http://<server>:7780`. `build/gokart-server -h` lists the options.

`go run ./server/cmd/loadtest` joins a server with fake consoles, to measure it.

## Testing

* `make test`: the tests of the simulation, the protocol and the server, on this computer
* `make check`: boots the game in PCSX2 until the splash screen
* `make check-visual`: plays through the menus and races and compares screenshots with
  `tests/visual`
* `make check-net`: runs netping and a network race against the server

The last three run PCSX2 without a display and need a BIOS dump from your own console. Set it up
once:

```sh
PS2GO=$(go list -m -f '{{.Dir}}' github.com/rgsilva/ps2go)
bash $PS2GO/tools/pcsx2/setup-pcsx2.sh ~/dev/ps2go/tools/pcsx2 /path/to/bios.bin
```

For another directory, set `PCSX2_DIR` in `config.mk`.

## Layout

* `*.go`, `assets/`: the game on the console
* `sim/`: the simulation, the bots and the courses; `sim/proto/` is the network protocol. The
  console and the server share both.
* `server/`: the server
* `netping/`: the network measuring program
* `tools/`, `mkassets.sh`: scripts that make the art
* `tests/visual/`: the steps and the reference images of the visual checks

## License and credits

The code is under the MIT license, see [LICENSE](LICENSE).

The Go gopher was designed by [Renee French](https://reneefrench.blogspot.com/) and is licensed
under the [Creative Commons Attribution 4.0](https://creativecommons.org/licenses/by/4.0/)
license. The drivers, the cover and the trophy of this game are based on it.

The art of this game (karts, drivers, items, scenery, backdrops, cover and logo) was generated
with AI image tools and then cut, scaled and converted for the console by the scripts in this
repository.
