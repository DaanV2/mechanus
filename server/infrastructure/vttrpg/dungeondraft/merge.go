package dungeondraft

import (
	"fmt"
	"math"
	"path"
	"slices"
	"strings"

	"github.com/DaanV2/mechanus/server/engine/scenes"
)

// mergeEntities joins the entities layers that are drawn right after each other, so what they hold of one texture is
// drawn together. The map looks the same: see [joinGroups].
func mergeEntities(layers []scenes.MapLayer) []scenes.MapLayer {
	result := make([]scenes.MapLayer, 0, len(layers))
	for i := range layers {
		layer := layers[i]
		last := len(result) - 1
		if last >= 0 && layer.Kind == scenes.MapLayerEntities && result[last].Kind == scenes.MapLayerEntities &&
			layer.Group == result[last].Group && layer.Hidden == result[last].Hidden {
			result[last].InstanceGroups = joinGroups(result[last].InstanceGroups, layer.InstanceGroups)

			continue
		}
		result = append(result, layer)
	}

	return result
}

// joinGroups draws the groups of above over those of below. A group joins the last one of below with its texture,
// which draws it under the groups that came after that one. When it overlaps one of those it stays a group of its own,
// so what is on top stays on top.
func joinGroups(below, above []scenes.InstanceGroup) []scenes.InstanceGroup {
	for i := range above {
		group := above[i]
		at := -1
		for j := range below {
			if below[j].Asset == group.Asset {
				at = j
			}
		}
		if at >= 0 && !slices.ContainsFunc(below[at+1:], func(over scenes.InstanceGroup) bool { return overlap(&over, &group) }) {
			below[at].Instances = append(below[at].Instances, group.Instances...)

			continue
		}
		// The number keeps the id unique within the layer
		group.ID = fmt.Sprintf("%s-%d", strings.TrimSuffix(path.Base(group.Asset), path.Ext(group.Asset)), len(below))
		below = append(below, group)
	}

	return below
}

// overlap tells whether an instance of one group covers part of an instance of the other.
func overlap(a, b *scenes.InstanceGroup) bool {
	for _, i := range a.Instances {
		ax, ay, aw, ah := bounds(a, &i)
		for _, j := range b.Instances {
			bx, by, bw, bh := bounds(b, &j)
			if math.Abs(ax-bx) < aw+bw && math.Abs(ay-by) < ah+bh {
				return true
			}
		}
	}

	return false
}

// bounds is the box around an instance as it is drawn, scaled and rotated: its center and half its size, in cells.
func bounds(group *scenes.InstanceGroup, instance *scenes.Instance) (x, y, halfWidth, halfHeight float64) {
	w, h := group.Size.X/2, group.Size.Y/2
	x, y = instance.X+w, instance.Y+h
	if instance.Scale != nil {
		w, h = w*instance.Scale.X, h*instance.Scale.Y
	}
	sin, cos := math.Sincos(instance.Rotation * math.Pi / 180)

	return x, y, math.Abs(cos)*w + math.Abs(sin)*h, math.Abs(sin)*w + math.Abs(cos)*h
}
