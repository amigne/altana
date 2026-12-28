import { expect, test } from "@playwright/test";
import { addSecondFactor, enterPassword } from "../helpers/login.js";

test.describe("without the session of the other tests", () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test("a security key is a second factor", async ({ page, context }) => {
    const devtools = await context.newCDPSession(page);
    await devtools.send("WebAuthn.enable");
    await devtools.send("WebAuthn.addVirtualAuthenticator", {
      options: {
        ...{ protocol: "ctap2", transport: "usb", hasUserVerification: true, isUserVerified: true },
        automaticPresenceSimulation: true,
      },
    });
    await enterPassword(page);
    await addSecondFactor(page, 1);
    const dialog = page.getByRole("dialog", { name: "Register WebAuthn Credential" });
    await dialog.getByRole("textbox").fill("Test key");
    await dialog.getByRole("button", { name: "Next" }).click();
    await expect(page.getByText(/^Test key/)).toBeVisible();

    await page.goto("/auth/logout");
    await page.waitForURL(/\/auth\/?(\?.*)?$/);
    await enterPassword(page);
    await page.waitForURL(/\/auth\/2fa\//);
    await page.getByRole("button", { name: "Methods" }).click();
    await page.getByRole("button", { name: /WebAuthn/ }).click();
    await page.waitForURL("/browser/");
  });
});
