# Pickups and progression

## XP and healing drops (ONE-177)

Each unique ordinary death yields an XP orb with the archetype's configured value. A separate seeded loot RNG rolls a 2% chance of a 20-HP healing pickup. Death IDs are consumed once; a repeated record cannot duplicate either reward. Keeping the loot RNG separate means a healing roll cannot change future spawn positions/types.

The run owns all pickups. Orbs enter attraction within a 32px base magnet radius and continue following the player's combat center once attracted. Movement clamps to remaining distance, preventing overshoot. Within 10px they collect exactly once and compact out of the slice. Healing uses Health.Heal, so it cannot exceed max HP or resurrect a dead player. Dead/paused simulation does not move or collect pickups.

Learn/look up: per-run lifecycle, idempotent event consumption, injected RNG, latched attraction and safe slice compaction. Run `go test ./pickups`. HUD/CLI exposes collected XP and remaining pickup count. Level thresholds and choices follow in their own tasks.
