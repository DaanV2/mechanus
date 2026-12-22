import { DiagonalRule, type Ruler } from '../../proto/screens/v1/state_pb';
import type { GridPoint } from './layers/battlemap';

const DEFAULT_FEET_PER_SQUARE = 5;

/** The middle of the square a point is in: rulers count squares. */
export function squareCenter(point: GridPoint): GridPoint {
  return { x: Math.floor(point.x) + 0.5, y: Math.floor(point.y) + 0.5 };
}

/** How many squares apart two squares are, counted as the campaign does. */
export function squaresBetween(rule: DiagonalRule, start: GridPoint, end: GridPoint): number {
  const dx = Math.abs(end.x - start.x);
  const dy = Math.abs(end.y - start.y);
  switch (rule) {
    case DiagonalRule.STRAIGHT:
      return round(Math.hypot(dx, dy));
    case DiagonalRule.ALTERNATING:
      // Every second diagonal step counts double
      return round(Math.max(dx, dy) + Math.floor(Math.min(dx, dy) / 2));
    default:
      return round(Math.max(dx, dy));
  }
}

/** What a ruler says about its length. */
export function distanceLabel(ruler: Ruler | undefined, start: GridPoint, end: GridPoint): string {
  const squares = squaresBetween(ruler?.diagonalRule ?? DiagonalRule.ONE_SQUARE, start, end);
  const feet = round(squares * (ruler?.feetPerSquare || DEFAULT_FEET_PER_SQUARE));

  return `${squares} sq · ${feet} ft`;
}

function round(value: number): number {
  return Math.round(value * 10) / 10;
}
