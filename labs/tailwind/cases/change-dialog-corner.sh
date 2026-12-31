entry=updates/js/tailwind-4/dialog-corner

code() {
  write src/index.html <<'HTML'
  <!doctype html>
  <meta name="viewport" content="width=device-width">
  <link rel="stylesheet" href="output.css">
  <dialog class="w-80 p-4">Delete this file?</dialog>
HTML
}

measure() {
  look <<'JS'
  const space = await page.locator('dialog').evaluate(dialog => {
    dialog.showModal()
    const { left, right } = dialog.getBoundingClientRect()
    return [left, innerWidth - right]
  })
  console.log(`Free space: ${space[0]}px on the left, ${space[1]}px on the right`)
JS
}

fix_1() {
  add_css <<'CSS'
  @layer base {
    dialog {
      margin: auto;
    }
  }
CSS
}
