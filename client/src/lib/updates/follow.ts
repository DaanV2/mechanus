import { Session } from '#lib/authentication/session.ts';
import { server_websocket_url } from '#lib/config/index.ts';
import { randomId } from '#lib/devices/identity.ts';
import { subprotocols } from '#lib/networking/subprotocols.ts';
import { create, fromBinary, toBinary } from '@bufbuild/protobuf';
import { ClientMessageSchema } from '../../proto/pages/v1/client_pb';
import { ServerMessageSchema, type ServerMessage } from '../../proto/pages/v1/server_pb';
import { TopicSchema, type Topic } from '../../proto/pages/v1/topics_pb';

/** Something the page shows, and how to read it again. The read handles its own errors */
export type Followed =
  | { topic: 'scene' | 'messages'; read: () => Promise<void> }
  | { topic: 'journal'; campaignId: string; read: () => Promise<void> };

/** The server sends something every 30 seconds. Silence for longer is a lost connection, eg after the computer slept */
const SILENCE_MS = 45_000;
/** How long to wait before connecting again, doubling for every failed attempt */
const RECONNECT_MS = 500;
const MAX_RETRY_MS = 10_000;

/** Close code of a connection whose token expired, or whose session was revoked */
const STATUS_POLICY_VIOLATION = 1008;

/** How a connection ended */
interface Ending {
  /** Whether the page followed its topics */
  confirmed: boolean;
  /** `token`: it may be about the token. `refused`: the topics may not be followed, or not anymore */
  reason: 'lost' | 'token' | 'refused';
}

/**
 * Reads what the page shows again whenever it changed, until the returned function is called. Everything is read when
 * the page starts to follow, and starts again: what changed before that isn't told. A tab that isn't visible follows
 * nothing, which saves its reads. When the server refuses, everything is read once more and that was it.
 */
export function follow(followed: Followed[]): () => void {
  let connection: AbortController | undefined;
  let stopped = false;

  const topics = followed.map((f) =>
    f.topic === 'journal'
      ? create(TopicSchema, { topic: { case: 'journal', value: { campaignId: f.campaignId } } })
      : create(TopicSchema, { topic: { case: f.topic, value: {} } })
  );
  const reads = followed.map((f) => oneAtATime(f.read, () => stopped));
  const readAll = () => reads.forEach((read) => read());
  const readChanged = (changed: Topic[]) =>
    followed.forEach((f, i) => {
      if (changed.some((topic) => matches(f, topic))) reads[i]();
    });

  /** Follows the topics over one connection, and returns how it ended */
  async function listen(signal: AbortSignal): Promise<Ending> {
    await Session.ensureFresh();
    if (signal.aborted) return { confirmed: false, reason: 'lost' };

    return new Promise((resolve) => {
      const socket = new WebSocket(
        `${server_websocket_url()}/api/v1/pages/${randomId()}`,
        subprotocols({ user: Session.accessToken() })
      );
      socket.binaryType = 'arraybuffer';
      const listeners = new AbortController();
      let opened = false;
      let confirmed = false;

      // Without waiting for the close event: on a connection that is gone it takes a while
      const end = (reason: Ending['reason']) => {
        clearTimeout(silence);
        listeners.abort();
        // Closing a connection that is still being opened logs an error in the browser, so that one closes once open
        if (socket.readyState === WebSocket.CONNECTING) {
          socket.addEventListener('open', () => socket.close());
        } else {
          socket.close();
        }
        resolve({ confirmed, reason });
      };
      const lost = () => end('lost');
      let silence = setTimeout(lost, SILENCE_MS);

      const receive = ({ action }: ServerMessage) => {
        clearTimeout(silence);
        silence = setTimeout(lost, SILENCE_MS);
        switch (action.case) {
          case 'following':
            confirmed = true;
            return readAll();
          case 'changed':
            return readChanged(action.value.topics);
          case 'refused':
            return end('refused');
        }
      };

      const options = { signal: listeners.signal };
      signal.addEventListener('abort', lost, options);
      socket.addEventListener(
        'open',
        () => {
          opened = true;
          const action = { case: 'follow' as const, value: { topics } };
          socket.send(toBinary(ClientMessageSchema, create(ClientMessageSchema, { action })));
        },
        options
      );
      socket.addEventListener(
        'message',
        (event) => receive(fromBinary(ServerMessageSchema, new Uint8Array(event.data))),
        options
      );
      socket.addEventListener(
        'close',
        // A browser can't see why a connection was refused, the token is one of the reasons
        ({ code }) => end(!opened || code === STATUS_POLICY_VIOLATION ? 'token' : 'lost'),
        options
      );
    });
  }

  /** Keeps a connection open until the signal is aborted, or the server refuses */
  async function connect(signal: AbortSignal) {
    let failures = 0;
    let refreshed = false; // Whether a new token was asked for since the page last followed

    while (!signal.aborted) {
      const { confirmed, reason } = await listen(signal);
      if (signal.aborted) return;
      if (confirmed) {
        failures = 0;
        refreshed = false;
      }

      if (reason === 'token' && !refreshed) {
        refreshed = true;
        if (await Session.refresh()) continue;
      }
      if (signal.aborted) return;
      // The server refusing a new token ends the session, which tells it from a server that can't be reached
      const signedIn = !!Session.claims() || Session.canRefresh();
      if (reason === 'refused' || !signedIn) {
        document.removeEventListener('visibilitychange', update);
        readAll(); // Which takes away what may no longer be seen

        return;
      }

      if (!confirmed) failures++;
      await wait(Math.min(RECONNECT_MS * 2 ** failures, MAX_RETRY_MS), signal);
    }
  }

  function update() {
    if (document.visibilityState === 'hidden') {
      connection?.abort();
      connection = undefined;
    } else if (!connection) {
      connection = new AbortController();
      void connect(connection.signal);
    }
  }

  document.addEventListener('visibilitychange', update);
  update();

  return () => {
    stopped = true;
    document.removeEventListener('visibilitychange', update);
    connection?.abort();
  };
}

function matches(followed: Followed, { topic }: Topic): boolean {
  if (followed.topic !== 'journal') return topic.case === followed.topic;

  return topic.case === 'journal' && topic.value.campaignId === followed.campaignId;
}

/**
 * Reads again after a read that is still going on, instead of at the same time: with quick changes and a slow connection
 * every answer would otherwise be overtaken by the next read.
 */
function oneAtATime(read: () => Promise<void>, stopped: () => boolean): () => void {
  let reading = false;
  let again = false;

  const start = async () => {
    reading = true;
    try {
      do {
        again = false;
        await read();
      } while (again && !stopped());
    } finally {
      reading = false;
    }
  };

  return () => {
    if (reading) again = true;
    else if (!stopped()) void start();
  };
}

/** Waits, or returns right away when the signal is aborted */
function wait(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const done = () => {
      clearTimeout(timer);
      signal.removeEventListener('abort', done);
      resolve();
    };
    const timer = setTimeout(done, ms);
    signal.addEventListener('abort', done);
    if (signal.aborted) done();
  });
}
