import { expect, test } from "@playwright/test";
import { addSecondFactor, enterPassword, totp } from "../helpers/login.js";

test("a new user adds an authenticator application and logs in", async ({ page }) => {
  await enterPassword(page);
  await addSecondFactor(page, 0);
  const dialog = page.getByRole("dialog", { name: "Register One-Time Password" });
  await dialog.getByRole("button", { name: "Next" }).click();
  const address = await dialog.locator('a[href^="otpauth:"]').getAttribute("href");
  const secret = new URL(address).searchParams.get("secret");
  await dialog.getByRole("button", { name: "Next" }).click();
  await dialog.getByRole("textbox").first().focus();
  await page.keyboard.type(totp(secret));
  await expect(dialog).toBeHidden();

  await page.goto("/");
  await expect(page).toHaveURL(/\/auth\/2fa\//);
  await page.getByRole("textbox").first().focus();
  await page.keyboard.type(totp(secret, 1));
  await page.waitForURL("/");
  await page.context().storageState({ path: "test-results/session.json" });
});
