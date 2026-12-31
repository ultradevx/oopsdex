entry=updates/js/tailwind-4/hover-on-phones

code() {
  write src/index.html <<'HTML'
  <!doctype html>
  <meta name="viewport" content="width=device-width">
  <link rel="stylesheet" href="output.css">
  <div class="card group p-4">
    Holiday.jpg <button class="opacity-0 group-hover:opacity-100">Delete</button>
  </div>
HTML
}

measure() {
  look phone <<'JS'
  await page.tap('.card')
  console.log('After a tap on the card, the button is', await style('button', 'opacity') === '1' ? 'visible' : 'invisible')
JS
}

fix_1() {
  echo '@custom-variant hover (&:hover);' >>src/input.css
}
