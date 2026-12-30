import { Container, Graphics, Matrix, Mesh, MeshGeometry, Texture } from 'pixi.js';
import { LayerKind, type Layer, type Vector2 } from '../../../proto/screens/v1/state_pb';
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
  graphics.alpha = layer.opacity;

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
 * Puts path layers that are drawn right after each other and look the same, apart from their width, together:
 * each run is drawn as one. Every other layer is a run of its own.
 */
export function pathRuns(layers: Layer[]): Layer[][] {
  const runs: Layer[][] = [];
  for (const layer of layers) {
    const run = runs.at(-1);
    if (run && sameStrip(run[0], layer)) run.push(layer);
    else runs.push([layer]);
  }

  return runs;
}

function sameStrip(a: Layer, b: Layer): boolean {
  return (
    a.kind === LayerKind.PATH &&
    b.kind === LayerKind.PATH &&
    !!a.asset?.url &&
    a.asset.url === b.asset?.url &&
    a.color === b.color &&
    a.opacity === b.opacity
  );
}

/** The segments of a path layer in map pixels, without those of no length. */
function segmentsOf(layer: Layer, space: MapSpace) {
  const points = layer.point.map((p) => ({ x: space.x(p.x), y: space.y(p.y) }));
  const segments = points.map((from, i) => ({ from, to: points[i + 1] ?? points[0] }));
  if (!layer.loop) segments.pop();

  return segments.filter(({ from, to }) => from.x !== to.x || from.y !== to.y);
}

/**
 * Draws a run of path layers in map pixels: a strip of their texture along each segment, as wide as the layer
 * says and tiled along its length, or else lines in the flat colour.
 */
export async function createPathLayer(
  run: Layer[],
  space: MapSpace,
  textures: TextureCache
): Promise<Container> {
  const [first] = run;
  const texture = await textures.load(first.asset);
  if (!texture) {
    const root = new Container({ label: first.id });
    root.alpha = first.opacity;
    for (const layer of run) {
      const points = layer.point.flatMap((p) => [space.x(p.x), space.y(p.y)]);
      const line = new Graphics().poly(points, layer.loop);
      line.stroke({
        width: layer.width * space.cell,
        color: tintOf(layer.color),
        join: 'round',
        cap: 'round'
      });
      root.addChild(line);
    }

    return root;
  }

  return createStrips(run, space, repeating(texture));
}

/** One mesh with a quad for every segment of the run, so all of them are one draw call. */
function createStrips(run: Layer[], space: MapSpace, texture: Texture): Container {
  const positions: number[] = [];
  const uvs: number[] = [];
  const indices: number[] = [];

  for (const layer of run) {
    const thickness = layer.width * space.cell;
    const scale = thickness / texture.height;
    for (const { from, to } of segmentsOf(layer, space)) {
      const length = Math.hypot(to.x - from.x, to.y - from.y);
      // Half the thickness, at a right angle to the segment
      const x = ((from.y - to.y) / length) * (thickness / 2);
      const y = ((to.x - from.x) / length) * (thickness / 2);
      const u = length / (texture.width * scale);
      const corner = positions.length / 2;

      positions.push(from.x - x, from.y - y, to.x - x, to.y - y);
      positions.push(to.x + x, to.y + y, from.x + x, from.y + y);
      uvs.push(0, 0, u, 0, u, 1, 0, 1);
      indices.push(corner, corner + 1, corner + 2, corner, corner + 2, corner + 3);
    }
  }
  if (indices.length === 0) return new Container({ label: run[0].id });

  const geometry = new MeshGeometry({
    positions: new Float32Array(positions),
    uvs: new Float32Array(uvs),
    indices: new Uint32Array(indices)
  });
  const mesh = new Mesh({ geometry, texture, label: run[0].id });
  mesh.tint = tintOf(run[0].color);
  mesh.alpha = run[0].opacity;
  // Destroying a mesh leaves its geometry, and views are built again for every new state
  mesh.once('destroyed', () => geometry.destroy(true));

  return mesh;
}
