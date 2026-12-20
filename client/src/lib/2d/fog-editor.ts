import type { Room } from '../../proto/screens/v1/state_pb';
import type { GridPoint } from './layers/battlemap';

/** What the GM's pointer does to the fog. */
export interface FogTool {
  /** Reveal areas, or fog them again. */
  reveal: boolean;
  /** Pick the rooms of the map, or draw a polygon. */
  rooms: boolean;
}

/** Fog needs this many corners to enclose an area, the server refuses less. */
export const MIN_CORNERS = 3;
/** The server's limit on the corners of one shape (scenes.MaxFogPoints). */
const MAX_CORNERS = 200;
/** A click this close to the first corner, in grid cells, closes the polygon. */
const CLOSE_DISTANCE = 0.3;

export interface FogShapeInput {
  reveal: boolean;
  point: GridPoint[];
}

/** Turns the GM's clicks into fog shapes: a room that was clicked, or the corners of a polygon. */
export class FogEditor {
  tool?: FogTool;
  draft: GridPoint[] = [];

  constructor(
    private readonly send: (shape: FogShapeInput) => void,
    private readonly changed: () => void
  ) {}

  use(tool: FogTool | undefined) {
    this.tool = tool;
    this.draft = [];
    this.changed();
  }

  /** A click on the map, in grid units. */
  click(point: GridPoint, rooms: Room[]) {
    if (!this.tool) return;

    if (this.tool.rooms) {
      // Later rooms are drawn on top, so they are picked first
      const room = rooms.findLast((r) => contains(r.point, point));
      if (room) this.send({ reveal: this.tool.reveal, point: room.point.map(toPoint) });

      return;
    }

    const first = this.draft[0];
    if (first && Math.hypot(point.x - first.x, point.y - first.y) <= CLOSE_DISTANCE) {
      this.finish();
    } else if (this.draft.length < MAX_CORNERS) {
      this.draft = [...this.draft, point];
      this.changed();
    }
  }

  /** Sends the polygon being drawn, once it encloses an area. */
  finish() {
    if (!this.tool || this.draft.length < MIN_CORNERS) return;

    this.send({ reveal: this.tool.reveal, point: this.draft });
    this.cancel();
  }

  cancel() {
    this.draft = [];
    this.changed();
  }
}

function toPoint({ x, y }: GridPoint): GridPoint {
  return { x, y };
}

/** Whether a polygon contains a point, by the even-odd rule, as the server decides it. */
function contains(corners: GridPoint[], p: GridPoint): boolean {
  let inside = false;
  corners.forEach((a, i) => {
    const b = corners[(i + 1) % corners.length];
    if (a.y > p.y !== b.y > p.y && p.x < a.x + ((p.y - a.y) / (b.y - a.y)) * (b.x - a.x)) {
      inside = !inside;
    }
  });

  return inside;
}
