import { defineConfig, devices } from "@playwright/test";

// The stack is started by run.sh, which gives the address of its Traefik. No name server knows the host name.
const { E2E_HOST, E2E_ADDRESS, E2E_KEY_HASH, E2E_FIREFOX, E2E_CHANNELS, E2E_ILLUSTRATIONS } = process.env;

const chromium = {
  ...devices["Desktop Chrome"],
  launchOptions: {
    args: [
      `--host-resolver-rules=MAP ${E2E_HOST} ${E2E_ADDRESS}`,
      `--ignore-certificate-errors-spki-list=${E2E_KEY_HASH}`,
      // Chromium protects private addresses, where the stack of the tests is, but not public servers.
      "--disable-features=LocalNetworkAccessChecks",
    ],
  },
};

// The official Firefox, and not the modified one of Playwright.
const firefox = {
  browserName: "firefox",
  channel: "moz-firefox",
  // Without a window, Firefox has no images in its clipboard.
  headless: false,
  viewport: { width: 1280, height: 720 },
  ignoreHTTPSErrors: true,
  permissions: [],
  launchOptions: { executablePath: E2E_FIREFOX, firefoxUserPrefs: { "network.dns.forceResolve": E2E_ADDRESS } },
};

// Other browsers only run the tests that depend on them.
const other = (name, use) => ({
  name,
  testMatch: "browsers.spec.js",
  dependencies: ["setup"],
  use: { ...use, storageState: "test-results/session.json" },
});

export default defineConfig({
  testDir: "tests",
  forbidOnly: true,
  reporter: "list",
  timeout: 90_000,
  // The tests share one instance.
  workers: 1,
  use: {
    baseURL: `https://${E2E_HOST}`,
    locale: "en-GB",
    permissions: ["clipboard-read", "clipboard-write"],
    actionTimeout: 10_000,
    navigationTimeout: 15_000,
  },
  projects: E2E_ILLUSTRATIONS ? [{ name: "illustrations", testDir: "illustrations", use: chromium }] : [
    // Adds a second factor, and keeps the session for the other tests.
    { name: "setup", testMatch: "login.setup.js", use: chromium },
    {
      name: "chromium",
      dependencies: ["setup"],
      use: { ...chromium, storageState: "test-results/session.json" },
    },
    other("firefox", firefox),
    ...E2E_CHANNELS.split(" ")
      .filter(Boolean)
      .map((channel) => other(channel, { ...chromium, channel })),
  ],
});
