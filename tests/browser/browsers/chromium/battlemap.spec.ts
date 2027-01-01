import { type Browser, type Page } from "@playwright/test";
import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { Actor } from "../../../lib/api/actor";
import { Character } from "../../../lib/api/characters";
import { followed } from "../../../lib/api/pages";
import { Scene } from "../../../lib/api/scenes";
import { watchFrames } from "../../../lib/devices/frames";
import { pairTouchScreen } from "../../../lib/devices/pair";
import { fingers } from "../../../lib/devices/touch";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// The example scene from docs/examples/battlemap: 16 x 9 cells, so at the default 1280 x 720 viewport
// one grid cell is 80 screen pixels.
const SCENE = "example-tavern";
const DEVICE = "example-tv";
const CELL = 80;

const FLOOR = "#8a6a4a";
const FLOOR_NIGHT = "#1f2a44";
const RUG = "#7c2d2d";
const BARREL = "#3f2a14";
const BARKEEP = "#16a34a";
const HERO = "#2563eb";
const SPY = "#dc2626";

// The tests share the one active scene and its saved state, so they run one after the other and put back what
// they changed
test.describe.configure({ mode: "serial" });

// Scenes are played by a campaign, so one is selected before anything is activated
test.beforeAll(async ({ request }) => {
  await Campaign.play(await Actor.admin(request));
});

/** A screenshot takes seconds where the browser renders in software, such as on CI. */
const SLOW = { timeout: 15000 };

type RGB = [number, number, number];

/** The colours at the given screen positions, read from a screenshot of the canvas as the user sees it. */
async function colorsAt(page: Page, points: [number, number][]): Promise<RGB[]> {
  const png = await page.locator("canvas").screenshot();

  return page.evaluate(
    async ({ data, points }) => {
      const image = new Image();
      image.src = `data:image/png;base64,${data}`;
      await image.decode();

      const canvas = document.createElement("canvas");
      canvas.width = image.width;
      canvas.height = image.height;
      const context = canvas.getContext("2d")!;
      context.drawImage(image, 0, 0);

      return points.map(([x, y]) => [...context.getImageData(x, y, 1, 1).data.slice(0, 3)] as RGB);
    },
    { data: png.toString("base64"), points },
  );
}

function isColor(actual: RGB, hex: string): boolean {
  const expected = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));

  return actual.every((v, i) => Math.abs(v - expected[i]) <= 6);
}

/** The screen position of the center of a grid cell. */
function cell(x: number, y: number): [number, number] {
  return [(x + 0.5) * CELL, (y + 0.5) * CELL];
}

/**
 * Expects each named point to have its colour. All points are read from one screenshot, as a screenshot
 * takes seconds where the browser renders in software, such as on CI.
 */
async function expectColors(page: Page, expected: Record<string, [[number, number], string]>) {
  const names = Object.keys(expected);

  await expect
    .poll(
      async () => {
        const colors = await colorsAt(page, names.map((name) => expected[name][0]));

        return names.filter((name, i) => !isColor(colors[i], expected[name][1]));
      },
      { message: "points with the wrong colour", timeout: 15000 },
    )
    .toEqual([]);
}

test.describe("battle map on a TV", { tag: ["@scenes", "@battlemap"] }, () => {
  test("shows the layers, grid and entities of the active scene", async ({ page, admin }) => {
    await test.step("by activating the example scene", async () => {
      await Scene.activate(admin, SCENE);
      await Scene.setVariant(admin);
    });

    await test.step("by opening the screen of the device, which takes a logged in user", async () => {
      await login(page, User.createAdmin());
      await page.goto(`/views/devices/?device=${DEVICE}`);
      await expect(page.locator("canvas")).toBeVisible();
    });

    await test.step("image layers are drawn in order", async () => {
      await expectColors(page, {
        "the floor image": [cell(3, 6), FLOOR],
        "the rug image, on top of the floor": [cell(7, 4), RUG],
      });
    });

    await test.step("grid lines are drawn", async () => {
      const y = cell(3, 6)[1];
      const colors = await colorsAt(page, [316, 317, 318, 319, 320, 321, 322, 323, 324].map((x) => [x, y]));

      expect(colors.some((c) => !isColor(c, FLOOR)), "a grid line between cell 3 and 4").toBe(true);
    });

    await test.step("instance groups draw one asset at every position", async () => {
      await expectColors(page, {
        "the first barrel": [cell(1, 1), BARREL],
        "the second barrel": [cell(2, 1), BARREL],
        "the third barrel": [cell(14, 7), BARREL],
      });
    });

    await test.step("entities are drawn, and hidden ones aren't", async () => {
      const [x, y] = cell(4, 4);

      await expectColors(page, {
        "the barkeep's token": [cell(11, 2), BARKEEP],
        "the hero's placeholder token": [[x - 28, y], HERO],
        "the floor, where the hidden spy stands": [cell(5, 7), FLOOR],
      });
    });

    await test.step("switching variant updates the TV", async () => {
      await Scene.setVariant(admin, "night");
      await expectColors(page, {
        "the night floor": [cell(3, 6), FLOOR_NIGHT],
        "the barkeep's token at night": [cell(11, 2), BARKEEP],
      });
    });
  });

  test("does not serve the map file, which names where hidden entities are", async ({ request }) => {
    const response = await request.get(`/assets/scenes/${SCENE}/maps/tavern.map.json`);

    expect(response.status()).toBe(404);
  });
});

declare global {
  interface Window {
    frameGate: { messages: number; hold(): Promise<void>; step(): void; release(): void };
  }
}

