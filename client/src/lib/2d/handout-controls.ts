import type { Container, FederatedPointerEvent, FederatedWheelEvent, Rectangle } from 'pixi.js';
import type { InfoBoardView } from './layers/info-board';

/**
 * Lets a finger or the mouse drag a handout, and the wheel scroll it, telling changed after a scroll. Returns what
 * detaches it.
 */
export function attachHandoutControls(
  stage: Container,
  screen: Rectangle,
  view: InfoBoardView,
  changed: () => void
): () => void {
  const scroll = (distance: number) => {
    view.scrollBy(distance);
    changed();
  };
  let dragging: { pointerId: number; y: number } | undefined;

  const down = (e: FederatedPointerEvent) => {
    if (e.button !== 0 || dragging || !view.scrollsAt(e.global.x, e.global.y)) return;

    dragging = { pointerId: e.pointerId, y: e.global.y };
  };
  const move = (e: FederatedPointerEvent) => {
    if (dragging?.pointerId !== e.pointerId) return;

    // The text follows the finger
    scroll(dragging.y - e.global.y);
    dragging.y = e.global.y;
  };
  const up = (e: { pointerId: number }) => {
    if (dragging?.pointerId === e.pointerId) dragging = undefined;
  };
  const wheel = (e: FederatedWheelEvent) => {
    if (view.scrollsAt(e.global.x, e.global.y)) scroll(e.deltaY);
  };

  stage.eventMode = 'static';
  stage.hitArea = screen;
  stage.on('pointerdown', down);
  stage.on('globalpointermove', move);
  stage.on('pointerup', up);
  stage.on('pointerupoutside', up);
  stage.on('wheel', wheel);
  // Pixi doesn't pass on that the system took a pointer away
  window.addEventListener('pointercancel', up);

  return () => {
    stage.off('pointerdown', down);
    stage.off('globalpointermove', move);
    stage.off('pointerup', up);
    stage.off('pointerupoutside', up);
    stage.off('wheel', wheel);
    window.removeEventListener('pointercancel', up);
  };
}
