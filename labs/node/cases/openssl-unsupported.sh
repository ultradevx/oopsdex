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

fix_2() {
  npm install --save-dev webpack@4.47
}

fix_3() {
  NODE_OPTIONS=--openssl-legacy-provider npm run build
  # The same for the next build.
  echo 'NODE_OPTIONS=--openssl-legacy-provider webpack --mode=production' >build.sh
  npm pkg set scripts.build='sh build.sh'
}
