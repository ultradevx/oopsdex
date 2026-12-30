entry=js/node/import-outside-module

cause() {
  # New versions of "npm init" write this. The shop uses import.
  npm pkg set type=commonjs
}

try() {
  serve npm start
  page / | shows Welcome
}

fix_1() {
  npm pkg set type=module
}

fix_2() {
  mv server.js server.mjs
  npm pkg set scripts.start='node server.mjs'
}

fix_3() {
  sed -i "s/^import express from 'express'/const express = require('express')/" server.js
}
