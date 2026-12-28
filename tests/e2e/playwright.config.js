import { defineConfig, devices } from "@playwright/test";

// The stack is started by run.sh, which gives the address of its Traefik. No name server knows the host name.
const { E2E_HOST, E2E_ADDRESS, E2E_KEY_HASH } = process.env;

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
    actionTimeout: 10_000,
    navigationTimeout: 15_000,
  },
  projects: [
    // Adds a second factor, and keeps the session for the other tests.
    { name: "setup", testMatch: "login.setup.js", use: chromium },
    {
      name: "chromium",
      dependencies: ["setup"],
      use: { ...chromium, storageState: "test-results/session.json" },
    },
  ],
});
