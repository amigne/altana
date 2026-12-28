import { defineConfig, devices } from "@playwright/test";

// The stack is started by run.sh, which gives the address of its Traefik. No name server knows the host name.
const { E2E_HOST, E2E_ADDRESS } = process.env;

export default defineConfig({
  testDir: "tests",
  forbidOnly: true,
  reporter: "list",
  timeout: 60_000,
  // The tests share one instance.
  workers: 1,
  use: {
    baseURL: `https://${E2E_HOST}`,
    // Traefik answers with its own self-signed certificate.
    ignoreHTTPSErrors: true,
  },
  projects: [
    {
      name: "chromium",
      use: {
        ...devices["Desktop Chrome"],
        launchOptions: { args: [`--host-resolver-rules=MAP ${E2E_HOST} ${E2E_ADDRESS}`] },
      },
    },
  ],
});
