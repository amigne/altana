// The colour in the middle of what the user sees.
export async function colour(page) {
  // Firefox sometimes does not finish a picture while the page changes.
  const picture = await page.screenshot({ timeout: 3000 }).catch(() => undefined);
  if (!picture) return "unknown";
  return page.evaluate(async (data) => {
    const image = new Image();
    image.src = `data:image/png;base64,${data}`;
    await image.decode();
    const canvas = new OffscreenCanvas(image.width, image.height).getContext("2d");
    canvas.drawImage(image, 0, 0);
    const [red, green, blue] = canvas.getImageData(image.width / 2, image.height / 2, 1, 1).data;
    if (green > 200 && red < 60 && blue < 60) return "green";
    if (blue > 200 && red < 60 && green < 60) return "blue";
    return `${red} ${green} ${blue}`;
  }, picture.toString("base64"));
}
