// What the gateway tells the page about the files, by name. The result is undefined if it does not answer.
export async function listFiles(page) {
  const { files } = await page.evaluate(() =>
    fetch("/api/files").then((response) => (response.ok ? response.json() : {})),
  );
  return files && Object.fromEntries(files.map((file) => [file.name, file]));
}

// Starts a download in the remote browser, as a click on a link does. HTTPS avoids a confirmation of Chromium.
export async function downloadRemotely(remote, name, query = "") {
  await remote.goto("https://site.test/");
  await remote.goto(`https://site.test/download/${encodeURIComponent(name)}?${query}`);
}
