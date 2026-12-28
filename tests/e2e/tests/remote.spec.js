import { expect, test } from "@playwright/test";
import { login } from "../helpers/login.js";
import { RemoteBrowser } from "../helpers/remote.js";
import { container } from "../helpers/stack.js";

// The colour in the middle of what the user sees.
async function colour(page) {
  const picture = (await page.screenshot()).toString("base64");
  return page.evaluate(async (data) => {
    const image = new Image();
    image.src = `data:image/png;base64,${data}`;
    await image.decode();
    const canvas = new OffscreenCanvas(image.width, image.height).getContext("2d");
    canvas.drawImage(image, 0, 0);
    const [red, green, blue] = canvas.getImageData(image.width / 2, image.height / 2, 1, 1).data;
    if (green > 200 && red < 60 && blue < 60) return "green";
    if (blue > 200 && red < 60 && green < 60) return "blue";
    return `${red} ${green} ${blue}`;
  }, picture);
}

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
    const opened = page.waitForEvent("websocket", { timeout: 30_000 });
    await login(page);
    const closed = (await opened).waitForEvent("close", { timeout: 60_000 });
    const other = await context.newPage();
    await other.goto("/auth/logout");
    await closed;
    await expect(page).toHaveURL(/\/auth\b/, { timeout: 30_000 });
  });
});
