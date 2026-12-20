# Bounded spawning (ONE-167)

Each run owns a seeded `spawning.Spawner`. It waits for active simulation time, samples a band around the camera's world bounds plus 24px margin, and asks EnemyManager to validate geometry. The whole 24x24 sprite must be outside the protected view. Candidates overlapping another living sprite are rejected. Defaults are one spawn/second, 120 active enemies, a 96px band and 32 attempts per event.

Impossible placements at finite map edges skip that event. A long frame catches up at most four events, preventing retry loops or a giant deferred burst. Failed events are counted for diagnostics. Timers advance only through Run.Step, so menus and result screens do not accrue spawns. The seed resets on restart for reproducible runs; phases will choose rates/types in ONE-171.

Learn/look up: rejection sampling, RNG injection, transforming viewport bounds to world coordinates, fixed simulation clocks, and bounding work per frame. Run `go test ./spawning` for deterministic replay, overlap/cap checks and impossible placements. Live gameplay now receives timed enemies; health/contact damage is connected by its later issue.
