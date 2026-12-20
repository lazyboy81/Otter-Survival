# Otter Survival

A Go + raylib survival game set in the Tideline Ruins. Survive eight active
minutes, then defeat the Ruins Guardian. This repository implements the gameplay
scope through ONE-188; release polish, audio, tuning and packaging are later tasks.

From the repository root, with Go 1.25 or newer and the raylib-go Windows build
prerequisites installed:

```powershell
go run .
```

Run the whole package rather than `go run main.go`. The resizable window presents
a point-filtered 320x180 world beneath a 1280x720 logical UI, with 16:9 letterboxing.

## Controls

| Screen | Controls |
| --- | --- |
| Start | Play starts a fresh run; Quit or Escape exits |
| Playing | WASD moves; attacks are automatic; Escape pauses; End run ends manually; F3 toggles collision bounds |
| Level up | 1-3, navigation/Enter or click selects one upgrade; all queued choices resolve before play resumes |
| Paused | Escape/Resume returns to the previous screen; Restart creates a new run; Main Menu discards it |
| Results | Restart creates a fresh run; Main Menu or Escape returns to Start |
| All menus | Arrows, W/S or Tab selects; Enter/Space confirms; mouse hover and click work |

Closing the window exits from any screen. Defeat takes precedence if the player
and boss die in the same frame. Results preserve session-only statistics.

## Headless checks

These commands never create a window, audio device or GPU texture:

```powershell
go run . verify-world --seed 166 --steps 1000 --json
go run . verify-horde --steps 600 --json
go run . verify-game --json
go run . simulate --actor player --weapon all --move-x 1 --move-y 1 --steps 120 --json
go run . simulate --actor enemy --enemy-type wolf --x 0 --y 0 --steps 600 --json
```

`verify-game` completes a scripted run using normal health, ordinary spawn phases,
actual randomized upgrade choices and weapon damage, then checks lethal contact,
simultaneous death precedence, pause, queued choices and a clean restart.
It is an integration check; human review and balancing remain separate.

```powershell
go test ./...
go vet ./...
go build -o build/otter-survival.exe .
```

For an optional native graphics check with a hidden window, set a writable PNG
output path. It captures gameplay, menus, pause, upgrade and result screens, and
checks the GPU-rendered letterbox presentation. It does not initialize audio.

```powershell
$env:OTTER_RENDER_SMOKE = "$env:TEMP/otter-render.png"
go test -run TestNativeRender -count=1
Remove-Item Env:OTTER_RENDER_SMOKE
```

## Code and learning guides

`Game` owns guarded enum states. An application owns the static map, assets and
render targets. A `Run` owns its player, enemies, weapons, damage, pickups, XP,
upgrade RNGs, boss AI, effects and active timers. Restart replaces the whole run.
Drawing reads state; `Run.Step` consumes explicit movement and time without input
polling, so the CLI and normal game share gameplay rules.

| Area | Guide |
| --- | --- |
| CLI, Tiled audit, movement and camera | [World verification](docs/world-verification.md) |
| Enemy definitions and lifecycle | [Enemies](docs/enemies.md) |
| Spawn phases and caps | [Spawning](docs/spawning.md) |
| Pursuit, separation and local avoidance | [Steering](docs/steering.md) |
| CPU horde baseline and limits | [Enemy load](docs/enemy-load.md) |
| Health, contact and attribution | [Combat](docs/combat.md) |
| Three automatic weapons and five levels | [Weapons](docs/weapons.md) |
| Pickups, eight passives and random choices | [Progression](docs/progression.md) |
| Pause, outcomes, stats and boss cycle | [Game loop](docs/game-loop.md) |
| World/UI targets and mouse mapping | [Rendering](docs/rendering.md) |
| Bounded visual effects | [Feedback](docs/feedback.md) |
| HUD and immediate-mode controls | [UI](docs/ui.md) |
| Integrated scenarios and completion scope | [Integration checks](docs/integration.md) |

The Tiled Collision layer supplies solid rectangles. DepthProps controls static
prop sorting; artwork does not implicitly become solid. Actors use foot boxes
against the environment and separate circles for combat. F3 displays red solids,
green feet, blue sprite bounds and the map boundary. Decorations stay static.
