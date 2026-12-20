# Combat foundations (ONE-165)

`combat.Health` is composed into the player and enemies. Enemies start with their definition's max health; the player starts at 100 HP. Its private HP fields prevent bypassing clamping rules. `Damage` applies base damage times a multiplier and returns the actual HP removed, source and a one-time death flag. Healing cannot resurrect dead actors. Invalid/nonfinite inputs are ignored. `LastSource` retains weapon attribution after death.

World collision still uses rectangular foot boxes. `Entity.CombatBounds` returns a separate radius-6 circle centered on those feet. Circle contact includes tangency and is independent of sprite dimensions and camera coordinates. Contact damage and weapons will use these bounds in their respective issues.

Learn/look up: Go composition, encapsulating invariants with methods, circle intersection using squared distances, damage pipelines, and table-driven tests. Run `go test ./combat` and `go run . verify-world --json`. The existing manager removes enemies whose composed health is dead.
