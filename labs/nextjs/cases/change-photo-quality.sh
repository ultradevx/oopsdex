entry=updates/js/nextjs-16/photo-quality

code() {
  photo public/shoes.jpg
  write app/page.js <<'JS'
  import Image from 'next/image'

  export default function Page() {
    return <Image src="/shoes.jpg" alt="Red shoes" width={600} height={400} quality={100} />
  }
JS
}

measure() {
  start
  local address
  address=$(page / | grep -oE ' src="/_next/image[^"]*"' | head -1 | sed 's/ src="//; s/"$//; s/&amp;/\&/g')
  echo "The quality of the photo: ${address##*q=}"
  page "$address" -o photo -w 'HTTP %{http_code}\n'
}

fix_1() {
  write next.config.mjs <<'JS'
  export default {
    images: {
      qualities: [75, 100],
    },
  }
JS
}
