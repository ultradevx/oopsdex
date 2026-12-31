# Small shadows, round corners and blurs are bigger

Tested on 2026-12-31 with Chrome 159.0.8154.112, Tailwind CSS 3.4.19, Tailwind CSS 4.3.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write src/index.html <<'HTML'
<!doctype html>
<meta name="viewport" content="width=device-width">
<link rel="stylesheet" href="output.css">
<button class="rounded-sm px-4 shadow-sm">Save</button>
<img class="blur-sm" alt="">
HTML
````

## 2. Measure what it does
````sh
look <<'JS'
console.log('The corners:', await style('button', 'borderTopLeftRadius'))
console.log('The shadow:', (await style('button', 'boxShadow')).match(/rgba\(0, 0, 0, 0\.\d+\)( -?\d+px){4}/g).join(', '))
console.log('The picture:', await style('img', 'filter'))
JS
````

## 3. The old version

Ran with Tailwind CSS 3.4.19, Chrome 159.0.8154.112.
````text
The corners: 2px
The shadow: rgba(0, 0, 0, 0.05) 0px 1px 2px 0px
The picture: blur(4px)
````

## 4. The new version in an updated app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The corners: 4px
The shadow: rgba(0, 0, 0, 0.1) 0px 1px 3px 0px, rgba(0, 0, 0, 0.1) 0px 1px 2px -1px
The picture: blur(8px)
````

## 5. The new version in an updated app with the new config files

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the same:
````text
The corners: 2px
The shadow: rgba(0, 0, 0, 0.05) 0px 1px 2px 0px
The picture: blur(4px)
````

## 6. The new version in a new app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
The corners: 4px
The shadow: rgba(0, 0, 0, 0.1) 0px 1px 3px 0px, rgba(0, 0, 0, 0.1) 0px 1px 2px -1px
The picture: blur(8px)
````

## 7. Step 1 of the fix in an updated app

> 1. Replace `-sm` with `-xs` in these classes:
>
>    ```html
>    <button class="rounded-xs px-4 shadow-xs">Save</button>
>    <img class="blur-xs" src="photo.jpg" alt="">
>    ```

````sh
sed -i 's/rounded-sm/rounded-xs/; s/shadow-sm/shadow-xs/; s/blur-sm/blur-xs/' src/index.html
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The corners: 2px
The shadow: rgba(0, 0, 0, 0.05) 0px 1px 2px 0px
The picture: blur(4px)
````

## 8. Step 1 of the fix in a new app

> 1. Replace `-sm` with `-xs` in these classes:
>
>    ```html
>    <button class="rounded-xs px-4 shadow-xs">Save</button>
>    <img class="blur-xs" src="photo.jpg" alt="">
>    ```

````sh
sed -i 's/rounded-sm/rounded-xs/; s/shadow-sm/shadow-xs/; s/blur-sm/blur-xs/' src/index.html
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
The corners: 2px
The shadow: rgba(0, 0, 0, 0.05) 0px 1px 2px 0px
The picture: blur(4px)
````
