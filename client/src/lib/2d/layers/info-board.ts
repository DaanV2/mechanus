import { CanvasTextMetrics, Container, Graphics, Sprite, Text, TextStyle } from 'pixi.js';
import type { Texture } from 'pixi.js';
import type { InfoBoard } from '../../../proto/screens/v1/state_pb';
import type { ScreenSize, ViewContent } from './layer';
import type { TextureCache } from './textures';

const TEXT = '#f4f4f5';
const MUTED = '#a1a1aa';
const PANEL = '#18181b';
/** How many lines of a handout are one text: a text of many screens would not fit in a texture. */
const CHUNK_LINES = 20;

/** How far this screen scrolled which handout. Kept by the renderer, so it survives a redraw. */
export interface HandoutScroll {
  key: string;
  offset: number;
}

/** The part of a handout that moves when it is scrolled. */
interface Scrolled {
  /** Where it can be dragged, in screen pixels. */
  area: Area;
  content: Container;
  top: number;
  /** How far it can move. */
  max: number;
  thumb: Graphics;
  /** The room the scroll bar moves in. */
  track: { x: number; height: number };
}

/**
 * An info board: the titles of the journal entries in a list, and the handout next to it. A handout that
 * doesn't fit is cut off, unless somebody can operate the screen: then it scrolls, on this screen only.
 */
export class InfoBoardView implements ViewContent {
  readonly root = new Container({ label: 'info-board' });
  private screen?: ScreenSize;
  private operable = false;
  private scrolled?: Scrolled;

  constructor(
    private readonly board: InfoBoard | undefined,
    private readonly image: Texture | undefined,
    private readonly scroll: HandoutScroll
  ) {
    const handout = board?.handout;
    const key = handout ? `${handout.title}\n${handout.text}` : '';
    if (scroll.key !== key) {
      scroll.key = key;
      scroll.offset = 0;
    }
  }

  layout(screen: ScreenSize) {
    this.screen = screen;
    this.draw();
  }

  /** Whether somebody can scroll here. A screen that was scrolled keeps its place when that is taken away. */
  setOperable(operable: boolean) {
    if (operable === this.operable) return;

    this.operable = operable;
    this.draw();
  }

  /** Whether the point is on a handout that has more to show. */
  scrollsAt(x: number, y: number): boolean {
    const area = this.scrolled?.area;

    return (
      !!area && x >= area.x && x <= area.x + area.width && y >= area.y && y <= area.y + area.height
    );
  }

  /** Moves further down the handout, in screen pixels. */
  scrollBy(distance: number) {
    this.scroll.offset += distance;
    this.place();
  }

  private place() {
    if (!this.scrolled) return;

    const { content, top, max, thumb, track, area } = this.scrolled;
    this.scroll.offset = Math.min(max, Math.max(0, this.scroll.offset));
    content.y = top - this.scroll.offset;

    const height = Math.max(24, (track.height * area.height) / (area.height + max));
    const y = top + (track.height - height) * (this.scroll.offset / max);
    thumb.clear().roundRect(track.x, y, 4, height, 2).fill({ color: MUTED });
  }

  private draw() {
    this.scrolled = undefined;
    for (const child of this.root.removeChildren()) child.destroy({ children: true });
    const { board, screen } = this;
    if (!board || !screen) return;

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
      this.root.addChild(createList(titles, { ...full, width: listWidth }, size));
    }
    if (board.handout) {
      const x = full.x + (board.entry.length > 0 ? listWidth + margin : 0);
      const area = { ...full, x, width: full.x + full.width - x };
      const scrolls = this.operable || this.scroll.offset > 0;
      const handout = createHandout(board.handout, this.image, area, size, scrolls);
      this.root.addChild(handout.panel);
      this.scrolled = handout.scrolled;
      this.place();
    }
  }
}

export async function createInfoBoard(
  board: InfoBoard | undefined,
  textures: TextureCache,
  scroll: HandoutScroll
): Promise<InfoBoardView> {
  return new InfoBoardView(board, await textures.load(board?.handout?.image), scroll);
}

interface Area {
  x: number;
  y: number;
  width: number;
  height: number;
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
  size: number,
  scrolls: boolean
): { panel: Container; scrolled?: Scrolled } {
  const panel = createPanel(area);
  const padding = size;
  const width = area.width - padding * 2;
  const bottom = area.height - padding;

  const style = (fontSize: number, fill: string) =>
    new TextStyle({
      fontSize,
      fill,
      lineHeight: fontSize * 1.4,
      wordWrap: true,
      wordWrapWidth: width,
      breakWords: true,
      whiteSpace: 'pre-line'
    });

  const titleStyle = style(size * 1.5, TEXT);
  const title = fitLines(handout.title, titleStyle, 2);
  let top = padding;
  if (title !== '') {
    const text = new Text({ text: title, style: titleStyle });
    text.position.set(padding, top);
    panel.addChild(text);
    top += text.height + padding / 2;
  }

  // Everything under the title, which scrolls as one
  const content = new Container();
  content.y = top;
  panel.addChild(content);
  let y = 0;

  if (image) {
    // The image gets what the title leaves, and half of it when text follows
    const maxHeight = (bottom - top) * (handout.text ? 0.5 : 1);
    const scale = Math.min(width / image.width, maxHeight / image.height);
    const sprite = new Sprite(image);
    sprite.scale.set(scale);
    sprite.position.set(padding + (width - image.width * scale) / 2, y);
    content.addChild(sprite);
    y += image.height * scale;
    // No gap under an image that fills the panel, or there would be a little to scroll
    if (handout.text) y += padding / 2;
  }

  const textStyle = style(size, MUTED);
  if (scrolls) {
    y += addChunks(content, handout.text, textStyle, { x: padding, y });
  } else {
    const lines = Math.floor((bottom - top - y) / (size * 1.4));
    const fitted = fitLines(handout.text, textStyle, lines);
    if (fitted !== '') {
      const text = new Text({ text: fitted, style: textStyle });
      text.position.set(padding, y);
      content.addChild(text);
    }
  }

  const height = bottom - top;
  if (!scrolls || y <= height) return { panel };

  const mask = new Graphics().rect(0, top, area.width, height).fill(0xffffff);
  panel.addChild(mask);
  content.mask = mask;
  const thumb = new Graphics();
  panel.addChild(thumb);

  return {
    panel,
    scrolled: {
      area: { x: area.x, y: area.y + top, width: area.width, height },
      content,
      top,
      max: y - height,
      thumb,
      track: { x: area.width - padding / 2 - 2, height }
    }
  };
}

/** Adds all of the text, in pieces, and returns its height. */
function addChunks(
  parent: Container,
  content: string,
  style: TextStyle,
  at: { x: number; y: number }
): number {
  if (content === '') return 0;

  const { lines } = CanvasTextMetrics.measureText(content, style);
  const lineHeight = style.lineHeight;
  for (let i = 0; i < lines.length; i += CHUNK_LINES) {
    const chunk = lines.slice(i, i + CHUNK_LINES).join('\n');
    if (chunk.trim() === '') continue;

    const text = new Text({ text: chunk, style });
    text.position.set(at.x, at.y + i * lineHeight);
    parent.addChild(text);
  }

  return lines.length * lineHeight;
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
