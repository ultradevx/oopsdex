// Takes a picture of every frame of each demo, at twice the size, so that the text stays sharp.
// Usage: node shoot.js <scenes.json> <folder for the frames> <node_modules with xterm.js>
const { chromium } = require("playwright");
const fs = require("fs");
const path = require("path");

const fps = 15;
const [, , scenesFile, target, modules] = process.argv;
(async () => {
  const scenes = JSON.parse(fs.readFileSync(scenesFile, "utf8"));
  const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {});
  const open = async (scene) => {
    const page = await browser.newPage({ viewport: { width: 1000, height: 900 }, deviceScaleFactor: 2 });
    await page.goto("file://" + path.join(__dirname, "stage.html") + "#" + encodeURIComponent(JSON.stringify(scene)));
    await page.addStyleTag({ path: path.join(modules, "@xterm/xterm/css/xterm.css") });
    await page.addScriptTag({ path: path.join(modules, "@xterm/xterm/lib/xterm.js") });
    await page.addScriptTag({ path: path.join(modules, "@xterm/addon-unicode11/lib/addon-unicode11.js") });
    await page.addScriptTag({ path: path.join(modules, "@xterm/addon-webgl/lib/addon-webgl.js") });
    await page.evaluate(() => window.start());
    return page;
  };
  const shoot = async (name, scene, first = 0) => {
    const page = await open(scene);
    const dir = path.join(target, name);
    fs.mkdirSync(dir, { recursive: true });
    const stage = await page.$("#stage");
    const frames = Math.ceil((await page.evaluate(() => window.duration)) * fps);
    const file = (i) => path.join(dir, String(first + i).padStart(4, "0") + ".png");
    for (let i = 0; i < frames; i++) {
      if ((await page.evaluate((t) => window.render(t), i / fps)) || i === 0) await stage.screenshot({ path: file(i) });
      else fs.linkSync(file(i - 1), file(i));
    }
    const size = await stage.boundingBox();
    console.log(`${name}: ${frames} frames, ${size.width}x${size.height}${scene.step ? ", " + scene.step : ""}`);
    await page.close();
    return frames;
  };
  // The tour shows all demos one after the other, for the README.
  const tour = async () => {
    const names = Object.keys(scenes);
    let next = 0;
    for (const [i, name] of names.entries()) next += await shoot("tour", { ...scenes[name], step: `${i + 1} of ${names.length}` }, next);
  };
  // The videos of the website have no caption: the page says it already.
  await Promise.all([tour(), ...Object.entries(scenes).map(([name, scene]) => shoot(name, { ...scene, caption: "" }))]);
  await browser.close();
})();
