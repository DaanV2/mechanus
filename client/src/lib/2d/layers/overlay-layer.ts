import { conditionIcon } from '#lib/conditions.ts';
import { Container, Graphics, Sprite, Text } from 'pixi.js';
import {
  OverlayKind,
  ViewKind,
  type Entity,
  type ScreenState
} from '../../../proto/screens/v1/state_pb';
import type { ScreenSize, ViewContent } from './layer';
import type { TextureCache } from './textures';

const MARGIN = 16;
const PADDING = 12;
const FONT_SIZE = 20;
const PORTRAIT = 48;
const BAR_WIDTH = 140;

/**
 * Draws the view's overlays on top of it, in screen pixels. The `entities` overlay shows the visible entities with
 * their portrait, bars and conditions; the `initiative` tracker and custom components have nothing to show yet.
 */
export async function createOverlays(
  state: ScreenState | undefined,
  textures: TextureCache
): Promise<ViewContent> {
  const root = new Container({ label: 'overlays' });
  const layouts: ((screen: ScreenSize) => void)[] = [];

  for (const overlay of state?.view?.overlay ?? []) {
    if (overlay.kind !== OverlayKind.ENTITIES) continue;

    const entities = overlayEntities(state);
    if (entities.length === 0) continue;

    const panel = await createEntityList(entities, textures);
    root.addChild(panel);
    layouts.push((screen) => {
      // Smaller when there are more entities than fit
      panel.scale.set(1);
      panel.scale.set(Math.min(1, (screen.height - MARGIN * 2) / panel.height));
      panel.position.set(screen.width - panel.width - MARGIN, MARGIN);
    });
  }

  return { root, layout: (screen) => layouts.forEach((layout) => layout(screen)) };
}

/**
 * The entities the overlay lists. On a battle map those of its layers, as fog takes tokens from them; other views
 * get their own list.
 */
function overlayEntities(state: ScreenState | undefined): Entity[] {
  if (state?.view?.kind !== ViewKind.BATTLEMAP) return state?.view?.roster ?? [];

  return state.layer.flatMap((layer) => layer.entity);
}

async function createEntityList(entities: Entity[], textures: TextureCache): Promise<Container> {
  const panel = new Container({ label: 'entities' });
  const rows = await Promise.all(entities.map((entity) => createRow(entity, textures)));

  let y = PADDING;
  for (const row of rows) {
    row.position.set(PADDING, y);
    y += Math.max(PORTRAIT, row.height) + PADDING;
  }
  const width = Math.max(...rows.map((row) => row.width));

  const background = new Graphics()
    .roundRect(0, 0, width + PADDING * 2, y, 8)
    .fill({ color: '#000000', alpha: 0.7 });
  panel.addChild(background, ...rows);

  return panel;
}

/** One entity: its portrait, and next to it the name, the conditions and the bars. */
async function createRow(entity: Entity, textures: TextureCache): Promise<Container> {
  const row = new Container({ label: entity.id });

  const texture = await textures.load(entity.asset);
  // A video token has no still portrait of its own, it is drawn like any other texture
  if (texture) {
    const portrait = new Sprite(texture);
    portrait.setSize(PORTRAIT, PORTRAIT);
    row.addChild(portrait);
  } else {
    const disc = new Graphics().circle(PORTRAIT / 2, PORTRAIT / 2, PORTRAIT / 2).fill('#737373');
    const initial = new Text({
      text: entity.name.charAt(0).toUpperCase(),
      style: { fontSize: FONT_SIZE, fill: '#ffffff' }
    });
    initial.anchor.set(0.5);
    initial.position.set(PORTRAIT / 2, PORTRAIT / 2);
    row.addChild(disc, initial);
  }

  const x = PORTRAIT + PADDING;
  const conditions = entity.condition
    .map((c) => `${conditionIcon(c.icon)}${c.rounds > 0 ? c.rounds : ''}`)
    .join(' ');
  const name = new Text({
    text: conditions ? `${entity.name}  ${conditions}` : entity.name,
    style: { fontSize: FONT_SIZE, fill: '#ffffff' }
  });
  name.position.set(x, 0);
  row.addChild(name);

  let y = name.height + 4;
  for (const bar of entity.bar) {
    const full = bar.max > 0 ? Math.min(1, Math.max(0, bar.current / bar.max)) : 0;
    const track = new Graphics().roundRect(x, y, BAR_WIDTH, 16, 4).fill('#404040');
    const fill = new Graphics();
    if (full > 0) fill.roundRect(x, y, BAR_WIDTH * full, 16, 4).fill('#16a34a');
    const label = new Text({
      text: `${bar.name} ${bar.current}/${bar.max}`,
      style: { fontSize: 12, fill: '#ffffff' }
    });
    label.position.set(x + 4, y + 1);
    row.addChild(track, fill, label);
    y += 20;
  }

  return row;
}
