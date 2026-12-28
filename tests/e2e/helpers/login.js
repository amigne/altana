import { createHmac } from "node:crypto";
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { setTimeout } from "node:timers/promises";
import { expect } from "@playwright/test";
import { compose } from "./stack.js";

const { E2E_DIRECTORY, E2E_PASSWORD } = process.env;

export async function enterPassword(page) {
  await page.goto("/");
  await expect(page).toHaveURL(/\/auth\//);
  // While it loads, the page may empty its form again.
  const next = /\/auth\/2fa\//;
  await expect(async () => {
    if (next.test(page.url())) return;
    await page.locator("#username-textfield").fill("tester");
    await page.locator("#password-textfield").fill(E2E_PASSWORD);
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    await expect(page).toHaveURL(next);
  }).toPass({ timeout: 40_000 });
}

// Opens the settings of the account, and proves the user's identity with the code of the message.
export async function addSecondFactor(page, index) {
  await page.goto("/auth/settings/two-factor-authentication");
  const previous = lastCode();
  await page.getByRole("button", { name: "Add" }).nth(index).click();
  const dialog = page.getByRole("dialog", { name: "Identity Verification" });
  await expect.poll(lastCode).not.toBe(previous);
  await dialog.getByRole("textbox").fill(lastCode());
  await dialog.getByRole("button", { name: "Verify" }).click();
}

// The one-time code that Authelia writes to its messages before it lets the user add a second factor.
function lastCode() {
  const messages = execFileSync(`${E2E_DIRECTORY}/altana`, ["messages"], { encoding: "utf8" });
  return messages.match(/-{10,}\s+([A-Z0-9]{8})\s+-{10,}/)?.[1];
}

const lastStep = "test-results/totp-step";

// A TOTP code (RFC 6238) of a Base32 secret. Authelia accepts one login in each step of 30 seconds, even if the secret
// changes. It also accepts the code of the next step.
export async function totp(secret) {
  const now = () => Math.floor(Date.now() / 30_000);
  const last = existsSync(lastStep) ? Number(readFileSync(lastStep, "utf8")) : 0;
  const step = Math.max(now(), last + 1);
  while (step > now() + 1) await setTimeout(500);
  mkdirSync("test-results", { recursive: true });
  writeFileSync(lastStep, String(step));

  const bits = [...secret].map((char) => "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".indexOf(char).toString(2).padStart(5, "0"));
  const key = Buffer.from(bits.join("").match(/.{8}/g).map((byte) => parseInt(byte, 2)));
  const counter = Buffer.alloc(8);
  counter.writeBigUInt64BE(BigInt(step));
  const digest = createHmac("sha1", key).update(counter).digest();
  const start = digest.at(-1) & 15;
  return String((digest.readUInt32BE(start) & 0x7fffffff) % 1_000_000).padStart(6, "0");
}

// Logs in with a session of its own, so that a test can end it. The user gets a new TOTP secret.
export async function login(page) {
  const command = ["authelia", "storage", "user", "totp", "generate", "tester", "--force"];
  const output = await compose("exec", "--no-TTY", "authelia", ...command);
  const secret = output.match(/secret=([A-Z2-7]+)/)[1];
  await enterPassword(page);
  // The page offers the method that the user chose last.
  await page.getByRole("button", { name: "Methods" }).click();
  await page.getByRole("button", { name: /One-Time Password/ }).click();
  await enterCode(page, await totp(secret));
  await page.waitForURL("/browser/");
}

export async function enterCode(page, code) {
  await page.getByRole("textbox").first().focus();
  await page.keyboard.type(code);
}