/**
 * Lets the test hold back the frames of a page, and then draw them one at a time, and count the messages the page
 * got from its WebSockets. Call it before the page loads.
 */
async function holdableFrames(page: Page) {
  await page.addInitScript(() => {
    const request = window.requestAnimationFrame.bind(window);
    let held: FrameRequestCallback[] | undefined;
    window.requestAnimationFrame = (frame) => (held ? held.push(frame) : request(frame));
    window.WebSocket = class extends WebSocket {
      constructor(url: string | URL, protocols?: string | string[]) {
        super(url, protocols);
        this.addEventListener("message", () => window.frameGate.messages++);
      }
    };
    window.frameGate = {
      messages: 0,
      // Resolves once the frames that were asked for before have run
      hold: () => {
        held = [];
        return new Promise((done) => request(() => done()));
      },
      step: () => held?.splice(0).forEach((frame) => frame(performance.now())),
      release: () => {
        const waiting = held ?? [];
        held = undefined;
        waiting.forEach((frame) => request(frame));
      },
    };
  });
}

test.describe("live play on the battle map", { tag: ["@scenes", "@battlemap"] }, () => {
  /** Opens the screen of the TV as a logged in user, who can move tokens on it. */
  async function openTV(page: Page) {
    await page.goto(`/views/devices/?device=${DEVICE}`);
    await expect(page.locator("canvas")).toBeVisible();
    await expectColors(page, { "the hero's placeholder token": [heroPoint(4, 4), HERO] });
  }

  /** A point on the hero's placeholder disc, left of the initial drawn in its middle. */
  function heroPoint(x: number, y: number): [number, number] {
    const [cx, cy] = cell(x, y);

    return [cx - 28, cy];
  }

  /** Drags the token in the one cell to the other. */
  async function drag(page: Page, from: [number, number], to: [number, number]) {
    await page.mouse.move(...cell(...from));
    // Without waiting in between: a press held still for half a second is a ping, not a drag, also on a slow machine
    await Promise.all([page.mouse.down(), page.mouse.move(...cell(...to), { steps: 10 })]);
    await page.mouse.up();
  }

  // Puts the scene back as configured, as the other tests expect it: hero at the map's position, spy hidden
  test.beforeEach(async ({ admin }) => {
    await Scene.restore(admin, SCENE);
  });

  test.afterEach(async ({ admin }) => {
    await Scene.restore(admin, SCENE);
  });

  test("dragging a token moves it on every screen and stores it in the scene state", async ({ page, admin }) => {
    await login(page, User.createAdmin());
    const frames = watchFrames(page);
    await openTV(page);
    const other = await page.context().newPage();
    await openTV(other);

    await test.step("by dragging the hero two cells right and down", async () => {
      await drag(page, [4, 4], [6, 6]);
      // A move, not a ping: this says which it was when the token didn't move
      await expect.poll(() => frames.sent, SLOW).toEqual(["move"]);
    });

    await test.step("the token moved on the screen it was dragged on", async () => {
      await expectColors(page, {
        "the hero at its new cell": [heroPoint(6, 6), HERO],
        "the floor where it stood": [heroPoint(4, 4), FLOOR],
      });
    });

    await test.step("and on the other screen showing the TV", async () => {
      await expectColors(other, {
        "the hero at its new cell": [heroPoint(6, 6), HERO],
        "the floor where it stood": [heroPoint(4, 4), FLOOR],
      });
    });

    await test.step("the position is kept in the scene state", async () => {
      expect(await Scene.position(admin, "hero")).toEqual({ x: 6, y: 6 });
    });
  });

  test("a token can be dragged as soon as the map is redrawn", async ({ page, admin, newActor }) => {
    const player = await newActor();
    await holdableFrames(page);
    await login(page, User.createAdmin());
    const frames = watchFrames(page);
    await openTV(page);

    // Who controls a token is part of the screen state. It changes no image, so the rebuild takes no loading
    await test.step("by drawing one frame after a new state arrived, which rebuilds the map", async () => {
      await page.evaluate(() => window.frameGate.hold());
      const before = await page.evaluate(() => window.frameGate.messages);
      const userIds = [await admin.userId(player.name)];
      await admin.call("scenes.v1.SceneService/SetEntityControllers", { entityId: "hero", userIds });
      // Polled with a timer, as the frames are held. Once counted, the page has handled the message as well
      await page.waitForFunction((n) => window.frameGate.messages > n, before, { polling: 50 });
      await page.evaluate(() => window.frameGate.step());
    });

    await test.step("and dragging the hero before the next one", async () => {
      await drag(page, [4, 4], [6, 6]);
      await page.evaluate(() => window.frameGate.release());
      await expect.poll(() => frames.sent, SLOW).toEqual(["move"]);
      await expect(page.getByRole("button", { name: "Follow table" }), "the map was not panned").toHaveCount(0);
    });
  });

  test("a screen opened later draws a moved token at its new position", async ({ page, admin }) => {
    await admin.call("scenes.v1.SceneService/MoveEntity", { entityId: "hero", position: { x: 6, y: 6 } });
    await login(page, User.createAdmin());
    await page.goto(`/views/devices/?device=${DEVICE}`);
    await expectColors(page, { "the hero at its new cell": [heroPoint(6, 6), HERO] });
  });

  test("the GM reveals and hides an entity from the GM view", async ({ page }) => {
    await login(page, User.createAdmin());
    await openTV(page);
    const gm = await page.context().newPage();
    await gm.goto("/views/game-master/");
    const spy = gm.getByTestId("entity-spy");
    await expect(spy).toContainText("Hidden");

    await test.step("the TV doesn't show the hidden spy", async () => {
      await expectColors(page, { "the floor, where the hidden spy stands": [cell(5, 7), FLOOR] });
    });

    await test.step("revealing the spy shows it on the TV", async () => {
      await spy.getByRole("button", { name: "Reveal" }).click();
      await expect(spy).toContainText("Visible");
      await expectColors(page, { "the spy's token": [cell(5, 7), SPY] });
    });

    await test.step("hiding it again removes it from the TV", async () => {
      await spy.getByRole("button", { name: "Hide" }).click();
      await expect(spy).toContainText("Hidden");
      await expectColors(page, { "the floor, where the hidden spy stands": [cell(5, 7), FLOOR] });
    });
  });

  test("the GM resets the scene to its configuration from the GM view", async ({ page, admin }) => {
    await login(page, User.createAdmin());
    await openTV(page);

    await test.step("by playing: moving the hero, revealing the spy and switching to night", async () => {
      await admin.call("scenes.v1.SceneService/MoveEntity", { entityId: "hero", position: { x: 6, y: 6 } });
      await admin.call("scenes.v1.SceneService/SetEntityHidden", { entityId: "spy", hidden: false });
      await Scene.setVariant(admin, "night");
      await expectColors(page, {
        "the night floor": [cell(3, 6), FLOOR_NIGHT],
        "the hero at its new cell": [heroPoint(6, 6), HERO],
        "the spy's token": [cell(5, 7), SPY],
      });
    });

    const gm = await page.context().newPage();
    await gm.goto("/views/game-master/");

    await test.step("cancelling the reset changes nothing", async () => {
      await gm.getByRole("button", { name: "Reset scene" }).click();
      const dialog = gm.getByRole("dialog");
      await expect(dialog).toContainText("Example tavern");
      await dialog.getByRole("button", { name: "Cancel" }).click();
      await expect(gm.getByTestId("entity-spy")).toContainText("Visible");
    });

    await test.step("confirming it puts the scene back as configured", async () => {
      await gm.getByRole("button", { name: "Reset scene" }).click();
      await gm.getByRole("dialog").getByRole("button", { name: "Reset" }).click();
      await expect(gm.getByTestId("entity-spy")).toContainText("Hidden");
    });

    await test.step("and the TV follows", async () => {
      await expectColors(page, {
        "the day floor": [cell(3, 6), FLOOR],
        "the hero at the map's position": [heroPoint(4, 4), HERO],
        "the floor, where the hidden spy stands": [cell(5, 7), FLOOR],
      });
    });
  });
  // Here rather than in general/, as the tests in this file are the ones that activate scenes
  test("the GM switches campaign and back, each keeps its own scene state", async ({ page, admin }) => {
    const first = await Campaign.create(admin);
    const second = await Campaign.create(admin);
    await login(page, User.createAdmin());
    await page.goto("/views/game-master/");
    const switcher = page.getByTestId("campaign-switcher");
    const spy = page.getByTestId("entity-spy");
    const activate = page.getByRole("button", { name: "Activate", exact: true });

    async function switchTo(campaign: Campaign) {
      await switcher.selectOption(campaign.id);
      await expect(switcher).toBeEnabled();
    }

    async function activateExample() {
      await Scene.activate(admin, SCENE);
      await page.reload();
    }

    await test.step("by revealing the spy in the first campaign", async () => {
      await switchTo(first);
      await expect(spy).toBeHidden();
      await expect(activate.first()).toBeEnabled();
      await activateExample();
      await spy.getByRole("button", { name: "Reveal" }).click();
      await expect(spy).toContainText("Visible");
    });

    await test.step("the second campaign starts without a scene, and has a hidden spy of its own", async () => {
      await switchTo(second);
      await expect(spy).toBeHidden();
      await activateExample();
      await expect(spy).toContainText("Hidden");
    });

    await test.step("back in the first campaign its scene is resumed as it was left", async () => {
      await switchTo(first);
      await expect(spy).toContainText("Visible");
      await page.reload();
      await expect(switcher).toHaveValue(first.id);
      await expect(spy).toContainText("Visible");
    });
  });

  test("the GM links an entity to a character", async ({ page, admin }) => {
    await Scene.activate(admin, SCENE);
    const campaign = await Campaign.create(admin);
    const character = await Character.create(admin, campaign.id, "Aragorn");

    await login(page, User.createAdmin());
    await page.goto("/views/game-master/");
    const select = page.getByRole("combobox", { name: "Character of Hero" });

    await test.step("by picking the character for the hero", async () => {
      await select.selectOption({ label: `Aragorn (${campaign.name})` });
      await expect(select).toBeEnabled();
      await page.reload();
      await expect(select).toHaveValue(character.id);
    });

    await test.step("by unlinking it again", async () => {
      await select.selectOption({ label: "None" });
      await expect(select).toBeEnabled();
      await page.reload();
      await expect(select).toHaveValue("");
    });
  });
  test("the GM places a character on the map, once", async ({ page, admin }) => {
    const campaign = await Campaign.create(admin);
    const name = `Gimli ${crypto.randomUUID().slice(0, 8)}`;
    const character = await Character.create(admin, campaign.id, name);

    await login(page, User.createAdmin());
    await page.goto("/views/game-master/");
    const form = page.getByRole("form", { name: "Place character" });
    await form.getByLabel("Character").selectOption({ label: `${name} (${campaign.name})` });
    await form.getByLabel("Column").fill("2");
    await form.getByLabel("Row").fill("3");
    await form.getByRole("button", { name: "Place" }).click();
    await expect(page.getByTestId(`entity-character-${character.id}`)).toContainText(name);

    await form.getByRole("button", { name: "Place" }).click();
    await expect(page.getByText(/on the map already/)).toBeVisible();
  });

  test("the GM decides who may move a token and can freeze movement", async ({ openPage, page, newActor }) => {
    const player = await newActor();
    const playerPage = await openPage();

    await login(page, User.createAdmin());
    await page.goto("/views/game-master/");
    const hero = page.getByTestId("entity-hero");

    await test.step("by giving the player control of the hero", async () => {
      await hero.getByRole("combobox", { name: "Give control of Hero" }).selectOption({ label: player.name });
      await expect(hero.getByRole("button", { name: `Take control of Hero from ${player.name}` })).toBeVisible();
    });

    await test.step("by the player moving it", async () => {
      await login(playerPage, player);
      await playerPage.goto("/views/devices/?device=players");
      await expect(playerPage.locator("canvas")).toBeVisible();
      await expectColors(playerPage, { "the hero": [heroPoint(4, 4), HERO] });
      await drag(playerPage, [4, 4], [6, 6]);
      await expectColors(playerPage, { "the moved hero": [heroPoint(6, 6), HERO] });
    });

    await test.step("by the token going back when movement is locked", async () => {
      await page.getByRole("button", { name: "Lock player movement" }).click();
      await expect(page.getByRole("button", { name: "Unlock player movement" })).toBeEnabled();
      await drag(playerPage, [6, 6], [8, 6]);
      await expectColors(playerPage, {
        "the hero where it was": [heroPoint(6, 6), HERO],
        "the floor where it was dropped": [heroPoint(8, 6), FLOOR],
      });
      await page.getByRole("button", { name: "Unlock player movement" }).click();
      await expect(page.getByRole("button", { name: "Lock player movement" })).toBeEnabled();
    });

    await test.step("by the token going back once control is taken away", async () => {
      await hero.getByRole("button", { name: `Take control of Hero from ${player.name}` }).click();
      await expect(hero.getByRole("button", { name: /Take control/ })).toHaveCount(0);
      await drag(playerPage, [6, 6], [8, 6]);
      await expectColors(playerPage, {
        "the hero where it was": [heroPoint(6, 6), HERO],
        "the floor where it was dropped": [heroPoint(8, 6), FLOOR],
      });
    });

    await playerPage.context().close();
  });

  const BLACK = "#000000";

  test("the GM covers the map in fog from the screen", async ({ openPage, page, newActor }) => {
    const player = await newActor();
    const playerPage = await openPage();
    const fog = page.getByRole("toolbar", { name: "Fog of war" });

    await test.step("by opening the screens as the GM and as a player", async () => {
      await login(page, User.createAdmin());
      await openTV(page);
      await login(playerPage, player);
      await playerPage.goto("/views/devices/?device=players");
      await expectColors(playerPage, { "the hero": [heroPoint(4, 4), HERO] });
      await expect(playerPage.getByRole("toolbar", { name: "Fog of war" })).toHaveCount(0);
    });

    await test.step("switching fog on covers the map for the player, the GM sees through it", async () => {
      await fog.getByRole("button", { name: "Fog off" }).click();
      await expect(fog.getByRole("button", { name: "Fog on" })).toBeVisible();
      await expectColors(playerPage, {
        "the floor": [cell(3, 6), BLACK],
        "the barkeep": [cell(11, 2), BLACK],
        "the hero, who no player controls yet": [heroPoint(4, 4), BLACK],
      });
      const [gm] = await colorsAt(page, [cell(11, 2)]);
      expect(isColor(gm, BLACK), "the GM sees the barkeep through the fog").toBe(false);
    });

    await playerPage.context().close();
  });

  test("the GM reveals and hides parts of the fog from the screen", async ({ openPage, page, newActor }) => {
    const player = await newActor();
    const playerPage = await openPage();
    const fog = page.getByRole("toolbar", { name: "Fog of war" });

    await test.step("by switching fog on as the GM, with the player looking on", async () => {
      await login(page, User.createAdmin());
      await openTV(page);
      await fog.getByRole("button", { name: "Fog off" }).click();
      await expect(fog.getByRole("button", { name: "Fog on" })).toBeVisible();
      await login(playerPage, player);
      await playerPage.goto("/views/devices/?device=players");
    });

    await test.step("clicking a room reveals it", async () => {
      await fog.getByRole("button", { name: "Reveal" }).click();
      // On the barkeep: a press on a token is a press on the map while a fog tool is used
      await page.mouse.click(...cell(11, 2));
      await expectColors(playerPage, {
        "the barkeep in the revealed room": [cell(11, 2), BARKEEP],
        "the floor outside it": [cell(3, 6), BLACK],
      });
    });

    await test.step("a drawn polygon fogs part of it again", async () => {
      await fog.getByRole("button", { name: "Hide" }).click();
      await fog.getByRole("button", { name: "Draw" }).click();
      for (const corner of [cell(10, 1), cell(13, 1), cell(13, 3), cell(10, 3)]) {
        await page.mouse.click(...corner);
      }
      await fog.getByRole("button", { name: "Finish" }).click();
      await expectColors(playerPage, { "the barkeep": [cell(11, 2), BLACK] });
    });

    await playerPage.context().close();
  });

  test("the fog never hides a token a player controls", async ({ openPage, page, admin, newActor }) => {
    const player = await newActor();
    const playerPage = await openPage();
    const fog = page.getByRole("toolbar", { name: "Fog of war" });

    await test.step("by switching fog on as the GM, with the player looking on", async () => {
      await login(page, User.createAdmin());
      await page.goto(`/views/devices/?device=${DEVICE}`);
      await fog.getByRole("button", { name: "Fog off" }).click();
      await expect(fog.getByRole("button", { name: "Fog on" })).toBeVisible();
      await login(playerPage, player);
      await playerPage.goto("/views/devices/?device=players");
    });

    await test.step("by giving the player control of the hero", async () => {
      const id = await admin.userId(player.name);
      await admin.call("scenes.v1.SceneService/SetEntityControllers", { entityId: "hero", userIds: [id] });
      await expectColors(playerPage, {
        "the hero": [heroPoint(4, 4), HERO],
        "the floor around it": [cell(3, 6), BLACK],
      });
    });

    await test.step("switching fog off shows everything again", async () => {
      await fog.getByRole("button", { name: "Fog on" }).click();
      await expectColors(playerPage, {
        "the floor": [cell(3, 6), FLOOR],
        "the barkeep": [cell(11, 2), BARKEEP],
      });
    });

    await playerPage.context().close();
  });

  test("the GM adjusts the lights, music and presets from the GM view", async ({ page, admin }) => {
    await login(page, User.createAdmin());
    await page.goto("/views/game-master/");
    const light = page.getByTestId("light-ambient");
    const music = page.getByTestId("music-music");
    const fog = page.getByTestId("custom-fog-machine");
    await expect(light).toContainText("60%");

    await test.step("by dimming the light, pausing the music and pressing a preset", async () => {
      await light.getByLabel("Brightness").fill("0.25");
      await expect(light).toContainText("25%");
      await music.getByRole("button", { name: "Pause" }).click();
      await expect(music.getByRole("button", { name: "Play" })).toBeVisible();
      await fog.getByRole("button", { name: "Fog burst" }).click();
      await expect(fog.getByRole("button", { name: "Fog burst" })).toHaveAttribute("aria-pressed", "true");
    });

    await test.step("which is still so after a reload", async () => {
      await page.reload();
      await expect(light).toContainText("25%");
      await expect(light).toContainText("Adjusted");
      await expect(music.getByRole("button", { name: "Play" })).toBeVisible();
      await expect(fog.getByRole("button", { name: "Fog burst" })).toHaveAttribute("aria-pressed", "true");
    });

    await test.step("dropping one adjustment leaves the others", async () => {
      await light.getByRole("button", { name: "Drop" }).click();
      await expect(light).toContainText("60%");
      await expect(light).not.toContainText("Adjusted");
      await expect(music).toContainText("Adjusted");
    });

    await test.step("and switching the variant drops the rest", async () => {
      await Scene.setVariant(admin, "night");
      await page.reload();
      await expect(light).toContainText("20%");
      await expect(music).not.toContainText("Adjusted");
      await expect(fog.getByRole("button", { name: "Fog off" })).toBeVisible();
      await expect(fog).not.toContainText("Adjusted");
    });
  });
});

