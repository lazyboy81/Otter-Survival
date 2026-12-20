package main

import (
	"fmt"
	"image"
	_ "image/png"
	"math"
	"math/rand"
	"os"
	"otter-survival/assets"
	"otter-survival/combat"
	"otter-survival/entity"
	"otter-survival/map_maker"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type verificationCheck struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail"`
}

type verificationReport struct {
	Passed       bool                `json:"passed"`
	Map          string              `json:"map"`
	Seed         int64               `json:"seed"`
	Steps        int                 `json:"steps_per_case"`
	Checks       []verificationCheck `json:"checks"`
	VisualReview string              `json:"visual_review"`
}

func (r *verificationReport) add(name, detail string, err error) {
	if err != nil {
		detail, r.Passed = err.Error(), false
	}
	r.Checks = append(r.Checks, verificationCheck{Name: name, Passed: err == nil, Detail: detail})
}

func verifyWorld(path string, seed int64, steps int) verificationReport {
	report := verificationReport{Passed: true, Map: path, Seed: seed, Steps: steps,
		VisualReview: "Headless checks cover geometry and sampling; visible flicker and appearance require rendered review."}
	world, err := map_maker.ReadMap(path)
	if err != nil {
		report.add("map", "", err)
		return report
	}
	report.add("map", fmt.Sprintf("%dx%d tiles, %d layers", world.Width, world.Height, len(*world.RenderTiles)), nil)
	report.add("authored_geometry", fmt.Sprintf("%d solids and %d static decorations match Tiled", len(world.Collision.Solids), len(world.DepthProps)), world.AuditSource(path))
	err = verifyAtlases(world)
	report.add("atlas_sampling", "tile and actor source rectangles stay inside their packed cells", err)
	report.add("enemy_lifecycle", "four configured types, stable instance IDs and adjacent-death removal", verifyEnemyLifecycle(world))
	report.add("combat", "clamped health, circular contact, one-time death and weapon attribution", verifyCombat())
	views, err := verifyTileViews(world)
	report.add("tile_access", fmt.Sprintf("%d camera views use valid layer indices", views), err)
	contacts, slides, err := verifyWallContacts(world)
	report.add("wall_contacts", fmt.Sprintf("%d authored-wall approaches; %d clear sliding checks", contacts, slides), err)
	err = verifyTraversal(world, seed, steps)
	report.add("traversal_camera", fmt.Sprintf("5 spawn regions, %d player steps and %d enemy steps; placement and pixel alignment valid", 5*steps, 20*steps), err)
	return report
}

func verifyCombat() error {
	health := combat.NewHealth(10)
	first := health.Damage(combat.Attack{Base: 2, Multiplier: 2, Source: combat.Source{Weapon: combat.PebbleLauncher}})
	if first.Amount != 4 || health.Heal(20) != 4 {
		return fmt.Errorf("damage/healing clamping failed")
	}
	if !health.Damage(combat.Attack{Base: 20, Multiplier: 1, Source: combat.Source{Weapon: combat.RiverPulse}}).Killed || health.Kill() || health.Heal(10) != 0 || health.LastSource().Weapon != combat.RiverPulse {
		return fmt.Errorf("death or source tracking failed")
	}
	if !(combat.Circle{Radius: 6}).Overlaps(combat.Circle{X: 12, Radius: 6}) {
		return fmt.Errorf("combat circle contact failed")
	}
	return nil
}

func pngConfig(path string) (image.Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return image.Config{}, err
	}
	defer file.Close()
	config, _, err := image.DecodeConfig(file)
	return config, err
}

func frameFits(frame rl.Rectangle, config image.Config) bool {
	width := float32(math.Abs(float64(frame.Width)))
	return width > 0 && frame.Height > 0 && frame.X >= 0 && frame.Y >= 0 &&
		frame.X+width <= float32(config.Width) && frame.Y+frame.Height <= float32(config.Height) &&
		math.Mod(float64(frame.X), float64(width)) == 0 && math.Mod(float64(frame.Y), float64(frame.Height)) == 0
}

func verifyAtlases(world *map_maker.WorldMap) error {
	tiles, err := pngConfig(assets.TileAtlasPath)
	if err != nil {
		return err
	}
	if err := world.ValidateAtlas(tiles.Width, tiles.Height); err != nil {
		return err
	}
	players, err := pngConfig(assets.PlayerAtlasPath)
	if err != nil {
		return err
	}
	enemies, err := pngConfig(assets.EnemyAtlasPath)
	if err != nil {
		return err
	}
	for _, kind := range []entity.PlayerType{entity.Coyote, entity.Otter, entity.Mouse, entity.Rabbit} {
		player := entity.NewPlayer(0, 0, kind)
		for i := 0; i < 32; i++ {
			player.Update(0.125, rl.Vector2{X: -1}, world.Collision)
			if !frameFits(player.SourceFrame(), players) {
				return fmt.Errorf("player row %g has an invalid source frame: %+v", kind, player.SourceFrame())
			}
		}
	}
	target := entity.NewPlayer(900, 600, entity.Otter)
	for _, definition := range entity.EnemyDefinitions() {
		kind := definition.Kind
		enemy, err := entity.NewEnemy(0, 0, kind, target)
		if err != nil {
			return err
		}
		for i := 0; i < 32; i++ {
			enemy.Update(0.125, world.Collision)
			if !frameFits(enemy.SourceFrame(), enemies) {
				return fmt.Errorf("enemy %s has an invalid source frame: %+v", kind, enemy.SourceFrame())
			}
		}
	}
	return nil
}

