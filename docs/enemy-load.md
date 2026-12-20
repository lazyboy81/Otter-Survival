# Enemy load baseline — ONE-173

Run `go run . verify-horde --steps 600 --json` from the repository root.
It places 160 mixed enemies on clear, non-overlapping grid positions across the
authored map, disables weapons, grants diagnostic player health, enters the
final ordinary phase, and moves the target through four directions for ten
seconds. Every frame checks obstacle placement and the active cap. End positions
check movement and exact coincidence. Initial placement is excluded from timings.

Workspace baseline (Windows, 2026-12-20, one unoptimized `go run` execution):

| Observation | Result |
| --- | --- |
| Fixed updates | 600 at 1/60 s |
| Peak / cap | 160 / 160 |
| Enemies moved more than one pixel | 160 |
| Pairs with positions within 0.1 pixel | 0 |
| CPU median | Below host clock resolution (reported 0 ms) |
| CPU p95 | 2.002 ms |
| CPU maximum | 5.738 ms |

This covers simulation, including steering, walls, spawn policy and contact.
It excludes GPU rendering, audio, driver synchronization and real input. It is
not a 60 FPS guarantee or an end-user hardware benchmark. Timing assertions are
intentionally absent from unit tests; the 120-frame regression checks behavior.
The opt-in native renderer check exercises actual textures and resizing.

Known limitations: neighbor scans are quadratic, steering probes check all solid
rectangles, and soft separation permits touching/overlapping sprites in crowds.
The test rejects exact stacks, not all sprite overlap. Local steering is not
global pathfinding and can take long detours around concave obstacles. A larger
map/load or slower CPU may expose those costs. No spatial grid is justified by
this baseline; revisit using profiling in ONE-192 before changing algorithms.

Learn: frame budgets (16.67 ms at 60 FPS), percentile timings, warm-up and clock
resolution, O(n²) neighbor searches, separating CPU observations from GPU FPS.
