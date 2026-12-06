import { Container, Graphics, Matrix, Texture, TilingSprite } from 'pixi.js';
import type { Layer, Vector2 } from '../../../proto/screens/v1/state_pb';
import type { MapSpace } from './layer';
import type { TextureCache } from './textures';

/** Converts the hex color code of the state to a Pixi color, white when there is none. */
export function tintOf(color: string): string {
  return color || '#ffffff';
}

/** Lets a texture repeat, so it can be tiled over an area. Textures are shared, so this is idempotent. */
function repeating(texture: Texture): Texture {
  texture.source.style.addressMode = 'repeat';

  return texture;
}

/** Pixels of the map one texture pixel covers: the texture is authored for `texelsPerCell` pixels per cell. */
function textureScale(layer: Layer, space: MapSpace): number {
  return layer.texelsPerCell > 0 ? space.cell / layer.texelsPerCell : 1;
}

function mapPoints(points: Vector2[], space: MapSpace): number[] {
  return points.flatMap((p) => [space.x(p.x), space.y(p.y)]);
}

/**
 * Draws a polygon layer in map pixels: its texture tiled over the polygon (anchored to the map, so
 * neighbouring polygons line up), or else a flat colour. Holes are cut out of it.
 */
export async function createPolygonLayer(
  layer: Layer,
  space: MapSpace,
  textures: TextureCache
): Promise<Graphics> {
  const texture = await textures.load(layer.asset);
  const graphics = new Graphics({ label: layer.id });
  graphics.alpha = layer.opacity || 1;

  graphics.poly(mapPoints(layer.point, space));
  if (texture) {
    const scale = textureScale(layer, space);
    graphics.fill({
      texture: repeating(texture),
      color: tintOf(layer.color),
      textureSpace: 'global',
      matrix: new Matrix().scale(scale, scale)
    });
  } else {
    graphics.fill({ color: tintOf(layer.color) });
  }
  for (const hole of layer.hole) {
    graphics.poly(mapPoints(hole.point, space)).cut();
  }

  return graphics;
}

/**
 * Draws a path layer in map pixels: a strip of its texture along each segment, as wide as the layer says
 * and tiled along its length, or else a line in the flat colour.
 */
export async function createPathLayer(
  layer: Layer,
  space: MapSpace,
  textures: TextureCache
): Promise<Container> {
  const root = new Container({ label: layer.id });
  root.alpha = layer.opacity || 1;

  const points = layer.point.map((p) => ({ x: space.x(p.x), y: space.y(p.y) }));
  const thickness = layer.width * space.cell;
  const segments = points.map((from, i) => ({ from, to: points[i + 1] ?? points[0] }));
  if (!layer.loop) segments.pop();

  const texture = await textures.load(layer.asset);
  if (!texture) {
    const line = new Graphics().poly(
      points.flatMap((p) => [p.x, p.y]),
      layer.loop
    );
    line.stroke({ width: thickness, color: tintOf(layer.color), join: 'round', cap: 'round' });
    root.addChild(line);

    return root;
  }

  const scale = thickness / texture.height;
  for (const { from, to } of segments) {
    const length = Math.hypot(to.x - from.x, to.y - from.y);
    if (length === 0) continue;

    const strip = new TilingSprite({
      texture: repeating(texture),
      width: length,
      height: thickness,
      tint: tintOf(layer.color)
    });
    strip.tileScale.set(scale);
    strip.anchor.set(0, 0.5);
    strip.position.set(from.x, from.y);
    strip.rotation = Math.atan2(to.y - from.y, to.x - from.x);
    root.addChild(strip);
  }

  return root;
}
