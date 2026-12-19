package state

import (
	"github.com/DaanV2/mechanus/server/engine/scenes"
	"github.com/DaanV2/mechanus/server/pkg/math/vectors"
)

// Layer represents a rendering layer. Which fields apply depends on its kind.
type Layer struct {
	ID   string              `json:"id"`   // Unique identifier for the layer within the screen
	Kind scenes.MapLayerKind `json:"kind"` // Image or entities

	// [scenes.MapLayerImage]
	Asset    *Asset            `json:"asset,omitempty"`   // The image
	Position vectors.Vector2D  `json:"position,omitzero"` // Top left corner in grid units, from the map's origin
	Size     *vectors.Vector2D `json:"size,omitempty"`    // Size in grid units, nil for the image's natural size
	Opacity  float64           `json:"opacity,omitempty"` // Value between 0.0 (invisible) and 1.0 (opaque)

	// [scenes.MapLayerPolygon] and [scenes.MapLayerPath], with Asset, Opacity and Color as the tint
	Points        []vectors.Vector2D   `json:"points,omitempty"`          // Corners or points of the line, in grid units from the map's origin
	Holes         [][]vectors.Vector2D `json:"holes,omitempty"`           // Polygon: areas cut out of it
	Color         string               `json:"color,omitempty"`           // Hex color code, the fill without an asset, else a tint
	TexelsPerCell float64              `json:"texels_per_cell,omitempty"` // Texture pixels per grid cell, zero for the cell size of the map
	Width         float64              `json:"width,omitempty"`           // Path: thickness in grid units
	Loop          bool                 `json:"loop,omitempty"`            // Path: the last point connects to the first

	// [scenes.MapLayerEntities]
	Entities       map[string]*Entity `json:"entities,omitempty"`        // Map of entity IDs to Entity objects
	InstanceGroups []*InstanceGroup   `json:"instance_groups,omitempty"` // One asset drawn at many positions
}

// InstanceGroup is one asset drawn at many positions.
type InstanceGroup struct {
	ID        string            `json:"id"`        // Unique identifier for the group within the layer
	Asset     *Asset            `json:"asset"`     // Image of every instance
	Size      vectors.Vector2D  `json:"size"`      // Size of every instance in grid units
	Instances []scenes.Instance `json:"instances"` // The positions, in grid units
}
