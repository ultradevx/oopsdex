entry=updates/js/tailwind-4/border-color

code() {
  write src/index.html <<'HTML'
  <!doctype html>
  <meta name="viewport" content="width=device-width">
  <link rel="stylesheet" href="output.css">
  <div class="card border p-4">Your order</div>
HTML
}

measure() {
  look <<'JS'
  console.log('The border:', await style('.card', 'borderTopColor'))
JS
}

fix_1() {
  add_css <<'CSS'
  @layer base {
    *, ::after, ::before, ::backdrop, ::file-selector-button {
      border-color: var(--color-gray-200, currentColor);
    }
  }
CSS
}
