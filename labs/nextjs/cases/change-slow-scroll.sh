entry=updates/js/nextjs-16/slow-scroll

code() {
  write app/globals.css <<'CSS'
  html {
    scroll-behavior: smooth;
  }
CSS
  write app/layout.js <<'JS'
  import './globals.css'

  export default function Layout({ children }) {
    return <html lang="en"><body>{children}</body></html>
  }
JS
  write app/page.js <<'JS'
  import Link from 'next/link'

  export default function Page() {
    return <main style={{ paddingTop: 6000 }}><Link href="/shoes">Shoes</Link></main>
  }
JS
  write app/shoes/page.js <<'JS'
  export default function Page() {
    return <main style={{ height: 6000 }}><h1>Shoes</h1></main>
  }
JS
}

measure() {
  start
  CHROME=$(chrome) NODE_PATH=$BROWSER/node_modules node <<'JS'
  const { chromium } = require('playwright-core')
  chromium.launch({ executablePath: process.env.CHROME }).then(async browser => {
    const page = await browser.newPage()
    await page.goto(`http://127.0.0.1:${process.env.PORT}/`)
    await page.getByText('Shoes').click()
    // The place in the page, as soon as the new one is there
    const top = await page.evaluate(() => new Promise(resolve => {
      const look = () => document.querySelector('h1') ? requestAnimationFrame(() => resolve(scrollY)) : requestAnimationFrame(look)
      look()
    }))
    console.log(top === 0 ? 'The new page starts at the top' : 'The new page starts far below, and scrolls up')
    await browser.close()
  })
JS
}

fix_1() {
  sed -i 's/<html lang="en">/<html lang="en" data-scroll-behavior="smooth">/' app/layout.js
}
