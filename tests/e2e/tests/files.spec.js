import { stat } from "node:fs/promises";
import { expect, test } from "@playwright/test";
import { colour } from "../helpers/display.js";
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

test("the user receives a file, which is deleted after the grace period", async ({ page }) => {
  await downloadRemotely(remote, "big.bin", "size=200000000");
  const state = async () => (await listFiles(page))["big.bin"]?.state;
  await expect.poll(state, { timeout: 15_000 }).toBe("available");
  const address = `/api/files/${(await listFiles(page))["big.bin"].id}/content`;

  // The user cancels a first transfer.
  await page.evaluate(async (url) => {
    const controller = new AbortController();
    const response = await fetch(url, { signal: controller.signal });
    await response.body.getReader().read();
    controller.abort();
  }, address);
  await expect.poll(async () => (await listFiles(page))["big.bin"].transferring).toBe(false);
  expect(await state()).toBe("available");

  const started = page.waitForEvent("download");
  await page.evaluate((url) => {
    location.href = url;
  }, address);
  const download = await started;
  expect(download.suggestedFilename()).toBe("big.bin");
  expect((await stat(await download.path())).size).toBe(200_000_000);
  await expect.poll(state).toBe("transferred");
  const { expiresAt } = (await listFiles(page))["big.bin"];
  await expect.poll(state, { timeout: 20_000 }).toBeUndefined();
  expect(Date.now()).toBeGreaterThanOrEqual(Date.parse(expiresAt));
  expect(await inside("chromium", "ls -A /downloads")).not.toContain("big.bin");
});

test("the user sends a file, which a website receives, and which is deleted at its expiry", async ({ page }) => {
  await page.locator("#globalFileInput").setInputFiles({
    name: "sent.txt",
    mimeType: "text/plain",
    buffer: Buffer.from("sent by the user"),
  });
  const sent = async () => (await listFiles(page))["sent.txt"];
  await expect.poll(async () => (await sent())?.state).toBe("available");
  const { area, size, id, expiresAt } = await sent();
  expect({ area, size }).toEqual({ area: "upload", size: 16 });
  // Only the interface of Altana sends files to the user, and only downloads.
  for (const path of [`/api/files/${id}/content`, "/browser/api/files/", "/browser/api/files/sent.txt"]) {
    expect(await page.evaluate((url) => fetch(url).then(({ status }) => status), path), path).toBeGreaterThanOrEqual(403);
  }

  await remote.goto("https://site.test/form");
  await expect.poll(() => colour(page)).toBe("green");
  // The page is green, and the dialog is not. The page may not react to a click immediately after it appeared.
  await expect(async () => {
    await page.mouse.click(640, 400);
    await expect.poll(() => colour(page), { timeout: 4000 }).not.toBe("green");
  }).toPass({ timeout: 20_000 });
  // "uploads" on the left, the only file, and "Ouvrir" at the bottom.
  for (const [x, y] of [
    [90, 211],
    [300, 122],
    [1227, 697],
  ]) {
    await page.mouse.click(x, y);
    await page.waitForTimeout(1000);
  }
  await expect.poll(() => remote.evaluate("document.body.innerText")).toContain("sent by the user");

  await expect.poll(sent, { timeout: 40_000 }).toBeUndefined();
  expect(Date.now()).toBeGreaterThanOrEqual(Date.parse(expiresAt));
  expect(await inside("chromium", "ls -A /uploads")).toBe("");
});