// The screens of the touch tests are in tests/test-data/config/rooms/room.yaml
test.describe("a preset made in the editor", { tag: ["@scenes", "@editor"] }, () => {
  test("has its button in the GM view when the scene is active", async ({ page, admin }) => {
    const id = `editor-preset-${Date.now()}`;
    await login(page, admin);

    await test.step("by adding it to a custom target of a new scene", async () => {
      await page.goto("/views/game-master/scene/");
      await page.getByRole("textbox", { name: "ID (file name)" }).fill(id);
      await page.getByRole("combobox", { name: "New custom target" }).fill("fog");
      await page.getByRole("button", { name: "Add custom target" }).click();
      await page.getByRole("combobox", { name: "Preset target" }).fill("fog");
      await page.getByRole("button", { name: "Add preset" }).click();
      await page.getByRole("textbox", { name: "Preset ID" }).fill("burst");
      await page.getByRole("textbox", { name: "Preset name" }).fill("Burst");
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("status").filter({ hasText: "Saved" })).toBeVisible();
    });

    await test.step("by activating the scene", async () => {
      await Scene.activate(admin, id);
      await page.goto("/views/game-master/");
      await expect(page.getByRole("button", { name: "Burst" })).toBeVisible();
    });

    await test.step("by putting the other scene back and removing this one", async () => {
      await Scene.activate(admin, SCENE);
      await page.goto(`/views/game-master/scene/?id=${id}`);
      await page.getByRole("button", { name: "Delete scene" }).click();
      await page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true }).click();
      await page.waitForURL(/\/views\/game-master\/$/);
    });
  });
});

