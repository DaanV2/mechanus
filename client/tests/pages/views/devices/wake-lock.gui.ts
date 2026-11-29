import { expect, test, type Page } from '@playwright/test';

const VIEW = '/views/devices/';
/** An origin that isn't localhost, so the browser treats it as insecure, like a Mechanus server on the LAN */
const LAN_ORIGIN = 'http://mechanus.test';

/** What the fake wake lock below records about the calls made to it */
interface FakeLocks {
  requests: number;
  held: number;
  /** Takes the lock away while the page stays visible, as a browser saving power may */
  drop(): void;
  hide(): void;
  show(): void;
}

declare global {
  interface Window {
    fakeLocks: FakeLocks;
  }
}

/**
 * Replaces the Screen Wake Lock API, which like a browser takes the lock away when the page gets hidden.
 * The first `refusals` requests are rejected.
 */
async function fakeWakeLock(page: Page, refusals = 0) {
  await page.addInitScript((refusals) => {
    let visibility: DocumentVisibilityState = 'visible';
    Object.defineProperty(document, 'visibilityState', { get: () => visibility });

    const sentinels = new Set<EventTarget & { release(): Promise<void> }>();
    window.fakeLocks = {
      requests: 0,
      get held() {
        return sentinels.size;
      },
      drop() {
        for (const sentinel of [...sentinels]) void sentinel.release();
      },
      hide() {
        visibility = 'hidden';
        document.dispatchEvent(new Event('visibilitychange'));
        this.drop();
      },
      show() {
        visibility = 'visible';
        document.dispatchEvent(new Event('visibilitychange'));
      }
    };

    Object.defineProperty(navigator, 'wakeLock', {
      value: {
        async request() {
          window.fakeLocks.requests++;
          if (window.fakeLocks.requests <= refusals)
            throw new DOMException('refused', 'NotAllowedError');

          const sentinel = Object.assign(new EventTarget(), {
            async release() {
              if (sentinels.delete(sentinel)) sentinel.dispatchEvent(new Event('release'));
            }
          });
          sentinels.add(sentinel);

          return sentinel;
        }
      }
    });
  }, refusals);
}

const video = (page: Page) => page.locator('video[data-keep-awake]');

/** Whether the fallback video is playing, and with or without sound */
function playback(page: Page) {
  return video(page).evaluate((v: HTMLVideoElement) => ({ paused: v.paused, muted: v.muted }));
}

