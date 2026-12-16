# Otter Survival

A Go + raylib survival-game prototype set in the Tideline Ruins.

From the repository root, with Go 1.25 or newer and the raylib-go Windows build prerequisites installed:

```powershell
go run .
```

Run the whole package, rather than `go run main.go`: the application is split across several Go files.

## Controls

| Screen | Controls |
| --- | --- |
| Start / Finish | Arrow keys, W/S or Tab to select; Enter or Space to confirm; mouse hover and click also work |
| Start | Play starts a fresh run; Quit or Escape exits |
| Playing | WASD moves; Escape or End run opens Finish |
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

## Checks

```powershell
go test ./...
go vet ./...
go build -o build/otter-survival.exe .
```

For a manual check: start with keyboard and mouse, move around the map, end a run, verify the duration stays fixed on Finish, restart and verify the timer and player reset, return to Main Menu, then quit. Map collisions are still the existing prototype and are handled by a separate task.
