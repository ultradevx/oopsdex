entry=js/npm/missing-script

cause() {
  write package.json <<'E'
  { "name": "shop", "version": "1.0.0" }
E
  write server.js <<'E'
  console.log("The shop is open");
E
}

try() {
  npm run dev
}

works() {
  npm run dev | shows "The shop is open"
}

fix_4() {
  npm pkg set scripts.dev="node server.js"
}
