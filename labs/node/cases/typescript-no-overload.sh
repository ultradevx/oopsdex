entry=js/typescript/no-overload

cause() {
  use_typescript
  write shop/app.ts <<'E'
  interface Order { product: string; day?: string }

  const order: Order = { product: "Shoes" };
  console.log(order.product, new Date(order.day).getFullYear());
E
}

try() {
  npx tsc
  node shop/app.ts | shows 'Shoes 2026'
}

fix_4() {
  # The day can be undefined, and no form of new Date() takes that.
  sed -i 's/new Date(order.day)/new Date(order.day ?? "2026-01-31")/' shop/app.ts
}
