entry=js/typescript/argument-not-assignable

cause() {
  use_typescript
  write shop/app.ts <<'E'
  function connect(key: string) {
    return `Connected with a key of ${key.length} letters`;
  }

  console.log(connect(process.env.API_KEY));
E
}

try() {
  npx tsc
  API_KEY=secret node shop/app.ts
}

fix() {
  write shop/app.ts <<'E'
  function connect(key: string) {
    return `Connected with a key of ${key.length} letters`;
  }

  const key = process.env.API_KEY;
  if (!key) throw new Error("API_KEY is not set");
  console.log(connect(key));
E
}
