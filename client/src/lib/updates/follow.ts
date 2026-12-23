import { Session } from '#lib/authentication/session.ts';
import { createUpdateClient } from '#lib/stores/clients.ts';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { TopicSchema, type SubscribeResponse, type Topic } from '../../proto/updates/v1/updates_pb';

/** Something the page shows, and how to read it again. The read handles its own errors */
export type Followed =
  | { topic: 'scene'; read: () => Promise<void> }
  | { topic: 'journal'; campaignId: string; read: () => Promise<void> };

/** The server sends something every 30 seconds. Silence for longer is a lost connection, eg after the computer slept */
const SILENCE_MS = 45_000;
/** How long to wait before subscribing again: after the server ended the stream, and doubling for every failed attempt */
const RESUBSCRIBE_MS = 500;
const MAX_RETRY_MS = 10_000;

/** Answers that mean the topics may not be followed, or not anymore */
const REFUSED_CODES = [
  Code.Unauthenticated,
  Code.PermissionDenied,
  Code.NotFound,
  Code.InvalidArgument
];

type Outcome = 'ended' | 'failed' | 'unauthenticated' | 'refused';

/**
 * Reads what the page shows again whenever it changed, until the returned function is called. Everything is read when
 * the updates start, and start again: what changed before that isn't told. A tab that isn't visible follows nothing, as
 * a browser only allows a few connections. When the server refuses, everything is read once more and that was it.
 */
export function follow(followed: Followed[]): () => void {
  let connection: AbortController | undefined;
  let stopped = false;

  const topics = followed.map((f) =>
    f.topic === 'scene'
      ? create(TopicSchema, { topic: { case: 'scene', value: {} } })
      : create(TopicSchema, { topic: { case: 'journal', value: { campaignId: f.campaignId } } })
  );
  const reads = followed.map((f) => oneAtATime(f.read, () => stopped));
  const readAll = () => reads.forEach((read) => read());
  const readChanged = (changed: Topic[]) =>
    followed.forEach((f, i) => {
      if (changed.some((topic) => matches(f, topic))) reads[i]();
    });

  /** Follows the topics over one stream, and returns how it ended */
  async function listen(signal: AbortSignal): Promise<{ outcome: Outcome; confirmed: boolean }> {
    const attempt = new AbortController();
    const abort = () => attempt.abort();
    signal.addEventListener('abort', abort);
    let silence = setTimeout(abort, SILENCE_MS);
    let confirmed = false;

    const receive = (message: SubscribeResponse) => {
      clearTimeout(silence);
      silence = setTimeout(abort, SILENCE_MS);
      if (confirmed) return readChanged(message.changed);
      confirmed = true;
      readAll();
    };

    try {
      const stream = createUpdateClient().subscribe(
        { topics },
        { signal: attempt.signal, timeoutMs: 0 } // Without the default timeout, it is meant to last
      );
      for await (const message of stream) {
        if (!signal.aborted) receive(message);
      }
    } catch (err) {
      // Only an answer to the subscription is a refusal, after that it is a connection that got lost
      const code = ConnectError.from(err).code;
      if (!confirmed && code === Code.Unauthenticated) {
        return { outcome: 'unauthenticated', confirmed };
      }
      if (!confirmed && REFUSED_CODES.includes(code)) return { outcome: 'refused', confirmed };
    } finally {
      clearTimeout(silence);
      signal.removeEventListener('abort', abort);
    }

    return { outcome: confirmed ? 'ended' : 'failed', confirmed };
  }

  /** Keeps a stream open until the signal is aborted, or the server refuses */
  async function connect(signal: AbortSignal) {
    let failures = 0;
    let refreshed = false; // Whether the token was refreshed since the last stream

    while (!signal.aborted) {
      const { outcome, confirmed } = await listen(signal);
      if (signal.aborted) return;
      if (confirmed) {
        failures = 0;
        refreshed = false;
      }

      let refused = outcome === 'refused';
      // The error of a stream passes by the interceptor that refreshes a token for the other calls
      if (outcome === 'unauthenticated') {
        if (!refreshed && (await Session.refresh())) {
          refreshed = true;
          continue;
        }
        // The session is only over when the server refused it, not when it couldn't be reached
        refused = refreshed || !Session.canRefresh();
      }
      if (signal.aborted) return;
      if (refused) {
        readAll(); // Which takes away what may no longer be seen
        document.removeEventListener('visibilitychange', update);

        return;
      }

      if (!confirmed) failures++;
      await wait(Math.min(RESUBSCRIBE_MS * 2 ** failures, MAX_RETRY_MS), signal);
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
  if (followed.topic === 'scene') return topic.case === 'scene';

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
