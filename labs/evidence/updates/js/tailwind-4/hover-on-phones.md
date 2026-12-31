# Buttons that show up on hover are invisible on phones

Tested on 2026-12-31 with Chrome 159.0.8154.112, Tailwind CSS 3.4.19, Tailwind CSS 4.3.5.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write src/index.html <<'HTML'
<!doctype html>
<meta name="viewport" content="width=device-width">
<link rel="stylesheet" href="output.css">
<div class="card group p-4">
  Holiday.jpg <button class="opacity-0 group-hover:opacity-100">Delete</button>
</div>
HTML
````

## 2. Measure what it does
````sh
look phone <<'JS'
await page.tap('.card')
console.log('After a tap on the card, the button is', await style('button', 'opacity') === '1' ? 'visible' : 'invisible')
JS
````

## 3. The old version

Ran with Tailwind CSS 3.4.19, Chrome 159.0.8154.112.
````text
After a tap on the card, the button is visible
````

## 4. The new version in an updated app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
After a tap on the card, the button is invisible
````

## 5. The new version in an updated app with the new config files

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
After a tap on the card, the button is invisible
````

## 6. The new version in a new app

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is different, and there is no error:
````text
After a tap on the card, the button is invisible
````

## 7. Step 1 of the fix in an updated app

> 1. Bring the old `hover` back, with this line in your CSS file:
>
>    ```css
>    @custom-variant hover (&:hover);
>    ```

````sh
echo '@custom-variant hover (&:hover);' >>src/input.css
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
After a tap on the card, the button is visible
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Bring the old `hover` back, with this line in your CSS file:
>
>    ```css
>    @custom-variant hover (&:hover);
>    ```

````sh
echo '@custom-variant hover (&:hover);' >>src/input.css
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
After a tap on the card, the button is visible
````

## 9. Step 1 of the fix in a new app

> 1. Bring the old `hover` back, with this line in your CSS file:
>
>    ```css
>    @custom-variant hover (&:hover);
>    ```

````sh
echo '@custom-variant hover (&:hover);' >>src/input.css
````

Ran with Tailwind CSS 4.3.5, Chrome 159.0.8154.112.
The result is the one of the old version again:
````text
After a tap on the card, the button is visible
````
