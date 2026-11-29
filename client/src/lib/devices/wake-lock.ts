// Served as its own file: it is small enough to get inlined otherwise, which not every TV can play
import clipUrl from './keep-awake.webm?no-inline';

/** Where the fallback video starts over, well before its 4 seconds are up */
const REWIND_AFTER_SECONDS = 2;

/** Input that browsers count as a user gesture, which autoplay policies may require */
const GESTURE_EVENTS = ['click', 'keydown', 'pointerup', 'touchend'] as const;

/**
 * Keeps the screen from dimming or sleeping until the returned function is called.
 *
 * A secure context gets a Screen Wake Lock. Without one (plain HTTP, the default on a LAN), or when the browser
 * refuses the lock, a silent video plays behind the page instead, as browsers keep the screen on during a video.
 */
export function keepScreenAwake(): () => void {
  let lock: WakeLockSentinel | undefined;
  let requesting = false;
  let video: HTMLVideoElement | undefined;
  let stopped = false;

  /** Takes a wake lock, or starts the fallback video. The browser only grants either to a visible page */
  async function acquire() {
    if (stopped || requesting || lock || document.visibilityState !== 'visible') return;
    // Only exists in a secure context
    if (!('wakeLock' in navigator)) return startVideo();

    requesting = true;
    try {
      const sentinel = await navigator.wakeLock.request('screen');
      if (stopped) return void sentinel.release();

      lock = sentinel;
      // The browser takes the lock away when the page gets hidden, or for instance to save power
      sentinel.addEventListener('release', () => {
        if (lock === sentinel) lock = undefined;
        void acquire();
      });
      stopVideo();
    } catch (err) {
      console.warn('screen wake lock refused, playing a video instead', err);
      if (!stopped) startVideo();
    } finally {
      requesting = false;
    }
  }

  function startVideo() {
    video ??= createVideo();
    void play(video);
  }

  function createVideo(): HTMLVideoElement {
    const element = document.createElement('video');
    // Only a muted, inline video may start by itself. Older browsers want to see the attributes
    element.defaultMuted = element.muted = true;
    element.playsInline = true;
    element.disablePictureInPicture = true;
    element.disableRemotePlayback = true;
    element.tabIndex = -1;
    element.setAttribute('aria-hidden', 'true');
    element.dataset.keepAwake = '';
    // Not hidden or tiny: Chromium only keeps the screen on for a muted video that is in view and covers a good part
    // of it. So it fills the viewport, behind the page
    element.style.cssText =
      'position:fixed;top:0;left:0;width:100%;height:100%;object-fit:cover;z-index:-1;pointer-events:none';
    element.src = clipUrl;
    // No `loop`: Safari lets the screen sleep during a looping video. Rewinding by hand keeps it from ending
    element.addEventListener('timeupdate', () => {
      if (element.currentTime > REWIND_AFTER_SECONDS) element.currentTime = 0;
    });
    // Resumes after the system paused it, or after it ended because `timeupdate` came too late
    element.addEventListener('pause', () => {
      if (document.visibilityState === 'visible') void play(element);
    });
    document.body.append(element);

    return element;
  }

  async function play(element: HTMLVideoElement) {
    if (element !== video || !element.paused) return;

    try {
      await element.play();
    } catch (err) {
      if (element !== video) return;
      // Playing with sound was refused, muted is the next best thing
      if (!element.muted) {
        element.muted = true;

        return play(element);
      }
      console.warn('could not play the keep awake video, retrying on the next input', err);
    }
  }

  function stopVideo() {
    const element = video;
    if (!element) return;
    video = undefined;

    element.pause();
    element.removeAttribute('src');
    element.load();
    element.remove();
  }

  function onGesture() {
    if (video) {
      // Safari only keeps the screen on for a video with sound. The clip is silent, and unmuting takes a gesture
      video.muted = false;
      void play(video);
    }
    // A lock that got refused before may be granted now
    void acquire();
  }

  document.addEventListener('visibilitychange', acquire);
  // Captured, so a handler on the page can't swallow the event
  for (const type of GESTURE_EVENTS) window.addEventListener(type, onGesture, true);
  void acquire();

  return () => {
    stopped = true;
    document.removeEventListener('visibilitychange', acquire);
    for (const type of GESTURE_EVENTS) window.removeEventListener(type, onGesture, true);
    void lock?.release();
    lock = undefined;
    stopVideo();
  };
}
