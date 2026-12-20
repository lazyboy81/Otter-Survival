# Combat foundations (ONE-165)

`combat.Health` is composed into the player and enemies. Enemies start with their definition's max health; the player starts at 100 HP. Its private HP fields prevent bypassing clamping rules. `Damage` applies base damage times a multiplier and returns the actual HP removed, source and a one-time death flag. Healing cannot resurrect dead actors. Invalid/nonfinite inputs are ignored. `LastSource` retains weapon attribution after death.

World collision still uses rectangular foot boxes. `Entity.CombatBounds` returns a separate radius-6 circle centered on those feet. Circle contact includes tangency and is independent of sprite dimensions and camera coordinates. Contact damage and weapons will use these bounds in their respective issues.

Learn/look up: Go composition, encapsulating invariants with methods, circle intersection using squared distances, damage pipelines, and table-driven tests. Run `go test ./combat` and `go run . verify-world --json`. The existing manager removes enemies whose composed health is dead.

## Contact and invulnerability (ONE-170)

Each accepted contact hit starts one global 0.5-second player cooldown. All enemies share this gate; changing source enemy cannot bypass it. Cooldown advances once per active Run.Step. Initial contact damages immediately. Player.Invulnerable exposes feedback state, and rendering tints the player during that window. HUD displays current HP. Death freezes the run and the application opens Finish with a defeat result; restarting creates full HP and no cooldown.

Learn/look up: invulnerability frames, shared versus per-attacker cooldowns, update ordering and death hooks. CLI simulation now includes health, dead status and actual steps run, and stops advancing a dead player.
