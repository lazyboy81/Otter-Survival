# Feature integration checkpoint — ONE-188

Run from the repository root:

```powershell
go run . verify-game --json
go run . verify-world --steps 5000 --json
go run . verify-horde --steps 600 --json
go test ./...
go vet ./...
go build -o build/otter-survival.exe .
```

`verify-game` uses the real Tiled map and shared `Game`/`Run.Step` pipeline.
It has fixed 0.05-second updates and reproducible director/drop/offer seeds
(166, 177, 181). It makes actual choices from eligible randomized offers, preferring
weapon acquisition/upgrades. Movement cycles through four directions every four
active seconds, then stops during the boss encounter. Player health, weapon damage,
XP, drop chances, enemy attributes and phase boundaries use normal game values.
No timer jump, boss-health reduction, invulnerability or forced win is used in
the full victory scenario. This is scripted self-testing, not a balance review.

| Scenario | Verified behavior |
| --- | --- |
| Full victory | All five phase boundaries including the boss; all three weapons deal actual damage; XP/choices and healing work; one boss completes pursuit/telegraph/charge/recovery, dies and freezes play |
| Defeat | An overlapping enemy with diagnostic lethal damage produces exactly 100 applied damage, releases the run, freezes results and returns to Menu |
| Simultaneous death | A one-HP boss dies to an actual pulse in the same frame as lethal ordinary contact; Defeat wins |
| Queue, pause and restart | Multiple choices freeze movement/spawns/time; pause/resume preserves the offer token; stale choices and skipping the queue fail; restart replaces owned systems and clears actors, IDs, upgrades, timers, effects and collections |

Workspace full-run result on 2026-12-20:

| Statistic | Result |
| --- | --- |
| Boss defeated at | 499.35 active seconds (about 8:19) |
| Player level / kills | 22 / 889 |
| Total XP | 746 |
| Actual healing / damage taken | 84 / 84 |
| Actual damage dealt | 13,490.88 |
| Pebble / shell / pulse damage | 10,260.58 / 508 / 2,722.30 |

Separate deterministic weapon/progression tests cover every five-level definition,
passive caps and recomputation, swept projectile collision/piercing, shell hit
cooldowns, pulse hits, drop deduplication and random-choice eligibility. A random
run need not offer enough upgrades to max every weapon before victory.

## Native rendering check

```powershell
$env:OTTER_RENDER_SMOKE = "$env:TEMP/otter-render.png"
go test -run TestNativeRender -count=1
Remove-Item Env:OTTER_RENDER_SMOKE
```

This opt-in test creates a hidden native window, loads actual textures and renders
Menu, gameplay with boss telegraph/weapons, upgrade, pause, Victory and Defeat at
multiple window sizes. It exports PNGs and checks a native-sized GPU presentation
target for black bars and nonblank content. Hidden windows can return blank front
buffers, so that target uses the same presentation function as the actual window.
The screen fixtures deliberately arrange states for visual inspection; the
separate full-run scenario proves actual victory. CPU tests also round-trip mouse
coordinates at six sizes and reject clicks outside the aspect-fit rectangle.

Inspect movement/camera stability interactively when convenient: still frames
cannot prove the absence of temporal flicker or judge subjective combat feel.
The horde CPU baseline is documented separately and is not a GPU FPS claim.

## Scope and commit transfer

Implementation stops at ONE-188. ONE-189 through ONE-195 remain in Linear for
screen polish, audio/settings, balancing, profiling, licensing, Windows packaging
and publication. No network publication or persistent progression is introduced.

The workspace branch is `implementation-batch-dec20`, based on `2ae8ef9`.
Each issue has one descriptive task-ID commit. Import the branch or cherry-pick
the range after that base into your main project when ready; preserve any local
work there before applying commits. Static map/assets remain shared across runs.

Learn: integration scenarios versus isolated unit tests, terminal-state precedence,
scripted input and deterministic RNGs, checking applied amounts rather than
requested damage, ownership/reset invariants, and regression isolation.