func verifyTileViews(world *map_maker.WorldMap) (int, error) {
	views := 0
	for _, x := range []float32{-float32(world.MapWidth()), 0, 128, float32(world.MapWidth()) / 2, float32(world.MapWidth()), float32(world.MapWidth()) * 2} {
		for _, y := range []float32{-float32(world.MapHeight()), 0, 96, float32(world.MapHeight()) / 2, float32(world.MapHeight()), float32(world.MapHeight()) * 2} {
			for _, zoom := range []float32{0.25, 1, 4, 8} {
				for _, rotation := range []float32{0, 45} {
					camera := rl.NewCamera2D(rl.Vector2{X: screenWidth / 2, Y: screenHeight / 2}, rl.Vector2{X: x, Y: y}, rotation, zoom)
					view := map_maker.VisibleTiles(screenWidth, screenHeight, world.Width, world.Height, camera)
					if view.StartCol < 0 || view.StartRow < 0 || view.EndCol > world.Width || view.EndRow > world.Height || view.EndCol < view.StartCol || view.EndRow < view.StartRow {
						return views, fmt.Errorf("invalid tile range at target (%g,%g), zoom %g: %+v", x, y, zoom, view)
					}
					for _, layer := range *world.RenderTiles {
						for row := view.StartRow; row < view.EndRow; row++ {
							for col := view.StartCol; col < view.EndCol; col++ {
								index := row*world.Width + col
								if index < 0 || index >= len(layer.Tiles) {
									return views, fmt.Errorf("layer %q tile index %d out of bounds", layer.Name, index)
								}
							}
						}
					}
					views++
				}
			}
		}
	}
	return views, nil
}

func verifyWallContacts(world *map_maker.WorldMap) (int, int, error) {
	player := entity.NewPlayer(0, 0, entity.Otter)
	body := player.Collider
	contacts, slides := 0, 0
	for _, solid := range world.Collision.Solids {
		alignX := max(world.Collision.Bounds.X, min(solid.X+(solid.Width-body.Width)/2-body.X, world.Collision.Bounds.Right()-float32(player.Width)))
		alignY := max(world.Collision.Bounds.Y, min(solid.Y+(solid.Height-body.Height)/2-body.Y, world.Collision.Bounds.Bottom()-float32(player.Height)))
		for _, approach := range [][4]float32{
			{solid.X - body.X - body.Width - 2, alignY, solid.Width + 4, 0},
			{solid.Right() - body.X + 2, alignY, -solid.Width - 4, 0},
			{alignX, solid.Y - body.Y - body.Height - 2, 0, solid.Height + 4},
			{alignX, solid.Bottom() - body.Y + 2, 0, -solid.Height - 4},
		} {
			player.Position = rl.Vector2{X: approach[0], Y: approach[1]}
			if !world.Collision.CanPlace(player.SpriteBounds(), body) {
				continue
			}
			start := player.Position
			player.Move(approach[2], approach[3], world.Collision)
			if !world.Collision.CanPlace(player.SpriteBounds(), body) ||
				(player.Position.X-start.X == approach[2] && player.Position.Y-start.Y == approach[3]) {
				return contacts, slides, fmt.Errorf("wall approach at %+v did not stop safely", start)
			}
			contacts++
			before := player.Position
			if approach[2] != 0 {
				player.Move(0, 1, world.Collision)
			} else {
				player.Move(1, 0, world.Collision)
			}
			if !world.Collision.CanPlace(player.SpriteBounds(), body) {
				return contacts, slides, fmt.Errorf("sliding produced overlap")
			}
			if player.Position != before {
				slides++
			}
		}
	}
	if len(world.Collision.Solids) > 0 && (contacts == 0 || slides == 0) {
		return contacts, slides, fmt.Errorf("no clear wall approaches or sliding cases were exercised")
	}
	return contacts, slides, nil
}

