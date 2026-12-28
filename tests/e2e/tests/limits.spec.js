import { expect, test } from "@playwright/test";
import { downloadRemotely, listFiles } from "../helpers/files.js";
import { RemoteBrowser } from "../helpers/remote.js";
import { container, inside } from "../helpers/stack.js";

test("a download that is too large stops, and the user learns why", async ({ page }) => {
  await page.goto("/");
  const remote = await RemoteBrowser.start(container("chromium"), { args: ["--ignore-certificate-errors"] });
  await downloadRemotely(remote, "huge.bin", "size=600000000&stall=1");
  const notice = page.getByRole("status").getByRole("listitem");
  await expect(notice).toHaveText(/A download was refused: a file cannot be larger than 250 MB/, { timeout: 30_000 });
  // Chromium still has the file open, but it uses no space.
  await downloadRemotely(remote, "small.bin", "size=1000");
  await expect.poll(async () => (await listFiles(page))["small.bin"]?.state).toBe("available");
  expect(await inside("chromium", "ls -A /downloads")).toBe("small.bin");
  await expect
    .poll(() => inside("chromium", "find /proc/[0-9]*/fd -lname '/downloads/*deleted*' -exec stat -Lc %b {} + || true"), {
      timeout: 40_000,
    })
    .toMatch(/^[0\s]*$/);
  await expect(notice).toHaveCount(1);
  await notice.getByRole("button", { name: "Close" }).click();
  await expect(notice).toHaveCount(0);
  await remote.close();
  await inside("chromium", "rm /downloads/small.bin");
});

test("a file that is too large is not sent to the remote browser", async ({ page }) => {
  await page.goto("/browser/");
  const answered = page.waitForResponse((response) => response.url().endsWith("/browser/api/upload"));
  await page.locator("#globalFileInput").setInputFiles({
    name: "large.bin",
    mimeType: "application/octet-stream",
    buffer: Buffer.alloc(3_000_000),
  });
  expect((await answered).status()).toBe(413);
  await expect(page.getByText("this file is too large").first()).toBeVisible();
  await page.goto("/");
  await expect(page.getByRole("status")).toContainText("“large.bin” was refused: a file cannot be larger than 1 MB.");
  expect(await inside("chromium", "ls -A /uploads")).toBe("");
});
