# Automatic weapons (ONE-172)

Each run starts with Pebble Launcher in its own Loadout. Definitions supply base values; Modifiers produce effective damage, range, speed and cooldown; Runtime owns a weapon's independent timer and level. Acquiring other weapons/upgrades follows ONE-178.

Timers advance in base-time units scaled by attack speed, so a modifier change affects remaining wait immediately. Each weapon emits at most one attack event per active frame, with a minimum 0.04s cooldown. No living in-range target means no event; a ready weapon remains ready. Target ties use stable enemy IDs. Zero-distance aim gets a finite fallback direction.

Attack events contain source weapon, target ID, origin, aim, damage, speed, range and piercing. Projectile/AoE tasks consume these events next; definitions alone do not apply damage. Learn/look up: separating data from runtime state, cooldown scheduling, squared-distance queries and effective stat calculation. `go test ./weapons` covers eligibility, no-target behavior, timers, stat changes and zero/invalid speed modifiers.

## Pebble projectiles (ONE-174)

Attack events now create straight-line pebbles. Each projectile owns range/lifetime, a hit budget (1 plus piercing) and a set of already-hit instance IDs. Swept segment/circle checks catch enemies between frames; segment/expanded-box checks catch thin obstacles. Contacts are ordered by travel fraction, and solids win ties. World boundaries, range, lifetime and exhausted hit budgets remove the projectile. Damage events snapshot position, XP and weapon-attributed health results for the following integration/progression tasks.

Learn/look up: segment-circle quadratics, slab intersection for AABBs, Minkowski expansion, collision ordering and per-projectile hit sets. Tests include a high-speed thin-wall crossing, multiple pierced targets, repeat-hit prevention and expiry. The live game auto-fires and renders pebbles; geometry stress verification intentionally disables weapons so its enemy cohort survives.

## Orbiting Shells and River Pulse (ONE-175)

Shells orbit continuously using polar coordinates. Each enemy has one shared shell hit cooldown, so multiple shells cannot damage it repeatedly in one frame. Per-runtime configuration exposes count, angular speed, radius and damage. Pulse events apply one radius query to all living enemies and produce a brief ring; each cast hits each eligible enemy at most once. Area modifiers use the same effective-stat layer. All damage retains its weapon source.

For a headless sandbox, use `go run . simulate --actor player --weapon all --steps 3600 --json`; `--weapon` also accepts comma-separated `pebble_launcher,orbiting_shells,river_pulse` to isolate combinations. Normal runs still begin with Pebble only, until acquisition is added. Learn/look up: polar coordinates, per-target cooldown maps, AoE queries and data-driven geometry. Tests cover orbit hits/cooldowns, changing orbital attributes and pulse membership.

## Acquisition and five-level paths (ONE-178)

Loadout.Upgrade acquires an unowned weapon at level one or advances an owned one by exactly one level, capped at five. DefinitionAt is the single predefined table: Pebble gains damage, multishot, speed, range and piercing; Shells gain damage, count, radius and angular speed; Pulse gains damage, radius and shorter cooldown. Multishot emits a small symmetric fan. Upgrading preserves fractional cooldown progress instead of resetting a ready/free attack.

Normal runs start with only Pebble. The eligible-choice issue connects acquisition/upgrades to XP choices. Learn/look up: data-driven upgrade paths, rank validation, base/effective state and preserving timer progress. `go test ./weapons` covers acquisition, all levels, caps, count and piercing.
