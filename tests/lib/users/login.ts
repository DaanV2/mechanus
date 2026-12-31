import { expect, Page } from "@playwright/test";
import { User } from "./create";

/** Fills in and sends the login form the page is on, without waiting for the result */
export async function submitLogin(page: Page, user: User): Promise<void> {
  await page.getByRole("textbox", { name: "Your username" }).fill(user.name);
  await page.getByRole("textbox", { name: "Your password" }).fill(user.password);
  await page.locator("button").filter({ hasText: "Login" }).click();
}

/** Fills in and sends the signup form the page is on, without waiting for the result */
export async function submitSignup(page: Page, user: User): Promise<void> {
  await page.getByRole("textbox", { name: "Your username" }).fill(user.name);
  await page.getByRole("textbox", { name: "Your password" }).fill(user.password);
  await page.getByRole("textbox", { name: "Confirm password" }).fill(user.password);
  await page.getByRole("button", { name: "Signup" }).click();
}

/**
 * Waits until the profile page has loaded the user. Leaving it earlier aborts what it is still loading, which the browser
 * reports as an error
 */
async function profileLoaded(page: Page, user: User): Promise<void> {
  await page.waitForURL(/\/users\/profile\//);
  await expect(page).toHaveTitle("User - " + user.name);
}

/** Logs in the given user via the login page, and waits until the profile page is shown */
export async function login(page: Page, user: User): Promise<void> {
  await page.goto("/users/login/");
  await submitLogin(page, user);
  await profileLoaded(page, user);
}

/** Signs up the given user via the signup page, and waits until the profile page is shown */
export async function signup(page: Page, user: User): Promise<void> {
  await page.goto("/users/signup/");
  await submitSignup(page, user);
  await profileLoaded(page, user);
}