test.describe("the GM page while others change the scene", { tag: ["@scenes"] }, () => {
  test.beforeEach(async ({ page, admin }) => {
    await Scene.restore(admin, SCENE);
    await login(page, admin);
  });

  test.afterEach(async ({ admin }) => {
    await Scene.restore(admin, SCENE);
  });

  async function openGM(page: Page) {
    const follows = followed(page);
    await page.goto("/views/game-master/");
    await follows;
    await expect(page.getByTestId("entity-spy")).toContainText("Hidden");
  }

  const variant = (page: Page, name: string) => page.getByRole("button", { name, exact: true });

  test("follows what is done in another tab, and keeps what is being typed", async ({ page }) => {
    await openGM(page);
    const other = await page.context().newPage();
    await openGM(other);
    const form = page.getByLabel("Name", { exact: true });
    await form.fill("Goblin");

    await variant(other, "Night").click();
    await expect(variant(page, "Night")).toHaveAttribute("aria-pressed", "true");
    await expect(variant(page, "Base")).toHaveAttribute("aria-pressed", "false");

    await other.getByTestId("entity-spy").getByRole("button", { name: "Reveal" }).click();
    await expect(page.getByTestId("entity-spy")).toContainText("Visible");

    await expect(form).toHaveValue("Goblin");
  });

  test("follows to a campaign that was made after it was opened, and back", async ({ page, admin }) => {
    await openGM(page);
    const switcher = page.getByTestId("campaign-switcher");
    const before = await switcher.inputValue();

    const campaign = await Campaign.play(admin);
    await expect(switcher).toHaveValue(campaign.id);
    await expect(page.getByTestId("entity-spy")).toHaveCount(0);

    await admin.call("scenes.v1.SceneService/SwitchCampaign", { campaignId: before });
    await expect(switcher).toHaveValue(before);
    await expect(page.getByTestId("entity-spy")).toBeVisible();
  });

  test("a slow read doesn't undo what the GM does meanwhile", async ({ page, admin }) => {
    await openGM(page);
    let release = () => {};
    const held = new Promise<void>((resolve) => (release = resolve));
    let answered = () => {};
    const old = new Promise<void>((resolve) => (answered = resolve)); // The server answered the slow read
    let slow = true;
    await page.route("**/scenes.v1.SceneService/GetActive", async (route) => {
      const response = await route.fetch();
      if (slow) {
        slow = false;
        answered();
        await held;
      }
      await route.fulfill({ response });
    });

    await admin.call("scenes.v1.SceneService/SetMovementLock", { locked: true });
    await old;
    await variant(page, "Night").click();
    await expect(variant(page, "Night")).toHaveAttribute("aria-pressed", "true");

    const arrived = page.waitForResponse((response) => response.url().endsWith("SceneService/GetActive"));
    release();
    await arrived;
    await page.waitForTimeout(500);
    await expect(variant(page, "Night")).toHaveAttribute("aria-pressed", "true");
    // What the dropped read was for shows as well
    await expect(page.getByRole("button", { name: "Unlock player movement" })).toBeVisible();
  });
});

