import { expect, test } from "@playwright/test";
import { downloadRemotely, listFiles } from "../helpers/files.js";
import { RemoteBrowser } from "../helpers/remote.js";
import { compose, container, inside } from "../helpers/stack.js";

let remote;
test.beforeEach(async ({ page }) => {
  await page.goto("/browser/");
  remote = await RemoteBrowser.start(container("chromium"), { args: ["--ignore-certificate-errors"] });
});
test.afterEach(() => remote.close());

test("files are followed and deleted at their expiry, even after a restart", async ({ page }) => {
  await inside("chromium", "ln -s /etc/passwd /downloads/link.txt; mkfifo /downloads/pipe");
  await downloadRemotely(remote, "stalled.bin", "size=2000000&stall=1");
  await downloadRemotely(remote, "report.pdf", "size=5000000");
  await expect.poll(async () => (await listFiles(page))["report.pdf"]?.state).toBe("available");

  const files = await listFiles(page);
  const report = files["report.pdf"];
  expect(report).toMatchObject({ area: "download", size: 5_000_000 });
  expect(Date.parse(report.expiresAt) - Date.parse(report.completedAt)).toBe(Number(process.env.E2E_RETENTION) * 1000);
  expect(Object.values(files).filter(({ state }) => state === "incomplete")).toHaveLength(1);
  expect(files["stalled.bin"]).toBeUndefined();
  expect(files["link.txt"] ?? files.pipe).toBeUndefined();

  await compose("restart", "gateway");
  // Traefik forgets the gateway for a moment.
  await expect.poll(() => listFiles(page), { timeout: 20_000 }).toHaveProperty(["report.pdf"], report);

  await expect.poll(() => listFiles(page), { timeout: 45_000 }).toEqual({});
  expect(Date.now()).toBeGreaterThanOrEqual(Date.parse(report.expiresAt));
  expect(await inside("chromium", "ls -A /downloads")).toBe("");
});
