# Automatic weapons (ONE-172)

Each run starts with Pebble Launcher in its own Loadout. Definitions supply base values; Modifiers produce effective damage, range, speed and cooldown; Runtime owns a weapon's independent timer and level. Acquiring other weapons/upgrades follows ONE-178.

Timers advance in base-time units scaled by attack speed, so a modifier change affects remaining wait immediately. Each weapon emits at most one attack event per active frame, with a minimum 0.04s cooldown. No living in-range target means no event; a ready weapon remains ready. Target ties use stable enemy IDs. Zero-distance aim gets a finite fallback direction.

Attack events contain source weapon, target ID, origin, aim, damage, speed, range and piercing. Projectile/AoE tasks consume these events next; definitions alone do not apply damage. Learn/look up: separating data from runtime state, cooldown scheduling, squared-distance queries and effective stat calculation. `go test ./weapons` covers eligibility, no-target behavior, timers, stat changes and zero/invalid speed modifiers.
