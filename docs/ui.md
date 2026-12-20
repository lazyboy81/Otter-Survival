# Immediate-mode UI — ONE-187

UI is drawn afresh from simulation state in 1280×720 logical coordinates.
Shared helpers cover panels, buttons, clamped progress bars and upgrade cards.
Only update functions handle input; rendering cannot advance time or choose an
upgrade. Every mouse control shares the letterbox-aware inverse transform.
Keyboard focus moves with arrows/W/S/Tab and only changes on actual mouse motion
or a click; 1–3 selects upgrades directly.

The HUD reads current/max health, active time, level, kills, current/required XP
and equipped weapon levels. Thin weapon bars indicate cooldown progress; shells
show continuous orbiting. Ordinary rendered enemies always draw a small HP bar.
A dedicated named boss bar shows remaining HP and the attack state while alive.
The bars use current simulation values, not separate UI counters. `Run.hud()`
is independently testable without a window.

Learn: immediate-mode controls, normalized/clamped progress, drawing versus input
ownership, UI data projections, screen-space HUD versus world-space health bars.
