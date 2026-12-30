entry=js/typescript/argument-not-assignable

cause() {
  use_typescript
  write shop/app.ts <<'E'
  function connect(host: string) {
    return `Connected to ${host}`;
  }

  console.log(connect(process.env.HOST));
E
}

try() {
  npx tsc
  HOST=shop.example node shop/app.ts
  # And without the setting. Only a clear message or a good default is fine.
  { env -u HOST node shop/app.ts 2>&1 || true; } | grep -xE 'Connected to localhost|Error: HOST is not set'
}

fix_1() {
  write shop/app.ts <<'E'
  function connect(host: string) {
    return `Connected to ${host}`;
  }

  const host = process.env.HOST;
  if (!host) throw new Error("HOST is not set");
  console.log(connect(host));
E
}

fix_2() {
  sed -i 's/process.env.HOST/process.env.HOST ?? "localhost"/' shop/app.ts
}
