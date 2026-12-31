# Light gray borders are black now

Tested on 2026-12-31 with Chrome 159.0.8154.112, Tailwind CSS 3.4.19, Tailwind CSS 4.3.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write src/index.html <<'HTML'
<!doctype html>
<meta name="viewport" content="width=device-width">
<link rel="stylesheet" href="output.css">
<div class="card border p-4">Your order</div>
HTML
````

## 2. Measure what it does
````sh
look <<'JS'
console.log('The border:', await style('.card', 'borderTopColor'))
JS
````

## 3. The old version

Ran with Tailwind CSS 3.4.19, Chrome 159.0.8154.112.
````text
The border: rgb(229, 231, 235)
````

## 4. The new version in an updated app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The border: rgb(0, 0, 0)
````

## 5. The new version in an updated app with the new config files

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the same:
````text
The border: rgb(229, 231, 235)
````

## 6. The new version in a new app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The border: rgb(0, 0, 0)
````

## 7. Step 1 of the fix in an updated app

> 1. Add the old color for all borders to your CSS file:
>
>    ```css
>    @layer base {
>      *, ::after, ::before, ::backdrop, ::file-selector-button {
>        border-color: var(--color-gray-200, currentColor);
>      }
>    }
>    ```

````sh
add_css <<'CSS'
@layer base {
  *, ::after, ::before, ::backdrop, ::file-selector-button {
    border-color: var(--color-gray-200, currentColor);
  }
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The border: rgb(229, 231, 235)
````

## 8. Step 1 of the fix in a new app

> 1. Add the old color for all borders to your CSS file:
>
>    ```css
>    @layer base {
>      *, ::after, ::before, ::backdrop, ::file-selector-button {
>        border-color: var(--color-gray-200, currentColor);
>      }
>    }
>    ```

````sh
add_css <<'CSS'
@layer base {
  *, ::after, ::before, ::backdrop, ::file-selector-button {
    border-color: var(--color-gray-200, currentColor);
  }
}
CSS
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The border: rgb(229, 231, 235)
````
