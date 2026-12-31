# Pages show nothing instead of the value from the address

Tested on 2026-12-31 with Next.js 15.5.31, Next.js 16.5.3, Node.js 22.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write 'app/products/[slug]/page.js' <<'JS'
export default function Page({ params }) {
  return <h1>Product: {params.slug}</h1>
}
JS
write app/search/page.js <<'JS'
export default function Page({ searchParams }) {
  return <h1>Results for: {searchParams.q}</h1>
}
JS
````

## 2. Measure what it does
````sh
start
echo "/products/shoes shows \"$(heading /products/shoes)\""
echo "/search?q=red shows \"$(heading '/search?q=red')\""
````

## 3. The old version

Ran with Next.js 15.5.31, Node.js 22.24.0.
````text
/products/shoes shows "Product: shoes"
/search?q=red shows "Results for: red"
````

## 4. The new version in an updated app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
/products/shoes shows "Product: "
/search?q=red shows "Results for: "
````

## 5. The new version in an updated app with the new config files

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the same:
````text
/products/shoes shows "Product: shoes"
/search?q=red shows "Results for: red"
````

## 6. The new version in a new app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
/products/shoes shows "Product: "
/search?q=red shows "Results for: "
````

## 7. Step 1 of the fix in an updated app

> 1. Make the page `async`, and wait for the values:
>
>    ```jsx
>    export default async function Page({ params }) {
>      const { slug } = await params
>
>      return <h1>Product: {slug}</h1>
>    }
>    ```

````sh
write 'app/products/[slug]/page.js' <<'JS'
export default async function Page({ params }) {
  const { slug } = await params

  return <h1>Product: {slug}</h1>
}
JS
write app/search/page.js <<'JS'
export default async function Page({ searchParams }) {
  const { q } = await searchParams

  return <h1>Results for: {q}</h1>
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
/products/shoes shows "Product: shoes"
/search?q=red shows "Results for: red"
````

## 8. Step 1 of the fix in a new app

> 1. Make the page `async`, and wait for the values:
>
>    ```jsx
>    export default async function Page({ params }) {
>      const { slug } = await params
>
>      return <h1>Product: {slug}</h1>
>    }
>    ```

````sh
write 'app/products/[slug]/page.js' <<'JS'
export default async function Page({ params }) {
  const { slug } = await params

  return <h1>Product: {slug}</h1>
}
JS
write app/search/page.js <<'JS'
export default async function Page({ searchParams }) {
  const { q } = await searchParams

  return <h1>Results for: {q}</h1>
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
/products/shoes shows "Product: shoes"
/search?q=red shows "Results for: red"
````
