entry=updates/js/nextjs-16/empty-sitemap

code() {
  write app/products/sitemap.js <<'JS'
  const products = ['shoes', 'shirts', 'hats', 'bags']

  export function generateSitemaps() {
    return [{ id: 0 }, { id: 1 }]
  }

  export default function sitemap({ id }) {
    return products.slice(id * 2, id * 2 + 2).map(name => ({ url: `https://example.com/products/${name}` }))
  }
JS
}

measure() {
  start
  for id in 0 1; do
    echo "Products in /products/sitemap/$id.xml: $(page "/products/sitemap/$id.xml" | grep -c '<loc>' || true)"
  done
}

fix_1() {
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
}