test.describe("touch screens and map tools", { tag: ["@scenes", "@battlemap", "@touch"] }, () => {
  const screens: Page[] = [];

  /** Pairs a touch screen and waits until it shows the map, recording what it sends and gets. */
  async function openTouchScreen(browser: Browser, admin: Actor, deviceId: string) {
    let frames!: ReturnType<typeof watchFrames>;
    const page = await pairTouchScreen(browser, admin, deviceId, {
      beforePairing: async (opened) => {
        frames = watchFrames(opened);
      },
    });
    screens.push(page);
    await expectColors(page, { "the hero": [heroPoint, HERO] });

    return { page, frames, touch: await fingers(page) };
  }

  /** Opens the screen players use, as a logged in user. */
  async function openOwnDevice(browser: Browser, user: User) {
    const context = await browser.newContext({ viewport: { width: 1280, height: 720 } });
    const page = await context.newPage();
    screens.push(page);
    const frames = watchFrames(page);
    await login(page, user);
    await page.goto("/views/devices/?device=players");
    await expectColors(page, { "the hero": [heroPoint, HERO] });

    return { page, frames };
  }

  const [heroX, heroY] = cell(4, 4);
  const heroPoint: [number, number] = [heroX - 28, heroY];
  const tools = (page: Page) => page.getByRole("toolbar", { name: "Map tools" });
  const button = (page: Page, name: string) => tools(page).getByRole("button", { name });
  /** For what should not happen, there is nothing to wait for but time. */
  const settle = (page: Page) => page.waitForTimeout(1000);

  const heroPosition = (admin: Actor) => Scene.position(admin, "hero");

  async function shown(page: Page) {
    // The map without the toolbars and the overlay
    return (await page.screenshot({ clip: { x: 100, y: 100, width: 1000, height: 500 } })).toString("base64");
  }

  async function mouseDrag(page: Page, from: [number, number], to: [number, number]) {
    await page.mouse.move(...from);
    await page.mouse.down();
    await page.mouse.move(...to, { steps: 8 });
    await page.mouse.up();
  }

  test.beforeEach(async ({ admin }) => {
    await Scene.restore(admin, SCENE);
  });

  test.afterEach(async ({ admin }) => {
    for (const page of screens.splice(0)) await page.context().close();
    await Scene.restore(admin, SCENE);
  });

  test("a paired screen does what its touch mode allows", async ({ browser, admin }) => {
    await test.step("off: nothing is sent and there are no tools", async () => {
      const off = await openTouchScreen(browser, admin, "touch-off");
      await off.touch.drag(heroPoint, cell(7, 6));
      await off.touch.down(cell(9, 6));
      await settle(off.page);
      await off.touch.up();
      expect(off.frames.sent).toEqual([]);
      await expect(tools(off.page)).toHaveCount(0);
    });

    await test.step("view: dragging a token pans the map", async () => {
      const view = await openTouchScreen(browser, admin, DEVICE);
      await view.touch.drag(cell(4, 4), cell(6, 4));
      await expect.poll(() => view.frames.sent).toEqual(["camera"]);
      expect(await heroPosition(admin)).toBeUndefined();
      await Scene.reset(admin, SCENE);
    });

    await test.step("control: dragging a token moves it, two fingers zoom", async () => {
      const control = await openTouchScreen(browser, admin, "touch-control");
      await control.touch.drag(cell(4, 4), cell(6, 6));
      await expect.poll(() => heroPosition(admin)).toEqual({ x: 6, y: 6 });
      expect(control.frames.sent).toEqual(["move"]);

      control.frames.clear();
      const before = await shown(control.page);
      // Starting on the token, which must not move
      await control.touch.down(cell(6, 6), cell(9, 6));
      await control.touch.move(cell(5, 6), cell(10, 6));
      await control.touch.up();
      await expect.poll(() => control.frames.sent).toEqual(["camera"]);
      expect(await shown(control.page)).not.toBe(before);
      expect(await heroPosition(admin)).toEqual({ x: 6, y: 6 });
    });
  });

  test("the lock stops the touch screens, not the users", async ({ browser, admin }) => {
    const table = await openTouchScreen(browser, admin, "touch-control");
    const own = await openOwnDevice(browser, User.createAdmin());

    await admin.call("scenes.v1.SceneService/SetTouchLock", { locked: true });
    await expect(tools(table.page)).toHaveCount(0);
    await table.touch.drag(cell(4, 4), cell(6, 6));
    await table.touch.down(cell(9, 6));
    await settle(table.page);
    await table.touch.up();
    expect(table.frames.sent).toEqual([]);
    await expect(tools(own.page)).toBeVisible();

    await admin.call("scenes.v1.SceneService/SetTouchLock", { locked: false });
    await expect(tools(table.page)).toBeVisible();
  });

  test("a ping shows on the other screens, by long press or with the tool", async ({ browser, admin }) => {
    const table = await openTouchScreen(browser, admin, "touch-control");
    const own = await openOwnDevice(browser, User.createAdmin());

    await test.step("a long press on a token pings and leaves it", async () => {
      await table.touch.down(cell(4, 4));
      await expect.poll(() => own.frames.received).toEqual(["ping"]);
      await table.touch.up();
      await settle(table.page);
      expect(table.frames.sent).toEqual(["ping"]);
      expect(await heroPosition(admin)).toBeUndefined();
    });

    await test.step("a cancelled touch doesn't ping", async () => {
      table.frames.clear();
      await table.touch.down(cell(9, 6));
      await table.touch.cancel();
      await settle(table.page);
      expect(table.frames.sent).toEqual([]);
    });

    await test.step("holding the mouse button still pings too", async () => {
      table.frames.clear();
      await own.page.mouse.move(...cell(9, 5));
      await own.page.mouse.down();
      await expect.poll(() => table.frames.received).toEqual(["ping"]);
      await own.page.mouse.up();
    });

    await test.step("with the ping tool a click is enough", async () => {
      table.frames.clear();
      await button(own.page, "Ping").click();
      await own.page.mouse.click(...cell(9, 5));
      await expect.poll(() => table.frames.received).toEqual(["ping"]);
    });
  });

  test("a ruler is private until shown to others", async ({ browser, admin }) => {
    const table = await openTouchScreen(browser, admin, "touch-control");
    const own = await openOwnDevice(browser, User.createAdmin());
    await button(own.page, "Ruler").click();

    await test.step("private: nothing is sent, and the map doesn't move", async () => {
      const before = await shown(own.page);
      await own.page.mouse.move(...cell(4, 3));
      await own.page.mouse.down();
      await own.page.mouse.move(...cell(7, 6), { steps: 8 });
      await expect.poll(() => shown(own.page), { message: "the ruler", ...SLOW }).not.toBe(before);
      await own.page.mouse.up();
      await expect.poll(() => shown(own.page), SLOW).toBe(before);
      expect(own.frames.sent).toEqual([]);
    });

    await test.step("shown to others until let go", async () => {
      await button(own.page, "Show others").click();
      const before = await shown(table.page);
      await own.page.mouse.move(...cell(4, 3));
      await own.page.mouse.down();
      await own.page.mouse.move(...cell(7, 6), { steps: 8 });
      await expect.poll(() => shown(table.page), SLOW).not.toBe(before);
      await own.page.mouse.up();
      await expect.poll(() => shown(table.page), SLOW).toBe(before);
    });

    await test.step("a cancelled touch stops being sent", async () => {
      await button(table.page, "Ruler").click();
      await button(table.page, "Show others").click();
      table.frames.clear();
      await table.touch.down(cell(4, 4));
      await table.touch.move(cell(6, 4));
      await table.touch.cancel();
      await settle(table.page);
      const count = table.frames.sent.length;
      expect(count).toBeGreaterThan(0);
      // Longer than a held ruler waits to be sent again
      await table.page.waitForTimeout(1500);
      expect(table.frames.sent).toHaveLength(count);
    });
  });

  test("a user's own device looks around by itself, until following the table again", async ({ browser, admin, newActor }) => {
    const user = await newActor();
    const table = await openTouchScreen(browser, admin, "touch-control");
    const player = await openOwnDevice(browser, user);
    const gm = await openOwnDevice(browser, User.createAdmin());
    const start = await shown(table.page);
    await expect(button(player.page, "Move the table")).toHaveCount(0);

    await test.step("a player pans without moving anyone else", async () => {
      await mouseDrag(player.page, [900, 500], [700, 500]);
      await expect(button(player.page, "Follow table")).toBeVisible();
      await settle(player.page);
      expect(player.frames.sent).toEqual([]);
      expect(await shown(table.page)).toBe(start);
    });

    await test.step("and keeps that view when the table moves, until following again", async () => {
      const own = await shown(player.page);
      await table.touch.drag([900, 500], [780, 410]);
      await expect.poll(() => shown(gm.page), SLOW).not.toBe(start);
      expect(await shown(player.page)).toBe(own);

      await button(player.page, "Follow table").click();
      await expect.poll(() => shown(player.page), SLOW).toBe(await shown(gm.page));
      await expect(button(player.page, "Follow table")).toHaveCount(0);
    });
  });

  test("the GM moves the table from their own device only with the toggle on", async ({ browser, admin }) => {
    const table = await openTouchScreen(browser, admin, "touch-control");
    const gm = await openOwnDevice(browser, User.createAdmin());

    await test.step("by panning with the toggle off and then on", async () => {
      const tableBefore = await shown(table.page);
      await mouseDrag(gm.page, [900, 500], [750, 500]);
      await settle(gm.page);
      expect(gm.frames.sent).toEqual([]);

      await button(gm.page, "Move the table").click();
      await mouseDrag(gm.page, [700, 500], [880, 500]);
      await expect.poll(() => gm.frames.sent).toEqual(["camera"]);
      await expect.poll(() => shown(table.page), SLOW).not.toBe(tableBefore);
    });
  });
});

