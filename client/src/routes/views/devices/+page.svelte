<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import type { FogTool } from '#lib/2d/fog-editor.ts';
  import { ScreenRenderer, type MapTool } from '#lib/2d/screen-renderer.ts';
  import MapTools from '#lib/components/scenes/map-tools.svelte';
  import FogTools from '#lib/components/scenes/fog-tools.svelte';
  import EntityValues from '#lib/components/scenes/entity-values.svelte';
  import { Session } from '#lib/authentication/session.ts';
  import { DeviceCredentials } from '#lib/devices/credentials.ts';
  import { deviceId, randomId, type HardwareType } from '#lib/devices/identity.ts';
  import { userHandler } from '#lib/handlers/user.ts';
  import { WebsocketHandler } from '#lib/networking/websocket.ts';
  import { create } from '@bufbuild/protobuf';
  import { onMount } from 'svelte';
  import {
    ChangeFogSchema,
    MoveEntitySchema,
    SetCameraSchema,
    type ChangeFog
  } from '../../../proto/screens/v1/play_actions_pb';
  import { MeasureSchema, PingSchema } from '../../../proto/screens/v1/general_pb';
  import { InitialSetupRequestSchema } from '../../../proto/screens/v1/setup_pb';
  import {
    CameraSchema,
    FogShapeSchema,
    Vector2Schema,
    type Fog
  } from '../../../proto/screens/v1/state_pb';

  const RECONNECT_DELAY_MS = 3000;
  const SHARE_RULER_KEY = 'ruler-shared';
  /** WebSocket close status the server uses when the credential of a connection expired or got revoked */
  const STATUS_POLICY_VIOLATION = 1008;

  let container: HTMLDivElement;
  let status = $state<'connecting' | 'connected' | 'disconnected'>('connecting');
  let screenId = $state('');
  // Only a GM's connection gets an editable fog
  let fog = $state.raw<Fog>();
  let fogTool = $state.raw<FogTool>();
  let toolsAvailable = $state(false);
  let mapTool = $state.raw<MapTool>();
  let shareRuler = $state(false);
  // A logged in player looking at a screen changes the bars and conditions of their own entities there
  let isPlayer = $state(false);
  let ownCamera = $state(false);
  let movesScreen = $state(false);
  let canMoveScreen = $state(false);
  let mapActions = $state.raw<{
    tool: (tool: MapTool | undefined) => void;
    share: (share: boolean) => void;
    follow: () => void;
    moveScreen: (moves: boolean) => void;
  }>();
  let fogActions = $state.raw<{
    change: (change: ChangeFog['change']) => void;
    tool: (tool: FogTool | undefined) => void;
    finish: () => void;
    cancel: () => void;
  }>();

  onMount(() => {
    // `?device=<id>` overrides the persisted device ID, `?type=<hardware>` reports the hardware type
    const override = page.url.searchParams.get('device');
    screenId = override || deviceId();
    const hardware = (page.url.searchParams.get('type') || 'screen') as HardwareType;
    const connectionId = randomId();

    // A paired device connects as itself. Looking at another device's screen takes a logged in user
    const asDevice = !override && DeviceCredentials.canRefresh();
    const hasCredentials = () =>
      asDevice ? DeviceCredentials.canRefresh() : !!Session.claims() || Session.canRefresh();
    const toPairing = () => goto(`/devices/pair/?type=${encodeURIComponent(hardware)}`);

    if (!hasCredentials()) {
      toPairing();

      return;
    }

    const renderer = new ScreenRenderer();
    let conn: WebsocketHandler | undefined;
    let reconnect: ReturnType<typeof setTimeout> | undefined;
    let stopped = false;

    // Reconnects refresh the access token first, the server closes the connection once the token expires
    async function connect() {
      status = 'connecting';
      const query = { deviceId: screenId, deviceType: hardware };
      conn = asDevice
        ? await WebsocketHandler.openAsDevice(screenId, connectionId, query)
        : await WebsocketHandler.open(screenId, connectionId, query);
      if (stopped) return conn.socket.close();
      let opened = false;
      // A paired device moves its screen anyway
      canMoveScreen = !asDevice && userHandler.isGM;
      isPlayer = !asDevice && !userHandler.isGM;
      conn.events.add('initialSetup', (_, msg) => renderer.setState(msg.state));
      conn.events.add('screenState', (_, msg) => renderer.setState(msg));
      conn.events.add('splashScreenUpdate', (_, msg) => renderer.setSplash(msg));
      conn.events.add('entityUpdate', (_, msg) => renderer.updateEntity(msg));
      conn.events.add('entityRemove', (_, msg) => renderer.removeEntity(msg));
      conn.events.add('cameraUpdate', (_, msg) => renderer.setCamera(msg));
      conn.events.add('fogUpdate', (_, msg) => renderer.setFog(msg));
      conn.events.add('ping', (_, msg) => renderer.showPing(msg));
      conn.events.add('measureUpdate', (_, msg) => renderer.showMeasure(msg));
      conn.events.add('actionError', (id, msg) => {
        console.warn('action refused', id, msg.code, msg.message);
        renderer.redraw();
      });
      conn.addEventListener('open', function () {
        opened = true;
        status = 'connected';
        this.send({
          action: { case: 'initialSetupRequest', value: create(InitialSetupRequestSchema, {}) }
        });
      });
      conn.addEventListener('close', async (ev) => {
        status = 'disconnected';
        if (stopped) return;

        // A browser can't see why a connection got refused. A refresh tells: the server refusing it forgets the
        // tokens, and a revoked device goes back to pairing. A network error keeps them, and keeps retrying
        if (!opened || ev.code === STATUS_POLICY_VIOLATION) {
          await (asDevice ? DeviceCredentials.refresh() : Session.refresh());
          if (stopped) return;
          if (!hasCredentials()) {
            toPairing();

            return;
          }
        }

        reconnect = setTimeout(connect, RECONNECT_DELAY_MS);
      });
    }

    // A logged in user looking at a screen can move tokens and the camera, a paired device what the touch setting
    // of the room allows
    renderer.enableControls(
      {
        moveEntity: (entityId, position) =>
          conn?.send({
            action: {
              case: 'moveEntity',
              value: create(MoveEntitySchema, {
                entityId,
                position: create(Vector2Schema, position)
              })
            }
          }),
        setCamera: (center, zoom) =>
          conn?.send({
            action: {
              case: 'setCamera',
              value: create(SetCameraSchema, {
                camera: create(CameraSchema, { center: create(Vector2Schema, center), zoom })
              })
            }
          }),
        ping: ({ x, y }) =>
          conn?.send({ action: { case: 'ping', value: create(PingSchema, { x, y }) } }),
        measure: (id, start, end, done) =>
          conn?.send({
            action: {
              case: 'measure',
              value: create(MeasureSchema, {
                id,
                startX: start.x,
                startY: start.y,
                endX: end.x,
                endY: end.y,
                done
              })
            }
          })
      },
      asDevice
    );

    // A paired screen without touch, like a TV, has nothing to use the tools with
    const canPoint = !asDevice || navigator.maxTouchPoints > 0;
    renderer.onTools((available) => {
      toolsAvailable = available && canPoint;
      if (!toolsAvailable && mapTool) {
        mapTool = undefined;
        renderer.setTool(undefined);
      }
    });
    renderer.onOwnCamera((own) => (ownCamera = own));
    shareRuler = localStorage.getItem(SHARE_RULER_KEY) === 'true';
    renderer.setShareRuler(shareRuler);
    mapActions = {
      tool: (tool) => {
        mapTool = tool;
        if (tool) fogTool = undefined;
        renderer.setTool(tool);
      },
      share: (share) => {
        shareRuler = share;
        localStorage.setItem(SHARE_RULER_KEY, String(share));
        renderer.setShareRuler(share);
      },
      follow: () => renderer.followScreen(),
      moveScreen: (moves) => {
        movesScreen = moves;
        renderer.setMovesScreen(moves);
      }
    };

    const changeFog = (change: ChangeFog['change']) =>
      conn?.send({ action: { case: 'changeFog', value: create(ChangeFogSchema, { change }) } });
    fogActions = {
      change: changeFog,
      tool: (tool) => {
        fogTool = tool;
        if (tool) mapTool = undefined;
        renderer.setFogTool(tool, ({ reveal, point }) =>
          changeFog({
            case: 'shape',
            value: create(FogShapeSchema, {
              reveal,
              point: point.map((p) => create(Vector2Schema, p))
            })
          })
        );
      },
      finish: () => renderer.finishFogShape(),
      cancel: () => renderer.cancelFogShape()
    };
    renderer.onFog((next) => {
      fog = next;
      // Without fog there is nothing to draw on, so the pointer moves tokens again
      if (fogTool && !next?.enabled) fogActions?.tool(undefined);
    });

    renderer.init(container).then(connect);

    return () => {
      stopped = true;
      clearTimeout(reconnect);
      conn?.socket.close();
      renderer.destroy();
    };
  });
