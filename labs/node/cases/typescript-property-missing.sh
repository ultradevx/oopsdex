entry=js/typescript/property-missing

cause() {
  use_typescript
  write shop/app.ts <<'E'
  interface Product { name: string; price: number }

  const shoes: Product = { name: "Shoes" };
  console.log(shoes.name, "cost", shoes.price);
E
}

try() {
  npx tsc
  node shop/app.ts
}

fix() {
  sed -i 's/name: "Shoes" }/name: "Shoes", price: 20 }/' shop/app.ts
}
