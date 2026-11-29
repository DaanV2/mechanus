package uvtt

// MapData is the content of a Universal VTT file. Coordinates and sizes are measured in squares.
type MapData struct {
	Format             float64     `json:"format"`
	Image              []byte      `json:"image"` // Image of the map, base64 encoded in the file
	Resolution         Resolution  `json:"resolution"`
	LineOfSight        [][]Vector2 `json:"line_of_sight"`
	ObjectsLineOfSight [][]Vector2 `json:"objects_line_of_sight"`
	Portals            []Portal    `json:"portals"`
	Environment        Environment `json:"environment"`
	Lights             []Light     `json:"lights"`
}

// Resolution is the size of the map and its image.
type Resolution struct {
	// MapOrigin stores the origin meassured in squares
	MapOrigin Vector2 `json:"map_origin"`
	// MapSize stores the size meassured in squares
	MapSize Vector2 `json:"map_size"`
	// PixelsPerGrid stores the amount of pixels per square
	PixelsPerGrid float64 `json:"pixels_per_grid"`
}

// Portal is a door or window.
type Portal struct {
	Position     Vector2   `json:"position"`
	Bounds       []Vector2 `json:"bounds"`
	Rotation     float64   `json:"rotation"` // Rotation is meassured in radians
	Closed       bool      `json:"closed"`
	Freestanding bool      `json:"freestanding"`
}

// Environment is the lighting of the map as a whole.
type Environment struct {
	BakedLighting bool   `json:"baked_lighting"`
	AmbientLight  string `json:"ambient_light"` // AmbientLight stores the hex colour code, as aarrggbb
}

// Light is a light source on the map.
type Light struct {
	Position  Vector2 `json:"position"`
	Range     float64 `json:"range"`
	Intensity float64 `json:"intensity"`
	Color     string  `json:"color"`   // Color stores the hex code of the light, as aarrggbb
	Shadows   bool    `json:"shadows"` // Whenever or not the light should produce shadows
}

// Vector2 is a point or size.
type Vector2 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}
