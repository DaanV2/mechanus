import { defineConfig, devices } from "@playwright/test";
import { defineBddProject } from "playwright-bdd";
import { TEST_TIMEOUT } from "./lib/timing";

const CI = process.env.CI === "true" || false;

/**
 * See https://playwright.dev/docs/test-configuration.
 */
const config = defineConfig({
  testDir: "./browser",
  /* Run tests in files in parallel */
  fullyParallel: true,
  // The CI runner renders in software, and screenshot tests take twice as long there with a worker per core. Locally too,
  // a browser per core overloads the machine, and tests reach their time limit
  workers: CI ? 2 : "25%",
  /* A hard cap, lib/fixtures fails a test that raises it */
  timeout: TEST_TIMEOUT,
  /* Fail the build on CI if you accidentally left test.only in the source code. */
  forbidOnly: CI,
  retries: CI ? 2 : 0,
  /* Reporter to use. See https://playwright.dev/docs/test-reporters */
  reporter: [["html", {}], ["list"]],
  /* Shared settings for all the projects below. See https://playwright.dev/docs/api/class-testoptions. */
  use: {
    /* See https://playwright.dev/docs/trace-viewer. Recording one takes time from a test, so CI only does on a retry */
    trace: CI ? "on-first-retry" : "retain-on-failure",
    screenshot: "only-on-failure",
    // headless: false,
    // When running in Docker, we need to use the host.docker.internal hostname
    // to access services running on the host machine
    baseURL: process.env.BASE_URL ?? "http://localhost:8080",
    // headless: false,
  },

  /* Configure projects for major browsers */
  projects: [
    // The business rules, written as Gherkin scenarios in ./business-rules. They only call the API, so this project
    // has no browser or device settings and runs once. The projects below are the browser tests in ./browser
    {
      ...defineBddProject({
        name: "business-rules",
        features: "business-rules/features/**/*.feature",
        steps: "business-rules/steps/**/*.ts",
      }),
    },
    {
      testMatch: ["browsers/chromium/**", "general/**"],
      name: "Desktop Chromium",
      use: { ...devices["Desktop Chrome"] },
    },
    {
      testMatch: ["browsers/firefox/**", "general/**"],
      name: "Desktop Firefox",
      use: { ...devices["Desktop Firefox"] },
    },
    {
      testMatch: ["browsers/webkit/**", "general/**"],
      name: "Desktop Webkit",
      use: { ...devices["Desktop Safari"] },
    },
    // The following browsers require specific installations that aren't included in the Docker image
    // You should comment these out when running in Docker
    /*
    {
      testMatch: ["browsers/edge/**", "general/**"],
      name: "Desktop Microsoft Edge",
      use: { ...devices["Desktop Edge"], channel: "msedge" },
    },
    {
      testMatch: ["browsers/chrome/**", "general/**"],
      name: "Desktop Google Chrome",
      use: { ...devices["Desktop Chrome"], channel: "chrome" },
    },
    */
    {
      testMatch: ["devices/pixel/**", "general/**"],
      name: "Mobile Chrome",
      use: { ...devices["Pixel 5"] },
    },
    {
      testMatch: ["devices/iphone/**", "general/**"],
      name: "Mobile Safari",
      use: { ...devices["iPhone 12"] },
    },
  ],
});

if (CI) {
  if (Array.isArray(config.reporter)) {
    config.reporter.push(["github"]);
  }
}

export default config;

