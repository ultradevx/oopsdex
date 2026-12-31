# The ring around a field is thin and black

Tested on 2026-12-31 with Chrome 159.0.8154.112, Tailwind CSS 3.4.19, Tailwind CSS 4.3.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write src/index.html <<'HTML'
<!doctype html>
<meta name="viewport" content="width=device-width">
<link rel="stylesheet" href="output.css">
<input class="focus:outline-none focus:ring" placeholder="Your email address">
HTML
````

## 2. Measure what it does
````sh
look <<'JS'
await page.locator('input').focus()
// A ring is a shadow without blur: only its width isn't 0.
const shadows = (await style('input', 'boxShadow')).match(/rgba?\([^)]*\)( -?[\d.]+px){4}/g)
const [, color, width] = shadows.map(s => s.match(/^(.*\)) 0px 0px 0px ([\d.]+px)$/)).find(s => s && s[2] !== '0px')
console.log(`The ring: ${width}, ${color}`)
JS
````

## 3. The old version

Ran with Tailwind CSS 3.4.19, Chrome 159.0.8154.112.
````text
The ring: 3px, rgba(59, 130, 246, 0.5)
````

## 4. The new version in an updated app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The ring: 1px, rgb(0, 0, 0)
````

## 5. The new version in an updated app with the new config files

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The ring: 3px, rgb(0, 0, 0)
````

## 6. The new version in a new app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The ring: 1px, rgb(0, 0, 0)
````

## 7. Step 1 of the fix in an updated app

> 1. Add the old width and the old color to your CSS file:
>
>    ```css
>    @theme {
>      --default-ring-width: 3px;
>      --default-ring-color: rgb(59 130 246 / 0.5);
>    }
>    ```

````sh
add_css <<'CSS'
@theme {
  --default-ring-width: 3px;
  --default-ring-color: rgb(59 130 246 / 0.5);
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The ring: 3px, rgba(59, 130, 246, 0.5)
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Add the old width and the old color to your CSS file:
>
>    ```css
>    @theme {
>      --default-ring-width: 3px;
>      --default-ring-color: rgb(59 130 246 / 0.5);
>    }
>    ```

````sh
add_css <<'CSS'
@theme {
  --default-ring-width: 3px;
  --default-ring-color: rgb(59 130 246 / 0.5);
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The ring: 3px, rgba(59, 130, 246, 0.5)
````

## 9. Step 1 of the fix in a new app

> 1. Add the old width and the old color to your CSS file:
>
>    ```css
>    @theme {
>      --default-ring-width: 3px;
>      --default-ring-color: rgb(59 130 246 / 0.5);
>    }
>    ```

````sh
add_css <<'CSS'
@theme {
  --default-ring-width: 3px;
  --default-ring-color: rgb(59 130 246 / 0.5);
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The ring: 3px, rgba(59, 130, 246, 0.5)
````
