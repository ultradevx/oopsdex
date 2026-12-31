// Opens src/index.html in Chrome and runs the code from standard input. The code can use:
//   page                    the page, see https://playwright.dev/docs/api/class-page
//   style(selector, name)   what the browser uses for this element, like "2px". Colors are always
//                           like "rgb(0, 0, 0)", because Tailwind CSS 3 and 4 write them differently
const { chromium, devices } = require('playwright-core')
const { readFileSync } = require('node:fs')
const { pathToFileURL } = require('node:url')

async function main() {
  const browser = await chromium.launch({ executablePath: process.env.CHROME })
  try {
    const screen = process.argv[2] === 'phone' ? devices['Pixel 7'] : { viewport: { width: 1280, height: 720 } }
    const page = await (await browser.newContext(screen)).newPage()
    page.on('pageerror', fail)
    page.on('console', message => { if (message.type() === 'error') fail(message.text()) })
    page.on('requestfailed', request => fail(`${request.url()} is missing`))
    await page.goto(pathToFileURL('src/index.html').href)
    const style = (selector, name) => page.locator(selector).evaluate(readStyle, name)
    const AsyncFunction = main.constructor
    await new AsyncFunction('page', 'style', readFileSync(0, 'utf8'))(page, style)
  } finally {
    await browser.close()
  }
}

// readStyle runs in the page. The canvas turns a color like oklch(0.92 0 264) into red, green and blue.
function readStyle(element, name) {
  const context = document.createElement('canvas').getContext('2d')
  return getComputedStyle(element)[name].replace(/\b(oklch|oklab|color)\([^)]*\)/g, color => {
    context.clearRect(0, 0, 1, 1)
    context.fillStyle = color
    context.fillRect(0, 0, 1, 1)
    const [red, green, blue, alpha] = context.getImageData(0, 0, 1, 1).data
    return alpha === 255 ? `rgb(${red}, ${green}, ${blue})` : color
  })
}

function fail(problem) {
  console.error(problem)
  process.exitCode = 1
}

main().catch(fail)