/** Expects the green of a filled bar somewhere in the area of the canvas. */
async function expectGreen(page: Page, [left, right]: [number, number], [top, bottom]: [number, number]) {
  const points: [number, number][] = [];
  for (let x = left; x < right; x += 3) for (let y = top; y < bottom; y += 2) points.push([x, y]);

  await expect.poll(async () => (await colorsAt(page, points)).some((c) => isColor(c, "#16a34a")), SLOW).toBe(true);
}

test.describe("bars and conditions", { tag: ["@scenes", "@battlemap"] }, () => {
  test("the GM and a player change them, and the screen shows them", async ({ page, admin, newActor, openPage }) => {
    const campaign = await Campaign.play(admin);
    await admin.call("scenes.v1.PrimitiveService/SetDefinitions", {
      campaignId: campaign.id,
      definitions: {
        bars: [{ name: "HP", visibility: "BAR_VISIBILITY_EVERYONE" }],
        conditions: [{ name: "Poisoned", icon: "poison" }],
      },
    });
    await Scene.restore(admin, SCENE);
    const player = await newActor();
    await Campaign.addPlayer(admin, campaign.id, player.name);
    const userIds = [await admin.userId(player.name)];
    await admin.call("scenes.v1.SceneService/SetEntityControllers", { entityId: "hero", userIds });

    await login(page, User.createAdmin());
    await page.goto("/views/game-master/");
    const hero = page.getByTestId("values-hero");

    await test.step("by the GM adding a bar and a condition", async () => {
      await hero.getByRole("combobox", { name: "Add a bar to Hero" }).selectOption({ label: "HP" });
      await expect(hero.getByRole("spinbutton", { name: "Hero HP current" })).toHaveValue("10");
      await hero.getByRole("spinbutton", { name: "Rounds of the next condition of Hero" }).fill("2");
      await hero.getByRole("combobox", { name: "Add a condition to Hero" }).selectOption({ label: "☠️ Poisoned" });
      await expect(hero.getByRole("button", { name: "Remove Poisoned of Hero" })).toContainText("(2)");
    });

    await test.step("by the GM starting the next round", async () => {
      await page.getByRole("button", { name: "Next round" }).click();
      await expect(hero.getByRole("button", { name: "Remove Poisoned of Hero" })).toContainText("(1)");
    });

    await test.step("by the player changing their own bar, and nothing of others", async () => {
      const screen = await openPage();
      await login(screen, player.user);
      await screen.goto(`/views/devices/?device=players`);
      const current = screen.getByRole("spinbutton", { name: "Hero HP current" });
      await current.fill("4");
      await current.press("Tab");
      await expect(screen.getByTestId("values-barkeep")).toHaveCount(0);
      await expect(hero.getByRole("spinbutton", { name: "Hero HP current" })).toHaveValue("4");
    });

    await test.step("by the screen showing the bar in the entity overlay", async () => {
      const screen = await openPage();
      await login(screen, User.createAdmin());
      await screen.goto(`/views/devices/?device=${DEVICE}`);
      await expect(screen.locator("canvas")).toBeVisible();
      // The filled part of the hero's bar, below the barkeep, whose portrait has the same green
      await expectGreen(screen, [1112, 1166], [116, 132]);
    });
  });

  test("a screen without a battle map lists the entities with their bars", async ({ page, admin }) => {
    const campaign = await Campaign.play(admin);
    const { definitions } = await admin.call<{ definitions: { bars: { id: string }[] } }>(
      "scenes.v1.PrimitiveService/SetDefinitions",
      { campaignId: campaign.id, definitions: { bars: [{ name: "HP", visibility: "BAR_VISIBILITY_EVERYONE" }] } },
    );
    await Scene.restore(admin, "test-roster");
    const value = { current: 10, max: 10 };
    await admin.call("scenes.v1.PrimitiveService/SetBar", { entityId: "scout", barId: definitions.bars[0].id, value });

    await login(page, User.createAdmin());
    await page.goto(`/views/devices/?device=${DEVICE}`);
    await expect(page.locator("canvas")).toBeVisible();
    // Past the text on the bar, in the only row of the overlay
    await expectGreen(page, [1200, 1245], [52, 76]);
  });
});
