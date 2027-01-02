# A changed photo stays the old one for 4 hours

Tested on 2026-12-31 with Next.js 15.5.31, Next.js 16.5.3, Node.js 22.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
photo public/shoes.jpg
write app/page.js <<'JS'
import Image from 'next/image'

export default function Page() {
  return <Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} />
}
JS
````

## 2. Measure what it does
````sh
start
local seconds
seconds=$(page '/_next/image?url=%2Fshoes.jpg&w=1200&q=75' -o photo -D - | grep -oiE 'max-age=[0-9]+' | tr -cd 0-9)
echo "The photo is kept for $((seconds / 60)) min"
````

## 3. The old version

Ran with Next.js 15.5.31, Node.js 22.24.0.
````text
The photo is kept for 1 min
````

## 4. The new version in an updated app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The photo is kept for 240 min
````

## 5. The new version in an updated app with the new config files

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The photo is kept for 240 min
````

## 6. The new version in a new app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
The photo is kept for 240 min
````

## 7. Step 1 of the fix in an updated app

> 1. Bring the old time back in `next.config.mjs`. It is in seconds:
>
>    ```js
>    export default {
>      images: {
>        minimumCacheTTL: 60,
>      },
>    }
>    ```

````sh
write next.config.mjs <<'JS'
export default {
  images: {
    minimumCacheTTL: 60,
  },
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The photo is kept for 1 min
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Bring the old time back in `next.config.mjs`. It is in seconds:
>
>    ```js
>    export default {
>      images: {
>        minimumCacheTTL: 60,
>      },
>    }
>    ```

````sh
write next.config.mjs <<'JS'
export default {
  images: {
    minimumCacheTTL: 60,
  },
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The photo is kept for 1 min
````

## 9. Step 1 of the fix in a new app

> 1. Bring the old time back in `next.config.mjs`. It is in seconds:
>
>    ```js
>    export default {
>      images: {
>        minimumCacheTTL: 60,
>      },
>    }
>    ```

````sh
write next.config.mjs <<'JS'
export default {
  images: {
    minimumCacheTTL: 60,
  },
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
The photo is kept for 1 min
````
