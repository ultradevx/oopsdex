# A new page scrolls up slowly instead of starting at the top

Tested on 2026-12-31 with Next.js 15.5.31, Next.js 16.5.3, Node.js 22.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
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
````

## 2. Measure what it does
````sh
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
````

## 3. The old version

Ran with Next.js 15.5.31, Node.js 22.24.0.
````text
The new page starts at the top
````

## 4. The new version in an updated app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The new page starts far below, and scrolls up
````

## 5. The new version in an updated app with the new config files

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The new page starts far below, and scrolls up
````

## 6. The new version in a new app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The new page starts far below, and scrolls up
````

## 7. Step 1 of the fix in an updated app

> 1. Add `data-scroll-behavior="smooth"` to `<html>` in `app/layout.js`:
>
>    ```jsx
>    <html lang="en" data-scroll-behavior="smooth">
>    ```

````sh
sed -i 's/<html lang="en">/<html lang="en" data-scroll-behavior="smooth">/' app/layout.js
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The new page starts at the top
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Add `data-scroll-behavior="smooth"` to `<html>` in `app/layout.js`:
>
>    ```jsx
>    <html lang="en" data-scroll-behavior="smooth">
>    ```

````sh
sed -i 's/<html lang="en">/<html lang="en" data-scroll-behavior="smooth">/' app/layout.js
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The new page starts at the top
````

## 9. Step 1 of the fix in a new app

> 1. Add `data-scroll-behavior="smooth"` to `<html>` in `app/layout.js`:
>
>    ```jsx
>    <html lang="en" data-scroll-behavior="smooth">
>    ```

````sh
sed -i 's/<html lang="en">/<html lang="en" data-scroll-behavior="smooth">/' app/layout.js
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The new page starts at the top
````
