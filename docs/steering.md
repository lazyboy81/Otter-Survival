# Local steering (ONE-169)

Enemies blend normalized pursuit with nearby-enemy separation. The manager snapshots circles before updating, avoiding dependence on already-moved neighbors. Coincident enemies use stable ID ordering to choose opposite separation directions; coincident targets produce a zero vector safely.

Eight fixed headings are probed through the real world resolver. The score favors clear movement, then desired heading and continuity. A remembered wall-tangent direction prevents alternating sides at a blocked route; stable ID parity breaks symmetric detour ties. This lets enemies slide around common wall ends without a navigation graph or full pathfinding; complex mazes may still trap local steering, so keep the arena open. Movement remains bounded by each archetype's speed and the same solid/map resolver. Enemies approach into circular combat-contact range rather than stopping a full sprite-width away.

Learn/look up: steering-vector blending, separation, snapshot updates, zero-vector normalization and local versus global navigation. `go test ./entity` covers a common wall detour, coincident targets, separation, speed and finite placements. CLI simulations now exercise the same steering code.
