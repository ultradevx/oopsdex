# The build no longer stops when the linter finds a mistake

Tested on 2026-12-31 with ESLint 9.39.5, Next.js 15.5.31, Next.js 16.5.3, Node.js 22.24.0.
Written by `labs/run.sh`. Don't edit this file, change the case instead.

## 1. The code of the project
````sh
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
````

## 2. Measure what it does
````sh
if npm run build >lint.log 2>&1; then
  echo "The build passes, and the wrong price goes online"
elif grep -q 'no-dupe-keys' lint.log; then
  echo "The build stops, because the linter finds a mistake"
else
  cat lint.log; return 1
fi
````

## 3. The old version

Ran with Next.js 15.5.31, Node.js 22.24.0, ESLint 9.39.5.
````text
The build stops, because the linter finds a mistake
````

## 4. The new version in an updated app

Ran with Next.js 16.5.3, Node.js 22.24.0, ESLint 9.39.5.
The result is different, and there is no error:
````text
The build passes, and the wrong price goes online
````

## 5. The new version in an updated app with the new config files

Ran with Next.js 16.5.3, Node.js 22.24.0, ESLint 9.39.5.
The result is different, and there is no error:
````text
The build passes, and the wrong price goes online
````

## 6. The new version in a new app

Ran with Next.js 16.5.3, Node.js 22.24.0, ESLint 9.39.5.
The result is different, and there is no error:
````text
The build passes, and the wrong price goes online
````

## 7. Step 1 of the fix in an updated app

> 1. Start ESLint before the build, in `package.json`:
>
>    ```json
>    "build": "eslint . && next build"
>    ```

````sh
npm pkg set scripts.build="eslint . && next build"
````

Ran with Next.js 16.5.3, Node.js 22.24.0, ESLint 9.39.5.
The result is the one of the old version again:
````text
The build stops, because the linter finds a mistake
````

## 8. Step 1 of the fix in an updated app with the new config files

> 1. Start ESLint before the build, in `package.json`:
>
>    ```json
>    "build": "eslint . && next build"
>    ```

````sh
npm pkg set scripts.build="eslint . && next build"
````

Ran with Next.js 16.5.3, Node.js 22.24.0, ESLint 9.39.5.
The result is the one of the old version again:
````text
The build stops, because the linter finds a mistake
````

## 9. Step 1 of the fix in a new app

> 1. Start ESLint before the build, in `package.json`:
>
>    ```json
>    "build": "eslint . && next build"
>    ```

````sh
npm pkg set scripts.build="eslint . && next build"
````

Ran with Next.js 16.5.3, Node.js 22.24.0, ESLint 9.39.5.
The result is the one of the old version again:
````text
The build stops, because the linter finds a mistake
````
