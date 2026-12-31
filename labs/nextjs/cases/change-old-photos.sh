entry=updates/js/nextjs-16/old-photos

code() {
  photo public/shoes.jpg
  write app/page.js <<'JS'
  import Image from 'next/image'

  export default function Page() {
    return <Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} />
  }
JS
}

measure() {
  start
  local seconds
  seconds=$(page '/_next/image?url=%2Fshoes.jpg&w=1200&q=75' -o photo -D - | grep -oiE 'max-age=[0-9]+' | tr -cd 0-9)
  echo "The photo is kept for $((seconds / 60)) min"
}

fix_1() {
  write next.config.mjs <<'JS'
  export default {
    images: {
      minimumCacheTTL: 60,
    },
  }
JS
}
