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

fix_1() {
  sed -i 's/name: "Shoes" }/name: "Shoes", price: 20 }/' shop/app.ts
}

fix_2() {
  # Now the price can be undefined, and the code has to say something else then.
  sed -i -e 's/price: number/price?: number/' -e 's/shoes.price/shoes.price ?? "a price that comes later"/' shop/app.ts
}
