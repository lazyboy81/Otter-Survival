# World verification and headless CLI (ONE-166)

The game accepts diagnostic subcommands before initializing raylib graphics, audio or GPU textures. Starting it without a command launches the normal game. Run from the repository root so asset paths resolve. The executable still uses the project's Go/raylib build dependencies; headless mode removes the need to create a display or audio device.

## Commands

```powershell
go run . help
go run . verify-world --help
go run . simulate --help
```

### Verify the world

```powershell
go run . verify-world
go run . verify-world --map assets/map/tideline_ruins_map.tmj --seed 166 --steps 5000 --json
```

`--steps` is the number of fixed 1/60-second steps **per spawn region**, from 1 to 100000. `--seed` reproduces the movement inputs. The report covers:

| Check | Evidence |
| --- | --- |
| Map loading | Finite orthogonal 16x16 map, valid dimensions and layer lengths, supported tile IDs and rectangle geometry |
| Authored geometry | Every runtime solid matches Tiled coordinates and order; static decoration counts match; no unrecognized environmental object layers |
| Atlas sampling | All drawn tile rectangles fit the atlas; player/enemy animation frames fit their packed cells |
| Enemy lifecycle | Four configured archetypes match their definitions; adjacent dead entries are removed safely; survivor order and instance IDs stay stable |
| Tile access | 288 viewport cases, including all map edges, outside-map cameras, rotations and multiple zoom levels, produce safe tile indices |
| Wall contact | Clear approaches to authored obstacle faces stop safely, then test movement along the wall |
| Traversal and camera | Player movement and four existing enemy pursuit types stay valid across center/corner spawn regions; the clamped camera and rendered player stay aligned |

The default 1000 steps exercise 5000 player updates and 20000 enemy updates. Geometry diagnostics disable weapons and limit the cohort to four enemies; the normal game uses its timed spawn director. Assertions print the failing check and, for traversal, the seed, region and step.

PNG dimensions are read using Go's image decoder, not GPU textures. The report states that visible flicker and final appearance require a rendered review; a headless pass cannot prove display output is correct.

### Simulate specific movement

```powershell
go run . simulate --actor player --move-x 1 --move-y 1 --steps 120 --json
go run . simulate --actor player --x 320 --y 274 --move-x 1 --steps 120 --json
go run . simulate --actor enemy --x 0 --y 0 --steps 600 --json
go run . simulate --actor enemy --enemy-type wolf --x 0 --y 0 --steps 600 --json
```

- `--map`: map path; defaults to the arena.
- `--actor`: `player` or `enemy`.
- `--enemy-type`: `larvae`, `fly`, `thingy` or `wolf`; valid with `--actor enemy`, defaults to `larvae`. JSON includes the selected definition's stats and the spawned instance ID.
- `--x`, `--y`: optional starting sprite origin, in world pixels. Supply both. Omit them to use the game's valid player spawn.
- `--move-x`, `--move-y`: player movement direction. The same normalization as keyboard input applies, so `(1, 1)` has the same speed as `(1, 0)`.
- `--target-x`, `--target-y`: optional enemy target sprite origin. Supply both. The default is the game's player spawn. Both actor and target placements must be valid.
- `--steps`: fixed update count, from 1 to 100000; defaults to 60.
- `--dt`: seconds per update, greater than zero and at most one; defaults to 1/60.
- `--json`: structured report with pass/failure, start/end coordinates and final animation source rectangle.

A blocked or out-of-map starting position fails immediately. Simulation does not silently move it elsewhere. Enemies use the shared resolver and local steering/obstacle avoidance. A stationary or blocked actor is a valid result, so inspect its start/end coordinates when testing progress. Player simulation uses the full run, automatically chooses from upgrade offers, and stops on death or victory. Use `--weapon all` to equip all three weapons in this diagnostic scenario. JSON also includes actual run statistics.

### Exit codes and automation

| Code | Meaning |
| --- | --- |
| 0 | All checks passed, or help was displayed |
| 1 | Map/asset/placement failure or failed verification |
| 2 | Invalid command, flag or argument |

Build the executable for scripts that need exact exit codes. `go run` wraps a program's nonzero exit status in its own failure status.

```powershell
go build -o build/otter-survival.exe .
./build/otter-survival.exe verify-world --json
if ($LASTEXITCODE -ne 0) { throw 'World verification failed' }
```

JSON command results go to stdout. Usage/argument errors go to stderr. Missing files and failed checks return structured failure reports when `--json` is selected.

## Follow the code

1. `main.go` selects a command before entering `runGame`.
2. `cli.go` parses flags with Go's `flag` package and writes text/JSON to injected `io.Writer` values. It never polls keyboard input.
3. `Run.Step` is shared by the live game and CLI. It advances the timer, player update and camera using an explicit direction.
4. `Player.Update` and `Enemy.Update` advance both movement and time-based animation. Rendering reads their state and never advances it. Facing flips a temporary source rectangle; stored frame width remains positive.
5. `map_maker.VisibleTiles` is shared by the renderer and verifier. `ViewBounds` inverts the camera with CPU math; tests compare it with raylib's CPU transform without creating a window.
6. `map_maker.ReadMap` returns errors to CLI callers. `AuditSource` and `ValidateAtlas` inspect the loaded data without drawing it.

The packed character sheets use 24-pixel cells with no spacing: row origins are 0, 24, 48 and 72. The old 25-pixel stride could sample adjacent rows and put the fourth type outside its image. Animation also used to advance from drawing; moving it into updates makes headless simulation meaningful and drawing repeatable.

What to learn: Go subcommands with `flag.FlagSet`, exit statuses, JSON reports, deterministic random seeds, fixed timesteps, separating input/update/render, and conservative viewport culling.

## Rendered review checklist

Run the normal game with `go run .` when reviewing visual output:

- Walk horizontally, vertically and diagonally; tile edges should remain stable as the camera moves.
- Reach all four map corners; the camera should stop at map boundaries and empty outside-map space should not appear.
- Press F3 and approach walls from each side. The green foot box should stop at red solids and slide along them; the upper sprite can overlap scenery.
- Walk in front of and behind tall props to check their existing depth sorting.
- Watch the otter animation facing both ways; its source frames should not bleed into neighboring rows.
- End and restart a run; position, animation, timer and debug state should reset.

Decorations remain static. No destructible scenery or environmental interaction has been added.
