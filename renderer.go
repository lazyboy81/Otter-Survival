package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Render targets belong to the application, not to an individual run.
type Renderer struct{ world, ui rl.RenderTexture2D }

func newRenderer() *Renderer {
	r := &Renderer{world: rl.LoadRenderTexture(worldWidth, worldHeight), ui: rl.LoadRenderTexture(screenWidth, screenHeight)}
	rl.SetTextureFilter(r.world.Texture, rl.FilterPoint)
	rl.SetTextureFilter(r.ui.Texture, rl.FilterPoint)
	return r
}
func (r *Renderer) Close() { rl.UnloadRenderTexture(r.ui); rl.UnloadRenderTexture(r.world) }
func drawTarget(target rl.RenderTexture2D, destination rl.Rectangle) {
	// OpenGL render textures have the opposite vertical orientation to sprites.
	source := rl.NewRectangle(0, 0, float32(target.Texture.Width), -float32(target.Texture.Height))
	rl.DrawTexturePro(target.Texture, source, destination, rl.Vector2{}, 0, rl.White)
}
func (r *Renderer) DrawFrame(g *Game) {
	if g.run != nil {
		rl.BeginTextureMode(r.world)
		g.drawWorld()
		rl.EndTextureMode()
	}
	rl.BeginTextureMode(r.ui)
	g.Draw()
	rl.EndTextureMode()
	rl.BeginDrawing()
	r.drawPresentation(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()))
	rl.EndDrawing()
}

func (r *Renderer) drawPresentation(width, height float32) {
	rl.ClearBackground(rl.Black)
	drawTarget(r.ui, presentationRect(width, height))
}

func presentationRect(width, height float32) rl.Rectangle {
	if width <= 0 || height <= 0 {
		return rl.Rectangle{}
	}
	scale := min(width/screenWidth, height/screenHeight)
	w, h := screenWidth*scale, screenHeight*scale
	return rl.NewRectangle((width-w)/2, (height-h)/2, w, h)
}

// This inverse is shared by every mouse control. Bars and zero-sized windows
// produce no coordinate, rather than a clamped position over a live button.
func windowToUI(position rl.Vector2, width, height float32) (rl.Vector2, bool) {
	rect := presentationRect(width, height)
	if rect.Width <= 0 || rect.Height <= 0 || position.X < rect.X || position.Y < rect.Y || position.X >= rect.X+rect.Width || position.Y >= rect.Y+rect.Height {
		return rl.Vector2{}, false
	}
	return rl.Vector2{X: (position.X - rect.X) * screenWidth / rect.Width, Y: (position.Y - rect.Y) * screenHeight / rect.Height}, true
}
func mouseOver(bounds rl.Rectangle) bool {
	position, ok := windowToUI(rl.GetMousePosition(), float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight()))
	return ok && rl.CheckCollisionPointRec(position, bounds)
}
