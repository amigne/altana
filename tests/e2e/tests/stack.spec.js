import { expect, test } from "@playwright/test";

test("the gateway answers through Traefik", async ({ page }) => {
  const response = await page.goto("/missing");
  expect(response.status()).toBe(404);
  // Traefik's own answer would be 404 too, but without this header.
  expect(response.headers()["x-content-type-options"]).toBe("nosniff");
});
