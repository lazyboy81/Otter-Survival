# Pickups and progression

## XP and healing drops (ONE-177)

Each unique ordinary death yields an XP orb with the archetype's configured value. A separate seeded loot RNG rolls a 2% chance of a 20-HP healing pickup. Death IDs are consumed once; a repeated record cannot duplicate either reward. Keeping the loot RNG separate means a healing roll cannot change future spawn positions/types.

The run owns all pickups. Orbs enter attraction within a 32px base magnet radius and continue following the player's combat center once attracted. Movement clamps to remaining distance, preventing overshoot. Within 10px they collect exactly once and compact out of the slice. Healing uses Health.Heal, so it cannot exceed max HP or resurrect a dead player. Dead/paused simulation does not move or collect pickups.

Learn/look up: per-run lifecycle, idempotent event consumption, injected RNG, latched attraction and safe slice compaction. Run `go test ./pickups`. HUD/CLI exposes collected XP and remaining pickup count. Level thresholds and choices follow in their own tasks.

## Eight passive categories (ONE-179)

Each category has five additive ranks: Might +10% damage, Quick Reflexes +8% attack speed, Swift Paws +5% movement, Vitality +10 max/current HP, Magnetism +25% attraction radius, Precision +10% projectile speed, Amplification +10% weapon area/range, Wisdom +10% XP. Values are recomputed from base stats, never multiplied repeatedly into already-modified values.

Vitality grants the maximum's increase as current health, preserving missing HP. Reapplying unchanged stats grants nothing; dead players cannot be resurrected. XP keeps fractional Wisdom rewards rather than rounding each orb. Configuration and aggregation are in progression/passives.go; Run.applyStats connects every category to actual mechanics. Learn/look up: additive aggregation, base versus effective stats, fractional rewards and explicit max-HP policies.
