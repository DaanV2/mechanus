import { CanvasTextMetrics, Container, Graphics, Sprite, Text, TextStyle } from 'pixi.js';
import type { Texture } from 'pixi.js';
import type { InfoBoard } from '../../../proto/screens/v1/state_pb';
import type { ScreenSize, ViewContent } from './layer';
import type { TextureCache } from './textures';

const TEXT = '#f4f4f5';
const MUTED = '#a1a1aa';
const PANEL = '#18181b';

/**
 * Draws an info board: the titles of the journal entries in a list, and the handout next to it. Nothing
 * scrolls, as nobody operates a board: what doesn't fit is cut off.
 */
export async function createInfoBoard(
  board: InfoBoard | undefined,
  textures: TextureCache
): Promise<ViewContent> {
  const root = new Container({ label: 'info-board' });
  const image = await textures.load(board?.handout?.image);

  return {
    root,
    layout(screen) {
      for (const child of root.removeChildren()) child.destroy({ children: true });
      if (board) draw(root, board, image, screen);
    }
  };
}

interface Area {
  x: number;
  y: number;
  width: number;
  height: number;
}

function draw(root: Container, board: InfoBoard, image: Texture | undefined, screen: ScreenSize) {
  // Sized to the screen, so it reads the same from across the room on any resolution
  const size = Math.max(12, Math.round(Math.min(screen.width, screen.height) / 32));
  const margin = size;
  const full = {
    x: margin,
    y: margin,
    width: screen.width - margin * 2,
    height: screen.height - margin * 2
  };

  const listWidth = board.handout ? full.width * 0.3 : full.width;
  if (board.entry.length > 0) {
    const titles = board.entry.map((e) => e.title);
    root.addChild(createList(titles, { ...full, width: listWidth }, size));
  }
  if (board.handout) {
    const x = full.x + (board.entry.length > 0 ? listWidth + margin : 0);
    const area = { ...full, x, width: full.x + full.width - x };
    root.addChild(createHandout(board.handout, image, area, size));
  }
}

/** One title per line. When they don't all fit the oldest are left out, as the newest were just revealed. */
function createList(titles: string[], area: Area, size: number): Container {
  const style = new TextStyle({ fontSize: size, fill: TEXT, lineHeight: size * 1.6 });
  const padding = size / 2;
  const room = Math.max(1, Math.floor((area.height - padding * 2) / (size * 1.6)));
  const shown = titles.length > room ? titles.slice(titles.length - Math.max(1, room - 1)) : titles;
  const lines = shown.map((title) => fitLine(title, style, area.width - padding * 2));
  if (shown.length < titles.length) lines.unshift(`+${titles.length - shown.length} earlier`);

  return createPanel(area, new Text({ text: lines.join('\n'), style }), padding);
}

/** The title cut to one line of the width. */
function fitLine(title: string, style: TextStyle, width: number): string {
  const line = title.replace(/\s+/g, ' ');
  if (CanvasTextMetrics.measureText(line, style).width <= width) return line;

  let length = line.length;
  while (length > 0) {
    length = Math.floor(length * 0.9);
    const cut = `${line.slice(0, length)}…`;
    if (CanvasTextMetrics.measureText(cut, style).width <= width) return cut;
  }

  return '…';
}

function createHandout(
  handout: NonNullable<InfoBoard['handout']>,
  image: Texture | undefined,
  area: Area,
  size: number
): Container {
  const panel = createPanel(area);
  const padding = size;
  const width = area.width - padding * 2;
  const bottom = area.height - padding;
  let y = padding;

  const add = (content: string, fontSize: number, fill: string, maxHeight: number) => {
    const style = new TextStyle({
      fontSize,
      fill,
      lineHeight: fontSize * 1.4,
      wordWrap: true,
      wordWrapWidth: width,
      breakWords: true,
      whiteSpace: 'pre-line'
    });
    // Cut before drawing: a text of many screens would not fit in a texture
    const fitted = fitLines(content, style, Math.floor(maxHeight / (fontSize * 1.4)));
    if (fitted === '') return;

    const text = new Text({ text: fitted, style });
    text.position.set(padding, y);
    panel.addChild(text);
    y += text.height + padding / 2;
  };

  add(handout.title, size * 1.5, TEXT, size * 1.5 * 1.4 * 2);

  if (image) {
    // The image gets what the text leaves, and at least half
    const maxHeight = (bottom - y) * (handout.text ? 0.5 : 1);
    const scale = Math.min(width / image.width, maxHeight / image.height);
    const sprite = new Sprite(image);
    sprite.scale.set(scale);
    sprite.position.set(padding + (width - image.width * scale) / 2, y);
    panel.addChild(sprite);
    y += image.height * scale + padding / 2;
  }

  add(handout.text, size, MUTED, bottom - y);

  return panel;
}

/** The first lines of the wrapped text, ending in an ellipsis when more follow. */
function fitLines(content: string, style: TextStyle, count: number): string {
  if (content === '' || count < 1) return '';

  const { lines } = CanvasTextMetrics.measureText(content, style);
  if (lines.length <= count) return lines.join('\n');

  return `${lines
    .slice(0, count)
    .join('\n')
    .replace(/.{0,2}$/, '')}…`;
}

function createPanel(area: Area, content?: Text, padding = 0): Container {
  const panel = new Container();
  panel.position.set(area.x, area.y);
  panel.addChild(
    new Graphics().roundRect(0, 0, area.width, area.height, 8).fill({ color: PANEL, alpha: 0.9 })
  );
  if (content) {
    content.position.set(padding, padding);
    panel.addChild(content);
  }

  return panel;
}
