import { create } from '@bufbuild/protobuf';
import { Container, Application as PixiApplication } from 'pixi.js';
import type { SplashScreen as SplashScreenState } from '../../proto/screens/v1/splash_screen_pb';
import type { EntityRemove, EntityUpdate } from '../../proto/screens/v1/server_pb';
import {
  TouchMode,
  CameraSchema,
  ViewKind,
  type Asset,
  type Camera,
  type Fog,
  type ScreenState
} from '../../proto/screens/v1/state_pb';
import {
  attachBattleMapControls,
  type BattleMapActions,
  type RulerHandler
} from './battlemap-controls';
import { SplashScreen } from './components/splashscreen';
import { FogEditor, type FogShapeInput, type FogTool } from './fog-editor';
import { createBackdrop } from './layers/backdrop';
import { BattleMapView, createBattleMap, type GridPoint } from './layers/battlemap';
import type { Measure, Ping } from '../../proto/screens/v1/general_pb';
import { createInfoBoard, InfoBoardView, type HandoutScroll } from './layers/info-board';
import { attachHandoutControls } from './handout-controls';
import type { ViewContent } from './layers/layer';
import { createOverlays } from './layers/overlay-layer';
import { distanceLabel, squareCenter } from './measure';
import { Markers } from './markers';
import { randomId } from '../devices/identity';
import { TextureCache } from './layers/textures';

/** What the pointer does besides panning and moving tokens. */
export type MapTool = 'ping' | 'ruler';

/** How often a shared ruler is sent while it moves, and while it is held still. */
const RULER_SEND_MS = 100;
const RULER_KEEP_ALIVE_MS = 1000;
/** The ID under which the screen draws its own ruler. */
const OWN_RULER = 'own';

/**
 * Renders the screen state pushed by the server: the view (battle map layers, scenery, splash, blank),
 * its overlays and, on top of everything, the splash screen while it is shown.
 *
 * The render loop is Pixi's ticker: every frame it applies what changed since the last one, so a burst
 * of states or resize events causes one rebuild. The stage is only drawn when something on it changed, or
 * moves by itself: drawing a picture that stays the same still costs a small device most of its time.
 */
export class ScreenRenderer {
  private readonly app = new PixiApplication();
  private readonly view = new Container();
  private readonly overlays = new Container();
  private readonly splash = new SplashScreen();
  private readonly textures = new TextureCache();

  private state?: ScreenState;
  private splashState?: SplashScreenState;
  private contents: ViewContent[] = [];
  private current?: ViewContent;
  private controls?: BattleMapActions;
  private followTouch = false;
  // Where a user looks on their own device, unset while following the screen's camera
  private ownCamera?: { map: string; center: GridPoint; zoom: number };
  private movesScreen = false;
  private ownCameraListener?: (own: boolean) => void;
  private readonly handoutScroll: HandoutScroll = { key: '', offset: 0 };
  private readonly markers = new Markers();
  private tool?: MapTool;
  private shareRuler = false;
  // The IDs of rulers this screen sent, the server sends them back
  private readonly sentRulers = new Set<string>();
  private stopRuler?: () => void;
  private toolsListener?: (available: boolean) => void;
  private detachControls?: () => void;
  private fogListener?: (fog: Fog | undefined) => void;
  private readonly fogEditor = new FogEditor(
    (shape) => this.sendShape?.(shape),
    () => this.drawGuides()
  );
  private sendShape?: (shape: FogShapeInput) => void;
  private stateChanged = false;
  private resized = false;
  // Whether what is on the canvas is out of date
  private dirty = true;
  // A video plays in the view, so every frame differs
  private video = false;
  // Incremented on every rebuild, so a slow asset load can't draw over a newer state
  private buildID = 0;

  async init(parent: HTMLElement) {
    // Without autoStart, or Pixi draws every frame by itself
    await this.app.init({ background: '#000000', resizeTo: parent, autoStart: false });
    parent.appendChild(this.app.canvas);

    this.app.stage.addChild(this.view, this.markers.root, this.overlays, this.splash);
    // A long press is a ping, not a menu
    this.app.canvas.addEventListener('contextmenu', (e) => e.preventDefault());
    this.splash.visible = false;
    this.app.renderer.on('resize', () => (this.resized = true));
    this.app.canvas.addEventListener('webglcontextrestored', () => this.invalidate());
    this.app.ticker.remove(this.app.render, this.app);
    this.app.ticker.add(this.tick, this);
    this.app.ticker.start();
  }

