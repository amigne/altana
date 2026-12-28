import { expect, test } from "@playwright/test";
import { inside } from "../helpers/stack.js";

const now = "2030-01-01T12:00:00Z";
const file = (id, name, properties) => ({
  ...{ id, name, area: "download", size: 1500, state: "available", transferring: false },
  ...{ completedAt: "2030-01-01T11:59:00Z", expiresAt: "2030-01-01T16:59:00Z" },
  ...properties,
});
const files = [
  file(1, "photo.jpg"),
  file(2, "a long name ".repeat(12) + ".zip", { size: 5e9, state: "transferred", expiresAt: "2030-01-01T12:09:05Z" }),
  file(3, "movie.mp4", { transferring: true }),
  file(4, "Unconfirmed 1.crdownload", { state: "incomplete", completedAt: undefined, expiresAt: undefined }),
  file(5, "<img src=x onerror=document.title='attacked'>", { expiresAt: "2030-01-01T11:59:59Z" }),
  file(6, "letter.txt", { area: "upload", size: 12 }),
];

// Shows given files at a given time, whatever the server has.
async function show(page, list = { now, deleteAfterTransfer: true, graceSeconds: 600, files, notices: [] }) {
  // The clock of this computer is two hours late: the page must use the one of the server.
  await page.clock.setFixedTime("2030-01-01T10:00:00Z");
  await page.route("/api/files", (route) => route.fulfill({ json: list }));
  await page.goto("/");
}
const row = (page, name) => page.getByRole("listitem").filter({ hasText: name });

for (const [device, viewport] of Object.entries({
  desktop: { width: 1280, height: 800 },
  phone: { width: 360, height: 740 },
})) {
  test.describe(device, () => {
    test.use({ viewport });

    test("the states and the remaining times are shown", async ({ page }) => {
      await show(page);
      await expect(page.locator("#download li")).toHaveCount(5);
      await expect(row(page, "photo.jpg")).toContainText("Available");
      await expect(row(page, "photo.jpg")).toContainText("1.5 KB");
      await expect(row(page, "photo.jpg").locator(".left")).toHaveText("4 hr 59 min");
      await expect(row(page, "a long name").locator(".left")).toHaveText("9 min 5 sec");
      await expect(row(page, "a long name")).toContainText("Transferred");
      await expect(row(page, "movie.mp4")).toContainText("Being transferred");
      await expect(row(page, "movie.mp4").locator(".left")).toHaveText("–");
      await expect(row(page, "Unconfirmed")).toContainText("In progress");
      await expect(row(page, "Unconfirmed").getByRole("link")).toHaveCount(0);
      await expect(row(page, "onerror").locator(".left")).toHaveText("About to be deleted");
      await expect(row(page, "letter.txt").getByRole("link")).toHaveCount(0);
      await expect(page.locator("#rules")).toContainText("10 min");
      await expect(row(page, "a long name")).toContainText("4.7 GB");
      await expect(page).toHaveTitle("Altana");
      // Nothing is wider than the window.
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(viewport.width);
      for (const target of await page.locator("main a:visible, main button:visible, nav > a").all()) {
        expect((await target.boundingBox()).height).toBeGreaterThanOrEqual(40);
      }
    });
  });
}

test("the interface is in French or in English, and remembers the choice", async ({ page, browser }) => {
  await show(page);
  await expect(page.getByRole("heading", { name: "Files sent to the browser" })).toBeVisible();
  await page.getByLabel("Language").selectOption("Français");
  await expect(page.locator("html")).toHaveAttribute("lang", "fr");
  await expect(row(page, "photo.jpg")).toContainText("Disponible");
  await expect(row(page, "photo.jpg").locator(".left")).toHaveText("4 h 59 min");
  await expect(row(page, "photo.jpg")).toContainText("1,5 Ko");
  await page.reload();
  await expect(page.getByRole("link", { name: "Se déconnecter" })).toBeVisible();

  const french = await browser.newPage({ locale: "fr-CH" });
  await show(french, { now, deleteAfterTransfer: false, graceSeconds: 600, files: [], notices: [] });
  await expect(french.getByText("Aucun fichier.", { exact: true })).toBeVisible();
  await expect(french.locator("#rules")).toContainText("jusqu'à son échéance");
  await french.close();
});

test("the user deletes a file, and nothing else can", async ({ page }) => {
  await page.goto("/");
  await inside("chromium", "echo one > /downloads/one.txt; echo two > /downloads/two.txt");
  await expect(row(page, "one.txt")).toContainText("Available", { timeout: 10_000 });
  await row(page, "one.txt").getByRole("button").click();
  await expect(page.getByRole("dialog")).toContainText("one.txt");
  await page.getByRole("button", { name: "Cancel" }).click();
  await expect(row(page, "one.txt")).toBeVisible();
  await row(page, "one.txt").getByRole("button").click();
  await page.getByRole("dialog").getByRole("button", { name: "Delete" }).click();
  await expect(row(page, "one.txt")).toHaveCount(0);
  await expect(row(page, "two.txt")).toBeVisible();
  expect(await inside("chromium", "ls /downloads")).toBe("two.txt");

  // Another application under the same domain sends the cookies of the user, but is refused.
  const link = await row(page, "two.txt").getByRole("link").getAttribute("href");
  const address = new URL(link.replace("/content", ""), page.url()).href;
  const other = `https://other.${new URL(page.url()).host.split(".").slice(1).join(".")}/`;
  await page.route(other, (route) => route.fulfill({ contentType: "text/html", body: "Other application" }));
  await page.goto(other);
  const answer = page.waitForResponse(address);
  await page.evaluate((url) => fetch(url, { method: "POST", mode: "no-cors", credentials: "include" }), address);
  expect((await answer).status()).toBe(403);
  await page.evaluate((url) => fetch(url, { method: "DELETE", credentials: "include" }).catch(() => {}), address);
  expect(await inside("chromium", "ls /downloads")).toBe("two.txt");
  await inside("chromium", "rm /downloads/two.txt");
});

test("problems are announced", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByText("No file.", { exact: true })).toBeVisible();
  await page.route("/api/files", (route) => route.abort());
  await expect(page.getByRole("alert")).toContainText("does not answer");
  await page.unroute("/api/files");
  await expect(page.getByRole("alert")).toBeHidden();
});
