# Automatic weapons (ONE-172)

Each run starts with Pebble Launcher in its own Loadout. Definitions supply base values; Modifiers produce effective damage, range, speed and cooldown; Runtime owns a weapon's independent timer and level. Acquiring other weapons/upgrades follows ONE-178.

Timers advance in base-time units scaled by attack speed, so a modifier change affects remaining wait immediately. Each weapon emits at most one attack event per active frame, with a minimum 0.04s cooldown. No living in-range target means no event; a ready weapon remains ready. Target ties use stable enemy IDs. Zero-distance aim gets a finite fallback direction.

Attack events contain source weapon, target ID, origin, aim, damage, speed, range and piercing. Projectile/AoE tasks consume these events next; definitions alone do not apply damage. Learn/look up: separating data from runtime state, cooldown scheduling, squared-distance queries and effective stat calculation. `go test ./weapons` covers eligibility, no-target behavior, timers, stat changes and zero/invalid speed modifiers.

## Pebble projectiles (ONE-174)

Attack events now create straight-line pebbles. Each projectile owns range/lifetime, a hit budget (1 plus piercing) and a set of already-hit instance IDs. Swept segment/circle checks catch enemies between frames; segment/expanded-box checks catch thin obstacles. Contacts are ordered by travel fraction, and solids win ties. World boundaries, range, lifetime and exhausted hit budgets remove the projectile. Damage events snapshot position, XP and weapon-attributed health results for the following integration/progression tasks.

Learn/look up: segment-circle quadratics, slab intersection for AABBs, Minkowski expansion, collision ordering and per-projectile hit sets. Tests include a high-speed thin-wall crossing, multiple pierced targets, repeat-hit prevention and expiry. The live game auto-fires and renders pebbles; geometry stress verification intentionally disables weapons so its enemy cohort survives.
