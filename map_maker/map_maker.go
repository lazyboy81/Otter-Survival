package map_maker

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"otter-survival/assets"
	"otter-survival/entity"
	"otter-survival/util"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	rectWidth  = 16
	rectHeight = 16
)

type Tile struct {
	tileSrc rl.Rectangle
	empty   bool
}

type RenderTiles struct {
	Id    int
	Name  string
	Tiles []Tile
}

func (r *RenderTiles) RenderBasedOnViewport(width, height, mapWidth, mapHeight int, camera rl.Camera2D) {
	topLeft := rl.GetScreenToWorld2D(rl.NewVector2(0, 0), camera)
	bottomRight := rl.GetScreenToWorld2D(rl.NewVector2(float32(width), float32(height)), camera)

	startCol := math.Floor(float64(topLeft.X / rectWidth))
	startRow := math.Floor(float64(topLeft.Y / rectHeight))

	endCol := math.Ceil(float64(bottomRight.X / rectWidth))
	endRow := math.Ceil(float64(bottomRight.Y / rectHeight))

	sC := util.Clamp(startCol, 0, float64(mapWidth))
	sR := util.Clamp(startRow, 0, float64(mapHeight))

	eC := util.Clamp(endCol, 0, float64(mapWidth))
	eR := util.Clamp(endRow, 0, float64(mapHeight))

	for row := sR; row < eR; row++ {
		for col := sC; col < eC; col++ {
			index := row*mapWidth + col
			worldX := col * rectWidth
			worldY := row * rectWidth
			if r.Tiles[index].empty {
				continue
			}

			rl.DrawTexturePro(
				assets.GTextures["atlas"],
				r.Tiles[index].tileSrc,
				rl.NewRectangle(float32(worldX), float32(worldY), rectWidth, rectHeight),
				rl.NewVector2(0, 0),
				0,
				rl.White,
			)
		}
	}
}

type tileMap struct {
	Width      int `json:"width"`
	Height     int `json:"height"`
	TileWidth  int `json:"tilewidth"`
	TileHeight int `json:"tileheight"`
	// some kind of polymorphic deserialization
	Layers    []any             `json:"-"`
	RawLayers []json.RawMessage `json:"layers"`
}

type Layer struct {
	Id      int    `json:"id"`
	Name    string `json:"name"`
	Type    string `json:"type"`
	Visible bool   `json:"visible"`
}

type TileLayer struct {
	Layer       // struct embedding, so we see everything Layer has in TileLayer
	Data  []int `json:"data"`
}

type ObjectGroup struct {
	Layer   // struct embedding, so we see everything Layer has in ObjectGroup
	Objects []Object
}

type Object struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Rotation int    `json:"rotation"`
	Visible  bool   `json:"visible"`
}

func (m *tileMap) UnmarshalJSON(b []byte) error {
	type maps tileMap
	err := json.Unmarshal(b, (*maps)(m))
	if err != nil {
		return err
	}

	for _, raw := range m.RawLayers {
		var l Layer
		err = json.Unmarshal(raw, &l)
		if err != nil {
			return err
		}

		var i interface{}
		switch l.Type {
		case "tilelayer":
			i = &TileLayer{}
		case "objectgroup":
			i = &ObjectGroup{}
		default:
			return errors.New("unknown layer type")
		}

		err = json.Unmarshal(raw, i)
		if err != nil {
			return err
		}
		m.Layers = append(m.Layers, i)
	}

	return nil
}

func (m *tileMap) MarshalJSON() ([]byte, error) {
	type maps tileMap
	if m.Layers != nil {
		for _, v := range m.Layers {
			b, err := json.Marshal(v)
			if err != nil {
				return nil, err
			}
			m.RawLayers = append(m.RawLayers, b)
		}
	}
	return json.Marshal((*maps)(m))
}

type WorldMap struct {
	Width       int
	Height      int
	TileWidth   int
	TileHeight  int
	RenderTiles *[]RenderTiles
	Objects     *[]entity.GameObject
}

func (m *WorldMap) MapWidth() int {
	return m.Width * m.TileWidth
}

func (m *WorldMap) MapHeight() int {
	return m.Height * m.TileHeight
}

func LoadMap() *WorldMap {
	tmjFile, err := os.Open("assets/map/tideline_ruins_map.tmj")
	if err != nil {
		fmt.Println(err)
		return nil
	}

	defer tmjFile.Close()

	byteValue, err := io.ReadAll(tmjFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return nil
	}

	var m tileMap

	// we unmarshal our byteArray which contains our
	// jsonFile's content into 'users' which we defined above
	err = json.Unmarshal(byteValue, &m)
	if err != nil {
		fmt.Println("Error unmarshalling JSON:", err)
		return nil
	}

	var result []RenderTiles
	var objects []entity.GameObject
	for _, layer := range m.Layers {
		switch layer := layer.(type) {
		case *TileLayer:
			tiles := make([]Tile, len(layer.Data))
			for index, id := range layer.Data {
				if id == 0 {
					tiles = append(tiles, Tile{empty: true})
					continue
				}

				tileId := id - 1

				srcX := (tileId % 18) * m.TileWidth
				srcY := (tileId / 18) * m.TileHeight

				rect := rl.NewRectangle(float32(srcX), float32(srcY), float32(m.TileWidth), float32(m.TileHeight))
				tiles[index] = Tile{tileSrc: rect}
			}

			result = append(result, RenderTiles{
				Id:    layer.Id,
				Name:  layer.Name,
				Tiles: tiles,
			})
		case *ObjectGroup:
			objects = make([]entity.GameObject, len(layer.Objects))
			for index, object := range layer.Objects {
				objects[index] = entity.GameObject{
					Entity: entity.Entity{
						Position: rl.NewVector2(float32(object.X), float32(object.Y)),
						Width:    object.Width,
						Height:   object.Height,
					},
					IsSolid:    true,  // all our objects are solid
					Collidable: true,  // all our objects are collidable
					Consumable: false, // all our objects are not consumable, we will use this for chests and sorts
					OnCollide: func(g *entity.GameObject, target *entity.Entity) {
						objectIsToTheRightOfTarget := g.Position.X > target.Position.X+float32(target.Width)
						objectIsToTheLeftOfTarget := g.Position.X+float32(g.Width) > target.Position.X
						objectIsBelowTarget := g.Position.Y > target.Position.Y+float32(target.Height)
						objectIsAboveTarget := g.Position.Y+float32(g.Height) > target.Position.Y

						if !objectIsToTheRightOfTarget {
							target.Position.X = g.Position.X - float32(target.Width) - 1
						} else if !objectIsToTheLeftOfTarget {
							target.Position.X = g.Position.X + float32(g.Width) + 1
						}

						if !objectIsBelowTarget {
							target.Position.Y = g.Position.Y - float32(target.Height) - 1
						} else if !objectIsAboveTarget {
							target.Position.Y = g.Position.Y + float32(g.Height) + 1
						}
					},
					OnConsume: nil,
				}
			}
		}

	}

	return &WorldMap{
		Width:       m.Width,
		Height:      m.Height,
		TileWidth:   m.TileWidth,
		TileHeight:  m.TileHeight,
		RenderTiles: &result,
		Objects:     &objects,
	}
}
