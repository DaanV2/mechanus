import { create } from '@bufbuild/protobuf';
import type { Container, FederatedPointerEvent, FederatedWheelEvent, Rectangle } from 'pixi.js';
import { Vector2Schema, type Entity, type ScreenState } from '../../proto/screens/v1/state_pb';
import type { BattleMapView, GridPoint } from './layers/battlemap';

/** What the controls ask the server to do. The server validates them and sends the result to every screen. */
export interface BattleMapActions {
  moveEntity(entityId: string, position: GridPoint): void;
  setCamera(center: GridPoint, zoom: number): void;
  ping(at: GridPoint): void;
  /** A ruler shown to others, sent again while held and once with done when let go. */
  measure(id: string, start: GridPoint, end: GridPoint, done: boolean): void;
}

/** Follows the pointer that measures, in grid units. */
export interface RulerHandler {
  start(point: GridPoint): void;
  move(point: GridPoint): void;
  /** Let go, or given up for a pinch. */
  end(): void;
}

/** How long the wheel has to stop before the zoom is sent, so a scroll is sent once. */
const WHEEL_SEND_DELAY_MS = 200;
const WHEEL_ZOOM_STEP = 1.1;
/** How far a pointer may move, in screen pixels, and still click. */
const CLICK_DISTANCE = 5;
/** How long a pointer is held still to ping, and how far it may move meanwhile, in screen pixels. */
const LONG_PRESS_MS = 500;
const LONG_PRESS_DISTANCE = 10;

interface Point {
  x: number;
  y: number;
}

export interface BattleMapControlOptions {
  /** Without it a press on a token pans the map. */
  moveTokens: boolean;
  /** Takes a click, rather than a drag. Tokens stay where they are. */
  click?: (point: GridPoint) => void;
  /** Takes a pointer that is held still. */
  longPress?: (point: GridPoint) => void;
  /** Takes a pointer that is dragged: nothing else moves. */
  ruler?: RulerHandler;
  /** Told after a token or the camera moved on this screen, which then has to be drawn again. */
  changed: () => void;
}

/**
 * Lets pointers move tokens (snapped to the grid) and pan / zoom the battle map, with a wheel or by pinching
 * with two fingers. Moves are shown right away and then sent; the server answers with the same move, or an error
 * on which the screen is redrawn. Returns a function that removes the controls again.
 */