  /** Draws the stage again in the next frame. Call it after changing anything on it. */
  private invalidate() {
    this.dirty = true;
  }

  destroy() {
    this.buildID++;
    this.stopRuler?.();
    this.detachControls?.();
    this.app.destroy(true, { children: true });
    this.textures.clear();
  }

  /** Replaces the screen state; a new state from a scene hides the splash screen. */
  setState(state: ScreenState | undefined) {
    this.state = state;
    // A blank view with overlays shows something too
    if (state?.view && (state.view.kind !== ViewKind.BLANK || state.view.overlay.length > 0))
      this.splashState = undefined;
    this.stateChanged = true;
    this.fogListener?.(state?.fog);
  }

  /**
   * Applies an entity update: a token that is drawn moves in place, anything else rebuilds the view.
   */
  updateEntity(update: EntityUpdate) {
    const layer = this.state?.layer.find((l) => l.id === update.layerId);
    const entity = update.entity;
    if (!layer || !entity) return;

    const i = layer.entity.findIndex((e) => e.id === entity.id);
    if (i >= 0) layer.entity[i] = entity;
    else layer.entity.push(entity);

    const view = this.current;
    if (!(view instanceof BattleMapView) || !view.moveToken(layer.id, entity))
      this.stateChanged = true;
    else this.invalidate();
  }

  removeEntity(remove: EntityRemove) {
    const layer = this.state?.layer.find((l) => l.id === remove.layerId);
    if (!layer) return;

    layer.entity = layer.entity.filter((e) => e.id !== remove.entityId);
    this.stateChanged = true;
  }

  /** Redraws the fog. Switching it on or off also moves tokens above or below it, so then the view is rebuilt. */
  setFog(fog: Fog) {
    if (!this.state) return;

    const toggled = fog.enabled !== (this.state.fog?.enabled ?? false);
    this.state.fog = fog;
    if (toggled) this.stateChanged = true;
    else if (this.current instanceof BattleMapView) {
      this.current.setFog(fog);
      this.invalidate();
    }
    this.fogListener?.(fog);
  }

  /** Tells about the fog of the state, so the GM's tools can follow it. */
  onFog(listener: (fog: Fog | undefined) => void) {
    this.fogListener = listener;
  }

  /** Lets clicks change the fog with the tool, sent with send. Without a tool the pointer moves tokens again. */
  setFogTool(tool: FogTool | undefined, send: (shape: FogShapeInput) => void) {
    this.sendShape = send;
    this.fogEditor.use(tool);
    if (tool) this.tool = undefined;
    this.attachControls();
  }

  /** Lets the pointer ping or measure, without one it moves tokens and the map again. */
  setTool(tool: MapTool | undefined) {
    this.tool = tool;
    if (tool) this.fogEditor.use(undefined);
    this.attachControls();
  }

  /** Whether the rulers drawn here are shown to others too. */
  setShareRuler(share: boolean) {
    this.shareRuler = share;
  }

  /** Tells whether there is a map the tools work on. */
  onTools(listener: (available: boolean) => void) {
    this.toolsListener = listener;
  }

  showPing(ping: Ping) {
    if (this.current instanceof BattleMapView)
      this.markers.ping({ x: ping.x, y: ping.y }, ping.name);
  }

  showMeasure(measure: Measure) {
    if (this.sentRulers.has(measure.id) || !(this.current instanceof BattleMapView)) return;
    if (measure.done) return this.markers.removeRuler(measure.id);

    const start = { x: measure.startX, y: measure.startY };
    const end = { x: measure.endX, y: measure.endY };
    const label = [measure.name, distanceLabel(this.state?.ruler, start, end)]
      .filter(Boolean)
      .join(': ');
    this.markers.setRuler(measure.id, start, end, label, true);
  }

  finishFogShape() {
    this.fogEditor.finish();
  }

  cancelFogShape() {
    this.fogEditor.cancel();
  }

  /** Draws the state again, which undoes what the controls showed for an action the server refused. */
  redraw() {
    this.stateChanged = true;
  }

  setCamera(camera: Camera) {
    if (this.state) this.state.camera = camera;
    if (this.current instanceof BattleMapView && !this.ownCamera) {
      this.current.setCamera(camera);
      this.invalidate();
    }
  }

  /** Tells whether the user looks somewhere of their own. */
  onOwnCamera(listener: (own: boolean) => void) {
    this.ownCameraListener = listener;
  }

