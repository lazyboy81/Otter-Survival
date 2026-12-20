# Rendering and coordinates

The world is drawn once into a 320×180 render texture with a unit-zoom camera.
The camera offset and culling use those world viewport dimensions. Sprite and
camera positions are rounded for drawing; simulation coordinates retain fractions.

The world texture is point-scaled into a 1280×720 UI target. Menus, overlays and
HUD use UI coordinates and the built-in raylib font. The final target is scaled
into a centered 16:9 rectangle in the resizable window, with black bars outside.
Both target samples invert the source height to correct OpenGL orientation.
Targets live until application shutdown; restarting does not allocate textures.

Every mouse button uses the inverse of that final rectangle. Outside positions
are rejected, so bars cannot select controls. Keyboard navigation is unchanged.
At integer scales each world pixel occupies equal-sized screen blocks; fractional
resizes retain sharp point sampling but may produce uneven pixel widths.

Learn: render-to-texture, texture filtering, camera versus UI coordinates,
aspect-fit rectangles and inverse coordinate transforms. Tests round-trip button
centers at six window sizes and reject bars, edges and minimized windows.
