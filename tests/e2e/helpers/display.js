// The colour in the middle of what the user sees.
export async function colour(page) {
  const [red, green, blue] = (await fromPicture(page)) ?? (await fromCanvas(page));
  if (green > 200 && red < 60 && blue < 60) return "green";
  if (blue > 200 && red < 60 && green < 60) return "blue";
  return `${red} ${green} ${blue}`;
}

async function fromPicture(page) {
  // Playwright sometimes never gets a picture from Firefox.
  const picture = await page.screenshot({ timeout: 3000 }).catch(() => undefined);
  if (!picture) return undefined;
  return page.evaluate(async (data) => {
    const image = new Image();
    image.src = `data:image/png;base64,${data}`;
    await image.decode();
    const canvas = new OffscreenCanvas(image.width, image.height).getContext("2d");
    canvas.drawImage(image, 0, 0);
    return [...canvas.getImageData(image.width / 2, image.height / 2, 1, 1).data];
  }, picture.toString("base64"));
}

// Reads what the visible canvas of Selkies shows.
function fromCanvas(page) {
  return page.evaluate(() => {
    const pixel = new OffscreenCanvas(1, 1).getContext("2d");
    for (const canvas of document.querySelectorAll("canvas")) {
      if (canvas.checkVisibility()) pixel.drawImage(canvas, canvas.width / 2, canvas.height / 2, 1, 1, 0, 0, 1, 1);
    }
    return [...pixel.getImageData(0, 0, 1, 1).data];
  });
}
