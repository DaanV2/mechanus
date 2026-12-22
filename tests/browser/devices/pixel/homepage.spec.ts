import { test, expect } from "../../../lib/fixtures";

test("basic elements for mobile are visible", async ({ page }) => {
  await page.goto("/");
  await expect(
    page.getByRole("button", { name: "Open main menu" })
  ).toBeInViewport();
  await expect(page.getByRole("link", { name: "Login" })).toBeInViewport();
  await expect(
    page.getByRole("button", { name: "Dark mode" })
  ).toBeInViewport();
});

