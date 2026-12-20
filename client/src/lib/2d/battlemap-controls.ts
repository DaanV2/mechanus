import { create } from '@bufbuild/protobuf';
import type { Container, FederatedPointerEvent, FederatedWheelEvent, Rectangle } from 'pixi.js';
import { Vector2Schema, type Entity, type ScreenState } from '../../proto/screens/v1/state_pb';
import type { BattleMapView, GridPoint } from './layers/battlemap';

/** What the controls ask the server to do. The server validates them and sends the result to every screen. */
export interface BattleMapActions {
  moveEntity(entityId: string, position: GridPoint): void;
  setCamera(center: GridPoint, zoom: number): void;
}

/** How long the wheel has to stop before the zoom is sent, so a scroll is sent once. */
const WHEEL_SEND_DELAY_MS = 200;
const WHEEL_ZOOM_STEP = 1.1;
/** How far a pointer may move, in screen pixels, and still click. */
const CLICK_DISTANCE = 5;

/**
 * Lets a pointer move tokens (snapped to the grid) and pan / zoom the battle map. Moves are shown right
 * away and then sent; the server answers with the same move, or an error on which the screen is redrawn.
 * With a click handler tokens stay where they are and a click, rather than a drag, is handed to it.
 * Returns a function that removes the controls again.
 */
export function attachBattleMapControls(
  stage: Container,
  screen: Rectangle,
  view: BattleMapView,
  state: ScreenState,
  actions: BattleMapActions,
  click?: (point: GridPoint) => void
): () => void {
  let dragging:
    { layerId: string; entity: Entity; token: Container; dx: number; dy: number } | undefined;
  let panning: { x: number; y: number; moved: boolean } | undefined;
  let wheelTimer: ReturnType<typeof setTimeout> | undefined;

  const sendCamera = () => {
    const camera = view.camera();
    actions.setCamera(camera.center, camera.zoom);
  };

  const tokens = view.tokens(state);
  for (const { layerId, entity, token } of tokens) {
    // Without a click handler tokens can be dragged, with one a press on a token is a press on the map
    token.eventMode = 'passive';
    token.cursor = 'default';
    if (click) continue;

    token.eventMode = 'static';
    token.cursor = 'grab';
    token.on('pointerdown', (e: FederatedPointerEvent) => {
      e.stopPropagation();
      const p = view.toMap(e.global.x, e.global.y);
      dragging = { layerId, entity, token, dx: p.x - token.x, dy: p.y - token.y };
      token.cursor = 'grabbing';
    });
  }

  const down = (e: FederatedPointerEvent) => {
    panning = { x: e.global.x, y: e.global.y, moved: false };
  };
  const move = (e: FederatedPointerEvent) => {
    if (dragging) {
      const p = view.toMap(e.global.x, e.global.y);
      dragging.token.position.set(p.x - dragging.dx, p.y - dragging.dy);
    } else if (panning) {
      const dx = e.global.x - panning.x;
      const dy = e.global.y - panning.y;
      // A hand that clicks is not perfectly still
      if (click && !panning.moved && Math.hypot(dx, dy) < CLICK_DISTANCE) return;

      view.pan(dx, dy);
      panning = { x: e.global.x, y: e.global.y, moved: true };
    }
  };
  const up = (e: FederatedPointerEvent) => {
    if (dragging) {
      const { layerId, entity, token } = dragging;
      const raw = view.tokenPosition(entity, token);
      const position = { x: Math.round(raw.x), y: Math.round(raw.y) };
      view.moveToken(layerId, { ...entity, position: create(Vector2Schema, position) });
      token.cursor = 'grab';
      dragging = undefined;
      actions.moveEntity(entity.id, position);
    } else if (panning) {
      const { moved } = panning;
      panning = undefined;
      if (click && !moved) click(view.toGrid(e.global.x, e.global.y));
      else sendCamera();
    }
  };
  const wheel = (e: FederatedWheelEvent) => {
    view.zoomBy(e.deltaY < 0 ? WHEEL_ZOOM_STEP : 1 / WHEEL_ZOOM_STEP);
    clearTimeout(wheelTimer);
    wheelTimer = setTimeout(sendCamera, WHEEL_SEND_DELAY_MS);
  };

  stage.eventMode = 'static';
  stage.hitArea = screen;
  stage.on('pointerdown', down);
  stage.on('globalpointermove', move);
  stage.on('pointerup', up);
  stage.on('pointerupoutside', up);
  stage.on('wheel', wheel);

  return () => {
    for (const { token } of tokens) token.removeAllListeners('pointerdown');
    clearTimeout(wheelTimer);
    stage.off('pointerdown', down);
    stage.off('globalpointermove', move);
    stage.off('pointerup', up);
    stage.off('pointerupoutside', up);
    stage.off('wheel', wheel);
  };
}
