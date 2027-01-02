entry=updates/js/nextjs-16/empty-pages

code() {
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
}

measure() {
  start
  echo "/products/shoes shows \"$(heading /products/shoes)\""
  echo "/search?q=red shows \"$(heading '/search?q=red')\""
}

fix_1() {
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
}