  /** Goes back to what the screen's camera shows. */
  followScreen() {
    this.setOwnCamera(undefined);
    if (this.current instanceof BattleMapView) this.current.setCamera(this.state?.camera);
    this.invalidate();
  }

  /** For a GM: whether panning and zooming moves the screen's camera, for everybody, instead of only here. */
  setMovesScreen(moves: boolean) {
    this.movesScreen = moves;
    // Starts from what the others see, so the screen doesn't jump
    if (moves) this.followScreen();
  }

  private setOwnCamera(camera: typeof this.ownCamera) {
    this.ownCamera = camera;
    this.ownCameraListener?.(!!camera);
  }

  /**
   * Lets the pointer move tokens and the camera of battle maps, which the actions send to the server. With
   * followTouch, for a paired device, only as far as the touch mode of the state allows.
   */
  enableControls(actions: BattleMapActions, followTouch = false) {
    // Only a paired device moves the camera of its screen, a user's own device looks around by itself
    this.controls = followTouch
      ? actions
      : {
          ...actions,
          setCamera: (center, zoom) => {
            if (this.movesScreen) actions.setCamera(center, zoom);
            else if (this.state) this.setOwnCamera({ map: this.state.mapId, center, zoom });
          }
        };
    this.followTouch = followTouch;
    this.attachControls();
  }

  setSplash(splash: SplashScreenState | undefined) {
    this.splashState = splash;
    this.renderSplash();
  }

  private tick() {
    if (this.stateChanged) {
      this.stateChanged = false;
      void this.build().catch((err) => console.error('could not build screen state', err));
    }
    if (this.resized) {
      this.resized = false;
      this.layout();
    }
    const view = this.current;
    if (view instanceof BattleMapView && this.markers.update((p) => view.toScreen(p)))
      this.invalidate();
    if (this.dirty || this.video) this.draw();
  }

  private draw() {
    this.dirty = false;
    this.app.render();
  }

  private layout() {
    for (const content of this.contents) content.layout(this.app.screen);
    this.renderSplash();
  }

  /** Loads what the state needs while the old state stays on screen, then swaps them in one go. */
  private async build() {
    const id = ++this.buildID;
    const state = this.state;

    const view = await createView(state, this.textures, this.handoutScroll);
    const overlays = await createOverlays(state, this.textures);
    if (id !== this.buildID) {
      view.root.destroy({ children: true });
      overlays.root.destroy({ children: true });

      return;
    }

    for (const old of this.view.removeChildren()) old.destroy({ children: true });
    for (const old of this.overlays.removeChildren()) old.destroy({ children: true });
    this.textures.release(new Set(usedAssets(state).map((a) => a.url)));

    this.app.renderer.background.color = state?.environment?.backgroundColor || '#000000';
    this.view.addChild(view.root);
    this.overlays.addChild(overlays.root);
    if (view instanceof BattleMapView && state && this.ownCamera) {
      // Another map is shown as the screen shows it
      if (this.ownCamera.map !== state.mapId) this.setOwnCamera(undefined);
      else view.setCamera(create(CameraSchema, this.ownCamera));
    }
    this.contents = [view, overlays];
    this.current = view;
    this.video = usedAssets(state).some((a) => a.mediaType.startsWith('video/'));
    if (!(view instanceof BattleMapView)) this.markers.clear();
    this.layout();
    this.attachControls();
    // Right away: Pixi only knows where new objects are once they were drawn, and a press that arrives before
    // the next frame would miss a token and pan the map instead
    this.draw();
  }

  private attachControls() {
    this.detachControls?.();
    this.detachControls = undefined;
    const touch = this.followTouch ? this.state?.touch : TouchMode.CONTROL;
    const enabled = touch !== TouchMode.NONE;
    if (this.current instanceof InfoBoardView) {
      // A paired screen without touch, like a TV, has nobody to scroll it
      const operable =
        enabled && !!this.controls && (!this.followTouch || navigator.maxTouchPoints > 0);
      this.current.setOperable(operable);
      if (operable) {
        this.detachControls = attachHandoutControls(
          this.app.stage,
          this.app.screen,
          this.current,
          () => this.invalidate()
        );
      }
    }
    const available = !!(
      enabled &&
      this.controls &&
      this.state &&
      this.current instanceof BattleMapView
    );
    this.toolsListener?.(available);
    if (available && this.controls && this.state && this.current instanceof BattleMapView) {
      const rooms = this.state.fog?.room ?? [];
      const actions = this.controls;
      const ping = (point: GridPoint) => actions.ping(point);
      let click: ((point: GridPoint) => void) | undefined;
      if (this.fogEditor.tool) click = (point) => this.fogEditor.click(point, rooms);
      else if (this.tool === 'ping') click = ping;
      this.detachControls = attachBattleMapControls(
        this.app.stage,
        this.app.screen,
        this.current,
        this.state,
        this.controls,
        {
          moveTokens: touch === TouchMode.CONTROL,
          click,
          // With a tool a press already means something
          longPress: this.fogEditor.tool || this.tool ? undefined : ping,
          ruler: this.tool === 'ruler' ? this.ruler(actions) : undefined,
          changed: () => this.invalidate()
        }
      );
    }
    this.drawGuides();
  }

