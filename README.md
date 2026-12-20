# Otter Survival

A Go + raylib survival-game prototype set in the Tideline Ruins.

From the repository root, with Go 1.25 or newer and the raylib-go Windows build prerequisites installed:

```powershell
go run .
```

Run the whole package, rather than `go run main.go`: the application is split across several Go files.

For verification without opening a window or audio device:

```powershell
go run . verify-world
go run . verify-world --seed 166 --steps 1000 --json
go run . simulate --actor player --move-x 1 --move-y 1 --steps 120 --json
go run . simulate --actor enemy --x 0 --y 0 --steps 600 --json
```

These commands use the same map loader, movement, animation and camera/tile calculations as the game. See [the CLI and world-verification guide](docs/world-verification.md) for flags, exit codes, architecture and the remaining rendered checks.

## Controls

| Screen | Controls |
| --- | --- |
| Start / Finish | Arrow keys, W/S or Tab to select; Enter or Space to confirm; mouse hover and click also work |
| Start | Play starts a fresh run; Quit or Escape exits |
| Playing | WASD moves; Escape pauses; End run opens Finish; F3 toggles collision bounds |
| Paused | Escape/Resume returns to the previous screen; Restart creates a new run; Main Menu discards the run |
| Level up | 1-3, navigation/Enter or click selects one upgrade; the world stays frozen |
| Finish | Restart creates a fresh run; Main Menu or Escape returns to Start |

Closing the window exits from any screen. Ending a run is currently manual; death and boss victory will supply outcomes when combat is implemented.

## State-machine foundation (ONE-182)

`Game` in `game.go` owns an enum with Menu, Playing and Finish states. Its `transition` method checks legal transitions and creates or releases the active `Run`. `Update` and `Draw` dispatch only to the active screen.

- `state_menu.go`: start-menu input and drawing.
- `state_playing.go`: run data, world updates, camera, depth-sorted rendering and gameplay HUD.
- `state_finish.go`: captured run duration and restart/menu actions.
- `ui.go`: small immediate-mode drawing and navigation helpers using raylib's built-in font.

Textures and the static map are loaded once for the application. Each run gets a new player, camera and timer. UI drawing happens outside `BeginMode2D`, so the world camera does not move or scale menus and the HUD.

This is the first part of ONE-182. Pause, level-up choices and distinct victory/defeat outcomes remain for their related gameplay tasks. Escape currently ends a run; it will become pause when that state is added.

To learn or extend this code, look up finite state machines and guarded transitions, application versus run lifetimes, raylib's `SetExitKey`, `IsKeyPressed` versus `IsKeyDown`, and world versus screen coordinates.

## World collision (ONE-164)

The Tiled `Collision` object layer defines static, axis-aligned solid rectangles. Unsupported shapes, rotations and out-of-map rectangles are rejected during loading. Decimal object coordinates are preserved. Tile artwork and the separate `DepthProps` layer control appearance and draw order; they do not automatically become solid.

`collision/world.go` contains the geometry without raylib input or drawing. `World.CanPlace(sprite, hitbox)` checks whether an actor fits at a proposed position. `World.Move` resolves X and then Y, stopping at crossed solid faces and allowing sliding on the other axis. Edge contact is allowed, and large steps cannot skip through thin walls along either resolved axis.

Player and enemy constructors each assign a local 12x8 foot box at offset (6, 16) inside their 24x24 sprite. You can tune an actor's `Entity.Collider` independently of its artwork. `Entity.Move` uses that foot box against obstacles and the full sprite against map boundaries. Existing enemy pursuit uses the same movement path, but enemy spawning and gameplay integration are still separate tasks.

`WorldMap.FindSpawn` first checks the requested position, then searches for the nearest valid tile origin. If none fits, starting a run reports an error instead of spawning inside a wall. Invalid starting placements are not repaired by movement; callers must use the placement query when spawning. The old enemy-generation helper also filters its bounded candidate attempts through this query.

Press F3 while playing to show red solid bounds, the green foot box, the blue sprite bounds and the gold map boundary. These outlines are drawn in world coordinates inside `BeginMode2D`.

To understand or extend this code, look up AABB intersection, local versus world coordinates, axis-separated movement, swept collision checks and spawn validation. Start with the independent tests in `collision/world_test.go`, then follow `Entity.Move` into `state_playing.go`.

## Checks

Enemy archetypes and the run-owned manager are described in [the enemy lifecycle guide](docs/enemies.md). Select a type headlessly with `go run . simulate --actor enemy --enemy-type wolf --x 0 --y 0 --steps 600 --json`.

```powershell
go test ./...
go vet ./...
go build -o build/otter-survival.exe .
```

For a manual check: start a run, toggle F3, walk into each side of a solid, hold diagonal movement against it, and verify that the foot box stops while movement along the wall continues. Try map edges and corners; the whole sprite should stay inside. End the run, verify its duration stays fixed on Finish, then restart and verify that position, timer and the debug overlay reset.
