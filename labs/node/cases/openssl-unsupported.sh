entry=js/node/openssl-unsupported

cause() {
  # An old project. The last version of webpack 4, 4.47, no longer has this problem.
  npm install --save-dev webpack@4.46 webpack-cli@4
}

try() {
  npm run build
}

fix_1() {
  npm install --save-dev webpack@5 webpack-cli@latest
}

# webpack 4.47 brings its own MD4, but only uses it with Node.js 18 and newer.
row_2="Node.js 17.9.1 18.0.0 newest"
fix_2() {
  npm install --save-dev webpack@4.47
}

fix_3() {
  NODE_OPTIONS=--openssl-legacy-provider npm run build
  # The same for the next build.
  echo 'NODE_OPTIONS=--openssl-legacy-provider webpack --mode=production' >build.sh
  npm pkg set scripts.build='sh build.sh'
}
