/**
 * Generates `src/lib/devices/keep-awake.webm`, the clip the device view plays to keep a screen awake when it
 * can't take a wake lock: 4 seconds of black VP9 video with a silent Opus track.
 *
 * Needs an ffmpeg with the `libvpx-vp9` encoder. The one Playwright installs will do, find it in the
 * `ms-playwright/ffmpeg-*` cache folder. Run from `client/`:
 *
 *   FFMPEG=/path/to/ffmpeg node scripts/generate-keep-awake-video.mjs
 */
import { chromium } from '@playwright/test';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

// Kept under 5 seconds: Chrome is expected to treat media that short as a passing sound once unmuted, rather than
// offering media controls for it (not verified on a device)
const SECONDS = 4;
const FRAMES_PER_SECOND = 5;

const ffmpeg = process.env.FFMPEG || 'ffmpeg';
const output = fileURLToPath(new URL('../src/lib/devices/keep-awake.webm', import.meta.url));

/** Splits ffmpeg options without spaces in their values, paths are passed separately */
const flags = (options) => options.split(' ');

function run(args, input) {
  const result = spawnSync(ffmpeg, ['-y', '-loglevel', 'error', ...args], { input });
  if (result.status !== 0) {
    throw new Error(`ffmpeg failed: ${result.error?.message ?? result.stderr.toString()}`);
  }
}

// The browser supplies what a minimal ffmpeg can't make itself: a black frame and silent Opus audio
async function record() {
  const browser = await chromium.launch({ args: ['--autoplay-policy=no-user-gesture-required'] });

  try {
    const page = await browser.newPage();

    return await page.evaluate(async (seconds) => {
      const canvas = document.createElement('canvas');
      canvas.width = canvas.height = 64;
      const context = canvas.getContext('2d');
      context.fillRect(0, 0, canvas.width, canvas.height);

      const audio = new AudioContext();
      await audio.resume();
      const destination = audio.createMediaStreamDestination();
      destination.channelCount = 1;
      const silence = audio.createConstantSource();
      silence.offset.value = 0;
      silence.connect(destination);
      silence.start();

      const recorder = new MediaRecorder(destination.stream, {
        mimeType: 'audio/webm;codecs=opus',
        audioBitsPerSecond: 6000
      });
      const chunks = [];
      recorder.ondataavailable = (event) => chunks.push(event.data);
      const stopped = new Promise((resolve) => (recorder.onstop = resolve));
      recorder.start();
      // A bit longer than needed, ffmpeg cuts it to length
      await new Promise((resolve) => setTimeout(resolve, (seconds + 1) * 1000));
      recorder.stop();
      await stopped;
      await audio.close();

      const bytes = new Uint8Array(await new Blob(chunks).arrayBuffer());

      return {
        frame: canvas.toDataURL('image/jpeg').split(',')[1],
        audio: btoa(String.fromCharCode(...bytes))
      };
    }, SECONDS);
  } finally {
    await browser.close();
  }
}

const { frame, audio } = await record();
const work = mkdtempSync(join(tmpdir(), 'keep-awake-'));

try {
  const video = join(work, 'video.webm');
  const sound = join(work, 'audio.webm');
  writeFileSync(sound, Buffer.from(audio, 'base64'));

  const frames = Array(SECONDS * FRAMES_PER_SECOND).fill(Buffer.from(frame, 'base64'));
  const input = `-f image2pipe -c:v mjpeg -framerate ${FRAMES_PER_SECOND} -i pipe:0`;
  run([...flags(input), ...flags('-c:v libvpx-vp9 -b:v 1k'), video], Buffer.concat(frames));
  // Copying the streams into one file gives it a duration and an index, which a recording lacks
  const mux = `-map 0:v -map 1:a -c copy -t ${SECONDS}`;
  run(['-i', video, '-i', sound, ...flags(mux), output]);
} finally {
  rmSync(work, { recursive: true, force: true });
}

console.log(`wrote ${output} (${statSync(output).size} bytes)`);
