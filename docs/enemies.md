# Enemy archetypes and lifecycle (ONE-163)

## Definitions and instances

`entity/enemy_types.go` holds the starting configuration:

| Kind | Sprite row | Max health | Speed (world px/s) | Contact damage | XP |
| --- | ---: | ---: | ---: | ---: | ---: |
| Larvae | 0 | 12 | 18 | 6 | 1 |
| Fly | 1 | 6 | 32 | 4 | 1 |
| Thingy | 2 | 30 | 12 | 10 | 3 |
| Wolf | 3 | 20 | 26 | 8 | 2 |

These are provisional balancing values. Change the Go configuration structs in `EnemyDefinitions` to tune them. The player currently moves at 30 px/s. Every enemy uses the shared pursuit and world-collision resolver, including Fly.

`EnemyType` is an ordinary enum ID. `SpriteRow` is separate data, so rearranging artwork does not change enemy identity. The source rectangle starts at `SpriteRow * 24` pixels on the packed atlas. `NewEnemy` copies its definition and returns an error for an unknown kind or missing target. Each instance has its own `Stats`; changing one does not change future spawns.

Max health, contact damage and XP are definition values at this stage. Reusable health/damage handling belongs to ONE-165; contact attacks and pickup drops follow their own tasks. `MarkDead` is the lifecycle hook those systems can call. It returns true only for the first call. Dead enemies stop updating and drawing immediately.

## Run ownership

Every `Run` creates a fresh `EnemyManager` targeting that run's player. The manager starts empty. Live spawn timing and position selection are implemented in later spawning issues; this task supplies the manager they will call.

```go
enemy, err := run.enemies.Spawn(entity.Wolf, position, world.Collision)
if err != nil {
    // The kind/target is invalid, or the actor does not fit at this position.
    return err
}
```

Successful spawns receive increasing `EnemyID` values starting at 1. IDs are distinct from `EnemyType`: two Wolves have the same kind but different instance IDs. Failed spawns consume no ID. Removed IDs are not reused during the run, and restarting resets the manager and its IDs.

`Run.Step` updates the player, updates all enemies through the manager, removes dead entries, then updates the camera. Future combat integration can place damage/death processing before the removal pass.

## Safe removal

The manager does not delete slice entries while updating them. `RemoveDead` instead makes one compaction pass:

1. Reuse the current slice's backing array with a zero-length destination.
2. Append each surviving pointer in its original order.
3. Clear the unused tail to release removed references.
4. Replace the active slice with the shorter survivor view.

This removes adjacent deaths correctly and preserves survivor IDs/order. `Enemies()` is a view for queries and drawing; callers may query or mark instances dead, but must not append, reorder or replace its entries. Removal invalidates retained views.

The renderer builds a separate sorted draw list for the player and living enemies and merges it with the existing depth-sorted props. It never reorders the manager's storage. F3 includes managed enemy sprite and foot bounds.

## Verify without a window

```powershell
go run . verify-world --json
go run . simulate --actor enemy --enemy-type larvae --x 0 --y 0 --steps 60 --json
go run . simulate --actor enemy --enemy-type fly --x 0 --y 0 --steps 60 --json
go run . simulate --actor enemy --enemy-type thingy --x 0 --y 0 --steps 60 --json
go run . simulate --actor enemy --enemy-type wolf --x 0 --y 0 --steps 60 --json
go test ./...
```

The simulator spawns through the manager and uses the selected type's actual speed. `verify-world` now also checks definitions, IDs, adjacent-death removal and respawning. Normal gameplay still begins with an empty manager until the spawn system is connected.

Start reading at `enemy_types.go`, then `enemies.go`, `enemy_manager.go`, and `Run.Step`. The deterministic tests in `entity/enemy_manager_test.go` cover the approved stats and sprite rows, shared pursuit, independent instance values, invalid spawns, removal order, cleared backing-array slots and ID behavior. `game_test.go` covers manager reset and the new player target after restart.

What to learn: Go struct composition, value copies versus pointers, enum IDs versus presentation data, data-driven archetypes, slice length/capacity and in-place compaction, and per-run object lifetimes.
