import { expect, test } from "@playwright/test";
import { colour } from "../helpers/display.js";
import { login } from "../helpers/login.js";
import { RemoteBrowser } from "../helpers/remote.js";
import { container } from "../helpers/stack.js";

test("the user sees and controls the remote browser", async ({ page }) => {
  const remote = await RemoteBrowser.start(container("chromium"));
  try {
    await remote.evaluate(`document.body.innerHTML = "";
      document.documentElement.style.background = "#0f0";
      document.onclick = () => (document.documentElement.style.background = "#00f");
      document.onkeydown = ({ key }) => (document.title += key);`);
    await page.goto("/browser/");
    await expect.poll(() => colour(page), { timeout: 20_000 }).toBe("green");
    await page.mouse.click(640, 400);
    await expect.poll(() => colour(page)).toBe("blue");
    await page.keyboard.type("Altana");
    await expect.poll(() => remote.evaluate("document.title")).toContain("Altana");
  } finally {
    await remote.close();
  }
});

test.describe("with a session of its own", () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test("the remote browser closes after logout from another tab", async ({ page, context }) => {
    await login(page);
    const opened = page.waitForEvent("websocket", { timeout: 30_000 });
    await page.goto("/browser/");
    const closed = (await opened).waitForEvent("close", { timeout: 60_000 });
    const other = await context.newPage();
    await other.goto("/auth/logout");
    await closed;
    await expect(page).toHaveURL(/\/auth\b/, { timeout: 30_000 });
  });
});
