// Scenarios of section 13 of the requirements that cross all the components.
import { expect, test } from "@playwright/test";
import { downloadRemotely, listFiles } from "../helpers/files.js";
import { RemoteBrowser } from "../helpers/remote.js";
import { container, docker, inside } from "../helpers/stack.js";

let remote;
test.beforeEach(async ({ page }) => {
  await page.goto("/browser/");
  remote = await RemoteBrowser.start(container("chromium"), { args: ["--ignore-certificate-errors"] });
});
test.afterEach(() => remote.close());

test("tabs work, and a video plays", async ({ page }) => {
  await remote.goto("https://site.test/");
  const tabs = async () =>
    (await remote.send("Target.getTargets")).targetInfos.filter(({ type }) => type === "page").length;
  await expect(async () => {
    await page.mouse.click(640, 400);
    await page.keyboard.press("Control+t");
    await expect.poll(tabs, { timeout: 2000 }).toBeGreaterThan(1);
  }).toPass({ timeout: 20_000 });
  await expect(async () => {
    await page.keyboard.press("Control+w");
    await expect.poll(tabs, { timeout: 2000 }).toBe(1);
  }).toPass({ timeout: 10_000 });

  // The page records a moving picture with a sound, then plays the file.
  const played = await remote.evaluate(`(async () => {
    const canvas = document.createElement("canvas");
    const picture = canvas.getContext("2d");
    let step = 0;
    const drawing = setInterval(() => picture.fillRect(step++, 0, 5, 50), 20);
    const context = new AudioContext();
    const sound = context.createOscillator();
    const output = context.createMediaStreamDestination();
    sound.connect(output);
    sound.start();
    const tracks = [...canvas.captureStream().getTracks(), ...output.stream.getTracks()];
    const recorder = new MediaRecorder(new MediaStream(tracks));
    const parts = [];
    recorder.ondataavailable = ({ data }) => parts.push(data);
    recorder.start();
    await new Promise((resolve) => setTimeout(resolve, 1500));
    await new Promise((resolve) => { recorder.onstop = resolve; recorder.stop(); });
    clearInterval(drawing);
    const video = document.createElement("video");
    document.body.append(video);
    video.muted = true;
    video.src = URL.createObjectURL(new Blob(parts));
    const ended = new Promise((resolve, reject) => { video.onended = resolve; video.onerror = reject; });
    await video.play();
    await ended;
    return { time: video.currentTime > 0.5, width: video.videoWidth, sound: video.webkitAudioDecodedByteCount > 0 };
  })()`);
  expect(played).toEqual({ time: true, width: 300, sound: true });
});

test("a transfer in parts is complete with its last byte, and several transfers run at once", async ({ page }) => {
  await downloadRemotely(remote, "parts.bin", "size=30000000");
  await downloadRemotely(remote, "whole.bin", "size=150000000");
  const files = () => listFiles(page);
  await expect.poll(async () => (await files())["whole.bin"]?.state, { timeout: 15_000 }).toBe("available");
  const { "parts.bin": parts, "whole.bin": whole } = await files();

  // receive <file> [range]: the status and the number of bytes.
  const receive = (file, range) =>
    page.evaluate(
      async ([id, headers]) => {
        const response = await fetch(`/api/files/${id}/content`, { headers });
        return [response.status, (await response.arrayBuffer()).byteLength];
      },
      [file.id, range ? { Range: range } : {}],
    );
  expect(await receive(parts, "bytes=0-9999999")).toEqual([206, 10_000_000]);
  expect(await receive(parts, "bytes=20000000-")).toEqual([206, 10_000_000]);
  expect((await files())["parts.bin"].state).toBe("available");
  expect(
    await Promise.all([receive(whole), receive(whole), receive(whole), receive(parts, "bytes=10000000-19999999")]),
  ).toEqual([
    [200, 150_000_000],
    [200, 150_000_000],
    [200, 150_000_000],
    [206, 10_000_000],
  ]);
  await expect
    .poll(async () => Object.values(await files()).map(({ state, transferring }) => `${state} ${transferring}`))
    .toEqual(["transferred false", "transferred false"]);

  // The gateway has sent almost 500 MB, but never held it in memory.
  const memory = await docker("stats", "--no-stream", "--format", "{{.MemUsage}}", container("gateway"));
  expect(memory).toMatch(/^[\d.]+MiB/);
  expect(parseFloat(memory)).toBeLessThan(100);
  await inside("chromium", "rm -f /downloads/parts.bin /downloads/whole.bin");
});
