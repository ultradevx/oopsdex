entry=js/typescript/type-not-assignable

cause() {
  use_typescript
  write shop/app.ts <<'E'
  const count: number = process.argv[2];

  console.log("Order", count, "shoes for", count * 20);
E
}

try() {
  npx tsc
  node shop/app.ts 3
}

fix_2() {
  sed -i 's/process.argv\[2\]/Number(process.argv[2])/' shop/app.ts
}
