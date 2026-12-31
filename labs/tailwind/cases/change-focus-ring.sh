entry=updates/js/tailwind-4/focus-ring

code() {
  write src/index.html <<'HTML'
  <!doctype html>
  <meta name="viewport" content="width=device-width">
  <link rel="stylesheet" href="output.css">
  <input class="focus:outline-none focus:ring" placeholder="Your email address">
HTML
}

measure() {
  look <<'JS'
  await page.locator('input').focus()
  // A ring is a shadow without blur: only its width isn't 0.
  const shadows = (await style('input', 'boxShadow')).match(/rgba?\([^)]*\)( -?[\d.]+px){4}/g)
  const [, color, width] = shadows.map(s => s.match(/^(.*\)) 0px 0px 0px ([\d.]+px)$/)).find(s => s && s[2] !== '0px')
  console.log(`The ring: ${width}, ${color}`)
JS
}

fix_1() {
  add_css <<'CSS'
  @theme {
    --default-ring-width: 3px;
    --default-ring-color: rgb(59 130 246 / 0.5);
  }
CSS
}