export function attachBattleMapControls(
  stage: Container,
  screen: Rectangle,
  view: BattleMapView,
  state: ScreenState,
  actions: BattleMapActions,
  { moveTokens, click, longPress, ruler, changed }: BattleMapControlOptions
): () => void {
  // Every finger (or the mouse) that is down, by pointer ID
  const pointers = new Map<number, Point>();
  let dragging:
    | {
        pointerId: number;
        layerId: string;
        entity: Entity;
        token: Container;
        dx: number;
        dy: number;
        from: Point;
      }
    | undefined;
  let panning: { x: number; y: number; moved: boolean } | undefined;
  // Set from the second finger until the last one is lifted
  let pinching = false;
  let wheelTimer: ReturnType<typeof setTimeout> | undefined;

  let holding:
    { pointerId: number; x: number; y: number; timer: number; frame?: number } | undefined;
  let measuring: number | undefined;

  const release = () => {
    clearTimeout(holding?.timer);
    if (holding?.frame !== undefined) cancelAnimationFrame(holding.frame);
    holding = undefined;
  };
  const stopMeasuring = () => {
    if (measuring === undefined) return;

    measuring = undefined;
    ruler?.end();
  };

  const sendCamera = () => {
    const camera = view.camera();
    actions.setCamera(camera.center, camera.zoom);
  };

  // A primary pointer is the only one down: forget fingers whose release never arrived
  const press = (e: FederatedPointerEvent) => {
    if (e.isPrimary) {
      pointers.clear();
      pinching = false;
      panning = undefined;
      dragging = undefined;
      release();
      stopMeasuring();
    }
    pointers.set(e.pointerId, { x: e.global.x, y: e.global.y });

    if (!longPress || pointers.size !== 1) return;

    const { x, y } = e.global;
    const held = () => {
      holding = undefined;
      // Held, not dragged: a token goes back and letting go moves nothing
      cancelDrag();
      panning = undefined;
      longPress(view.toGrid(x, y));
    };
    holding = {
      pointerId: e.pointerId,
      x,
      y,
      timer: window.setTimeout(() => {
        // Moves wait for the next frame, so on a slow screen one can still be on its way: look again then
        if (holding) holding.frame = requestAnimationFrame(held);
      }, LONG_PRESS_MS)
    };
  };

  const cancelDrag = () => {
    if (!dragging) return;

    dragging.token.position.set(dragging.from.x, dragging.from.y);
    dragging.token.cursor = 'grab';
    dragging = undefined;
    changed();
  };

  const tokens = view.tokens(state);
  for (const { layerId, entity, token } of tokens) {
    // When tokens can't be dragged a press on a token is a press on the map
    token.eventMode = 'passive';
    token.cursor = 'default';
    if (click || ruler || !moveTokens) continue;

    token.eventMode = 'static';
    token.cursor = 'grab';
    token.on('pointerdown', (e: FederatedPointerEvent) => {
      // A second finger pinches, also on a token
      if (!e.isPrimary && pointers.size > 0) return;

      e.stopPropagation();
      press(e);
      const p = view.toMap(e.global.x, e.global.y);
      dragging = {
        pointerId: e.pointerId,
        layerId,
        entity,
        token,
        dx: p.x - token.x,
        dy: p.y - token.y,
        from: { x: token.x, y: token.y }
      };
      token.cursor = 'grabbing';
    });
  }

  /** The middle of the first two fingers, and how far they are apart. */
  const span = () => {
    const [a, b] = [...pointers.values()];

    return {
      x: (a.x + b.x) / 2,
      y: (a.y + b.y) / 2,
      distance: Math.hypot(a.x - b.x, a.y - b.y)
    };
  };

  const down = (e: FederatedPointerEvent) => {
    press(e);
    if (pointers.size === 1 && ruler) {
      measuring = e.pointerId;
      ruler.start(view.toGrid(e.global.x, e.global.y));

      return;
    }
    if (pointers.size === 1) {
      panning = { x: e.global.x, y: e.global.y, moved: false };

      return;
    }

    // A second finger makes it a pinch: a token that was being dragged goes back
    release();
    stopMeasuring();
    cancelDrag();
    panning = undefined;
    pinching = true;
  };

  const pinch = (e: FederatedPointerEvent) => {
    const before = span();
    pointers.set(e.pointerId, { x: e.global.x, y: e.global.y });
    const after = span();
    view.pan(after.x - before.x, after.y - before.y);
    if (before.distance === 0) return;

    const zoom = view.camera().zoom;
    view.zoomBy(after.distance / before.distance);
    // Zooming is around the middle of the screen: pan so what is between the fingers stays there
    const grown = 1 - view.camera().zoom / zoom;
    view.pan(
      (after.x - screen.x - screen.width / 2) * grown,
      (after.y - screen.y - screen.height / 2) * grown
    );
  };

  const move = (e: FederatedPointerEvent) => {
    if (!pointers.has(e.pointerId)) return;

    changed();

    if (holding?.pointerId === e.pointerId) {
      // A finger is never perfectly still
      if (Math.hypot(e.global.x - holding.x, e.global.y - holding.y) < LONG_PRESS_DISTANCE) return;

      release();
    }

    if (pinching) {
      if (pointers.size > 1) pinch(e);
    } else if (measuring === e.pointerId) {
      ruler?.move(view.toGrid(e.global.x, e.global.y));
    } else if (dragging) {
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
    if (!pointers.delete(e.pointerId)) return;

    if (holding?.pointerId === e.pointerId) release();

    if (measuring === e.pointerId) {
      stopMeasuring();
    } else if (pinching) {
      if (pointers.size > 0) return;

      pinching = false;
      sendCamera();
    } else if (dragging?.pointerId === e.pointerId) {
      const { layerId, entity, token } = dragging;
      const raw = view.tokenPosition(entity, token);
      const position = { x: Math.round(raw.x), y: Math.round(raw.y) };
      view.moveToken(layerId, { ...entity, position: create(Vector2Schema, position) });
      changed();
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
    changed();
    clearTimeout(wheelTimer);
    wheelTimer = setTimeout(sendCamera, WHEEL_SEND_DELAY_MS);
  };

  // The system took the pointer away, which Pixi doesn't pass on: give the gesture up
  const cancel = (e: PointerEvent) => {
    if (!pointers.delete(e.pointerId)) return;

    if (holding?.pointerId === e.pointerId) release();
    if (measuring === e.pointerId) stopMeasuring();
    if (dragging?.pointerId === e.pointerId) cancelDrag();
    if (pointers.size > 0) return;

    if (pinching || panning?.moved) sendCamera();
    pinching = false;
    panning = undefined;
  };
  window.addEventListener('pointercancel', cancel);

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
    release();
    stopMeasuring();
    window.removeEventListener('pointercancel', cancel);
    stage.off('pointerdown', down);
    stage.off('globalpointermove', move);
    stage.off('pointerup', up);
    stage.off('pointerupoutside', up);
    stage.off('wheel', wheel);
  };
}
