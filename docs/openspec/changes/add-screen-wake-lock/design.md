# Design

## Context

The device view keeps the screen awake (see docs/architecture/client.md, "Keeping screens awake"). It has been tested in headless desktop browsers only, not on a TV, a tablet or an HTTPS setup.

## Decisions

- A Screen Wake Lock in a secure context; a bundled video behind the page over plain HTTP or when the lock is refused
- The video fills the viewport and rewinds itself instead of using `loop`, based on reading the Chromium and WebKit sources (not tested on devices)

## Risks / Trade-offs

- A TV's own screensaver or power saving may override both mechanisms → the TV setting has to be changed
- A TV with one hardware video decoder may have trouble playing this video next to a scenery video → check while verifying task 1.2

## Open Questions

- The first input unmutes the (silent) video in every browser, though only Safari is believed to need it. On a phone or tablet this may take audio focus or show a media indicator. Unmute on WebKit only?
- The clip is WebM only, so iOS before 17.4 and TVs without VP9 have no working fallback. Add an H.264 MP4 clip?
- An iPad over plain HTTP needs one tap. Should the screen show a hint?
