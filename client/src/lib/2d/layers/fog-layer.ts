import { Container, Graphics, Sprite, Text, Texture } from 'pixi.js';
import type { Fog, Room, Vector2 } from '../../../proto/screens/v1/state_pb';
import type { MapSpace, ScreenSize } from './layer';

/** The longest side of the canvas the fog is painted on: it has no detail that needs more. */
const MAX_TEXTURE_SIZE = 2048;
/** How see-through the fog is for the GM. */
const GM_ALPHA = 0.55;

/**
 * Paints the fog of war in map pixels: black over the map and a margin around it, with the fog's shapes applied in
 * order. Undefined while the fog is off.
 */
export function createFogLayer(
  fog: Fog | undefined,
  space: MapSpace,
  map: ScreenSize
): Sprite | undefined {
  if (!fog?.enabled || map.width <= 0 || map.height <= 0) return undefined;

  // A map's size on every side, so scenery sticking out of it and a zoomed out view stay covered
  const width = map.width * 3;
  const height = map.height * 3;
  const scale = Math.min(1, MAX_TEXTURE_SIZE / Math.max(width, height));

  const canvas = document.createElement('canvas');
  canvas.width = Math.ceil(width * scale);
  canvas.height = Math.ceil(height * scale);
  const context = canvas.getContext('2d');
  if (!context) return undefined;

  context.scale(scale, scale);
  context.fillStyle = '#000000';
  context.fillRect(0, 0, width, height);
  context.translate(map.width, map.height);
  for (const shape of fog.shape) {
    context.globalCompositeOperation = shape.reveal ? 'destination-out' : 'source-over';
    context.beginPath();
    for (const p of shape.point) context.lineTo(space.x(p.x), space.y(p.y));
    context.closePath();
    context.fill('evenodd');
  }

  const texture = Texture.from(canvas, true);
  const sprite = new Sprite(texture);
  sprite.label = 'fog';
  sprite.position.set(-map.width, -map.height);
  sprite.setSize(width, height);
  sprite.alpha = fog.editable ? GM_ALPHA : 1;
  sprite.on('destroyed', () => texture.destroy(true));

  return sprite;
}

/** The outlines the GM draws with: the rooms that can be picked, and the polygon being drawn. */
export function createFogGuides(
  rooms: Room[],
  draft: { x: number; y: number }[],
  space: MapSpace
): Container {
  const root = new Container({ label: 'fog-guides' });
  const lines = new Graphics();
  root.addChild(lines);

  const corners = (points: Vector2[] | { x: number; y: number }[]) =>
    points.flatMap((p) => [space.x(p.x), space.y(p.y)]);

  for (const room of rooms) {
    lines.poly(corners(room.point)).stroke({ width: space.cell * 0.06, color: '#facc15' });
    const name = new Text({
      text: room.name || room.id,
      style: { fontSize: space.cell * 0.4, fill: '#facc15' }
    });
    name.anchor.set(0.5);
    const center = room.point.reduce((sum, p) => ({ x: sum.x + p.x, y: sum.y + p.y }), {
      x: 0,
      y: 0
    });
    name.position.set(space.x(center.x / room.point.length), space.y(center.y / room.point.length));
    root.addChild(name);
  }

  if (draft.length > 0) {
    lines.poly(corners(draft), false).stroke({ width: space.cell * 0.06, color: '#38bdf8' });
    for (const p of draft)
      lines.circle(space.x(p.x), space.y(p.y), space.cell * 0.1).fill('#38bdf8');
  }

  return root;
}