  /** The ruler of this screen: drawn here, and sent to the others while it is shared. */
  private ruler(actions: BattleMapActions): RulerHandler {
    let id = '';
    let start: GridPoint = { x: 0, y: 0 };
    let end = start;
    let sentAt = 0;
    let later: ReturnType<typeof setTimeout> | undefined;
    let shared = false;

    const send = (done: boolean) => {
      clearTimeout(later);
      sentAt = performance.now();
      actions.measure(id, start, end, done);
      // Sent again while held still, or the others drop it
      if (!done) later = setTimeout(() => send(false), RULER_KEEP_ALIVE_MS);
    };
    const draw = () =>
      this.markers.setRuler(
        OWN_RULER,
        start,
        end,
        distanceLabel(this.state?.ruler, start, end),
        false
      );
    const finish = () => {
      this.stopRuler = undefined;
      this.markers.removeRuler(OWN_RULER);
      if (shared) send(true);
      shared = false;
    };

    return {
      start: (point) => {
        id = randomId();
        start = end = squareCenter(point);
        shared = this.shareRuler;
        this.stopRuler = finish;
        draw();
        if (!shared) return;

        this.sentRulers.add(id);
        send(false);
      },
      move: (point) => {
        const next = squareCenter(point);
        if (next.x === end.x && next.y === end.y) return;

        end = next;
        draw();
        if (!shared) return;

        clearTimeout(later);
        const wait = RULER_SEND_MS - (performance.now() - sentAt);
        if (wait <= 0) send(false);
        else later = setTimeout(() => send(false), wait);
      },
      end: finish
    };
  }

  private drawGuides() {
    if (!(this.current instanceof BattleMapView)) return;

    const rooms = this.fogEditor.tool?.rooms ? (this.state?.fog?.room ?? []) : [];
    this.current.setGuides(rooms, this.fogEditor.draft);
    this.invalidate();
  }

  private renderSplash() {
    this.invalidate();
    const s = this.splashState ?? this.state?.splashScreen;
    this.splash.visible = s?.show ?? false;
    if (!s?.show) return;

    this.splash.title.text = s.title ?? '';
    this.splash.subtitle.text = s.subtitle ?? '';
    this.splash.background
      .clear()
      .rect(0, 0, 1, 1)
      .fill(s.backgroundHex || '#000000');
    this.splash.title.anchor.set(0.5);
    this.splash.subtitle.anchor.set(0.5);
    this.splash.handleResize(this.app.screen);
  }
}

// TODO: custom views
function createView(
  state: ScreenState | undefined,
  textures: TextureCache,
  handoutScroll: HandoutScroll
): Promise<ViewContent> {
  switch (state?.view?.kind) {
    case ViewKind.BATTLEMAP:
      return createBattleMap(state, textures);
    case ViewKind.SCENERY:
      return createBackdrop(state.view.asset, 'cover', textures);
    case ViewKind.SPLASH:
      return createBackdrop(state.view.asset, 'contain', textures);
    case ViewKind.INFOBOARD:
      return createInfoBoard(state.view.infoBoard, textures, handoutScroll);
    default:
      return Promise.resolve({ root: new Container(), layout: () => {} });
  }
}

/** Every asset the state shows. */
function usedAssets(state: ScreenState | undefined): Asset[] {
  const assets: (Asset | undefined)[] = [
    state?.view?.asset,
    state?.view?.infoBoard?.handout?.image,
    ...(state?.view?.roster.map((e) => e.asset) ?? [])
  ];
  for (const layer of state?.layer ?? []) {
    assets.push(layer.asset);
    assets.push(...layer.entity.map((e) => e.asset));
    assets.push(...layer.instanceGroup.map((g) => g.asset));
  }

  return assets.filter((a): a is Asset => !!a?.url);
}
