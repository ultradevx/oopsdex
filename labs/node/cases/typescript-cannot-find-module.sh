entry=js/typescript/cannot-find-module

cause() {
  use_typescript
  write shop/store/prices.ts <<'E'
  export const shoes = 20;
E
  write shop/app.ts <<'E'
  import { shoes } from "./prices.ts";

  console.log("Shoes cost", shoes);
E
}

try() {
  npx tsc
  node shop/app.ts
}

fix_1() {
  sed -i 's#./prices.ts#./store/prices.ts#' shop/app.ts
}
