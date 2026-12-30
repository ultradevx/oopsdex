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
  node shop/app.ts | shows 'The shoes are red'
}

fix_1() {
  sed -i 's/colour/color/' shop/app.ts
}

fix_5() {
  # Both names are fine from now on, also inside the function.
  sed -i -e 's/color?: string/&; colour?: string/' -e 's/options.color/& ?? options.colour/' shop/app.ts
}
