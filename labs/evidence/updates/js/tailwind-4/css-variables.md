# Colors and sizes from a CSS variable are gone

Tested on 2026-12-31 with Chrome 159.0.8154.112, Tailwind CSS 3.4.19, Tailwind CSS 4.3.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
echo ":root { --brand: rgb(200, 30, 90); }" >>src/input.css
write src/index.html <<'HTML'
<!doctype html>
<meta name="viewport" content="width=device-width">
<link rel="stylesheet" href="output.css">
<button class="bg-[--brand] px-4">Buy now</button>
HTML
````

## 2. Measure what it does
````sh
look <<'JS'
console.log('The background:', await style('button', 'backgroundColor'))
JS
````

## 3. The old version

Ran with Tailwind CSS 3.4.19, Chrome 159.0.8154.112.
````text
The background: rgb(200, 30, 90)
````

## 4. The new version in an updated app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The background: rgba(0, 0, 0, 0)
````

## 5. The new version in an updated app with the new config files

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the same:
````text
The background: rgb(200, 30, 90)
````

## 6. The new version in a new app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The background: rgba(0, 0, 0, 0)
````

## 7. Step 1 of the fix in an updated app

> 1. Search your project for `[--`, and use round brackets:
>
>    ```html
>    <button class="bg-(--brand) px-4">Buy now</button>
>    ```

````sh
sed -i 's/bg-\[--brand\]/bg-(--brand)/' src/index.html
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The background: rgb(200, 30, 90)
````

## 8. Step 1 of the fix in a new app

> 1. Search your project for `[--`, and use round brackets:
>
>    ```html
>    <button class="bg-(--brand) px-4">Buy now</button>
>    ```

````sh
sed -i 's/bg-\[--brand\]/bg-(--brand)/' src/index.html
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The background: rgb(200, 30, 90)
````
