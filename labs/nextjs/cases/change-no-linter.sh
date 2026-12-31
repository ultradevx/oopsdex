entry=updates/js/nextjs-16/no-linter

code() {
  npm install --save-dev eslint@9
  write eslint.config.mjs <<'JS'
  export default [
    {
      files: ['app/**/*.js'],
      languageOptions: { parserOptions: { ecmaFeatures: { jsx: true } } },
      rules: { 'no-dupe-keys': 'error' },
    },
  ]
JS
  write app/page.js <<'JS'
  const price = { shoes: 50, shirt: 20, shoes: 5 }

  export default function Page() {
    return <h1>Shoes: ${price.shoes}</h1>
  }
JS
}

measure() {
  if npm run build >lint.log 2>&1; then
    echo "The build passes, and the wrong price goes online"
  elif grep -q 'no-dupe-keys' lint.log; then
    echo "The build stops, because the linter finds a mistake"
  else
    cat lint.log; return 1
  fi
}

fix_1() {
  npm pkg set scripts.build="eslint . && next build"
}