</script>

<svelte:head>
  <title>Mechanus screen</title>
</svelte:head>

<div class="fixed inset-0 bg-black" bind:this={container}></div>

{#if fog?.editable && fogActions}
  <FogTools
    {fog}
    tool={fogTool}
    onenabled={(enabled) => fogActions?.change({ case: 'enabled', value: enabled })}
    ontool={fogActions.tool}
    onfinish={fogActions.finish}
    oncancel={fogActions.cancel}
    onreset={() => fogActions?.change({ case: 'reset', value: true })}
  />
{/if}

{#if toolsAvailable && mapActions}
  <MapTools
    tool={mapTool}
    share={shareRuler}
    ontool={mapActions.tool}
    onshare={mapActions.share}
    {ownCamera}
    onfollow={mapActions.follow}
    gm={canMoveScreen}
    {movesScreen}
    onmovescreen={mapActions.moveScreen}
  />
{/if}

{#if isPlayer}
  <!-- Over the map, and only there when the player controls something -->
  <div class="fixed top-2 left-2 max-h-[70vh] max-w-md overflow-y-auto">
    <EntityValues pollMs={3000} />
  </div>
{/if}

{#if status !== 'connected'}
  <div class="fixed right-2 bottom-2 rounded bg-gray-800/80 px-3 py-1 text-sm text-gray-200">
    {status === 'connecting' ? 'Connecting' : 'Disconnected, retrying'} · device {screenId}
  </div>
{/if}
