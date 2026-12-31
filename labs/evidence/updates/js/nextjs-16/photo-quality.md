# Photos are less sharp than your code says

Tested on 2026-12-31 with Next.js 15.5.31, Next.js 16.5.3, Node.js 22.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
photo public/shoes.jpg
write app/page.js <<'JS'
import Image from 'next/image'

export default function Page() {
  return <Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} quality={100} />
}
JS
````

## 2. Measure what it does
````sh
start
local address
address=$(page / | grep -oE ' src="/_next/image[^"]*"' | head -1 | sed 's/ src="//; s/"$//; s/&amp;/\&/g')
echo "The quality of the photo: ${address##*q=}"
page "$address" -o photo -w 'HTTP %{http_code}\n'
````

## 3. The old version

Ran with Next.js 15.5.31, Node.js 22.24.0.
````text
The quality of the photo: 100
HTTP 200
````

## 4. The new version in an updated app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The quality of the photo: 75
HTTP 200
````

## 5. The new version in an updated app with the new config files

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The quality of the photo: 75
HTTP 200
````

## 6. The new version in a new app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The quality of the photo: 75
HTTP 200
````

## 7. Step 1 of the fix in an updated app

> 1. Write every quality that you use in `next.config.mjs`:
>
>    ```js
>    export default {
>      images: {
>        qualities: [75, 100],
>      },
>    }
>    ```

````sh
write next.config.mjs <<'JS'
export default {
  images: {
    qualities: [75, 100],
  },
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The quality of the photo: 100
HTTP 200
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Write every quality that you use in `next.config.mjs`:
>
>    ```js
>    export default {
>      images: {
>        qualities: [75, 100],
>      },
>    }
>    ```

````sh
write next.config.mjs <<'JS'
export default {
  images: {
    qualities: [75, 100],
  },
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The quality of the photo: 100
HTTP 200
````

## 9. Step 1 of the fix in a new app

> 1. Write every quality that you use in `next.config.mjs`:
>
>    ```js
>    export default {
>      images: {
>        qualities: [75, 100],
>      },
>    }
>    ```

````sh
write next.config.mjs <<'JS'
export default {
  images: {
    qualities: [75, 100],
  },
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The quality of the photo: 100
HTTP 200
````
