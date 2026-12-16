package map_maker

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"otter-survival/assets"
	"otter-survival/collision"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	rectWidth      = 16
	rectHeight     = 16
	DefaultMapPath = "assets/map/tideline_ruins_map.tmj"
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
	view := VisibleTiles(width, height, mapWidth, mapHeight, camera)
	for row := view.StartRow; row < view.EndRow; row++ {
		for col := view.StartCol; col < view.EndCol; col++ {
			index := row*mapWidth + col
			worldX := col * rectWidth
			worldY := row * rectHeight
			if r.Tiles[index].empty {
				continue
			}

			drawTile(r.Tiles[index], worldX, worldY)
		}
	}
}

func drawTile(tile Tile, worldX, worldY int) {
	rl.DrawTexturePro(
		assets.GTextures["atlas"],
		tile.tileSrc,
		rl.NewRectangle(float32(worldX), float32(worldY), rectWidth, rectHeight),
		rl.Vector2{},
		0,
		rl.White,
	)
}

type positionedTile struct {
	tile Tile
	x, y int
}

type DepthProp struct {
	BaseY int
	tiles []positionedTile
}

func (p DepthProp) Render() {
	for _, tile := range p.tiles {
		drawTile(tile.tile, tile.x, tile.y)
	}
}

// collectDepthProps moves the tiles covered by each authored rectangle into one draw item.
func collectDepthProps(layers []RenderTiles, markers []Object, width, height int) ([]DepthProp, error) {
	props := make([]DepthProp, 0, len(markers))
	for _, marker := range markers {
		bounds := collision.Rect{Width: float32(width * rectWidth), Height: float32(height * rectHeight)}
		if !marker.axisAlignedRectangle() || !bounds.Contains(marker.rect()) ||
			math.Mod(float64(marker.X), rectWidth) != 0 || math.Mod(float64(marker.Y), rectHeight) != 0 ||
			math.Mod(float64(marker.Width), rectWidth) != 0 || math.Mod(float64(marker.Height), rectHeight) != 0 {
			return nil, fmt.Errorf("depth prop %d (%s) must be a tile-aligned rectangle inside the map", marker.Id, marker.Name)
		}

		prop := DepthProp{BaseY: int(marker.Y + marker.Height)}
		for _, layer := range layers {
			if layer.Name != "Objects" && layer.Name != "Foreground" {
				continue
			}
			for y := int(marker.Y); y < prop.BaseY; y += rectHeight {
				for x := int(marker.X); x < int(marker.X+marker.Width); x += rectWidth {
					index := (y/rectHeight)*width + x/rectWidth
					tile := layer.Tiles[index]
					if tile.empty {
						continue
					}
					prop.tiles = append(prop.tiles, positionedTile{tile: tile, x: x, y: y})
					layer.Tiles[index] = Tile{empty: true}
				}
			}
		}
		if len(prop.tiles) == 0 {
			return nil, fmt.Errorf("depth prop %d (%s) covers no tiles", marker.Id, marker.Name)
		}
		props = append(props, prop)
	}
	sort.SliceStable(props, func(i, j int) bool {
		return props[i].BaseY < props[j].BaseY
	})
	return props, nil
}

type tileMap struct {
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	TileWidth   int    `json:"tilewidth"`
	TileHeight  int    `json:"tileheight"`
	Infinite    bool   `json:"infinite"`
	Orientation string `json:"orientation"`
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
	Id       int             `json:"id"`
	Name     string          `json:"name"`
	Type     string          `json:"type"`
	X        float32         `json:"x"`
	Y        float32         `json:"y"`
	Width    float32         `json:"width"`
	Height   float32         `json:"height"`
	Rotation float32         `json:"rotation"`
	Visible  bool            `json:"visible"`
	Ellipse  bool            `json:"ellipse"`
	Point    bool            `json:"point"`
	Polygon  json.RawMessage `json:"polygon"`
	Polyline json.RawMessage `json:"polyline"`
	Text     json.RawMessage `json:"text"`
	GID      uint32          `json:"gid"`
	Template string          `json:"template"`
}

