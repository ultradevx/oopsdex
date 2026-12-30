entry=js/typescript/cannot-find-name

cause() {
  use_typescript
  # TypeScript doesn't know what only Node.js has.
  npm uninstall --save-dev @types/node
  sed -i '/"types"/d' tsconfig.json
  write shop/app.ts <<'E'
  console.log("The shop runs on", process.platform);
E
}

try() {
  npx tsc
  node shop/app.ts
}

fix_4_5() {
  npm install --save-dev @types/node
  # TypeScript 6 and newer only load the types that are named here.
  sed -i 's/"compilerOptions": {/&\n    "types": ["node"],/' tsconfig.json
}
