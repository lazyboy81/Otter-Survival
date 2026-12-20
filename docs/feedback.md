# Gameplay feedback — ONE-186

`feedbackSystem` consumes applied hits, one-time death records, collected XP and
actual healing. Numbers rise for 0.65 seconds; six radial gold squares mark a
death for 0.35 seconds. Enemy hit tint lasts 0.12 seconds, while the player uses
the existing damage/invulnerability tint. XP text is mint, healing green and
incoming damage red. XP and healing pickups also use different colors/sizes.

The system caps visual items and flash IDs at 256 each. New excess effects are
skipped; expired entries and backing-array references are removed. Updates use
active simulation time, so pause and upgrade screens freeze feedback. It owns
no actors, health, collision or randomness. Restart discards the entire system.

Pebbles have short gold trails, shells outlined mint circles, and pulses expanding
blue/mint rings. These shapes are drawings of existing attack state; visual
expansion does not delay pulse damage. The boss telegraph has a red path and a
yellow arrow pointing along the locked charge direction. It vanishes when the
charge starts; pursuit/recovery remain visible via the HUD state (ONE-187).

Learn: event-driven feedback, bounded particle arrays, lifetime compaction,
world-space text, sprite tint and separating visual time from damage timing.
