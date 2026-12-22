import { type APIRequestContext, type Page } from "@playwright/test";
import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { callRPC, createUserAndLogin, login as apiLogin } from "../../../lib/api/client";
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
  await Campaign.play(request, await apiLogin(request, User.createAdmin()));
});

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
  test("shows the layers, grid and entities of the active scene", async ({ page, request }) => {
    test.setTimeout(60000);
    let token = "";

    await test.step("by activating the example scene", async () => {
      token = await apiLogin(request, User.createAdmin());
      await callRPC(request, "scenes.v1.SceneService/Activate", { sceneId: SCENE }, token);
      await callRPC(request, "scenes.v1.SceneService/SetVariant", {}, token);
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
      await callRPC(request, "scenes.v1.SceneService/SetVariant", { variantId: "night" }, token);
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

test.describe("live play on the battle map", { tag: ["@scenes", "@battlemap"] }, () => {
  let token = "";

  /** Puts the scene back as configured, as the other tests expect it: hero at the map's position, spy hidden. */
  async function resetScene(request: APIRequestContext) {
    await callRPC(request, "scenes.v1.SceneService/Activate", { sceneId: SCENE }, token);
    await callRPC(request, "scenes.v1.SceneService/Reset", { sceneId: SCENE }, token);
  }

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
    await page.mouse.down();
    await page.mouse.move(...cell(...to), { steps: 10 });
    await page.mouse.up();
  }

  test.beforeEach(async ({ request }) => {
    token = await apiLogin(request, User.createAdmin());
    await resetScene(request);
  });

  test.afterEach(async ({ request }) => {
    await resetScene(request);
  });

  test("dragging a token moves it on every screen and stores it in the scene state", async ({ page, request }) => {
    test.setTimeout(90000);
    await login(page, User.createAdmin());
    await openTV(page);
    const other = await page.context().newPage();
    await openTV(other);

    await test.step("by dragging the hero two cells right and down", async () => {
      const [fromX, fromY] = cell(4, 4);
      const [toX, toY] = cell(6, 6);
      await page.mouse.move(fromX, fromY);
      await page.mouse.down();
      await page.mouse.move(toX, toY, { steps: 10 });
      await page.mouse.up();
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
      const resp = await callRPC<{ active: { entities: { id: string; position?: { x?: number; y?: number } }[] } }>(
        request,
        "scenes.v1.SceneService/GetActive",
        {},
        token,
      );
      const hero = resp.active.entities.find((e) => e.id === "hero");
      expect(hero?.position).toEqual({ x: 6, y: 6 });
    });

    await test.step("a screen opened later draws it at its new position", async () => {
      const later = await page.context().newPage();
      await later.goto(`/views/devices/?device=${DEVICE}`);
      await expectColors(later, { "the hero at its new cell": [heroPoint(6, 6), HERO] });
    });
  });

  test("the GM reveals and hides an entity from the GM view", async ({ page }) => {
    test.setTimeout(90000);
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

  test("the GM resets the scene to its configuration from the GM view", async ({ page, request }) => {
    test.setTimeout(90000);
    await login(page, User.createAdmin());
    await openTV(page);

    await test.step("by playing: moving the hero, revealing the spy and switching to night", async () => {
      await callRPC(request, "scenes.v1.SceneService/MoveEntity", { entityId: "hero", position: { x: 6, y: 6 } }, token);
      await callRPC(request, "scenes.v1.SceneService/SetEntityHidden", { entityId: "spy", hidden: false }, token);
      await callRPC(request, "scenes.v1.SceneService/SetVariant", { variantId: "night" }, token);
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
  test("the GM switches campaign and back, each keeps its own scene state", async ({ page, request }) => {
    test.setTimeout(60000);
    const first = await Campaign.create(request, token);
    const second = await Campaign.create(request, token);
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
      await callRPC(request, "scenes.v1.SceneService/Activate", { sceneId: SCENE }, token);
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

  test("the GM links an entity to a character", async ({ page, request }) => {
    const token = await apiLogin(request, User.createAdmin());
    await callRPC(request, "scenes.v1.SceneService/Activate", { sceneId: SCENE }, token);
    const campaign = await Campaign.create(request, token);
    const { character } = await callRPC<{ character: { id: string } }>(
      request,
      "campaigns.v1.CharacterService/Create",
      { campaignId: campaign.id, name: "Aragorn" },
      token,
    );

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
  test("the GM places a character on the map, once", async ({ page, request }) => {
    const token = await apiLogin(request, User.createAdmin());
    const campaign = await Campaign.create(request, token);
    const name = `Gimli ${crypto.randomUUID().slice(0, 8)}`;
    const { character } = await callRPC<{ character: { id: string } }>(
      request,
      "campaigns.v1.CharacterService/Create",
      { campaignId: campaign.id, name },
      token,
    );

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

  test("the GM decides who may move a token and can freeze movement", async ({ browser, page, request }) => {
    test.setTimeout(90000);
    const player = User.createRandom();
    await createUserAndLogin(request, player);
    const context = await browser.newContext();
    const playerPage = await context.newPage();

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

    await context.close();
  });

  test("the GM covers the map in fog and reveals it from the screen", async ({ browser, page, request }) => {
    test.setTimeout(120000);
    const player = User.createRandom();
    await createUserAndLogin(request, player);
    const context = await browser.newContext();
    const playerPage = await context.newPage();
    const BLACK = "#000000";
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

    await test.step("a token a player controls is never hidden", async () => {
      const { users } = await callRPC<{ users: { id: string; name: string }[] }>(
        request,
        "users.v1.UserService/List",
        {},
        token,
      );
      const id = users.find((user) => user.name === player.name)?.id;
      await callRPC(request, "scenes.v1.SceneService/SetEntityControllers", { entityId: "hero", userIds: [id] }, token);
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

    await context.close();
  });

  test("the GM adjusts the lights, music and presets from the GM view", async ({ page, request }) => {
    test.setTimeout(90000);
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
      await callRPC(request, "scenes.v1.SceneService/SetVariant", { variantId: "night" }, token);
      await page.reload();
      await expect(light).toContainText("20%");
      await expect(music).not.toContainText("Adjusted");
      await expect(fog.getByRole("button", { name: "Fog off" })).toBeVisible();
      await expect(fog).not.toContainText("Adjusted");
    });
  });
});
