// Takes a picture of every frame of each demo, at twice the size, so that the text stays sharp.
// Usage: node shoot.js <scenes.json> <folder for the frames>
const { chromium } = require("playwright");
const fs = require("fs");
const path = require("path");

const fps = 15;
(async () => {
  const scenes = JSON.parse(fs.readFileSync(process.argv[2], "utf8"));
  const browser = await chromium.launch(process.env.CHROME ? { executablePath: process.env.CHROME } : {});
  // The tour shows all demos one after the other, in the same size, for the README.
  const width = Math.max(...Object.values(scenes).map((s) => s.width));
  const height = await measure(browser, { ...scenes.follow, width });
  const names = ["explain", "run", "follow", "check"].filter((name) => name in scenes);
  // The videos of the website have no caption: the page says it already.
  const jobs = Object.entries(scenes).map(([name, scene]) => [name, { ...scene, caption: "" }, 0]);
  let next = 0;
  names.forEach((name, i) => {
    jobs.push(["tour", { ...scenes[name], width, height, step: `${i + 1} of ${names.length}` }, next]);
    next += Math.ceil(duration(scenes[name]) * fps);
  });
  for (const [name, scene, first] of jobs) {
    const page = await browser.newPage({ viewport: { width: 1000, height: 900 }, deviceScaleFactor: 2 });
    await page.goto("file://" + path.join(__dirname, "stage.html") + "#" + encodeURIComponent(JSON.stringify(scene)));
    await page.evaluate(() => document.fonts.ready);
    const dir = path.join(process.argv[3], name);
    fs.mkdirSync(dir, { recursive: true });
    const stage = await page.$("#stage");
    const frames = Math.ceil((await page.evaluate(() => window.duration)) * fps);
    for (let i = 0; i < frames; i++) {
      await page.evaluate((t) => window.render(t), i / fps);
      await stage.screenshot({ path: path.join(dir, String(first + i).padStart(4, "0") + ".png") });
    }
    console.log(`${name}: ${frames} frames${name === "tour" ? ", " + scene.step : ""}`);
    await page.close();
  }
  await browser.close();
})();

// duration is the same as window.duration in stage.html, without a browser.
function duration(s) {
  let t = 0.8;
  for (let i = 0; i < s.cmd.length; i++) {
    if (s.paste && i > s.paste[0] && i < s.paste[1]) continue;
    if (s.paste && i === s.paste[0]) t += 0.5;
    t += 0.045 + ((i * 37) % 7) * 0.007 + (s.cmd[i] === " " ? 0.04 : 0);
  }
  const enter = t + 0.35;
  return s.log || s.timed ? Math.max(...s.out.map((o) => o[0])) + enter + s.hold : enter + s.out.length * 0.025 + s.out[0][0] + s.hold;
}

// measure gives the height of a demo at its natural size.
async function measure(browser, scene) {
  const page = await browser.newPage({ viewport: { width: 1000, height: 900 } });
  await page.goto("file://" + path.join(__dirname, "stage.html") + "#" + encodeURIComponent(JSON.stringify(scene)));
  const height = await page.evaluate(() => document.getElementById("stage").offsetHeight);
  await page.close();
  return height;
}
