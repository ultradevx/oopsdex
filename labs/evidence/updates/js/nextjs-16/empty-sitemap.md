# The sitemap has no pages for Google anymore

Tested on 2026-12-31 with Next.js 15.5.31, Next.js 16.5.3, Node.js 22.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
write app/products/sitemap.js <<'JS'
const products = ['shoes', 'shirts', 'hats', 'bags']

export function generateSitemaps() {
  return [{ id: 0 }, { id: 1 }]
}

export default function sitemap({ id }) {
  return products.slice(id * 2, id * 2 + 2).map(name => ({ url: `https://example.com/products/${name}` }))
}
JS
````

## 2. Measure what it does
````sh
start
for id in 0 1; do
  echo "Products in /products/sitemap/$id.xml: $(page "/products/sitemap/$id.xml" | grep -c '<loc>' || true)"
done
````

## 3. The old version

Ran with Next.js 15.5.31, Node.js 22.24.0.
````text
Products in /products/sitemap/0.xml: 2
Products in /products/sitemap/1.xml: 2
````

## 4. The new version in an updated app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
Products in /products/sitemap/0.xml: 0
Products in /products/sitemap/1.xml: 0
````

## 5. The new version in an updated app with the new config files

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
Products in /products/sitemap/0.xml: 0
Products in /products/sitemap/1.xml: 0
````

## 6. The new version in a new app

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is different, and there is no error:
````text
Products in /products/sitemap/0.xml: 0
Products in /products/sitemap/1.xml: 0
````

## 7. Step 1 of the fix in an updated app

> 1. Make the function `async`, and wait for the `id`:
>
>    ```js
>    export default async function sitemap(props) {
>      const id = await props.id
>
>      return products.slice(id * 1000, id * 1000 + 1000).map(name => ({ url: `https://example.com/products/${name}` }))
>    }
>    ```

````sh
write app/products/sitemap.js <<'JS'
const products = ['shoes', 'shirts', 'hats', 'bags']

export function generateSitemaps() {
  return [{ id: 0 }, { id: 1 }]
}

export default async function sitemap(props) {
  const id = await props.id

  return products.slice(id * 2, id * 2 + 2).map(name => ({ url: `https://example.com/products/${name}` }))
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
Products in /products/sitemap/0.xml: 2
Products in /products/sitemap/1.xml: 2
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Make the function `async`, and wait for the `id`:
>
>    ```js
>    export default async function sitemap(props) {
>      const id = await props.id
>
>      return products.slice(id * 1000, id * 1000 + 1000).map(name => ({ url: `https://example.com/products/${name}` }))
>    }
>    ```

````sh
write app/products/sitemap.js <<'JS'
const products = ['shoes', 'shirts', 'hats', 'bags']

export function generateSitemaps() {
  return [{ id: 0 }, { id: 1 }]
}

export default async function sitemap(props) {
  const id = await props.id

  return products.slice(id * 2, id * 2 + 2).map(name => ({ url: `https://example.com/products/${name}` }))
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
Products in /products/sitemap/0.xml: 2
Products in /products/sitemap/1.xml: 2
````

## 9. Step 1 of the fix in a new app

> 1. Make the function `async`, and wait for the `id`:
>
>    ```js
>    export default async function sitemap(props) {
>      const id = await props.id
>
>      return products.slice(id * 1000, id * 1000 + 1000).map(name => ({ url: `https://example.com/products/${name}` }))
>    }
>    ```

````sh
write app/products/sitemap.js <<'JS'
const products = ['shoes', 'shirts', 'hats', 'bags']

export function generateSitemaps() {
  return [{ id: 0 }, { id: 1 }]
}

export default async function sitemap(props) {
  const id = await props.id

  return products.slice(id * 2, id * 2 + 2).map(name => ({ url: `https://example.com/products/${name}` }))
}
JS
````

Ran with Next.js 16.5.3, Node.js 22.24.0.
The result is the one of the old version again:
````text
Products in /products/sitemap/0.xml: 2
Products in /products/sitemap/1.xml: 2
````
