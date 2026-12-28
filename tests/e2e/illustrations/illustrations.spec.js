// Takes the pictures of the tutorial. It is not a test: see scripts/illustrations.sh.
import { expect, test } from "@playwright/test";
import { enterCode, enterPassword, lastCode, totp } from "../helpers/login.js";
import { RemoteBrowser } from "../helpers/remote.js";
import { compose, container, inside } from "../helpers/stack.js";

const pictures = `${import.meta.dirname}/../../../docs/users/images`;

const languages = [
  {
    code: "en",
    locale: "en-GB",
    register: "Register device",
    texts: ["Annual report", "Everything that happened this year, in one file.", "Download the report"],
    form: ["Send a photo", "The website receives the file from the remote browser."],
    names: ["report.pdf", "photo.jpg"],
  },
  {
    code: "fr",
    locale: "fr-CH",
    register: "Enregistrer l'appareil",
    texts: ["Rapport annuel", "Tout ce qui s'est passé cette année, dans un seul fichier.", "Télécharger le rapport"],
    form: ["Envoyer une photo", "Le site reçoit le fichier depuis le navigateur distant."],
    names: ["rapport.pdf", "photo.jpg"],
  },
];

for (const { code, locale, register, texts, form, names } of languages) {
  test(code, async ({ browser }) => {
    const context = await browser.newContext({ locale, viewport: { width: 1100, height: 700 } });
    const page = await context.newPage();
    const picture = async (name) => {
      await page.waitForTimeout(1000);
      await page.screenshot({ path: `${pictures}/${code}-${name}.png` });
    };

    await page.goto("/");
    await page.locator("#username-textfield").fill("tester");
    await page.locator("#password-textfield").fill("a long password");
    await picture("login");
    await enterPassword(page);
    await expect(page.getByText(register)).toBeVisible();
    await picture("register");

    await page.goto("/auth/settings/two-factor-authentication");
    const previous = lastCode();
    await page.locator("#one-time-password-add").click();
    await expect.poll(lastCode).not.toBe(previous);
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("textbox").fill("A1B2C3D4");
    await picture("identity");
    await dialog.getByRole("textbox").fill(lastCode());
    await page.locator("#dialog-verify").click();
    await expect(page.locator("#dialog-next")).toBeVisible();
    await page.locator("#dialog-next").click();
    const secret = new URL(await dialog.locator('a[href^="otpauth:"]').getAttribute("href")).searchParams.get("secret");
    // Even the secret of an instance that no longer exists stays out of the documentation.
    await dialog.locator('a[href^="otpauth:"]').evaluate((link) => {
      link.style.filter = "blur(5px)";
    });
    await picture("authenticator");
    await page.locator("#dialog-next").click();
    await dialog.getByRole("textbox").first().focus();
    await page.keyboard.type(await totp(secret));
    await expect(page.locator("[data-slot=dialog-content]")).toBeHidden();

    await page.goto("/");
    await expect(page).toHaveURL(/\/auth\/2fa\//);
    await picture("code");
    await enterCode(page, await totp(secret));
    await page.waitForURL("/");
    await picture("empty");

    const files = await context.newPage();
    await files.goto("/");
    await page.goto("/browser/");
    const args = [`--ignore-certificate-errors-spki-list=${process.env.E2E_SITE_KEY_HASH}`, "--test-type"];
    const remote = await RemoteBrowser.start(container("chromium"), { args, language: code });
    try {
      await remote.goto("https://site.test/");
      const style = "font: 20px sans-serif; max-width: 40rem; margin: 4rem auto; line-height: 1.6";
      const show = (title, content) => {
        const html = JSON.stringify(`<body style="${style}"><h1>${title}</h1>${content}`);
        return remote.evaluate(`document.title = ${JSON.stringify(title)}; document.body.outerHTML = ${html};`);
      };
      await show(texts[0], `<p>${texts[1]}</p><p><a href="/download/${names[0]}?size=2400000">${texts[2]}</a></p>`);
      await page.waitForTimeout(3000);
      await picture("browser");
      await remote.evaluate("document.querySelector('a').click()");
      await page.waitForTimeout(3000);
      await picture("download");

      const row = files.locator("li, article").filter({ hasText: names[0] }).first();
      await expect(row).toBeVisible();
      await files.bringToFront();
      await files.waitForTimeout(1000);
      await files.screenshot({ path: `${pictures}/${code}-files.png` });
      const received = files.waitForEvent("download");
      await files.locator(".transfer").first().click();
      await (await received).path();
      await files.waitForTimeout(2500);
      await files.screenshot({ path: `${pictures}/${code}-transferred.png` });

      await page.bringToFront();
      await page.locator("#globalFileInput").setInputFiles({
        name: names[1],
        mimeType: "image/jpeg",
        buffer: Buffer.alloc(800_000),
      });
      await show(form[0], `<p>${form[1]}</p><input type="file" style="font-size: 20px">`);
      await page.waitForTimeout(3000);
      await page.mouse.click(4, 350);
      await page.waitForTimeout(1000);
      await page.getByText(code === "fr" ? "Fichiers" : "Files", { exact: true }).click();
      await picture("bar");
      await page.mouse.click(4, 350);
      await page.waitForTimeout(1000);
      await remote.evaluate("document.querySelector('input').focus()");
      await page.mouse.click(700, 500);
      await page.waitForTimeout(500);
      await page.keyboard.press("Tab");
      await page.keyboard.press("Space");
      await page.waitForTimeout(3000);
      await page.mouse.click(90, 211);
      await page.waitForTimeout(1000);
      await page.mouse.click(300, 122);
      await picture("select");
    } finally {
      await remote.close();
      await inside("chromium", "rm -rf /downloads/* /uploads/*");
      await compose("exec", "--no-TTY", "authelia", "authelia", "storage", "user", "totp", "delete", "tester");
    }
  });
}
