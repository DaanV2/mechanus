import { Container, Application as PixiApplication } from 'pixi.js';
import type { SplashScreen as SplashScreenState } from '../../proto/screens/v1/splash_screen_pb';
import type { EntityRemove, EntityUpdate } from '../../proto/screens/v1/server_pb';
import {
  TouchMode,
  ViewKind,
  type Asset,
  type Camera,
  type Fog,
  type ScreenState
} from '../../proto/screens/v1/state_pb';
import { attachBattleMapControls, type BattleMapActions } from './battlemap-controls';
import { SplashScreen } from './components/splashscreen';
import { FogEditor, type FogShapeInput, type FogTool } from './fog-editor';
import { createBackdrop } from './layers/backdrop';
import { BattleMapView, createBattleMap } from './layers/battlemap';
import { createInfoBoard } from './layers/info-board';
import type { ViewContent } from './layers/layer';
import { createOverlays } from './layers/overlay-layer';
import { TextureCache } from './layers/textures';

/**
 * Renders the screen state pushed by the server: the view (battle map layers, scenery, splash, blank),
 * its overlays and, on top of everything, the splash screen while it is shown.
 *
 * The render loop is Pixi's ticker: every frame it applies what changed since the last one, so a burst
 * of states or resize events causes one rebuild, then Pixi draws the stage.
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
  private detachControls?: () => void;
  private fogListener?: (fog: Fog | undefined) => void;
  private readonly fogEditor = new FogEditor(
    (shape) => this.sendShape?.(shape),
    () => this.drawGuides()
  );
  private sendShape?: (shape: FogShapeInput) => void;
  private stateChanged = false;
  private resized = false;
  // Incremented on every rebuild, so a slow asset load can't draw over a newer state
  private buildID = 0;

  async init(parent: HTMLElement) {
    await this.app.init({ background: '#000000', resizeTo: parent });
    parent.appendChild(this.app.canvas);

    this.app.stage.addChild(this.view, this.overlays, this.splash);
    this.splash.visible = false;
    this.app.renderer.on('resize', () => (this.resized = true));
    this.app.ticker.add(this.tick, this);
  }

  destroy() {
    this.buildID++;
    this.detachControls?.();
    this.app.destroy(true, { children: true });
    this.textures.clear();
  }

  /** Replaces the screen state; a new state from a scene hides the splash screen. */
  setState(state: ScreenState | undefined) {
    this.state = state;
    if (state?.view && state.view.kind !== ViewKind.BLANK) this.splashState = undefined;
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
    else if (this.current instanceof BattleMapView) this.current.setFog(fog);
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
    this.attachControls();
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
    if (this.current instanceof BattleMapView) this.current.setCamera(camera);
  }

  /**
   * Lets the pointer move tokens and the camera of battle maps, which the actions send to the server. With
   * followTouch, for a paired device, only as far as the touch mode of the state allows.
   */
  enableControls(actions: BattleMapActions, followTouch = false) {
    this.controls = actions;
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
  }

  private layout() {
    for (const content of this.contents) content.layout(this.app.screen);
    this.renderSplash();
  }

  /** Loads what the state needs while the old state stays on screen, then swaps them in one go. */
  private async build() {
    const id = ++this.buildID;
    const state = this.state;

    const view = await createView(state, this.textures);
    const overlays = createOverlays(state);
    if (id !== this.buildID) {
      view.root.destroy({ children: true });
      overlays.root.destroy({ children: true });

      return;
    }

    for (const old of this.view.removeChildren()) old.destroy({ children: true });
    for (const old of this.overlays.removeChildren()) old.destroy({ children: true });
    this.textures.release(usedAssets(state));

    this.app.renderer.background.color = state?.environment?.backgroundColor || '#000000';
    this.view.addChild(view.root);
    this.overlays.addChild(overlays.root);
    this.contents = [view, overlays];
    this.current = view;
    this.attachControls();
    this.layout();
  }

  private attachControls() {
    this.detachControls?.();
    this.detachControls = undefined;
    const touch = this.followTouch ? this.state?.touch : TouchMode.CONTROL;
    const enabled = touch !== TouchMode.NONE;
    if (enabled && this.controls && this.state && this.current instanceof BattleMapView) {
      const rooms = this.state.fog?.room ?? [];
      this.detachControls = attachBattleMapControls(
        this.app.stage,
        this.app.screen,
        this.current,
        this.state,
        this.controls,
        {
          moveTokens: touch === TouchMode.CONTROL,
          click: this.fogEditor.tool ? (point) => this.fogEditor.click(point, rooms) : undefined
        }
      );
    }
    this.drawGuides();
  }

  private drawGuides() {
    if (!(this.current instanceof BattleMapView)) return;

    const rooms = this.fogEditor.tool?.rooms ? (this.state?.fog?.room ?? []) : [];
    this.current.setGuides(rooms, this.fogEditor.draft);
  }

  private renderSplash() {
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
function createView(state: ScreenState | undefined, textures: TextureCache): Promise<ViewContent> {
  switch (state?.view?.kind) {
    case ViewKind.BATTLEMAP:
      return createBattleMap(state, textures);
    case ViewKind.SCENERY:
      return createBackdrop(state.view.asset, 'cover', textures);
    case ViewKind.SPLASH:
      return createBackdrop(state.view.asset, 'contain', textures);
    case ViewKind.INFOBOARD:
      return createInfoBoard(state.view.infoBoard, textures);
    default:
      return Promise.resolve({ root: new Container(), layout: () => {} });
  }
}

/** The URLs of every asset the state shows. */
function usedAssets(state: ScreenState | undefined): Set<string> {
  const assets: (Asset | undefined)[] = [
    state?.view?.asset,
    state?.view?.infoBoard?.handout?.image
  ];
  for (const layer of state?.layer ?? []) {
    assets.push(layer.asset);
    assets.push(...layer.entity.map((e) => e.asset));
    assets.push(...layer.instanceGroup.map((g) => g.asset));
  }

  return new Set(assets.flatMap((a) => (a?.url ? [a.url] : [])));
}
