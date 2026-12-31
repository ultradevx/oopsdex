# A dialog opens in the corner, not in the middle

Tested on 2026-12-31 with Chrome 159.0.8154.112, Tailwind CSS 3.4.19, Tailwind CSS 4.3.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write src/index.html <<'HTML'
<!doctype html>
<meta name="viewport" content="width=device-width">
<link rel="stylesheet" href="output.css">
<dialog class="w-80 p-4">Delete this file?</dialog>
HTML
````

## 2. Measure what it does
````sh
look <<'JS'
const space = await page.locator('dialog').evaluate(dialog => {
  dialog.showModal()
  const { left, right } = dialog.getBoundingClientRect()
  return [left, innerWidth - right]
})
console.log(`Free space: ${space[0]}px on the left, ${space[1]}px on the right`)
JS
````

## 3. The old version

Ran with Tailwind CSS 3.4.19, Chrome 159.0.8154.112.
````text
Free space: 480px on the left, 480px on the right
````

## 4. The new version in an updated app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
Free space: 0px on the left, 960px on the right
````

## 5. The new version in an updated app with the new config files

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
Free space: 0px on the left, 960px on the right
````

## 6. The new version in a new app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
Free space: 0px on the left, 960px on the right
````

## 7. Step 1 of the fix in an updated app

> 1. Add the old margin to your CSS file:
>
>    ```css
>    @layer base {
>      dialog {
>        margin: auto;
>      }
>    }
>    ```

````sh
add_css <<'CSS'
@layer base {
  dialog {
    margin: auto;
  }
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
Free space: 480px on the left, 480px on the right
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Add the old margin to your CSS file:
>
>    ```css
>    @layer base {
>      dialog {
>        margin: auto;
>      }
>    }
>    ```

````sh
add_css <<'CSS'
@layer base {
  dialog {
    margin: auto;
  }
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
Free space: 480px on the left, 480px on the right
````

## 9. Step 1 of the fix in a new app

> 1. Add the old margin to your CSS file:
>
>    ```css
>    @layer base {
>      dialog {
>        margin: auto;
>      }
>    }
>    ```

````sh
add_css <<'CSS'
@layer base {
  dialog {
    margin: auto;
  }
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
Free space: 480px on the left, 480px on the right
````
