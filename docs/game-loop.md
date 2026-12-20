# Game/run state machine (ONE-182)

Application-owned map/textures/audio survive across runs. Run owns actors, pickups, projectiles, weapons, RNGs, progression, timers and statistics. Restart replaces the whole run; returning to Menu releases it. No persistent progression exists.

Enum states are Menu, Playing, Paused, LevelUp, Victory and Defeat, plus a shared manual Finish result. Legal transitions are guarded. Escape pauses Playing or LevelUp; the saved resume state restores the same run and the same outstanding upgrade offer. Pause never calls Run.Step. LevelUp also guards Step until every queued choice is resolved. Terminal results own a snapshot and release the run.

Death takes the Defeat route; Victory is guarded by the boss win hook and living player. The boss encounter issue connects that hook. All GPU/audio resources remain application-scoped and are unloaded by the existing main-loop defers. Per-run resources are ordinary Go data, so restart/menu needs no GPU destruction.

Learn/look up: finite state machines with guarded transitions, ownership/lifetimes, input edge detection and modal resume states. Tests cover invalid outcomes, freeze/resume, queued-offer preservation and complete fresh-run reset.

## Timed encounter (ONE-183)

At 480 active seconds a guarded encounter creates one enlarged, gold-tinted Wolf boss from the existing project atlas. Candidate positions are checked against world bounds, static solids, player contact and other enemies; a bounded tile-grid fallback searches when camera-edge positions fail. Failed placement retries later, while successful spawn is latched for the run. Existing enemies remain, and the director's reduced ordinary spawning continues. Pause/LevelUp never invoke the active clock. The boss behavior issue supplies its attack cycle next.

Learn/look up: active versus wall-clock time, scripted event latches, validated encounter placement and preserving existing simulation state.
