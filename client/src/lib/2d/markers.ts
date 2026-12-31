import { Container, Graphics, Text, TextStyle } from 'pixi.js';
import type { GridPoint } from './layers/battlemap';

/** How long a ping is shown. */
const PING_MS = 3000;
const PING_PULSE_MS = 1000;
/** A ruler of somebody else that wasn't sent for this long is dropped: its owner may be gone. */
const RULER_TIMEOUT_MS = 5000;
const PING_COLOR = 0xfacc15;
const RULER_COLOR = 0x38bdf8;

interface Ping {
  at: GridPoint;
  born: number;
  root: Container;
  ring: Graphics;
}

interface RulerLine {
  start: GridPoint;
  end: GridPoint;
  /** When it is dropped, unset for one that stays until removed. */
  expires?: number;
  root: Container;
  line: Graphics;
  label: Text;
}

/** Converts grid units to a point on the screen. */
export type ToScreen = (point: GridPoint) => GridPoint;

/**
 * The pings and rulers on a battle map. They are drawn over it in screen pixels, so they are as large at every zoom,
 * and keep their place on the map while the camera moves or the map is redrawn.
 */
export class Markers {
  readonly root = new Container({ label: 'markers' });
  private readonly pings: Ping[] = [];
  private readonly rulers = new Map<string, RulerLine>();
  // Set by what update() hasn't placed or what still has to disappear from the screen
  private changed = false;

  ping(at: GridPoint, name: string) {
    const root = new Container();
    const ring = new Graphics();
    root.addChild(ring, createLabel(name, PING_COLOR));
    this.root.addChild(root);
    this.pings.push({ at, born: performance.now(), root, ring });
    this.changed = true;
  }

  /** Draws or moves a ruler. With expires it is dropped unless it is set again in time. */
  setRuler(id: string, start: GridPoint, end: GridPoint, label: string, expires: boolean) {
    let ruler = this.rulers.get(id);
    if (!ruler) {
      const root = new Container();
      const line = new Graphics();
      const text = createLabel('', RULER_COLOR);
      root.addChild(line, text);
      this.root.addChild(root);
      ruler = { start, end, root, line, label: text };
      this.rulers.set(id, ruler);
    }
    this.changed = true;
    ruler.start = start;
    ruler.end = end;
    ruler.expires = expires ? performance.now() + RULER_TIMEOUT_MS : undefined;
    if (ruler.label.text !== label) ruler.label.text = label;
  }

  removeRuler(id: string) {
    this.changed ||= this.rulers.has(id);
    this.rulers.get(id)?.root.destroy({ children: true });
    this.rulers.delete(id);
  }

  clear() {
    this.changed ||= this.pings.length > 0;
    for (const ping of this.pings.splice(0)) ping.root.destroy({ children: true });
    for (const id of [...this.rulers.keys()]) this.removeRuler(id);
  }

  /** Places everything on the screen, to be called every frame. True when that has to be drawn again. */
  update(toScreen: ToScreen): boolean {
    const now = performance.now();
    // A ping pulses
    const pulsing = this.pings.length > 0;
    for (let i = this.pings.length - 1; i >= 0; i--) {
      const ping = this.pings[i];
      const age = now - ping.born;
      if (age > PING_MS) {
        ping.root.destroy({ children: true });
        this.pings.splice(i, 1);
        continue;
      }

      const p = toScreen(ping.at);
      ping.root.position.set(p.x, p.y);
      const pulse = (age % PING_PULSE_MS) / PING_PULSE_MS;
      ping.ring
        .clear()
        .circle(0, 0, 6)
        .fill(PING_COLOR)
        .circle(0, 0, 10 + pulse * 40)
        .stroke({ width: 4, color: PING_COLOR, alpha: 1 - pulse });
    }

    for (const [id, ruler] of this.rulers) {
      if (ruler.expires !== undefined && now > ruler.expires) {
        this.removeRuler(id);
        continue;
      }

      const a = toScreen(ruler.start);
      const b = toScreen(ruler.end);
      ruler.line
        .clear()
        .moveTo(a.x, a.y)
        .lineTo(b.x, b.y)
        .stroke({ width: 4, color: RULER_COLOR })
        .circle(a.x, a.y, 5)
        .circle(b.x, b.y, 5)
        .fill(RULER_COLOR);
      ruler.label.position.set(b.x, b.y);
    }

    const changed = this.changed || pulsing;
    this.changed = false;

    return changed;
  }
}

/** A name or distance, above the point it belongs to so a finger doesn't cover it. */
function createLabel(text: string, color: number): Text {
  const label = new Text({
    text,
    style: new TextStyle({
      fontSize: 18,
      fontWeight: 'bold',
      fill: color,
      stroke: { color: 0x000000, width: 4 }
    })
  });
  label.anchor.set(0.5, 1);
  label.pivot.set(0, 16);

  return label;
}
