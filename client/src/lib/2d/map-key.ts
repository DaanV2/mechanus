import { LayerKind, type ScreenState } from '../../proto/screens/v1/state_pb';

/** Tells battle maps apart: the same for a map that is only drawn again, as when fog or tokens change. */
export function mapKey(state: ScreenState): string {
  const grid = state.grid;
  const images = state.layer
    .filter((l) => l.kind === LayerKind.IMAGE)
    .map((l) => l.asset?.url ?? '');

  return [state.view?.asset?.url, grid?.columns, grid?.rows, grid?.cellSize, ...images].join('|');
}
