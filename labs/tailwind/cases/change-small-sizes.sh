entry=updates/js/tailwind-4/small-sizes

code() {
  write src/index.html <<'HTML'
  <!doctype html>
  <meta name="viewport" content="width=device-width">
  <link rel="stylesheet" href="output.css">
  <button class="rounded-sm px-4 shadow-sm">Save</button>
  <img class="blur-sm" alt="">
HTML
}

measure() {
  look <<'JS'
  console.log('The corners:', await style('button', 'borderTopLeftRadius'))
  console.log('The shadow:', (await style('button', 'boxShadow')).match(/rgba\(0, 0, 0, 0\.\d+\)( -?\d+px){4}/g).join(', '))
  console.log('The picture:', await style('img', 'filter'))
JS
}

fix_1() {
  sed -i 's/rounded-sm/rounded-xs/; s/shadow-sm/shadow-xs/; s/blur-sm/blur-xs/' src/index.html
}
