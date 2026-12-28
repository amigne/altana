// What depends on the local browser of the user. These tests also run in Chrome, Edge and Firefox.
import { expect, test } from "@playwright/test";
import { colour } from "../helpers/display.js";
import { RemoteBrowser } from "../helpers/remote.js";
import { container } from "../helpers/stack.js";

let remote;
test.beforeEach(async () => {
  remote = await RemoteBrowser.start(container("chromium"), { args: ["--ignore-certificate-errors"] });
  // A page may use the clipboard only over HTTPS.
  await remote.goto("https://site.test/");
});
test.afterEach(() => remote.close());

// Opens the remote browser on a page that contains a green element only, and clicks on it.
async function openPage(page, content) {
  await remote.evaluate(`document.body.innerHTML = ${JSON.stringify(content)};
    const element = document.body.firstElementChild;
    element.style = "position: fixed; inset: 0; width: 100%; height: 100%; background: #0f0";`);
  await page.goto("/browser/");
  await expect.poll(() => colour(page), { timeout: 20_000 }).toBe("green");
  await page.mouse.click(640, 400);
}

test("text is copied in both directions", async ({ page }) => {
  await openPage(page, "<textarea></textarea>");
  const sent = "Text of the user: é, 漢字, 🙂\nsecond line";
  await page.evaluate((text) => navigator.clipboard.writeText(text), sent);
  await expect(async () => {
    await page.keyboard.press("Control+a");
    await page.keyboard.press("Control+v");
    await expect.poll(() => remote.evaluate("element.value"), { timeout: 1000 }).toBe(sent);
  }).toPass({ timeout: 10_000 });

  const received = "Text of the remote browser: ü, 漢字, 🙂";
  await remote.evaluate(`element.value = ${JSON.stringify(received)}`);
  await page.keyboard.press("Control+a");
  await page.keyboard.press("Control+c");
  // Firefox fails while the clipboard changes.
  await expect.poll(() => page.evaluate(() => navigator.clipboard.readText().catch(() => ""))).toBe(received);
});

test("images are copied in both directions", async ({ page }) => {
  await openPage(page, "<div contenteditable></div>");
  await page.evaluate(async () => {
    const canvas = new OffscreenCanvas(30, 20);
    canvas.getContext("2d").fillRect(0, 0, 30, 20);
    await navigator.clipboard.write([new ClipboardItem({ "image/png": canvas.convertToBlob() })]);
  });
  const size = "(({ naturalWidth, naturalHeight } = {}) => naturalWidth + 'x' + naturalHeight)";
  await expect(async () => {
    await page.keyboard.press("Control+a");
    await page.keyboard.press("Control+v");
    await expect.poll(() => remote.evaluate(`${size}(element.querySelector('img') ?? {})`), { timeout: 1000 }).toBe("30x20");
  }).toPass({ timeout: 10_000 });

  // The remote page copies another image when the user clicks.
  await remote.evaluate(`element.onclick = () => {
      const canvas = new OffscreenCanvas(50, 40);
      canvas.getContext("2d").fillRect(0, 0, 50, 40);
      navigator.clipboard.write([new ClipboardItem({ "image/png": canvas.convertToBlob({ type: "image/png" }) })]);
    }`);
  await page.mouse.click(640, 400);
  await expect
    .poll(() =>
      page.evaluate(async () => {
        // Firefox fails while the clipboard changes.
        const [item] = await navigator.clipboard.read().catch(() => []);
        if (!item?.types.includes("image/png")) return "none";
        const { width, height } = await createImageBitmap(await item.getType("image/png"));
        return `${width}x${height}`;
      }),
    )
    .toBe("50x40");
});

test("the resolution follows the window, also in full screen", async ({ page }) => {
  await openPage(page, "<div></div>");
  const resolution = () => remote.evaluate("innerWidth + 'x' + screen.height");
  for (const [width, height] of [
    [1600, 900],
    [900, 700],
  ]) {
    await page.setViewportSize({ width, height });
    await expect.poll(resolution, { timeout: 15_000 }).toBe(`${width}x${height}`);
  }
  await page.keyboard.press("Control+Shift+F");
  await expect.poll(() => page.evaluate(() => Boolean(document.fullscreenElement))).toBe(true);
});

test("sound is heard", async ({ page }) => {
  // Listens to what the page of Selkies plays.
  await page.addInitScript(() => {
    const { connect } = AudioNode.prototype;
    globalThis.analysers = [];
    AudioNode.prototype.connect = function (target, ...rest) {
      if (target === this.context.destination) {
        const analyser = this.context.createAnalyser();
        connect.call(this, analyser);
        globalThis.analysers.push(analyser);
      }
      return connect.call(this, target, ...rest);
    };
  });
  await openPage(page, "<div></div>");
  await remote.evaluate(`element.onclick = () => {
      const context = new AudioContext();
      const oscillator = context.createOscillator();
      oscillator.frequency.value = 1000;
      oscillator.connect(context.destination);
      oscillator.start();
    }`);
  await page.mouse.click(640, 400);
  const frequency = () =>
    page.evaluate(() => {
      for (const analyser of globalThis.analysers) {
        const levels = new Uint8Array(analyser.frequencyBinCount);
        analyser.getByteFrequencyData(levels);
        const loudest = Math.max(...levels);
        if (loudest > 100) return (levels.indexOf(loudest) * analyser.context.sampleRate) / analyser.fftSize;
      }
      return 0;
    });
  await expect.poll(async () => Math.abs((await frequency()) - 1000), { timeout: 15_000 }).toBeLessThan(60);
});

test("the settings of the server apply, and unused functions are hidden", async ({ page }) => {
  await openPage(page, "<div></div>");
  await expect(page).toHaveTitle("Altana");
  await page.mouse.click(3, 360);
  await page.getByText("Video Settings", { exact: true }).click();
  await expect(page.getByText("Frames per second (24 FPS)")).toBeVisible();
  await expect(page.getByText("Video Bitrate (6 Mbps)")).toBeVisible();
  await page.getByText("Audio Settings", { exact: true }).click();
  await expect(page.getByText("Audio Bitrate (96 kbps)")).toBeVisible();
  for (const hidden of ["WebRTC", "Gamepads", "Applications", "Sharing"]) {
    await expect(page.getByText(hidden, { exact: true })).toHaveCount(0);
  }
  await expect(page.getByRole("button", { name: /microphone|webcam|gamepad/i })).toHaveCount(0);
});