func verifyTraversal(world *map_maker.WorldMap, seed int64, steps int) error {
	rng := rand.New(rand.NewSource(seed))
	directions := []rl.Vector2{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: -1}}
	for region, origin := range []rl.Vector2{
		{X: float32(world.MapWidth())/2 - 12, Y: float32(world.MapHeight())/2 - 12}, {},
		{X: float32(world.MapWidth()) - 24}, {Y: float32(world.MapHeight()) - 24},
		{X: float32(world.MapWidth()) - 24, Y: float32(world.MapHeight()) - 24},
	} {
		run := newRun(world)
		if run == nil {
			return fmt.Errorf("no valid player spawn")
		}
		config := run.spawner.Config()
		// Geometry stress tests keep actors alive; contact behavior has its own tests.
		run.player.Health = combat.NewHealth(1e9)
		config.MaxActive = 4
		if err := run.spawner.Configure(config); err != nil {
			return err
		}
		preferred := run.player.SpriteBounds()
		preferred.X, preferred.Y = origin.X, origin.Y
		spawn, ok := world.FindSpawn(preferred, run.player.Collider)
		if !ok {
			return fmt.Errorf("no valid spawn in region %d", region)
		}
		run.player.Position = rl.Vector2{X: spawn.X, Y: spawn.Y}
		for i, definition := range entity.EnemyDefinitions() {
			kind := definition.Kind
			enemy, err := entity.NewEnemy(spawn.X, spawn.Y, kind, run.player)
			if err != nil {
				return err
			}
			preferred := enemy.SpriteBounds()
			preferred.X += float32((i%2)*128 - 64)
			preferred.Y += float32((i/2)*128 - 64)
			position, ok := world.FindSpawn(preferred, enemy.Collider)
			if !ok {
				return fmt.Errorf("no valid enemy spawn in region %d", region)
			}
			if _, err := run.enemies.Spawn(kind, rl.Vector2{X: position.X, Y: position.Y}, world.Collision); err != nil {
				return err
			}
		}
		direction := directions[0]
		for step := 0; step < steps; step++ {
			if step%45 == 0 {
				direction = directions[rng.Intn(len(directions))]
			}
			run.Step(1.0/60, direction, world)
			if !world.Collision.CanPlace(run.player.SpriteBounds(), run.player.Collider) {
				return fmt.Errorf("seed %d region %d step %d: invalid player placement", seed, region, step)
			}
			if err := verifyCamera(run, world); err != nil {
				return fmt.Errorf("region %d step %d: %w", region, step, err)
			}
			for i, enemy := range run.enemies.Enemies() {
				if !world.Collision.CanPlace(enemy.SpriteBounds(), enemy.Collider) {
					return fmt.Errorf("seed %d region %d step %d: invalid enemy %d placement", seed, region, step, i)
				}
			}
		}
	}
	return nil
}

func verifyEnemyLifecycle(world *map_maker.WorldMap) error {
	run := newRun(world)
	if run == nil {
		return fmt.Errorf("no valid player spawn for enemy lifecycle check")
	}
	manager := run.enemies
	definitions := entity.EnemyDefinitions()
	spawned := make([]*entity.Enemy, 0, 6)
	for i := 0; i < 6; i++ {
		definition := definitions[i%len(definitions)]
		enemy, err := manager.Spawn(definition.Kind, run.player.Position, world.Collision)
		if err != nil {
			return err
		}
		if enemy.Kind != definition.Kind || enemy.Stats != definition.Stats || enemy.SourceFrame().Y != float32(definition.SpriteRow*24) {
			return fmt.Errorf("%s does not match its definition", definition.Name)
		}
		spawned = append(spawned, enemy)
	}
	spawned[1].MarkDead()
	spawned[2].MarkDead()
	spawned[4].MarkDead()
	manager.Update(1.0/60, world.Collision)
	if manager.RemoveDead() != 3 || manager.Len() != 3 {
		return fmt.Errorf("adjacent dead enemies were not removed correctly")
	}
	for i, want := range []entity.EnemyID{1, 4, 6} {
		if manager.Enemies()[i].ID != want || !manager.Enemies()[i].Alive() {
			return fmt.Errorf("survivor order or IDs changed")
		}
	}
	if manager.RemoveDead() != 0 {
		return fmt.Errorf("removing dead enemies twice must be harmless")
	}
	for _, enemy := range manager.Enemies() {
		enemy.MarkDead()
	}
	manager.RemoveDead()
	enemy, err := manager.Spawn(entity.Wolf, run.player.Position, world.Collision)
	if err != nil {
		return err
	}
	if enemy.ID != 7 {
		return fmt.Errorf("enemy instance ID was reused during a run")
	}
	return nil
}

func verifyCamera(run *Run, world *map_maker.WorldMap) error {
	view := map_maker.ViewBounds(screenWidth, screenHeight, run.camera)
	if float32(world.MapWidth()) >= view.Width && (view.X < 0 || view.Right() > float32(world.MapWidth())) {
		return fmt.Errorf("camera passes horizontal map bounds")
	}
	if float32(world.MapHeight()) >= view.Height && (view.Y < 0 || view.Bottom() > float32(world.MapHeight())) {
		return fmt.Errorf("camera passes vertical map bounds")
	}
	position := run.player.PixelPosition()
	x := (position.X-run.camera.Target.X)*run.camera.Zoom + run.camera.Offset.X
	y := (position.Y-run.camera.Target.Y)*run.camera.Zoom + run.camera.Offset.Y
	if x != float32(math.Round(float64(x))) || y != float32(math.Round(float64(y))) {
		return fmt.Errorf("rendered player is not aligned to screen pixels")
	}
	return nil
}