test.describe('device view stays awake', () => {
  test.beforeEach(async ({ page }) => {
    // Looks like a paired device, without a server behind it
    await page.addInitScript(() => {
      const claims = btoa(JSON.stringify({ exp: Date.now() / 1000 + 3600 }));
      localStorage.setItem('device-token', `header.${claims}.signature`);
      localStorage.setItem('device-refresh-token', `header.${claims}.signature`);
    });
    await page.route(/:8080\//, (route) => route.abort());
    await page.routeWebSocket(/:8080\//, () => {});
  });

  test('takes a wake lock, again after the page was hidden', async ({ page }) => {
    await fakeWakeLock(page);
    await page.goto(VIEW);

    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(1);

    await page.evaluate(() => window.fakeLocks.hide());
    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(0);
    expect(await page.evaluate(() => window.fakeLocks.requests)).toBe(1);

    await page.evaluate(() => window.fakeLocks.show());
    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(1);
    expect(await page.evaluate(() => window.fakeLocks.requests)).toBe(2);
    await expect(video(page)).toHaveCount(0);
  });

  test('takes a wake lock again when the browser takes it away', async ({ page }) => {
    await fakeWakeLock(page);
    await page.goto(VIEW);
    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(1);

    await page.evaluate(() => window.fakeLocks.drop());

    await expect.poll(() => page.evaluate(() => window.fakeLocks.requests)).toBe(2);
    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(1);
  });

  test('plays a video when the wake lock is refused', async ({ page }) => {
    await fakeWakeLock(page, Number.MAX_SAFE_INTEGER);
    await page.goto(VIEW);

    await expect.poll(() => playback(page)).toEqual({ paused: false, muted: true });
  });

  test('swaps the video for a wake lock that is granted later', async ({ page }) => {
    await fakeWakeLock(page, 1);
    await page.goto(VIEW);
    await expect.poll(() => playback(page)).toMatchObject({ paused: false });

    await page.keyboard.press('Enter');

    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(1);
    await expect(video(page)).toHaveCount(0);
  });

  test('releases the wake lock when the view is left', async ({ page }) => {
    await fakeWakeLock(page);
    await page.goto(VIEW);
    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(1);

    await leaveView(page);

    await expect.poll(() => page.evaluate(() => window.fakeLocks.held)).toBe(0);
    await page.evaluate(() => window.fakeLocks.show());
    expect(await page.evaluate(() => window.fakeLocks.requests)).toBe(1);
  });

  test.describe('over plain HTTP', () => {
    test.beforeEach(async ({ page, baseURL }) => {
      await page.route(`${LAN_ORIGIN}/**`, async (route) => {
        const url = route.request().url().replace(LAN_ORIGIN, baseURL!);
        await route.fulfill({ response: await route.fetch({ url }) });
      });
    });

    // A test can end while the page is still loading files, which would fail the run
    test.afterEach(({ page }) => page.unrouteAll({ behavior: 'ignoreErrors' }));

    test('plays a muted video that fills the screen and never ends', async ({ page }) => {
      await page.goto(LAN_ORIGIN + VIEW);

      expect(await page.evaluate(() => [window.isSecureContext, 'wakeLock' in navigator])).toEqual([
        false,
        false
      ]);
      await expect.poll(() => playback(page)).toEqual({ paused: false, muted: true });
      await expect(video(page)).toHaveJSProperty('loop', false);
      await expect(video(page)).toHaveAttribute('playsinline', '');
      await expect(video(page)).toBeInViewport({ ratio: 1 });
      expect(await video(page).boundingBox()).toEqual({ x: 0, y: 0, ...page.viewportSize() });

      // Longer than the clip, so it has to start over to still be playing
      const seen = await video(page).evaluate(async (v: HTMLVideoElement) => {
        let rewinds = 0;
        let ended = 0;
        v.addEventListener('seeked', () => rewinds++);
        v.addEventListener('ended', () => ended++);
        await new Promise((resolve) => setTimeout(resolve, 6000));

        return { rewinds, ended, duration: v.duration, paused: v.paused };
      });
      expect(seen.duration).toBeCloseTo(4, 0);
      expect(seen.rewinds).toBeGreaterThanOrEqual(2);
      expect(seen.ended).toBe(0);
      expect(seen.paused).toBe(false);
    });

    test('resumes the video when the page is shown again', async ({ page }) => {
      await fakeVisibility(page);
      await page.goto(LAN_ORIGIN + VIEW);
      await expect.poll(() => playback(page)).toMatchObject({ paused: false });

      await page.evaluate(() => window.fakeLocks.hide());
      await video(page).evaluate((v: HTMLVideoElement) => v.pause());
      await page.waitForTimeout(200);
      expect(await playback(page)).toMatchObject({ paused: true });

      await page.evaluate(() => window.fakeLocks.show());
      await expect.poll(() => playback(page)).toMatchObject({ paused: false });
    });

    test('starts the video on input when autoplay is blocked', async ({ page }) => {
      await page.addInitScript(() => {
        const play = HTMLMediaElement.prototype.play;
        let gesture = false;
        window.addEventListener('keydown', () => (gesture = true), true);
        HTMLMediaElement.prototype.play = function () {
          if (!gesture) return Promise.reject(new DOMException('blocked', 'NotAllowedError'));

          return play.call(this);
        };
      });
      await page.goto(LAN_ORIGIN + VIEW);
      await expect(video(page)).toHaveCount(1);
      expect(await playback(page)).toMatchObject({ paused: true });

      await page.keyboard.press('Enter');

      await expect.poll(() => playback(page)).toMatchObject({ paused: false });
    });

    test('unmutes the video on input', async ({ page }) => {
      await page.goto(LAN_ORIGIN + VIEW);
      await expect.poll(() => playback(page)).toEqual({ paused: false, muted: true });

      await page.mouse.click(10, 10);

      await expect.poll(() => playback(page)).toEqual({ paused: false, muted: false });
    });

    test('keeps playing muted when sound is refused', async ({ page }) => {
      // Like Chrome does without a user gesture: unmuting pauses, and playing with sound is rejected
      await page.addInitScript(() => {
        const { prototype } = HTMLMediaElement;
        const { play } = prototype;
        const muted = Object.getOwnPropertyDescriptor(prototype, 'muted')!;
        Object.defineProperty(prototype, 'muted', {
          ...muted,
          set(this: HTMLMediaElement, value: boolean) {
            muted.set!.call(this, value);
            if (!value) this.pause();
          }
        });
        prototype.play = function () {
          if (!this.muted) return Promise.reject(new DOMException('blocked', 'NotAllowedError'));

          return play.call(this);
        };
      });
      await page.goto(LAN_ORIGIN + VIEW);
      await expect.poll(() => playback(page)).toEqual({ paused: false, muted: true });

      await page.mouse.click(10, 10);
      await page.waitForTimeout(200);

      expect(await playback(page)).toEqual({ paused: false, muted: true });
    });

    test('removes the video when the view is left', async ({ page }) => {
      await page.goto(LAN_ORIGIN + VIEW);
      await expect.poll(() => playback(page)).toMatchObject({ paused: false });
      const element = await video(page).elementHandle();

      await leaveView(page);

      await expect(video(page)).toHaveCount(0);
      expect(
        await element!.evaluate((v: HTMLVideoElement) => [v.paused, v.getAttribute('src')])
      ).toEqual([true, null]);

      // Input and visibility changes on the next page must not bring it back
      await page.mouse.click(10, 10);
      await page.evaluate(() => document.dispatchEvent(new Event('visibilitychange')));
      await expect(video(page)).toHaveCount(0);
    });
  });
});

/** Lets a test hide and show the page, without a wake lock API */
async function fakeVisibility(page: Page) {
  await page.addInitScript(() => {
    let visibility: DocumentVisibilityState = 'visible';
    Object.defineProperty(document, 'visibilityState', { get: () => visibility });
    const set = (state: DocumentVisibilityState) => {
      visibility = state;
      document.dispatchEvent(new Event('visibilitychange'));
    };
    window.fakeLocks = {
      requests: 0,
      held: 0,
      drop: () => {},
      hide: () => set('hidden'),
      show: () => set('visible')
    };
  });
}

/** Navigates away inside the app, like following a link, so the view is unmounted without a page load */
async function leaveView(page: Page) {
  await page.evaluate(() => {
    const link = document.createElement('a');
    link.href = '/about/';
    link.textContent = 'leave';
    link.style.cssText = 'position:fixed;top:50%;left:50%;z-index:1000;color:white';
    document.body.append(link);
  });
  await page.getByText('leave', { exact: true }).click();
  await page.waitForURL('**/about/');
}