func (o Object) rect() collision.Rect {
	return collision.Rect{X: o.X, Y: o.Y, Width: o.Width, Height: o.Height}
}

func (o Object) axisAlignedRectangle() bool {
	return o.Rotation == 0 && !o.Ellipse && !o.Point && o.GID == 0 && o.Template == "" &&
		len(o.Polygon) == 0 && len(o.Polyline) == 0 && len(o.Text) == 0
}

func solidFromObject(o Object, bounds collision.Rect) (collision.Rect, error) {
	if !o.axisAlignedRectangle() || !bounds.Contains(o.rect()) {
		return collision.Rect{}, fmt.Errorf("solid %d (%s) must be an unrotated rectangle inside the map", o.Id, o.Name)
	}
	return o.rect(), nil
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
	Collision   collision.World
	DepthProps  []DepthProp
}

func (m *WorldMap) MapWidth() int {
	return m.Width * m.TileWidth
}

func (m *WorldMap) MapHeight() int {
	return m.Height * m.TileHeight
}

func LoadMap() *WorldMap {
	world, err := ReadMap(DefaultMapPath)
	if err != nil {
		fmt.Println(err)
	}
	return world
}

// ReadMap performs CPU-only loading and returns errors to both the game and CLI.
func ReadMap(path string) (*WorldMap, error) {
	byteValue, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read map: %w", err)
	}

	var m tileMap

	// we unmarshal our byteArray which contains our
	// jsonFile's content into 'users' which we defined above
	err = json.Unmarshal(byteValue, &m)
	if err != nil {
		return nil, fmt.Errorf("decode map: %w", err)
	}
	if m.Width <= 0 || m.Height <= 0 || m.Width > 4096 || m.Height > 4096 ||
		m.Width*m.Height > 1_000_000 || m.Infinite || m.Orientation != "orthogonal" ||
		m.TileWidth != rectWidth || m.TileHeight != rectHeight {
		return nil, errors.New("map must be finite and orthogonal, with positive dimensions, at most 1,000,000 tiles, and 16x16 tiles")
	}

	var result []RenderTiles
	bounds := collision.Rect{Width: float32(m.Width * m.TileWidth), Height: float32(m.Height * m.TileHeight)}
	var solids []collision.Rect
	var depthMarkers []Object
	for _, layer := range m.Layers {
		switch layer := layer.(type) {
		case *TileLayer:
			if len(layer.Data) != m.Width*m.Height {
				return nil, fmt.Errorf("layer %q has %d tiles, expected %d", layer.Name, len(layer.Data), m.Width*m.Height)
			}
			tiles := make([]Tile, len(layer.Data))
			for index, id := range layer.Data {
				if id < 0 || uint64(id) > 0x0FFFFFFF {
					return nil, fmt.Errorf("layer %q tile %d: flipped or invalid GIDs are not supported", layer.Name, index)
				}
				if id == 0 {
					tiles[index] = Tile{empty: true}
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
			if layer.Name == "DepthProps" {
				depthMarkers = append(depthMarkers, layer.Objects...)
				continue
			}
			if layer.Name != "Collision" {
				continue
			}
			for _, object := range layer.Objects {
				solid, err := solidFromObject(object, bounds)
				if err != nil {
					return nil, err
				}
				solids = append(solids, solid)
			}
		}

	}

	depthProps, err := collectDepthProps(result, depthMarkers, m.Width, m.Height)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, errors.New("map has no tile layers")
	}
	return &WorldMap{
		Width:       m.Width,
		Height:      m.Height,
		TileWidth:   m.TileWidth,
		TileHeight:  m.TileHeight,
		RenderTiles: &result,
		Collision:   collision.World{Bounds: bounds, Solids: solids},
		DepthProps:  depthProps,
	}, nil
}
