import { createHmac } from "node:crypto";
import { execFileSync } from "node:child_process";
import { expect } from "@playwright/test";

const { E2E_DIRECTORY, E2E_PASSWORD } = process.env;

export async function enterPassword(page) {
  await page.goto("/");
  await expect(page).toHaveURL(/\/auth\//);
  // The page resets its form when it has loaded its state.
  await page.waitForLoadState("networkidle");
  await page.locator("#username-textfield").fill("tester");
  await page.locator("#password-textfield").fill(E2E_PASSWORD);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
}

// Opens the settings of the account, and proves the user's identity with the code of the message.
export async function addSecondFactor(page, index) {
  await page.waitForURL(/\/auth\/2fa\//);
  await page.goto("/auth/settings/two-factor-authentication");
  await page.getByRole("button", { name: "Add" }).nth(index).click();
  const dialog = page.getByRole("dialog", { name: "Identity Verification" });
  await dialog.getByRole("textbox").fill(await lastCode(dialog));
  await dialog.getByRole("button", { name: "Verify" }).click();
}

// The one-time code that Authelia writes to its messages before it lets the user add a second factor.
async function lastCode(dialog) {
  await dialog.waitFor();
  const messages = execFileSync(`${E2E_DIRECTORY}/altana`, ["messages"], { encoding: "utf8" });
  return messages.match(/-{10,}\s+([A-Z0-9]{8})\s+-{10,}/)[1];
}

// The TOTP code of a Base32 secret (RFC 6238). A server also accepts the next one, with the offset 1. Each works once.
export function totp(secret, offset = 0) {
  const bits = [...secret].map((char) => "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".indexOf(char).toString(2).padStart(5, "0"));
  const key = Buffer.from(bits.join("").match(/.{8}/g).map((byte) => parseInt(byte, 2)));
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(Math.floor(Date.now() / 30_000) + offset));
  const digest = createHmac("sha1", key).update(counter).digest();
  const start = digest.at(-1) & 15;
  return String((digest.readUInt32BE(start) & 0x7fffffff) % 1_000_000).padStart(6, "0");
}
