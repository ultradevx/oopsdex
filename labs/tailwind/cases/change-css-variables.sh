entry=updates/js/tailwind-4/css-variables

code() {
  echo ":root { --brand: rgb(200, 30, 90); }" >>src/input.css
  write src/index.html <<'HTML'
  <!doctype html>
  <meta name="viewport" content="width=device-width">
  <link rel="stylesheet" href="output.css">
  <button class="bg-[--brand] px-4">Buy now</button>
HTML
}

measure() {
  look <<'JS'
  console.log('The background:', await style('button', 'backgroundColor'))
JS
}

fix_1() {
  sed -i 's/bg-\[--brand\]/bg-(--brand)/' src/index.html
}
