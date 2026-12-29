entry=js/typescript/unknown-property

cause() {
  use_typescript
  write shop/app.ts <<'E'
  interface Options { color?: string }

  function paint(options: Options) {
    return `The shoes are ${options.color ?? "white"}`;
  }

  console.log(paint({ colour: "red" }));
E
}

try() {
  npx tsc
  node shop/app.ts
}

fix() {
  sed -i 's/colour/color/' shop/app.ts
}
